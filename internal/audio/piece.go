package audio

import "bytes"

// Piece is a short piece of what the microphone hears.
type Piece struct {
	// Sound is what to keep, and to turn into text.
	Sound []byte
	// Voice is the same moment, for telling whether someone talks. It is Sound too,
	// unless what the computer plays was taken out: then it has less of that left than
	// Sound, but the voice in it is damaged.
	Voice []byte
	// IsCleaned is whether what the computer plays was taken out.
	IsCleaned bool
}

// Plain returns a piece as the microphone hears it.
func Plain(pcm []byte) Piece {
	return Piece{Sound: pcm, Voice: pcm}
}

// Clone returns a copy that does not change with the audio that p was made of.
func (p Piece) Clone() Piece {
	if !p.IsCleaned {
		return Plain(bytes.Clone(p.Sound))
	}
	return Piece{Sound: bytes.Clone(p.Sound), Voice: bytes.Clone(p.Voice), IsCleaned: true}
}
