// Package pi downloads and runs Pi, the coding agent that yap-man uses to
// control the computer: https://github.com/earendil-works/pi.
//
//	Install ─► the program       SignIn ─► the ChatGPT account
//	                 └───► Start ◄──────────────┘
//	                         └─► one Pi for each Role
//
// It is apart from a Pi that the user may have: it has its own settings and login.
package pi

import (
	"bytes"
	"embed"
	"errors"
	"os"
	"path/filepath"

	"github.com/BenjaminBenetti/yap-man/internal/userdata"
)

// ErrNotSetUp means that Pi cannot be used before the user has signed in.
var ErrNotSetUp = errors.New("sign in with ChatGPT first, in the settings of Yap Man")

// extension holds what yap-man adds to Pi, and what it tells the models.
//
//go:embed extension
var extension embed.FS

// Home is where yap-man keeps Pi and what belongs to it.
type Home struct {
	dir string
}

// NewHome returns the Home in dir.
func NewHome(dir string) Home {
	return Home{dir: dir}
}

// DefaultHome returns the Home of the current user.
func DefaultHome() (Home, error) {
	dir, err := userdata.Dir()
	return NewHome(dir), err
}

// program is the path of Pi. It names the version, so that a new one is
// downloaded beside the old one, which may be running.
func (h Home) program() string {
	return filepath.Join(h.dir, "pi", version, "pi", "pi")
}

// agentDir is what Pi calls its agent directory: its settings and its login.
func (h Home) agentDir() string {
	return filepath.Join(h.dir, "agent")
}

// extensionDir is where the extension is put for Pi to read.
func (h Home) extensionDir() string {
	return filepath.Join(h.agentDir(), "yap-man")
}

// writeExtension puts the extension of this version of yap-man where Pi reads it.
func (h Home) writeExtension() error {
	files, err := extension.ReadDir("extension")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.extensionDir(), 0o700); err != nil {
		return err
	}
	for _, file := range files {
		data, err := extension.ReadFile("extension/" + file.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(h.extensionDir(), file.Name())
		// The other agent may just be reading it.
		if there, err := os.ReadFile(path); err == nil && bytes.Equal(there, data) {
			continue
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
	}
	return nil
}
