package desktop

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/extension"
)

// fakeSettings stands in for gsettings.
type fakeSettings map[string]string

// run answers gsettings commands, and accepts any other command.
func (f fakeSettings) run(name string, args ...string) (string, error) {
	if name == "gsettings" && args[0] == "get" {
		return f[args[2]], nil
	}
	if name == "gsettings" {
		f[args[2]] = args[3]
	}
	return "", nil
}

// TestInstall installs twice and checks files and settings: other extensions
// and shortcuts stay, and nothing is added twice.
func TestInstall(t *testing.T) {
	home := t.TempDir()
	self := filepath.Join(home, "download")
	if err := os.WriteFile(self, []byte("program"), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := fs.Sub(extension.Files, "src")
	if err != nil {
		t.Fatal(err)
	}
	settings := fakeSettings{enabledExtensions: "['other@x']", switchLayout: "['<Super>space', 'XF86Keyboard']"}
	installer := Installer{Home: home, UUID: extension.UUID, Extension: files, Run: settings.run}
	for range 2 {
		if err := installer.Install(self); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Stat(filepath.Join(home, ".local/bin/yap-man"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("program: %v, %v", info, err)
	}
	metadata, err := os.ReadFile(filepath.Join(home, ".local/share/gnome-shell/extensions", extension.UUID, "metadata.json"))
	if err != nil || !strings.Contains(string(metadata), `"uuid": "`+extension.UUID+`"`) {
		t.Errorf("metadata: %s, %v", metadata, err)
	}
	if got, want := settings[enabledExtensions], "['other@x', '"+extension.UUID+"']"; got != want {
		t.Errorf("extensions = %s, want %s", got, want)
	}
	if got := settings[switchLayout]; got != "['XF86Keyboard']" {
		t.Errorf("layout shortcut = %s", got)
	}
}

// TestParseList checks what gsettings prints, and that anything else is refused
// instead of being overwritten.
func TestParseList(t *testing.T) {
	for value, want := range map[string][]string{"@as []": nil, "[]": nil, "['a']": {"a"}, "['a', 'b@c']": {"a", "b@c"}} {
		if got, err := parseList(value); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %v, %v", value, got, err)
		}
	}
	for _, value := range []string{"", "true", `["it's"]`} {
		if _, err := parseList(value); err == nil {
			t.Errorf("%q was accepted", value)
		}
	}
}
