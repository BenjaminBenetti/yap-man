package audio

import (
	"bytes"
	"errors"
	"time"
)

const (
	// gap is how long a quiet moment is, to cut a recording at.
	gap = 200 * time.Millisecond
	// step is how far apart the moments are that Split looks at.
	step = 20 * time.Millisecond
)

// errFormat means that a WAV file is not one of those that WAV returns.
var errFormat = errors.New("the recording is not in the format that yap-man uses")

// FromWAV returns the samples in a file from WAV.
func FromWAV(wav []byte) ([]byte, error) {
	if len(wav) < headerSize || !bytes.Equal(wav[:headerSize], header(len(wav)-headerSize)) {
		return nil, errFormat
	}
	return wav[headerSize:], nil
}

// Split cuts pcm into parts that are no longer than longest, each at the
// quietest moment in the last third of what a part can be.
func Split(pcm []byte, longest time.Duration) [][]byte {
	var parts [][]byte
	for Duration(pcm) > longest {
		cut, least := Bytes(longest), 2.0
		for at := Bytes(longest * 2 / 3); at+Bytes(gap) <= Bytes(longest); at += Bytes(step) {
			if loudness := Loudness(pcm[at : at+Bytes(gap)]); loudness < least {
				cut, least = at+Bytes(gap/2), loudness
			}
		}
		parts = append(parts, pcm[:cut])
		pcm = pcm[cut:]
	}
	return append(parts, pcm)
}
