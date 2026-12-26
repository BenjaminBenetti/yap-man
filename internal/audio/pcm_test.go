package audio

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

// TestLoudness checks silence, full scale and an empty recording.
func TestLoudness(t *testing.T) {
	loud := binary.LittleEndian.AppendUint16(nil, 0x7fff)
	for _, tt := range []struct {
		pcm  []byte
		want float64
	}{{nil, 0}, {make([]byte, 64), 0}, {bytes.Repeat(loud, 32), 1}} {
		if got := Loudness(tt.pcm); got != tt.want {
			t.Errorf("Loudness of %d bytes = %v, want %v", len(tt.pcm), got, tt.want)
		}
	}
}

// TestWAV checks the sizes and the rate in the header, and that the audio follows it.
func TestWAV(t *testing.T) {
	pcm := bytes.Repeat([]byte{1, 2}, 100)
	wav := WAV(pcm)
	if string(wav[:4]) != "RIFF" || string(wav[8:16]) != "WAVEfmt " || string(wav[36:40]) != "data" {
		t.Fatalf("header = %q", wav[:44])
	}
	if got := binary.LittleEndian.Uint32(wav[4:]); int(got) != len(wav)-8 {
		t.Errorf("file size = %d, want %d", got, len(wav)-8)
	}
	if got := binary.LittleEndian.Uint32(wav[24:]); got != SampleRate {
		t.Errorf("rate = %d", got)
	}
	if got := binary.LittleEndian.Uint32(wav[40:]); int(got) != len(pcm) || !bytes.Equal(wav[44:], pcm) {
		t.Errorf("audio is %d bytes, header says %d", len(wav)-44, got)
	}
}

// TestLengths checks that Bytes and Duration are each other's inverse.
func TestLengths(t *testing.T) {
	if got := Duration(make([]byte, Bytes(1500*time.Millisecond))); got != 1500*time.Millisecond {
		t.Errorf("got %v", got)
	}
}
