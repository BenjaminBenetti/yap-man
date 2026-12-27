// Command yap-man is a self-hosted voice dictation app for GNOME.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/extension"
	"github.com/BenjaminBenetti/yap-man/internal/clientconfig"
	"github.com/BenjaminBenetti/yap-man/internal/desktop"
	"github.com/BenjaminBenetti/yap-man/internal/engine"
	"github.com/BenjaminBenetti/yap-man/internal/mic"
	"github.com/BenjaminBenetti/yap-man/internal/serverclient"
	"github.com/BenjaminBenetti/yap-man/internal/version"
)

const usage = `usage: yap-man <command>

  setup -server URL   connect to a yap-man server; reads its API key from the input
  check               try the connection to the server
  install             install the GNOME extension for the current user
  version             print the version

  engine              record and transcribe; run by the GNOME extension
`

// dictationTimeout is how long the server may take for one recording.
const dictationTimeout = 3 * time.Minute

// checkTimeout is how long the server may take to say that it is there.
const checkTimeout = 10 * time.Second

// errUsage means that the command line makes no sense.
var errUsage = errors.New("usage")

// main runs the command line and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes one command and returns the process exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	err := execute(args, stdin, stdout)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		_, _ = io.WriteString(stderr, usage)
		return 2
	default:
		_, _ = fmt.Fprintln(stderr, "yap-man:", err)
		return 1
	}
}

// execute picks the command to run.
func execute(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	switch command, rest := args[0], args[1:]; {
	case command == "setup":
		return setup(rest, stdin, stdout)
	case command == "check" && len(rest) == 0:
		return check(stdout)
	case command == "install" && len(rest) == 0:
		return install(stdout)
	case command == "engine" && len(rest) == 0:
		return runEngine(stdin, stdout)
	case command == "version" && len(rest) == 0:
		_, err := fmt.Fprintln(stdout, version.Version)
		return err
	}
	return errUsage
}

// setup saves the connection to a server.
func setup(args []string, stdin io.Reader, stdout io.Writer) error {
	flags := flag.NewFlagSet("setup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	server := flags.String("server", "", "")
	if flags.Parse(args) != nil || *server == "" || flags.NArg() != 0 {
		return errUsage
	}
	_, _ = fmt.Fprint(stdout, "API key: ")
	key, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	path, err := clientconfig.Path()
	if err != nil {
		return err
	}
	config := clientconfig.Config{Server: strings.TrimSpace(*server), Key: strings.TrimSpace(key)}
	if err := clientconfig.Save(path, config); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "saved to", path)
	return err
}

// check tries the saved connection.
func check(stdout io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	if err := serverclient.New(connection, http.DefaultClient).Check(ctx); err != nil {
		return err
	}
	_, err := fmt.Fprintln(stdout, "connected")
	return err
}

// connection returns the server from the settings as they are now.
func connection() (serverclient.Connection, error) {
	path, err := clientconfig.Path()
	if err != nil {
		return serverclient.Connection{}, err
	}
	config, err := clientconfig.Load(path)
	return serverclient.Connection{URL: config.Server, Key: config.Key}, err
}

// install puts this program and its extension in place.
func install(stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	files, err := fs.Sub(extension.Files, "src")
	if err != nil {
		return err
	}
	installer := desktop.Installer{Home: home, UUID: extension.UUID, Extension: files, Run: desktop.Run}
	if err := installer.Install(self); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "Installed. Log out and back in to start using it.")
	return err
}

// runEngine serves the extension until it goes away. What keeps the engine from
// starting is reported to the extension too, which shows it.
func runEngine(stdin io.Reader, stdout io.Writer) error {
	emitter := engine.NewEmitter(stdout)
	dictation, err := newEngine(emitter)
	if err != nil {
		emitter.Emit(engine.Event{Event: "error", Message: err.Error()})
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	commands := make(chan engine.Command)
	failed := make(chan error, 1)
	go func() { failed <- engine.ReadCommands(stdin, commands) }()
	dictation.Run(ctx, commands)
	if ctx.Err() != nil {
		return nil
	}
	return <-failed
}

// newEngine connects the engine to the microphone and the server.
func newEngine(emitter *engine.Emitter) (*engine.Engine, error) {
	if _, err := connection(); err != nil {
		return nil, err
	}
	recorder, err := mic.NewRecorder(exec.LookPath)
	if err != nil {
		return nil, err
	}
	server := serverclient.New(connection, &http.Client{Timeout: dictationTimeout})
	return engine.New(recorder, server, emitter), nil
}
