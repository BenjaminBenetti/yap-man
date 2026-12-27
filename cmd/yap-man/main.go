// Command yap-man is a self-hosted voice dictation app for GNOME.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/clientconfig"
	"github.com/BenjaminBenetti/yap-man/internal/engine"
	"github.com/BenjaminBenetti/yap-man/internal/local"
	"github.com/BenjaminBenetti/yap-man/internal/mic"
	"github.com/BenjaminBenetti/yap-man/internal/route"
	"github.com/BenjaminBenetti/yap-man/internal/serverclient"
	"github.com/BenjaminBenetti/yap-man/internal/version"
)

const usage = `usage: yap-man <command>

  setup -server URL   connect to a yap-man server; reads its API key from the input
  check               try the connection to the server, or the models on this computer
  version             print the version

  local install       download the models, and turn speech into text on this computer
  local on|off        choose between this computer and the server
  local status        print what is downloaded, as JSON
  local remove        delete the models, and go back to the server

  agent login         sign in with ChatGPT, for controlling the computer
  agent logout        forget the ChatGPT account
  agent models        list the models that the account can use, as JSON
  agent new           have the next "agent run" start a new conversation

  engine              record and transcribe; run by the GNOME extension
  agent run           control the computer; run by the GNOME extension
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
	case command == "engine" && len(rest) == 0:
		return runEngine(stdin, stdout)
	case command == "local" && len(rest) == 1:
		return executeLocal(rest[0], stdout)
	case command == "agent" && len(rest) == 1:
		return executeAgent(rest[0], stdin, stdout)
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

// check tries what is chosen in the settings.
func check(stdout io.Writer) error {
	config, err := settings()
	if err != nil {
		return err
	}
	if config.Local {
		home, err := local.DefaultHome()
		if err != nil {
			return err
		}
		if err := checkLocal(context.Background(), home); err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, "it works on this computer")
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	if err := serverclient.New(connection, http.DefaultClient).Check(ctx); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "connected")
	return err
}

// settings returns the settings as they are now.
func settings() (clientconfig.Config, error) {
	path, err := clientconfig.Path()
	if err != nil {
		return clientconfig.Config{}, err
	}
	return clientconfig.Load(path)
}

// connection returns the server from the settings.
func connection() (serverclient.Connection, error) {
	config, err := settings()
	return serverclient.Connection{URL: config.Server, Key: config.Key}, err
}

// isLocal reports whether the settings say to do without the server.
func isLocal() bool {
	config, err := settings()
	return err == nil && config.Local
}

// runEngine serves the extension until it goes away. What keeps the engine from
// starting is reported to the extension too, which shows it.
func runEngine(stdin io.Reader, stdout io.Writer) error {
	emitter := engine.NewEmitter(stdout)
	dictation, end, err := newEngine(emitter)
	if err != nil {
		emitter.Emit(engine.Event{Event: "error", Message: err.Error()})
		return err
	}
	defer end()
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

// newEngine connects the engine to the microphone, and to the server and the
// models here. end has to be called when the engine has stopped.
func newEngine(emitter *engine.Emitter) (dictation *engine.Engine, end func(), err error) {
	if _, err := settings(); err != nil {
		return nil, nil, err
	}
	recorder, err := mic.NewRecorder(exec.LookPath)
	if err != nil {
		return nil, nil, err
	}
	home, err := local.DefaultHome()
	if err != nil {
		return nil, nil, err
	}
	here := newLocalServer(home)
	there := serverclient.New(connection, &http.Client{Timeout: dictationTimeout})
	return engine.New(recorder, route.New(isLocal, here, there), emitter), here.Close, nil
}
