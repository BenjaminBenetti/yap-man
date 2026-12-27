package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/clientconfig"
	"github.com/BenjaminBenetti/yap-man/internal/local"
)

// localCheckTimeout is how long the models may take to load and answer once, on
// a computer without a graphics card too.
const localCheckTimeout = 5 * time.Minute

// idleVariable is the environment variable with another time, such as 10s, after
// which the models leave the memory, for trying that out.
const idleVariable = "YAP_LOCAL_IDLE"

// localEvent is one line about an installation. Exactly one is the last: ready
// or error.
type localEvent struct {
	// Event is "progress", "trying", "ready" or "error".
	Event string `json:"event"`
	// Done and Total are bytes, with progress.
	Done  int64 `json:"done,omitempty"`
	Total int64 `json:"total,omitempty"`
	// Message says what went wrong, worded for the person who installs.
	Message string `json:"message,omitempty"`
}

// executeLocal picks the command about running the models here to run.
func executeLocal(command string, stdout io.Writer) error {
	home, err := local.DefaultHome()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	switch command {
	case "install":
		return installLocal(ctx, home, json.NewEncoder(stdout))
	case "status":
		return json.NewEncoder(stdout).Encode(home.Status(ctx))
	case "on":
		if !home.IsInstalled() {
			return local.ErrNotInstalled
		}
		return setLocal(true)
	case "off":
		return setLocal(false)
	case "remove":
		if err := setLocal(false); err != nil {
			return err
		}
		return home.Remove()
	}
	return errUsage
}

// installLocal downloads everything, tries it, and turns it on if it works.
func installLocal(ctx context.Context, home local.Home, out *json.Encoder) error {
	var told int64
	err := home.Install(ctx, http.DefaultClient, func(done, total int64) {
		// A thousand steps are enough for any progress bar.
		if step := done * 1000 / total; step != told || done == 0 {
			told = step
			_ = out.Encode(localEvent{Event: "progress", Done: done, Total: total})
		}
	})
	if err == nil {
		_ = out.Encode(localEvent{Event: "trying"})
		err = checkLocal(ctx, home)
	}
	if err == nil {
		err = setLocal(true)
	}
	if err != nil {
		_ = out.Encode(localEvent{Event: "error", Message: err.Error()})
		return err
	}
	return out.Encode(localEvent{Event: "ready"})
}

// checkLocal starts the models once.
func checkLocal(ctx context.Context, home local.Home) error {
	ctx, cancel := context.WithTimeout(ctx, localCheckTimeout)
	defer cancel()
	server := newLocalServer(home)
	defer server.Close()
	return server.Check(ctx)
}

// newLocalServer returns what turns speech into text here.
func newLocalServer(home local.Home) *local.Server {
	idle, err := time.ParseDuration(os.Getenv(idleVariable))
	if err != nil {
		idle = local.DefaultIdle
	}
	return local.NewServer(home, idle, slog.New(slog.NewTextHandler(os.Stderr, nil)))
}

// setLocal changes whether speech is turned into text here.
func setLocal(on bool) error {
	path, err := clientconfig.Path()
	if err != nil {
		return err
	}
	return clientconfig.SetLocal(path, on)
}
