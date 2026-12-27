package spoken

import "testing"

// TestIsStop checks that only whole sentences stop something.
func TestIsStop(t *testing.T) {
	for text, want := range map[string]bool{
		"Stop.":           true,
		"stop it":         true,
		" Cancel that! ":  true,
		"Stop the music.": false,
		"Don't stop.":     false,
		"":                false,
	} {
		if got := IsStop(text); got != want {
			t.Errorf("IsStop(%q) = %v, want %v", text, got, want)
		}
	}
}
