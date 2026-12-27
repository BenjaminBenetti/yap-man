// Package clientconfig stores which server the desktop app uses.
package clientconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
)

var (
	// ErrNotSetUp means there is no configuration yet.
	ErrNotSetUp = errors.New("Yap Man does not know your server yet: open its settings from the top bar") //nolint:staticcheck // it is shown to people as it is
	// ErrAddress means that a server's address cannot be one.
	ErrAddress = errors.New("the address has to look like https://yap.example.com or http://10.0.0.5:8091")
	// ErrNoKey means that there is no API key.
	ErrNoKey = errors.New("the API key is missing")
)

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

// check returns what is wrong with a configuration.
func (c Config) check() error {
	address, err := url.Parse(c.Server)
	if err != nil || address.Host == "" || (address.Scheme != "http" && address.Scheme != "https") {
		return ErrAddress
	}
	if c.Key == "" {
		return ErrNoKey
	}
	return nil
}

// Save writes the configuration to path, readable only by its owner. It replaces
// the file in one go, because the engine may be reading it.
func Save(path string, config Config) error {
	if err := config.check(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Files made this way are readable only by their owner.
	file, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, err = file.Write(append(data, '\n'))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
