// Package clientconfig stores which server the desktop app uses.
package clientconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrNotSetUp means there is no configuration yet.
var ErrNotSetUp = errors.New("yap-man is not set up: run yap-man setup")

// Config is the desktop app's connection to a server.
type Config struct {
	// Server is the address of yap-server, such as http://localhost:8091.
	Server string `json:"server"`
	// Key is the server's YAP_KEY.
	Key string `json:"key"`
}

// Path returns where the configuration of the current user is kept.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "yap-man", "config.json"), nil
}

// Load reads the configuration at path.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, ErrNotSetUp
	}
	if err != nil {
		return Config{}, err
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if config.Server == "" || config.Key == "" {
		return Config{}, ErrNotSetUp
	}
	return config, nil
}

// Save writes the configuration to path, readable only by its owner.
func Save(path string, config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
