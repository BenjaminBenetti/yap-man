package agent

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// Tool is a kind of tool, of which the desktop shows a picture.
type Tool string

// The kinds of tools.
const (
	Look    Tool = "look"
	Mouse   Tool = "mouse"
	Keys    Tool = "keys"
	App     Tool = "app"
	Wait    Tool = "wait"
	Shell   Tool = "shell"
	Read    Tool = "read"
	Write   Tool = "write"
	Search  Tool = "search"
	Web     Tool = "web"
	Present Tool = "present"
	Notes   Tool = "annotate"
	Talk    Tool = "talk"
	Unknown Tool = "other"
)

// longestLabel is how many letters of a label there is room for.
const longestLabel = 70

// skillFile is what the file with the instructions of a skill is called.
const skillFile = "SKILL.md"

// describe says in a few words what a tool is being used for.
func describe(name string, args json.RawMessage) (Tool, string) {
	var given struct {
		Command string `json:"command"`
		Path    string `json:"path"`
		Pattern string `json:"pattern"`
		Query   string `json:"query"`
		Actions []struct {
			Type string `json:"type"`
			Name string `json:"name"`
			Keys string `json:"keys"`
		} `json:"actions"`
		Notes []json.RawMessage `json:"notes"`
	}
	// A tool can be given anything, and then only its name is known.
	_ = json.Unmarshal(args, &given)
	file := filepath.Base(given.Path)
	switch name {
	case "computer":
		for _, action := range given.Actions {
			switch action.Type {
			case "open", "focus":
				return App, label("Opening", action.Name)
			case "type":
				return Keys, "Typing"
			case "keys":
				return Keys, label("Pressing", action.Keys)
			case "scroll":
				return Mouse, "Scrolling"
			case "drag":
				return Mouse, "Dragging"
			case "move":
				return Mouse, "Moving the mouse"
			case "wait":
				continue
			default:
				return Mouse, "Clicking"
			}
		}
		if len(given.Actions) > 0 {
			return Wait, "Waiting"
		}
		return Look, "Looking at the screen"
	case "bash":
		return Shell, label("Running", given.Command)
	case "read":
		if file == skillFile {
			return Read, label("Using the skill", filepath.Base(filepath.Dir(given.Path)))
		}
		return Read, label("Reading", file)
	case "ls":
		return Read, label("Looking in", file)
	case "write", "edit":
		return Write, label("Writing", file)
	case "grep", "find":
		return Search, label("Looking for", given.Pattern)
	case "web_search":
		return Web, label("Searching the web:", given.Query)
	case "present":
		return Present, "Preparing a page"
	case "close_presentation":
		return Present, "Closing the page"
	case "annotate":
		if len(given.Notes) == 0 {
			return Notes, "Removing the notes"
		}
		return Notes, "Adding notes"
	case "message":
		return Talk, "Passing on a message"
	case "new_conversation":
		return Unknown, "Starting a new conversation"
	case "codemode":
		return Shell, "Running a script"
	default:
		return Unknown, label("Using", strings.ReplaceAll(name, "_", " "))
	}
}

// label joins what is done and to what, on one line and not too long.
func label(verb, object string) string {
	letters := []rune(verb + " " + strings.Join(strings.Fields(object), " "))
	if len(letters) > longestLabel {
		return string(letters[:longestLabel-1]) + "…"
	}
	return string(letters)
}
