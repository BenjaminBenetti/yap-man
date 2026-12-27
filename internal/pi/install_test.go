package pi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zip.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// offer serves a file and returns the release with it, and how often it was asked for.
func offer(t *testing.T, file []byte) (release, *int) {
	t.Helper()
	count := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*count++
		_, _ = w.Write(file)
	}))
	t.Cleanup(server.Close)
	sum := sha256.Sum256(file)
	return release{url: server.URL, sum: hex.EncodeToString(sum[:])}, count
}

// TestInstall downloads Pi once, and can run it.
func TestInstall(t *testing.T) {
	home := NewHome(t.TempDir())
	from, count := offer(t, pack(t,
		tar.Header{Name: "pi/", Typeflag: tar.TypeDir, Mode: 0o755},
		tar.Header{Name: "pi/pi", Typeflag: tar.TypeReg, Mode: 0o755},
		tar.Header{Name: "pi/docs/rpc.md", Typeflag: tar.TypeReg, Mode: 0o644}))
	for range 2 {
		if err := home.install(context.Background(), http.DefaultClient, from); err != nil {
			t.Fatal(err)
		}
	}
	if *count != 1 {
		t.Errorf("downloaded %d times", *count)
	}
	for name, mode := range map[string]os.FileMode{"pi": 0o700, "docs/rpc.md": 0o600} {
		info, err := os.Stat(filepath.Join(filepath.Dir(home.program()), name))
		if err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s: %v, %v", name, info, err)
		}
	}
	left, err := filepath.Glob(filepath.Join(home.dir, "pi", ".download-*"))
	if err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

// TestInstallRefuses leaves nothing behind that looks like Pi when something is wrong.
func TestInstallRefuses(t *testing.T) {
	good := tar.Header{Name: "pi/pi", Typeflag: tar.TypeReg, Mode: 0o755}
	other, _ := offer(t, pack(t, good))
	other.sum = strings.Repeat("0", 64)
	outside, _ := offer(t, pack(t, good, tar.Header{Name: "../../outside", Typeflag: tar.TypeReg, Mode: 0o644}))
	link, _ := offer(t, pack(t, good, tar.Header{Name: "pi/link", Typeflag: tar.TypeSymlink, Linkname: "/etc"}))
	for name, from := range map[string]release{"another file": other, "a path outside": outside, "a link": link} {
		dir := t.TempDir()
		home := NewHome(filepath.Join(dir, "home"))
		if err := home.install(context.Background(), http.DefaultClient, from); err == nil {
			t.Errorf("%s: no error", name)
		}
		if _, err := os.Stat(home.program()); err == nil {
			t.Errorf("%s: Pi is there", name)
		}
	}
}
