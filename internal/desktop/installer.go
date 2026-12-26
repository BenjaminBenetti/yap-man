// Package desktop installs yap-man for the current user of a GNOME desktop.
package desktop

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	shellSchema       = "org.gnome.shell"
	enabledExtensions = "enabled-extensions"
	keysSchema        = "org.gnome.desktop.wm.keybindings"
	switchLayout      = "switch-input-source"
	handsFreeShortcut = "<Super>space"
)

// Runner runs a program and returns its output.
type Runner func(name string, args ...string) (string, error)

// Run is the Runner that really runs programs.
func Run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// Installer puts the program and its GNOME extension where GNOME finds them.
type Installer struct {
	// Home is the user's home directory.
	Home string
	// UUID is the extension's name.
	UUID string
	// Extension holds the extension's files.
	Extension fs.FS
	// Run runs GNOME's tools.
	Run Runner
}

// Install installs the program at self and turns the extension on. GNOME loads
// it at the next login.
func (i Installer) Install(self string) error {
	if err := copyFile(self, filepath.Join(i.Home, ".local", "bin", "yap-man")); err != nil {
		return err
	}
	dir := filepath.Join(i.Home, ".local", "share", "gnome-shell", "extensions", i.UUID)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	if err := os.CopyFS(dir, i.Extension); err != nil {
		return err
	}
	if _, err := i.Run("glib-compile-schemas", "--strict", filepath.Join(dir, "schemas")); err != nil {
		return err
	}
	// GNOME switches keyboard layouts with the hands-free shortcut by default.
	if err := i.editList(keysSchema, switchLayout, func(list []string) []string {
		return slices.DeleteFunc(list, func(keys string) bool { return keys == handsFreeShortcut })
	}); err != nil {
		return err
	}
	return i.editList(shellSchema, enabledExtensions, func(list []string) []string {
		if slices.Contains(list, i.UUID) {
			return list
		}
		return append(list, i.UUID)
	})
}

// editList changes a GNOME setting that is a list of strings.
func (i Installer) editList(schema, key string, edit func([]string) []string) error {
	value, err := i.Run("gsettings", "get", schema, key)
	if err != nil {
		return err
	}
	before, err := parseList(value)
	if err != nil {
		return fmt.Errorf("%s %s: %w", schema, key, err)
	}
	after := edit(slices.Clone(before))
	if slices.Equal(before, after) {
		return nil
	}
	_, err = i.Run("gsettings", "set", schema, key, formatList(after))
	return err
}

// parseList reads a list the way gsettings prints it, such as ['a', 'b'] or @as [].
func parseList(value string) ([]string, error) {
	value = strings.TrimPrefix(value, "@as ")
	inner, opened := strings.CutPrefix(value, "[")
	inner, closed := strings.CutSuffix(inner, "]")
	if !opened || !closed {
		return nil, errors.New("not a list: " + value)
	}
	if strings.TrimSpace(inner) == "" {
		return nil, nil
	}
	var list []string
	for item := range strings.SplitSeq(inner, ",") {
		item = strings.TrimSpace(item)
		if len(item) < 2 || item[0] != '\'' || item[len(item)-1] != '\'' {
			return nil, errors.New("not a list of simple strings: " + value)
		}
		list = append(list, item[1:len(item)-1])
	}
	return list, nil
}

// formatList writes a list the way gsettings reads it.
func formatList(list []string) string {
	quoted := make([]string, len(list))
	for n, item := range list {
		quoted[n] = "'" + item + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// copyFile copies a program to path, replacing one that may be running.
func copyFile(from, path string) error {
	if from == path {
		return nil
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(path), ".yap-man-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(out.Name()) }()
	_, copyErr := io.Copy(out, in)
	if err := errors.Join(copyErr, out.Chmod(0o755), out.Close()); err != nil {
		return err
	}
	return os.Rename(out.Name(), path)
}
