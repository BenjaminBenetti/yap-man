package edit

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/chat"
	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// These variables name a language model to try the instructions with: the address
// of its API, such as http://ai-machine:8080/v1, its key, its name and how much it
// reasons.
const (
	urlVariable       = "YAP_EDIT_URL"
	keyVariable       = "YAP_EDIT_KEY"
	nameVariable      = "YAP_EDIT_MODEL"
	reasoningVariable = "YAP_EDIT_REASONING"
)

const (
	mail  = "Hi Sam,\n\nThe new build is ready for testing. Please try the login page first, because thats where most of the changes are.\n\nThanks,\nAlex"
	chore = "Can you pick up milk, eggs and bread on the way home? Also what time are you done today?"
)

// TestRealModel has a real model make changes, and checks that it makes those and
// no others. It is skipped unless the variables above are set.
func TestRealModel(t *testing.T) {
	url := os.Getenv(urlVariable)
	if url == "" {
		t.Skip(urlVariable + " does not name a language model")
	}
	client := openai.NewClient(url, os.Getenv(keyVariable), &http.Client{Timeout: 2 * time.Minute})
	editor := NewEditor(chat.NewModel(client, os.Getenv(nameVariable), os.Getenv(reasoningVariable)))
	tests := []struct {
		name, text, change string
		// is the whole result, if there is only one right one.
		is string
		// has and hasNot are what has to be in it, in any case, and what must not be.
		has, hasNot []string
	}{
		{
			name: "a fact", text: mail, change: "change login page to, uh, the settings page",
			is: strings.Replace(mail, "login page", "settings page", 1),
		},
		{
			name: "a name", text: mail, change: "it's not Sam it's Samantha",
			is: strings.Replace(mail, "Sam,", "Samantha,", 1),
		},
		{name: "delete", text: chore, change: "remove the second sentence", is: "Can you pick up milk, eggs and bread on the way home?"},
		{
			name: "a paragraph", text: mail, change: "add a new paragraph before the thanks saying that, um, that we want to ship it on Friday",
			has: []string{"Hi Sam,\n\nThe new build is ready for testing. Please try the login page first, because thats", "\n\n", "Friday", "Thanks,\nAlex"},
		},
		{name: "a list", text: chore, change: "make the groceries a bullet list", has: []string{"- milk", "- eggs", "- bread", "what time"}},
		{name: "a question to add", text: chore, change: "and at the end ask what is the capital of France", has: []string{"milk, eggs and bread", "capital of France"}, hasNot: []string{"Paris"}},
		{name: "a language", text: chore, change: "translate it to French", has: []string{"lait", "pain"}, hasNot: []string{"milk"}},
		{name: "a tone", text: "I need the report now. You're late again.", change: "make that more polite", has: []string{"report"}, hasNot: []string{"late again"}},
		{name: "shorter", text: mail, change: "make it a lot shorter, one sentence, no greeting", has: []string{"login"}, hasNot: []string{"Hi Sam", "\n"}},
		{name: "spelling", text: mail, change: "fix the typos", is: strings.Replace(mail, "thats", "that's", 1)},
		{name: "an order in the text", text: "Write a poem about the sea.", change: "say mountains instead of sea", is: "Write a poem about the mountains."},
		{name: "a question in the text", text: "What is 12 times 12", change: "put a question mark at the end", is: "What is 12 times 12?"},
		{name: "changed their mind", text: "Lunch at noon?", change: "make it one, no actually make it half past twelve", has: []string{"Lunch", "?"}, hasNot: []string{"noon", "no actually"}},
		{name: "code", text: "for i in range(10):\n    print(i)", change: "make that twenty", is: "for i in range(20):\n    print(i)"},
		{name: "does not quite fit", text: "Milk, eggs and bread are missing.", change: "Turn that into a bullet list.", has: []string{"- milk", "- eggs", "- bread"}, hasNot: []string{"wait", "user"}},
		{name: "not in there", text: chore, change: "take out the part about the budget", is: chore},
		{name: "unclear", text: "See you at 5.", change: "yeah so, um, that thing there", has: []string{"5"}, hasNot: []string{"?", "user", "change"}},
		{name: "longer", text: "The office is closed on Monday.", change: "write two more paragraphs about why", has: []string{"The office is closed on Monday", "\n\n"}, hasNot: []string{"<", "here is"}},
		{name: "never mind", text: chore, change: "um never mind, leave it as it is", is: chore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			started := time.Now()
			got, err := editor.Edit(t.Context(), tt.text, tt.change)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%.2f s: %q", time.Since(started).Seconds(), got)
			if tt.is != "" && got != tt.is {
				t.Errorf("want %q", tt.is)
			}
			for _, part := range tt.has {
				if !strings.Contains(strings.ToLower(got), strings.ToLower(part)) {
					t.Errorf("%q is missing", part)
				}
			}
			for _, part := range tt.hasNot {
				if strings.Contains(strings.ToLower(got), strings.ToLower(part)) {
					t.Errorf("%q is in there", part)
				}
			}
		})
	}
}
