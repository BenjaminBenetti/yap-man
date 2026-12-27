package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// actVariable has this test program act as llama.cpp's server instead. Its value
// is what goes wrong, or "well".
const actVariable = "YAP_TEST_LLAMA"

// TestMain runs the tests, or acts as llama.cpp.
func TestMain(m *testing.M) {
	if act := os.Getenv(actVariable); act != "" {
		actAsLlama(act, os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

// actAsLlama answers requests with the arguments that it was started with.
func actAsLlama(act string, args []string) {
	if act == "broken" || act == "card" && !slices.Contains(args, "--no-mmproj-offload") {
		fmt.Fprintln(os.Stderr, "0.00.020.573 E srv    load_model: not enough memory")
		fmt.Fprintln(os.Stderr, "0.00.020.600 E srv    main: exiting")
		os.Exit(1)
	}
	listener, err := net.Listen("unix", args[slices.Index(args, "--host")+1])
	if err != nil {
		panic(err)
	}
	starting := 3
	_ = http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { //nolint:gosec // it is a test
		switch {
		case r.URL.Path == "/v1/health" && starting > 0:
			starting--
			w.WriteHeader(http.StatusServiceUnavailable)
		case r.URL.Path == "/v1/die":
			os.Exit(1)
		case r.URL.Path == "/v1/args":
			_, _ = fmt.Fprintf(w, "%q", strings.Join(append(args, os.Getenv("LLAMA_ARG_MODEL")), " "))
		}
	}))
}

// begin starts the pretended llama.cpp, with its sockets in a folder that is returned.
func begin(t *testing.T, act string) (program, string, error) {
	t.Helper()
	sockets := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", sockets)
	t.Setenv("LLAMA_ARG_MODEL", "another")
	t.Setenv(actVariable, act)
	started, err := startLlama(os.Args[0], []string{"--model", "m"}, [][]string{nil, onProcessor}, func(context.Context, *openai.Client) error { return nil })
	return started, sockets, err
}

// argsOf asks a program how it was started.
func argsOf(t *testing.T, from program) string {
	t.Helper()
	var args string
	api := openai.NewClient(address, "", &http.Client{Transport: from})
	if err := api.Post(t.Context(), "/args", "text/plain", strings.NewReader(""), &args); err != nil {
		t.Fatal(err)
	}
	return args
}

// TestLlama waits until it is up, reaches it, and stops it without a trace.
func TestLlama(t *testing.T) {
	started, sockets, err := begin(t, "well")
	if err != nil {
		t.Fatal(err)
	}
	// Nothing after "--model m": it uses the card, and not the settings of another llama.cpp.
	if args := argsOf(t, started); !strings.HasSuffix(args, "--model m ") {
		t.Errorf("it was started with %q", args)
	}
	started.Stop()
	select {
	case <-started.Ended():
	default:
		t.Error("it has not ended")
	}
	if left, err := os.ReadDir(sockets); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

// TestSweep deletes what a yap-man that was killed left, and nothing that is in use.
func TestSweep(t *testing.T) {
	started, sockets, err := begin(t, "well")
	if err != nil {
		t.Fatal(err)
	}
	defer started.Stop()
	old := filepath.Join(sockets, socketDir+"old")
	if err := os.Mkdir(old, 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(old, socketName)})
	if err != nil {
		t.Fatal(err)
	}
	listener.SetUnlinkOnClose(false)
	sweep(sockets)
	if left, err := os.ReadDir(sockets); err != nil || len(left) != 2 {
		t.Errorf("while both are in use: %v, %v", left, err)
	}
	_ = listener.Close()
	sweep(sockets)
	if left, err := os.ReadDir(sockets); err != nil || len(left) != 1 || left[0].Name() == socketDir+"old" {
		t.Errorf("once one is not: %v, %v", left, err)
	}
	argsOf(t, started)
}

// TestLlamaWithoutCard goes on without the graphics card if that does not work.
func TestLlamaWithoutCard(t *testing.T) {
	started, _, err := begin(t, "card")
	if err != nil {
		t.Fatal(err)
	}
	defer started.Stop()
	if args := argsOf(t, started); !strings.HasSuffix(args, "--model m --device none --no-mmproj-offload ") {
		t.Errorf("it was started with %q", args)
	}
}

// TestLlamaFails says why, in as few words as possible.
func TestLlamaFails(t *testing.T) {
	_, sockets, err := begin(t, "broken")
	if want := "Local AI cannot start: srv    load_model: not enough memory"; err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
	if left, err := os.ReadDir(sockets); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
	_, err = startLlama(filepath.Join(sockets, "nothing"), nil, [][]string{nil, onProcessor}, nil)
	if !errors.Is(err, ErrNotInstalled) {
		t.Errorf("without a program: %v", err)
	}
}

// TestLlamaDies has the next one answer when one dies over a request.
func TestLlamaDies(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv(actVariable, "well")
	count := 0
	d := newOnDemand(func() (program, error) {
		count++
		return startLlama(os.Args[0], nil, [][]string{nil, onProcessor}, func(context.Context, *openai.Client) error { return nil })
	}, DefaultIdle)
	defer d.Close()
	client := &http.Client{Transport: d}
	for _, path := range []string{"/args", "/die", "/args"} {
		reply, err := client.Post(address+path, "text/plain", strings.NewReader("hello"))
		if (err != nil) != (path == "/die") {
			t.Errorf("%s: %v", path, err)
		}
		if err == nil {
			_, _ = io.Copy(io.Discard, reply.Body)
			_ = reply.Body.Close()
		}
	}
	// One that died over /die, one that died over /die again, and the last one.
	if count != 3 {
		t.Errorf("started %d times", count)
	}
}

// TestSharing leaves half of the processor to the other program.
func TestSharing(t *testing.T) {
	for cpus, want := range map[int]string{1: "1", 2: "1", 4: "2", 8: "4", 12: "6", 16: "8", 64: "8"} {
		if got := sharing(cpus); got[0] != "--threads" || got[1] != want {
			t.Errorf("with %d: %v", cpus, got)
		}
	}
}
