package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/agent"
	"github.com/BenjaminBenetti/yap-man/internal/openaimodels"
	"github.com/BenjaminBenetti/yap-man/internal/pi"
)

const (
	// signInTimeout is how long someone has to sign in, with the download of Pi.
	signInTimeout = 15 * time.Minute
	// modelsTimeout is how long OpenAI may take to list its models.
	modelsTimeout = 30 * time.Second
)

// openAIVariable is the environment variable with another address for OpenAI,
// for trying things out without it.
const openAIVariable = "YAP_OPENAI_URL"

// executeAgent picks the command about controlling the computer to run.
func executeAgent(command string, stdin io.Reader, stdout io.Writer) error {
	home, err := pi.DefaultHome()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	switch command {
	case "login":
		return signIn(ctx, home)
	case "logout":
		return home.SignOut(ctx)
	case "models":
		return listModels(ctx, home, stdout)
	case "new":
		return home.StartOver(pi.Hands(nil, nil), pi.Thinker(""))
	case "run":
		return runAgent(ctx, home, stdin, stdout)
	}
	return errUsage
}

// signIn downloads Pi if it is not there yet, and signs in.
func signIn(ctx context.Context, home pi.Home) error {
	ctx, cancel := context.WithTimeout(ctx, signInTimeout)
	defer cancel()
	if err := home.Install(ctx, http.DefaultClient); err != nil {
		return err
	}
	return home.SignIn(ctx)
}

// listModels prints what the account can use, and prepares Pi for it.
func listModels(ctx context.Context, home pi.Home, stdout io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, modelsTimeout)
	defer cancel()
	token, err := home.Token(ctx)
	if err != nil {
		return err
	}
	other := os.Getenv(openAIVariable)
	url := other
	if url == "" {
		url = openaimodels.DefaultURL
	}
	models, err := openaimodels.Fetch(ctx, http.DefaultClient, url, token)
	if err != nil {
		return err
	}
	if err := home.Learn(ctx, models, other); err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(models)
}

// runAgent serves the extension until it goes away. What keeps the agent from
// working is reported to the extension too, which shows it.
func runAgent(ctx context.Context, home pi.Home, stdin io.Reader, stdout io.Writer) error {
	emitter := agent.NewEmitter(stdout)
	err := connectAgent(ctx, home, stdin, emitter)
	if err != nil {
		emitter.Emit(agent.Event{Event: "error", Message: err.Error(), SetUp: errors.Is(err, pi.ErrNotSetUp)})
	}
	return err
}

// connectAgent runs the two agents and connects them to the extension.
func connectAgent(ctx context.Context, home pi.Home, stdin io.Reader, emitter *agent.Emitter) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if _, err := home.Token(ctx); err != nil {
		return err
	}
	folders, err := makeFolders()
	if err != nil {
		return err
	}
	servers, err := home.ConnectServers(folders.servers)
	if err != nil {
		// Everything else works without them.
		emitter.Emit(agent.Event{Event: "error", Message: err.Error()})
	}
	skills, err := pi.Skills(folders.skills)
	if err != nil {
		return err
	}
	hands, err := home.Start(ctx, pi.Hands(skills, servers), folders.work, os.Stderr)
	if err != nil {
		return err
	}
	thinker, err := home.Start(ctx, pi.Thinker(folders.skills), folders.work, os.Stderr)
	if err != nil {
		return err
	}
	commands := make(chan agent.Command)
	failed := make(chan error, 1)
	go func() { failed <- agent.ReadCommands(stdin, commands) }()
	if err := agent.New(hands, thinker, emitter).Run(ctx, commands); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return nil
	}
	return errors.Join(<-failed, hands.Close(), thinker.Close())
}

// folders are the ones that the user shares with the agents.
type folders struct {
	// work is where the agents start, and what they make goes there.
	work string
	// skills and servers are for the user to add to what the thinker can do.
	skills, servers string
}

// makeFolders returns the folders, and makes those that are not there:
//
//	~/yap          so that files are not all over the home folder
//	├── skills     one folder for each skill
//	└── mcp        files with MCP servers
func makeFolders() (folders, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return folders{}, err
	}
	work := filepath.Join(home, "yap")
	made := folders{work: work, skills: filepath.Join(work, "skills"), servers: filepath.Join(work, "mcp")}
	return made, errors.Join(os.MkdirAll(made.skills, 0o750), os.MkdirAll(made.servers, 0o750))
}
