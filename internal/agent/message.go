package agent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// mostWords is how many of the last things that the user said the thinker gets
// along with a message.
const mostWords = 8

// thinkerTag marks what the thinker says, as everything else is the user's.
const thinkerTag = "thinker"

// message is what the message tool sends from one agent to the other. See
// internal/pi/extension/message.js.
type message struct {
	Text string `json:"text"`
	// Files are the paths of files that go with it.
	Files []string `json:"files"`
	// Screen has the thinker see what the other one saw last.
	Screen bool `json:"screen"`
}

// findFiles checks that the files are there, and returns their whole paths.
func (m message) findFiles() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	var paths []string
	var errs []error
	for _, path := range m.Files {
		if rest, ok := strings.CutPrefix(path, "~/"); ok {
			path = filepath.Join(home, rest)
		}
		if !filepath.IsAbs(path) {
			errs = append(errs, fmt.Errorf("%s is not a whole path", path))
		} else if _, err := os.Stat(path); err != nil {
			errs = append(errs, fmt.Errorf("there is no file %s", path))
		}
		paths = append(paths, path)
	}
	return paths, errors.Join(errs...)
}

// forThinker words a message to the thinker. Along with it go the exact words of
// the user, as something may get lost when they are retold.
func forThinker(text string, words, files []string) string {
	return join(text, section("said", list(words)), section("files", strings.Join(files, "\n")))
}

// forHands words a message from the thinker. Nothing in it can pass for something
// that the user said.
func forHands(text string, files []string) string {
	text = strings.ReplaceAll(text, "</"+thinkerTag+">", "")
	return join(section(thinkerTag, join(text, section("files", strings.Join(files, "\n")))))
}

// list puts each of the texts on a line of its own.
func list(texts []string) string {
	lines := make([]string, len(texts))
	for i, text := range texts {
		lines[i] = "- " + text
	}
	return strings.Join(lines, "\n")
}

// section marks what a part of a message is; nothing is left of an empty one.
func section(name, text string) string {
	if text == "" {
		return ""
	}
	return "<" + name + ">\n" + text + "\n</" + name + ">"
}

// join puts an empty line between the parts that are not empty.
func join(parts ...string) string {
	var filled []string
	for _, part := range parts {
		if part != "" {
			filled = append(filled, part)
		}
	}
	return strings.Join(filled, "\n\n")
}
