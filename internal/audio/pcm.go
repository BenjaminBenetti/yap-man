// Package audio holds the one audio format yap-man records and sends.
package audio

import (
	"encoding/binary"
	"math"
	"time"
)

// Recordings are 16 kHz mono with 16-bit little-endian samples, which is what
// speech models take.
const (
	SampleRate     = 16000
	bytesPerSample = 2
	BytesPerSecond = SampleRate * bytesPerSample
)

// Bytes returns how many bytes of audio last for d.
func Bytes(d time.Duration) int {
	return int(d.Seconds()*SampleRate) * bytesPerSample
}

// Duration returns how long pcm lasts.
func Duration(pcm []byte) time.Duration {
	return time.Duration(len(pcm)) * time.Second / BytesPerSecond
}

// Loudness returns the RMS level of pcm, from 0 for silence to 1.
func Loudness(pcm []byte) float64 {
	count := len(pcm) / bytesPerSample
	if count == 0 {
		return 0
	}
	var sum float64
	for i := range count {
		sample := float64(int16(binary.LittleEndian.Uint16(pcm[i*bytesPerSample:]))) / math.MaxInt16
		sum += sample * sample
	}
	return math.Min(math.Sqrt(sum/float64(count)), 1)
}

// headerSize is the length of what WAV puts before the samples.
const headerSize = 44

// WAV returns pcm as a WAV file.
func WAV(pcm []byte) []byte {
	return append(header(len(pcm)), pcm...)
}

// header returns what comes before size bytes of samples in a WAV file, with
// room for them after it.
func header(size int) []byte {
	wav := make([]byte, 0, headerSize+size)
	wav = append(wav, "RIFF"...)
	wav = binary.LittleEndian.AppendUint32(wav, uint32(headerSize-8+size))
	wav = append(wav, "WAVEfmt "...)
	wav = binary.LittleEndian.AppendUint32(wav, 16)
	wav = binary.LittleEndian.AppendUint16(wav, 1) // PCM
	wav = binary.LittleEndian.AppendUint16(wav, 1) // mono
	wav = binary.LittleEndian.AppendUint32(wav, SampleRate)
	wav = binary.LittleEndian.AppendUint32(wav, BytesPerSecond)
	wav = binary.LittleEndian.AppendUint16(wav, bytesPerSample)
	wav = binary.LittleEndian.AppendUint16(wav, 8*bytesPerSample)
	wav = append(wav, "data"...)
	return binary.LittleEndian.AppendUint32(wav, uint32(size))
}
