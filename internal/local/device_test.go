package local

import (
	"errors"
	"net/http"
	"slices"
	"testing"
)

// TestCardsIn reads the names that people know, for all kinds of cards.
func TestCardsIn(t *testing.T) {
	const said = `Available devices:
  Vulkan0: Intel(R) Iris(R) Xe Graphics (TGL GT2) (11873 MiB, 10686 MiB free)
  Vulkan1: NVIDIA GeForce RTX 3050 Laptop GPU (4096 MiB, 3770 MiB free)
  Vulkan2: AMD Radeon RX 9070 XT (RADV GFX1201) (16304 MiB, 7684 MiB free)
  Vulkan3: AMD Radeon RX 9070 XT (RADV GFX1201) (16304 MiB, 16000 MiB free)
`
	want := []card{
		{"Vulkan0", "Intel(R) Iris(R) Xe Graphics"},
		{"Vulkan1", "NVIDIA GeForce RTX 3050 Laptop GPU"},
		{"Vulkan2", "AMD Radeon RX 9070 XT"},
		{"Vulkan3", "AMD Radeon RX 9070 XT #2"},
	}
	if got := cardsIn(said); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
	if got := cardsIn("Available devices:\n"); len(got) != 0 {
		t.Errorf("without a card: %q", got)
	}
}

// TestDevice finds a card by its name, wherever it is in the list.
func TestDevice(t *testing.T) {
	home := homeWith(t, "#!/bin/sh\necho ' Vulkan0: Small (X) (2 MiB, 1 MiB free)'\necho ' Vulkan1: Large (4 MiB, 3 MiB free)'\n")
	if err := home.CheckDevice(t.Context(), "Large"); !errors.Is(err, ErrNoDevice) {
		t.Errorf("before the download: %v", err)
	}
	if err := home.Install(t.Context(), http.DefaultClient, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		device  string
		problem error
		ways    [][]string
	}{
		{Automatic, nil, [][]string{nil, onProcessor}},
		{Processor, nil, [][]string{onProcessor}},
		{"Small", nil, [][]string{{"--device", "Vulkan0"}, onProcessor}},
		{"Large", nil, [][]string{{"--device", "Vulkan1"}, onProcessor}},
		{"Gone", ErrNoDevice, [][]string{nil, onProcessor}},
	} {
		if err := home.CheckDevice(t.Context(), want.device); !errors.Is(err, want.problem) {
			t.Errorf("%q: %v", want.device, err)
		}
		if ways := home.waysToRun(t.Context(), want.device); !slices.EqualFunc(ways, want.ways, slices.Equal) {
			t.Errorf("%q runs with %q", want.device, ways)
		}
	}
}
