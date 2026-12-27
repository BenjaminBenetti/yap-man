package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRun checks the exit code and output stream of each command.
func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
	}{
		{name: "version", args: []string{"version"}, wantCode: 0, wantStdout: "dev\n"},
		{name: "no command", args: nil, wantCode: 2},
		{name: "unknown command", args: []string{"sing"}, wantCode: 2},
		{name: "too many words", args: []string{"version", "please"}, wantCode: 2},
		{name: "setup without a server", args: []string{"setup"}, wantCode: 2},
		{name: "setup without a key", args: []string{"setup", "-server", "http://x"}, wantCode: 1, wantStdout: "API key: "},
		{name: "local without a word", args: []string{"local"}, wantCode: 2},
		{name: "local with an unknown word", args: []string{"local", "beer"}, wantCode: 2},
		{name: "local with an unknown size", args: []string{"local", "on", "-huge"}, wantCode: 2},
		{name: "device without a name", args: []string{"local", "device"}, wantCode: 2},
		{name: "device that is not there", args: []string{"local", "device", "GeForce"}, wantCode: 1},
		{name: "device", args: []string{"local", "device", "processor"}, wantCode: 0},
		{name: "local before the download", args: []string{"local", "on"}, wantCode: 1},
		{name: "small before the download", args: []string{"local", "on", "-small"}, wantCode: 1},
		{name: "check before setup", args: []string{"check"}, wantCode: 1},
		{name: "engine before setup", args: []string{"engine"}, wantCode: 1, wantStdout: "{\"event\":\"error\",\"message\":\"Yap Man is not set up yet: open its settings from the top bar\"}\n"},
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, strings.NewReader(""), &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantCode != 0 && stderr.Len() == 0 {
				t.Error("a failed command printed no help")
			}
		})
	}
}

// TestMakeFolders makes the folders the first time, and keeps what is in them.
func TestMakeFolders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	want := folders{
		work:    filepath.Join(home, "yap"),
		skills:  filepath.Join(home, "yap", "skills"),
		servers: filepath.Join(home, "yap", "mcp"),
	}
	for range 2 {
		got, err := makeFolders()
		if err != nil || got != want {
			t.Fatalf("got %q, %v", got, err)
		}
		for _, dir := range []string{got.work, got.skills, got.servers} {
			if err := os.WriteFile(filepath.Join(dir, "notes"), nil, 0o600); err != nil {
				t.Error(err)
			}
		}
	}
}
