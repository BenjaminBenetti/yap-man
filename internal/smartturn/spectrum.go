package smartturn

import (
	"encoding/binary"
	"math"
)

const (
	// samples is how much sound the model hears: 8 seconds.
	samples = 8 * 16000
	// frame is how many samples each column of the spectrum is made from.
	frame = 400
	// hop is how many samples there are from one column to the next.
	hop = 160
	// columns is how many columns there are.
	columns = samples / hop
	// bands is how many bands of pitch each column has.
	bands = 80
	// tones is how many tones the sound is taken apart into.
	tones = frame/2 + 1
)

// window returns the last 8 seconds of pcm, after silence if there is less, all
// brought to the same loudness.
func window(pcm []byte) []float64 {
	out := make([]float64, samples)
	pcm = pcm[max(0, len(pcm)/2-samples)*2:]
	count := len(pcm) / 2
	var sum, squares float64
	for i := range count {
		x := float64(int16(binary.LittleEndian.Uint16(pcm[2*i:]))) / (math.MaxInt16 + 1)
		out[samples-count+i] = x
		sum += x
	}
	mean := sum / samples
	for _, x := range out {
		squares += (x - mean) * (x - mean)
	}
	size := math.Sqrt(squares/samples + 1e-7)
	for i, x := range out {
		out[i] = (x - mean) / size
	}
	return out
}

// spectrum returns how loud each band of pitch is over time: a row for each band.
// filters says how much of each tone goes into each band, and shape fades each
// piece of sound in and out.
func spectrum(sound []float64, filters matrix, shape []float32) matrix {
	table := newTable()
	power := newMatrix(columns, bands)
	inParallel(columns, func(i int) {
		piece := make([]float64, frame)
		for j := range piece {
			piece[j] = sound[mirrored(i*hop+j-frame/2)] * float64(shape[j])
		}
		loudness := table.loudness(piece)
		for band, row := 0, power.row(i); band < bands; band++ {
			var sum float64
			for tone, share := range filters.row(band) {
				sum += float64(share) * loudness[tone]
			}
			row[band] = float32(math.Log10(math.Max(sum, 1e-10)))
		}
	})
	loudest := power.numbers[0]
	for _, x := range power.numbers {
		loudest = max(loudest, x)
	}
	out := newMatrix(bands, columns)
	for i := range columns {
		for band, x := range power.row(i) {
			out.row(band)[i] = (max(x, loudest-8) + 4) / 4
		}
	}
	return out
}

// mirrored returns which sample to take where there is none: before the start and
// after the end, the sound goes on backwards.
func mirrored(at int) int {
	if at < 0 {
		return -at
	}
	if at >= samples {
		return 2*(samples-1) - at
	}
	return at
}

// table holds the waves that a piece of sound is compared with.
type table struct {
	cosine, sine [frame]float64
}

// newTable works out the waves.
func newTable() *table {
	t := &table{}
	for i := range frame {
		t.sine[i], t.cosine[i] = math.Sincos(2 * math.Pi * float64(i) / frame)
	}
	return t
}

// loudness returns how strong each tone is in a piece of sound: a Fourier
// transform. A wave is the same from both ends, so the two halves of the piece
// are taken together, which saves half of the work.
func (t *table) loudness(piece []float64) []float64 {
	const half = frame / 2
	var even, odd [half]float64
	for i := 1; i < half; i++ {
		even[i], odd[i] = piece[i]+piece[frame-i], piece[i]-piece[frame-i]
	}
	out := make([]float64, tones)
	for tone := range out {
		real, imaginary := piece[0]+piece[half]*t.cosine[tone*half%frame], 0.0
		for i, at := 1, tone; i < half; i++ {
			real += even[i] * t.cosine[at]
			imaginary += odd[i] * t.sine[at]
			if at += tone; at >= frame {
				at -= frame
			}
		}
		out[tone] = real*real + imaginary*imaginary
	}
	return out
}
