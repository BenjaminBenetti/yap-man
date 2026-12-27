package main

import (
	"context"
	"encoding/json"
	"flag"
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
func executeLocal(command string, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("local", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	small := flags.Bool("small", false, "")
	if flags.Parse(args) != nil {
		return errUsage
	}
	if command == "device" {
		return executeDevice(flags.Args())
	}
	if flags.NArg() != 0 {
		return errUsage
	}
	home, err := local.DefaultHome(sizeFor(*small))
	if err != nil {
		return err
	}
	turnOn := func() error {
		return change(func(config *clientconfig.Config) { config.Local, config.Small = true, *small })
	}
	turnOff := func() error {
		return change(func(config *clientconfig.Config) { config.Local = false })
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	switch command {
	case "install":
		return installLocal(ctx, home, turnOn, json.NewEncoder(stdout))
	case "status":
		return json.NewEncoder(stdout).Encode(home.Status(ctx))
	case "on":
		if !home.IsInstalled() {
			return local.ErrNotInstalled
		}
		return turnOn()
	case "off":
		return turnOff()
	case "remove":
		if err := turnOff(); err != nil {
			return err
		}
		return home.Remove()
	}
	return errUsage
}

// executeDevice changes what the models run on.
func executeDevice(args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	home, err := local.DefaultHome(local.Normal)
	if err != nil {
		return err
	}
	if err := home.CheckDevice(context.Background(), args[0]); err != nil {
		return err
	}
	return change(func(config *clientconfig.Config) { config.Device = args[0] })
}

// installLocal downloads everything, tries it, and turns it on if it works.
func installLocal(ctx context.Context, home local.Home, turnOn func() error, out *json.Encoder) error {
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
		err = checkLocal(ctx, home, savedDevice())
	}
	if err == nil {
		err = turnOn()
	}
	if err != nil {
		_ = out.Encode(localEvent{Event: "error", Message: err.Error()})
		return err
	}
	return out.Encode(localEvent{Event: "ready"})
}

// checkLocal starts the models once.
func checkLocal(ctx context.Context, home local.Home, device string) error {
	ctx, cancel := context.WithTimeout(ctx, localCheckTimeout)
	defer cancel()
	server := newLocalServer(home, device)
	defer server.Close()
	return server.Check(ctx)
}

// savedDevice returns what the models run on, according to the settings. That can
// be chosen before anything else is set up.
func savedDevice() string {
	path, err := clientconfig.Path()
	if err != nil {
		return local.Automatic
	}
	config, err := clientconfig.Read(path)
	if err != nil {
		return local.Automatic
	}
	return config.Device
}

// newLocalServer returns what turns speech into text here.
func newLocalServer(home local.Home, device string) *local.Server {
	idle, err := time.ParseDuration(os.Getenv(idleVariable))
	if err != nil {
		idle = local.DefaultIdle
	}
	return local.NewServer(home, device, idle, slog.New(slog.NewTextHandler(os.Stderr, nil)))
}

// change changes something in the settings.
func change(what func(config *clientconfig.Config)) error {
	path, err := clientconfig.Path()
	if err != nil {
		return err
	}
	return clientconfig.Change(path, what)
}
