package pi

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestRoles gives each agent its own tools and words, and only the thinker the
// commands, the skills and the MCP servers.
func TestRoles(t *testing.T) {
	hands := Hands([]string{"pdf", "charts"}, []string{"jira"}).commandLine("/x")
	thinker := Thinker("/yap/skills").commandLine("/x")
	for _, tt := range []struct {
		arguments []string
		want      [2]string
		isThere   bool
	}{
		{hands, [2]string{"--extension", "/x/hands.js"}, true},
		{hands, [2]string{"--system-prompt", "/x/hands.md"}, true},
		{hands, [2]string{"--no-builtin-tools", "--no-mcp"}, true},
		{hands, [2]string{"--append-system-prompt", "The thinker has these skills: pdf, charts."}, true},
		{hands, [2]string{"--append-system-prompt", "The thinker is connected to these MCP servers: jira."}, true},
		{hands, [2]string{"--skill", "/yap/skills"}, false},
		{thinker, [2]string{"--extension", "/x/thinker.js"}, true},
		{thinker, [2]string{"--append-system-prompt", "/x/page.md"}, true},
		{thinker, [2]string{"--skill", "/yap/skills"}, true},
	} {
		at := slices.Index(tt.arguments, tt.want[1])
		if got := at > 0 && tt.arguments[at-1] == tt.want[0]; got != tt.isThere {
			t.Errorf("%q in %q: %v", tt.want, tt.arguments, got)
		}
	}
	if slices.Contains(thinker, "--no-mcp") {
		t.Error("the thinker has no MCP servers")
	}
	if got := Hands(nil, nil).commandLine("/x"); slices.Contains(got, "--append-system-prompt") {
		t.Errorf("without any: %q", got)
	}
}

// writeFile writes a file and the folders that it is in.
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestSkills finds skills, also in collections, and nothing else.
func TestSkills(t *testing.T) {
	dir := t.TempDir()
	if got, err := Skills(dir); err != nil || len(got) != 0 {
		t.Errorf("in an empty folder: %q, %v", got, err)
	}
	for _, path := range []string{
		"pdf/SKILL.md", "collection/charts/SKILL.md", "repository/skills/mail/SKILL.md", "copy/pdf/SKILL.md",
		"notes/README.md", "SKILL.md",
	} {
		writeFile(t, filepath.Join(dir, path), "")
	}
	if got, err := Skills(dir); err != nil || !slices.Equal(got, []string{"charts", "mail", "pdf"}) {
		t.Errorf("got %q, %v", got, err)
	}
}

// TestConnectServers puts all servers in Pi's file, and tells what cannot be used.
func TestConnectServers(t *testing.T) {
	home, dir := NewHome(t.TempDir()), t.TempDir()
	path := filepath.Join(home.agentDir(), "mcp.json")
	if got, err := home.ConnectServers(dir); err != nil || len(got) != 0 {
		t.Errorf("without any: %q, %v", got, err)
	}
	writeFile(t, filepath.Join(dir, "a.json"), `{"mcpServers": {"tickets": {"url": "https://example.com/mcp", "headers": {"X": "${KEY}"}}}}`)
	writeFile(t, filepath.Join(dir, "b.json"), `{"mcpServers": {"files": {"command": "npx", "args": ["-y", "files"]}}}`)
	writeFile(t, filepath.Join(dir, "notes.txt"), `nothing`)
	if got, err := home.ConnectServers(dir); err != nil || !slices.Equal(got, []string{"files", "tickets"}) {
		t.Errorf("got %q, %v", got, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "${KEY}") || !strings.Contains(string(data), `"npx"`) {
		t.Errorf("got %s, %v", data, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("others can read it: %v, %v", info, err)
	}
	for name, text := range map[string]string{
		"broken.json": `{"mcpServers": `, "empty.json": `{"command": "npx"}`, "twice.json": `{"mcpServers": {"files": {}}}`,
	} {
		bad := filepath.Join(dir, name)
		writeFile(t, bad, text)
		got, err := home.ConnectServers(dir)
		if err == nil || !strings.Contains(err.Error(), bad) || !slices.Equal(got, []string{"files", "tickets"}) {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
		if err := os.Remove(bad); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := home.ConnectServers(t.TempDir()); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the servers are still there")
	}
}
