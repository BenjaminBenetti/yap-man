// Package userdata knows where yap-man keeps what it downloads and remembers.
package userdata

import (
	"os"
	"path/filepath"
)

// Dir returns yap-man's folder for the data of the current user.
func Dir() (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		user, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		data = filepath.Join(user, ".local", "share")
	}
	return filepath.Join(data, "yap-man"), nil
}
