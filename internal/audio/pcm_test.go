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

// TestFromWAV takes back what WAV made, and nothing else.
func TestFromWAV(t *testing.T) {
	pcm := bytes.Repeat([]byte{1, 2}, 100)
	if got, err := FromWAV(WAV(pcm)); err != nil || !bytes.Equal(got, pcm) {
		t.Errorf("got %d bytes, %v", len(got), err)
	}
	stereo := WAV(pcm)
	stereo[22] = 2
	for _, wav := range [][]byte{nil, pcm[:40], stereo, WAV(pcm)[:100]} {
		if _, err := FromWAV(wav); err == nil {
			t.Errorf("%d bytes were accepted", len(wav))
		}
	}
}

// TestSplit cuts where it is quiet, loses nothing, and leaves short recordings alone.
func TestSplit(t *testing.T) {
	loud := binary.LittleEndian.AppendUint16(nil, 0x4000)
	pcm := bytes.Repeat(loud, 70*SampleRate)
	for _, quiet := range []time.Duration{10 * time.Second, 27 * time.Second, 50 * time.Second} {
		clear(pcm[Bytes(quiet):Bytes(quiet+300*time.Millisecond)])
	}
	parts := Split(pcm, 30*time.Second)
	if len(parts) != 3 || !bytes.Equal(bytes.Join(parts, nil), pcm) {
		t.Fatalf("%d parts", len(parts))
	}
	for i, want := range []time.Duration{27 * time.Second, 50 * time.Second} {
		at := Duration(bytes.Join(parts[:i+1], nil))
		if at < want || at > want+300*time.Millisecond {
			t.Errorf("cut %d is at %v, want %v", i, at, want)
		}
	}
	if parts := Split(pcm[:100], 30*time.Second); len(parts) != 1 || len(parts[0]) != 100 {
		t.Errorf("a short one became %d parts", len(parts))
	}
}
