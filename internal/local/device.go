package local

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"time"
)

// What the models can run on, besides a graphics card by its name.
const (
	// Automatic leaves it to llama.cpp, which prefers a graphics card of its own to
	// one that is a part of the processor.
	Automatic = ""
	// Processor is without any graphics card.
	Processor = "processor"
)

// ErrNoDevice means that there is no graphics card with that name.
var ErrNoDevice = errors.New("this graphics card is not there")

// listTimeout is how long the graphics cards may take to say that they are there.
// One that sleeps has to wake up first.
const listTimeout = 15 * time.Second

// onProcessor keeps everything off the graphics cards.
var onProcessor = []string{"--device", "none", "--no-mmproj-offload"}

// card is a graphics card.
type card struct {
	// id is what llama.cpp calls it, such as Vulkan0. Another card can have that
	// the next time.
	id string
	// name is what people call it. No two have the same one.
	name string
}

// listedCard is how llama.cpp lists a graphics card, with its driver or its chip
// after the name: "Vulkan0: AMD Radeon RX 9070 XT (RADV GFX1201) (16304 MiB, 15000 MiB free)".
var listedCard = regexp.MustCompile(`(?m)^\s*(Vulkan\d+): (.+?)(?: \([^()]*\))? \(\d+ MiB, \d+ MiB free\)\s*$`)

// cardsIn returns the graphics cards in what llama.cpp said.
func cardsIn(said string) []card {
	var cards []card
	seen := map[string]int{}
	for _, found := range listedCard.FindAllStringSubmatch(said, -1) {
		id, name := found[1], found[2]
		seen[name]++
		if count := seen[name]; count > 1 {
			name = fmt.Sprintf("%s #%d", name, count)
		}
		cards = append(cards, card{id: id, name: name})
	}
	return cards
}

// cards returns the graphics cards that llama.cpp can use. There are none before
// it is installed.
func (h Home) cards(ctx context.Context) []card {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	said, err := exec.CommandContext(ctx, h.llama(), "--list-devices").Output() //nolint:gosec // it is the program from Install
	if err != nil {
		return nil
	}
	return cardsIn(string(said))
}

// CheckDevice returns nil if the models can run on a device.
func (h Home) CheckDevice(ctx context.Context, device string) error {
	if device == Automatic || device == Processor {
		return nil
	}
	if !slices.ContainsFunc(h.cards(ctx), func(card card) bool { return card.name == device }) {
		return ErrNoDevice
	}
	return nil
}

// waysToRun returns the arguments that have llama.cpp use a device, and what to
// try after that. The processor always comes last: it can do it when a game has
// taken all of the card's memory. A card that is gone is like Automatic.
func (h Home) waysToRun(ctx context.Context, device string) [][]string {
	switch device {
	case Processor:
		return [][]string{onProcessor}
	case Automatic:
		return [][]string{nil, onProcessor}
	}
	for _, card := range h.cards(ctx) {
		if card.name == device {
			return [][]string{{"--device", card.id}, onProcessor}
		}
	}
	return h.waysToRun(ctx, Automatic)
}
