package local

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/download"
)

// offer serves files by name, and returns where each one is.
func offer(t *testing.T, files map[string][]byte) map[string]download.File {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(files[r.URL.Path[1:]])
	}))
	t.Cleanup(server.Close)
	offered := map[string]download.File{}
	for name, content := range files {
		sum := sha256.Sum256(content)
		offered[name] = download.File{URL: server.URL + "/" + name, Sum: hex.EncodeToString(sum[:]), Size: int64(len(content))}
	}
	return offered
}

// packLlama makes a build of llama.cpp that only runs script.
func packLlama(t *testing.T, script string) []byte {
	t.Helper()
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	archive := tar.NewWriter(zip)
	header := &tar.Header{Name: "llama-" + llamaVersion + "/llama-server", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(script))}
	if err := archive.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	_, err := archive.Write([]byte(script))
	if err := errors.Join(err, archive.Close(), zip.Close()); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// homeWith returns an empty Home for which llama.cpp is script.
func homeWith(t *testing.T, script string) Home {
	t.Helper()
	offered := offer(t, map[string][]byte{"llama": packLlama(t, script), "a.gguf": []byte("speech"), "b.gguf": []byte("words")})
	home := NewHome(filepath.Join(t.TempDir(), "local"), Normal)
	home.builds = map[string]download.File{runtime.GOARCH: offered["llama"]}
	delete(offered, "llama")
	home.models = offered
	return home
}

// TestInstall downloads what is missing, tells how far it is, and cleans up.
func TestInstall(t *testing.T) {
	const script = "#!/bin/sh\necho 'Vulkan0: a card (2 MiB, 1 MiB free)'\n"
	home := homeWith(t, script)
	old := home.path("old.gguf")
	others := []string{home.path(smallCleanupModel), home.path(smallSpeechEars + download.Partial)}
	if err := errors.Join(os.MkdirAll(home.dir, 0o700), os.WriteFile(old, nil, 0o600), os.WriteFile(others[0], nil, 0o600), os.WriteFile(others[1], nil, 0o600), os.WriteFile(home.path("a.gguf"), []byte("speech"), 0o600)); err != nil {
		t.Fatal(err)
	}
	if home.IsInstalled() {
		t.Error("it is installed already")
	}
	var seen []int64
	err := home.Install(t.Context(), http.DefaultClient, func(done, total int64) {
		if total != home.total() {
			t.Errorf("total = %d", total)
		}
		seen = append(seen, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen[0] != int64(len("speech")) || seen[len(seen)-1] != home.total() {
		t.Errorf("progress = %v of %d", seen, home.total())
	}
	used := int64(len("speech") + len("words") + len(script))
	if status := home.Status(t.Context()); !reflect.DeepEqual(status, Status{Installed: true, Total: home.total(), Used: used, Cards: []string{"a card"}}) {
		t.Errorf("status = %+v", status)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an old model is still there: %v", err)
	}
	for _, other := range others {
		if _, err := os.Stat(other); err != nil {
			t.Errorf("what the other size needs is gone: %v", err)
		}
	}
	if err := home.Remove(); err != nil || home.IsInstalled() {
		t.Errorf("after removing it: %v, installed %v", err, home.IsInstalled())
	}
}

// TestInstallStops before the models if llama.cpp does not run, and when asked to.
func TestInstallStops(t *testing.T) {
	home := homeWith(t, "#!/bin/sh\necho 'libgomp.so.1: cannot open' >&2\nexit 127\n")
	err := home.Install(t.Context(), http.DefaultClient, func(int64, int64) {})
	if err == nil || !strings.HasSuffix(err.Error(), "libgomp.so.1: cannot open") {
		t.Errorf("without a library: %v", err)
	}
	if _, err := os.Stat(home.path("a.gguf")); err == nil {
		t.Error("the models were downloaded")
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if err := homeWith(t, "").Install(stopped, http.DefaultClient, func(int64, int64) {}); !errors.Is(err, context.Canceled) {
		t.Errorf("when stopped: %v", err)
	}
	full := homeWith(t, "")
	full.models["huge.gguf"] = download.File{Size: 1 << 60}
	if err := full.Install(t.Context(), http.DefaultClient, nil); err == nil || !strings.Contains(err.Error(), "on the disk") {
		t.Errorf("without room: %v", err)
	}
}

// TestSizes makes sure that there is a download for each model, and that the
// small ones are smaller.
func TestSizes(t *testing.T) {
	totals := map[Size]int64{}
	for size := range lineups {
		home := NewHome(t.TempDir(), size)
		if len(home.models) != 4 || home.lineup.context == 0 {
			t.Errorf("%s: %+v", size, home.lineup)
		}
		for name, file := range home.models {
			if !strings.HasSuffix(file.URL, "/"+name) || len(file.Sum) != 64 || file.Size == 0 {
				t.Errorf("%s: %s comes from %+v", size, name, file)
			}
		}
		totals[size] = home.total()
	}
	if totals[Small] >= totals[Normal]*2/3 {
		t.Errorf("small is %d bytes, normal %d", totals[Small], totals[Normal])
	}
}
