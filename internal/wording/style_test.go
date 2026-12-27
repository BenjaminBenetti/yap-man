package wording

import "testing"

// TestParse checks the names that the desktop and the API use.
func TestParse(t *testing.T) {
	for name, want := range map[string]Style{"": Tidy, "as-said": AsSaid, "tidy": Tidy, "convey": Convey} {
		if got, err := Parse(name); got != want || err != nil {
			t.Errorf("Parse(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
	if got, err := Parse("poem"); err == nil {
		t.Errorf("Parse accepted a style that does not exist, as %q", got)
	}
}
