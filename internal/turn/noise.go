package turn

import "slices"

const (
	// noiseFrames is how many pieces of audio the noise is judged by: 3 s.
	noiseFrames = 150
	// noiseRank picks the level that 1 in noiseRank pieces is below. Talking has
	// that many gaps, so the result is the room and not the voice.
	noiseRank = 10
	// digitalSilence is below what any real microphone picks up.
	digitalSilence = 1e-5
)

// noiseFloor estimates the background level from the quietest recent moments.
type noiseFloor struct {
	levels []float64
	next   int
}

// update adds the level of one piece of audio and returns the estimate.
func (n *noiseFloor) update(level float64) float64 {
	switch {
	case level < digitalSilence:
	case len(n.levels) < noiseFrames:
		n.levels = append(n.levels, level)
	default:
		n.levels[n.next] = level
		n.next = (n.next + 1) % noiseFrames
	}
	if len(n.levels) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(n.levels))
	return sorted[len(sorted)/noiseRank]
}
