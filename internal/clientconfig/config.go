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
	// Small is whether to use smaller models there, for a weaker computer.
	Small bool `json:"small,omitempty"`
	// Device is what to run them on: the name of a graphics card, or another one of
	// the devices of the package local.
	Device string `json:"device,omitempty"`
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

// Load reads the configuration at path, which has to say where to go.
func Load(path string) (Config, error) {
	config, err := Read(path)
	if err != nil {
		return Config{}, err
	}
	if !config.Local && (config.Server == "" || config.Key == "") {
		return Config{}, ErrNotSetUp
	}
	return config, nil
}

// Read returns what is at path, even if that is only a part of a configuration.
// It is empty if there is nothing.
func Read(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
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

// Change changes something in the configuration at path, and nothing else in it.
// There does not have to be one yet.
func Change(path string, change func(config *Config)) error {
	config, err := Read(path)
	if err != nil {
		return err
	}
	change(&config)
	return write(path, config)
}

// UseServer makes the configuration at path one for a server.
func UseServer(path, server, key string) error {
	if err := (Config{Server: server, Key: key}).check(); err != nil {
		return err
	}
	return Change(path, func(config *Config) {
		config.Local, config.Server, config.Key = false, server, key
	})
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
