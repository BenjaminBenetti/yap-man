package pi

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestConversation goes on with the last conversation until it is told to start over.
func TestConversation(t *testing.T) {
	home := fakePi(t, `read line`)
	hands, thinker := Hands(nil, nil), Thinker("")
	dir := []string{"--session-dir", home.conversationsDir(hands)}
	current := filepath.Join(home.conversationsDir(hands), currentFile)
	check := func(when string, want []string) {
		t.Helper()
		got, err := home.conversation(hands)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: got %q, %v, want %q", when, got, err, want)
		}
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(current, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := home.StartOver(hands, thinker); err != nil {
		t.Errorf("without any: %v", err)
	}
	check("the first time", dir)
	if info, err := os.Stat(home.conversationsDir(hands)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("others can read it: %v, %v", info, err)
	}
	write("01a2-b3\n")
	check("later", append(slices.Clone(dir), "--session-id", "01a2-b3"))
	if err := home.StartOver(hands, thinker); err != nil {
		t.Error(err)
	}
	check("after starting over", dir)
	write("--help")
	check("with a broken file", dir)
	// The other one has its own.
	if got, err := home.conversation(thinker); err != nil || got[1] == dir[1] || len(got) != 2 {
		t.Errorf("the thinker: got %q, %v", got, err)
	}
}

// TestStartArguments saves what is said, but not when Pi is only asked for its models.
func TestStartArguments(t *testing.T) {
	home := fakePi(t, `echo "{\"arguments\": \"$*\"}"`)
	receive := func(process *Process, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Arguments string `json:"arguments"`
		}
		if err := process.Receive(&got); err != nil {
			t.Fatal(err)
		}
		_ = process.Close()
		return got.Arguments
	}
	conversing := receive(home.Start(context.Background(), Hands(nil, nil), t.TempDir(), io.Discard))
	asking := receive(home.start(context.Background(), Hands(nil, nil), t.TempDir(), io.Discard, "--no-session"))
	for _, tt := range []struct {
		arguments, argument string
		want                bool
	}{
		{conversing, "--session-dir", true},
		{conversing, "--no-session", false},
		{asking, "--session-dir", false},
		{asking, "--no-session", true},
	} {
		if got := containsWord(tt.arguments, tt.argument); got != tt.want {
			t.Errorf("%s in %q: %v", tt.argument, tt.arguments, got)
		}
	}
}

// containsWord reports whether word is one of the words of text.
func containsWord(text, word string) bool {
	return slices.Contains(strings.Fields(text), word)
}
