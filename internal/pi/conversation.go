package pi

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// currentFile holds the name of the conversation to go on with. The extension
// writes it when a conversation starts; see conversation.js.
const currentFile = "current"

// conversationName matches the names that Pi gives to conversations.
var conversationName = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z-]*$`)

// conversationsDir is where Pi keeps what was said, with nothing but words in it.
func (h Home) conversationsDir() string {
	return filepath.Join(h.agentDir(), "conversations")
}

// StartOver has the next Start begin a new conversation. The last one stays on
// the disk. A Pi that is running is told to with its own command instead.
func (h Home) StartOver() error {
	err := os.Remove(filepath.Join(h.conversationsDir(), currentFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// conversation returns what has Pi go on with the last conversation, or begin a
// new one if there is none.
//
//	Start ─► current? ─ no ──► new one ──┐
//	             └ yes ─► that one       └─► the extension writes current
func (h Home) conversation() ([]string, error) {
	// Only for this user: it is about everything they do.
	if err := os.MkdirAll(h.conversationsDir(), 0o700); err != nil {
		return nil, err
	}
	args := []string{"--session-dir", h.conversationsDir()}
	data, err := os.ReadFile(filepath.Join(h.conversationsDir(), currentFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if name := strings.TrimSpace(string(data)); conversationName.MatchString(name) {
		args = append(args, "--session-id", name)
	}
	return args, nil
}
