package download

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// source serves one file, and can break off.
type source struct {
	content []byte
	// breakAfter is how many bytes of each reply arrive; 0 for all.
	breakAfter int
	ranges     []string
}

// ServeHTTP sends the file, or the part that is asked for.
func (s *source) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.ranges = append(s.ranges, r.Header.Get("Range"))
	if s.breakAfter > 0 {
		w = &breaking{ResponseWriter: w, left: s.breakAfter}
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(s.content))
}

// breaking is a connection that is cut after some bytes.
type breaking struct {
	http.ResponseWriter
	left int
}

// Write sends what is left, and then cuts the connection.
func (b *breaking) Write(data []byte) (int, error) {
	if len(data) <= b.left {
		b.left -= len(data)
		return b.ResponseWriter.Write(data)
	}
	_, _ = b.ResponseWriter.Write(data[:b.left])
	_ = http.NewResponseController(b.ResponseWriter).Flush()
	panic(http.ErrAbortHandler)
}

// offer serves content and returns the File for it.
func offer(t *testing.T, from *source) File {
	t.Helper()
	server := httptest.NewServer(from)
	t.Cleanup(server.Close)
	sum := sha256.Sum256(from.content)
	return File{URL: server.URL, Sum: hex.EncodeToString(sum[:]), Size: int64(len(from.content))}
}

// ignore takes progress and does nothing with it.
func ignore(int64) {}

// TestFetchGoesOn gets a file over connections that keep breaking, and without
// asking for any byte twice.
func TestFetchGoesOn(t *testing.T) {
	from := &source{content: bytes.Repeat([]byte("0123456789"), 300), breakAfter: 1000}
	path := filepath.Join(t.TempDir(), "model")
	var last int64
	if err := Fetch(t.Context(), http.DefaultClient, offer(t, from), path, func(done int64) { last = done }); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, from.content) {
		t.Errorf("got %d bytes, %v", len(got), err)
	}
	if want := ",bytes=1000-,bytes=2000-"; strings.Join(from.ranges, ",") != want || last != 3000 {
		t.Errorf("asked for %q, ended at %d", from.ranges, last)
	}
}

// TestFetchLater goes on with what an earlier Fetch left behind.
func TestFetchLater(t *testing.T) {
	from := &source{content: []byte("hello there")}
	path := filepath.Join(t.TempDir(), "model")
	if err := os.WriteFile(path+".part", []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Fetch(t.Context(), http.DefaultClient, offer(t, from), path, ignore); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "hello there" || from.ranges[0] != "bytes=5-" {
		t.Errorf("got %q, %v, after asking for %q", got, err, from.ranges)
	}
	if _, err := os.Stat(path + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the part is still there: %v", err)
	}
}

// TestFetchRefuses starts over after anything but the file that was meant.
func TestFetchRefuses(t *testing.T) {
	from := &source{content: []byte("hello there")}
	file := offer(t, from)
	path := filepath.Join(t.TempDir(), "model")
	for _, left := range []string{"HELLO", "hello there, and more"} {
		if err := os.WriteFile(path+".part", []byte(left), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Fetch(t.Context(), http.DefaultClient, file, path, ignore); !errors.Is(err, errOther) {
			t.Errorf("after %q: %v", left, err)
		}
		if err := Fetch(t.Context(), http.DefaultClient, file, path, ignore); err != nil {
			t.Errorf("the second time: %v", err)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	file.URL += "/%"
	if err := Fetch(t.Context(), http.DefaultClient, file, path, ignore); err == nil {
		t.Error("no error for a wrong address")
	}
}

// pack makes a .tar.gz file of these entries.
func pack(t *testing.T, entries ...tar.Header) []byte {
	t.Helper()
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	archive := tar.NewWriter(zip)
	for _, entry := range entries {
		if entry.Typeflag == tar.TypeReg {
			entry.Size = int64(len("content"))
		}
		if err := archive.WriteHeader(&entry); err != nil {
			t.Fatal(err)
		}
		if entry.Typeflag == tar.TypeReg {
			if _, err := archive.Write([]byte("content")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := errors.Join(archive.Close(), zip.Close()); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// TestFetchFolder unpacks a program with its libraries, once.
func TestFetchFolder(t *testing.T) {
	from := &source{content: pack(t,
		tar.Header{Name: "llama/", Typeflag: tar.TypeDir, Mode: 0o755},
		tar.Header{Name: "llama/server", Typeflag: tar.TypeReg, Mode: 0o755},
		tar.Header{Name: "llama/lib.so.1", Typeflag: tar.TypeReg, Mode: 0o644},
		tar.Header{Name: "llama/lib.so", Typeflag: tar.TypeSymlink, Linkname: "lib.so.1"})}
	file := offer(t, from)
	parent := t.TempDir()
	for range 2 {
		if err := FetchFolder(t.Context(), http.DefaultClient, file, filepath.Join(parent, "b1"), ignore); err != nil {
			t.Fatal(err)
		}
	}
	if len(from.ranges) != 1 {
		t.Errorf("downloaded %d times", len(from.ranges))
	}
	for name, mode := range map[string]os.FileMode{"server": 0o700, "lib.so": 0o600} {
		info, err := os.Stat(filepath.Join(parent, "b1", "llama", name))
		if err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s: %v, %v", name, info, err)
		}
	}
	if left, err := os.ReadDir(parent); err != nil || len(left) != 1 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

// TestFetchFolderRefuses leaves nothing behind that looks complete when something is wrong.
func TestFetchFolderRefuses(t *testing.T) {
	good := tar.Header{Name: "llama/server", Typeflag: tar.TypeReg, Mode: 0o755}
	for name, bad := range map[string]tar.Header{
		"a path outside":      {Name: "../../outside", Typeflag: tar.TypeReg, Mode: 0o644},
		"a link outside":      {Name: "llama/link", Typeflag: tar.TypeSymlink, Linkname: "/etc"},
		"a link further up":   {Name: "llama/link", Typeflag: tar.TypeSymlink, Linkname: ".."},
		"something different": {Name: "llama/pipe", Typeflag: tar.TypeFifo},
	} {
		parent := t.TempDir()
		file := offer(t, &source{content: pack(t, good, bad)})
		if err := FetchFolder(t.Context(), http.DefaultClient, file, filepath.Join(parent, "b1"), ignore); err == nil {
			t.Errorf("%s: no error", name)
		}
		if left, err := os.ReadDir(parent); err != nil || len(left) != 0 {
			t.Errorf("%s: left behind %v, %v", name, left, err)
		}
	}
}
