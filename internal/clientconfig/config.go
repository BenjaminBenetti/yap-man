// Package clientconfig stores where the desktop app has speech turned into text.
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
	ErrNotSetUp = errors.New("Yap Man is not set up yet: open its settings from the top bar") //nolint:staticcheck // it is shown to people as it is
	// ErrAddress means that a server's address cannot be one.
	ErrAddress = errors.New("the address has to look like https://yap.example.com or http://10.0.0.5:8091")
	// ErrNoKey means that there is no API key.
	ErrNoKey = errors.New("the API key is missing")
)

// Config is where the desktop app has speech turned into text.
type Config struct {
	// Local is whether that is on this computer. What there is of a server is kept.
	Local bool `json:"local,omitempty"`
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
	if !config.Local && (config.Server == "" || config.Key == "") {
		return Config{}, ErrNotSetUp
	}
	return config, nil
}

// check returns what is wrong with the server in a configuration.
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

// SetLocal changes whether the configuration at path is for this computer, and
// nothing else in it. There does not have to be a server yet.
func SetLocal(path string, local bool) error {
	config, err := Load(path)
	if err != nil && !errors.Is(err, ErrNotSetUp) {
		return err
	}
	config.Local = local
	return write(path, config)
}

// Save writes a configuration with a server to path.
func Save(path string, config Config) error {
	if err := config.check(); err != nil {
		return err
	}
	return write(path, config)
}

// write puts a configuration at path, readable only by its owner. It replaces the
// file in one go, because the engine may be reading it.
func write(path string, config Config) error {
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
