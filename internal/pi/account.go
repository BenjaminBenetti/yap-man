package pi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// provider is how Pi calls OpenAI with a ChatGPT login.
const provider = "openai"

// SignIn opens OpenAI's page in the browser and waits until the user has signed
// in there with a ChatGPT account.
func (h Home) SignIn(ctx context.Context) error {
	outside, inside, err := openTerminal()
	if err != nil {
		return err
	}
	defer func() { _ = outside.Close() }()
	command := h.command(ctx, "auth", "login", provider)
	// Pi signs in only from a terminal.
	command.Stdin, command.Stdout, command.Stderr = inside, inside, inside
	command.SysProcAttr.Setsid = true
	command.SysProcAttr.Setctty = true
	err = command.Start()
	_ = inside.Close()
	if err != nil {
		return setUpError(err)
	}
	// It ends with an error once Pi has closed its end.
	said, _ := io.ReadAll(outside)
	if err := command.Wait(); err != nil {
		if ctx.Err() != nil {
			return errors.New("nobody signed in")
		}
		return errors.New(lastLine(said))
	}
	return nil
}

// SignOut forgets the ChatGPT account.
func (h Home) SignOut(ctx context.Context) error {
	return setUpError(h.command(ctx, "auth", "logout", provider).Run())
}

// Token returns what lets a request to OpenAI in, or ErrNotSetUp.
func (h Home) Token(ctx context.Context) (string, error) {
	token, err := h.command(ctx, "auth", "check", "--provider", provider, "--credentials").Output()
	if err != nil || len(bytes.TrimSpace(token)) == 0 {
		return "", errors.Join(ErrNotSetUp, ctx.Err())
	}
	return string(bytes.TrimSpace(token)), nil
}

// command prepares running Pi with these arguments. It ends when yap-man does. The
// commands that it runs find it as pi, for what the thinker does with MCP servers.
func (h Home) command(ctx context.Context, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, h.program(), append([]string{"--agent-dir", h.agentDir()}, args...)...)
	path := filepath.Dir(h.program()) + string(os.PathListSeparator) + os.Getenv("PATH")
	command.Env = append(os.Environ(), "PI_SKIP_VERSION_CHECK=1", "PATH="+path)
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	return command
}

// setUpError makes it clear what to do when Pi has not been downloaded.
func setUpError(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotSetUp
	}
	return err
}

// lastLine returns the last thing that a program printed to a terminal.
func lastLine(said []byte) string {
	lines := strings.Split(strings.TrimSpace(string(said)), "\n")
	line := lines[len(lines)-1]
	// Without what moves the cursor.
	if at := strings.LastIndex(line, "\x1b["); at >= 0 {
		line = strings.TrimLeft(line[at+2:], "0123456789;?")
		if line != "" {
			line = line[1:]
		}
	}
	if line = strings.TrimSpace(line); line == "" {
		return "signing in did not work"
	}
	return line
}
