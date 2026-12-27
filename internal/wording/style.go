// Package wording says how close a text stays to the words that were said.
package wording

import "fmt"

// Style is how much of the wording may change.
type Style string

const (
	// AsSaid keeps every word as it was recognized.
	AsSaid Style = "as-said"
	// Tidy leaves out filler words and false starts, and keeps the rest.
	Tidy Style = "tidy"
	// Convey keeps what someone meant, not how they got there.
	Convey Style = "convey"
)

// Parse returns the style with this name. No name means Tidy.
func Parse(name string) (Style, error) {
	switch style := Style(name); style {
	case "":
		return Tidy, nil
	case AsSaid, Tidy, Convey:
		return style, nil
	default:
		return "", fmt.Errorf("there is no style %q", name)
	}
}
