// Package gguf reads the numbers out of GGUF files, the format that llama.cpp
// and its relatives keep models in:
//
//	magic, version, counts │ metadata │ tensor names, sizes, places │ numbers
//
// See https://github.com/ggml-org/ggml/blob/master/docs/gguf.md.
package gguf

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

const (
	// magic is how each file starts: "GGUF".
	magic = 0x46554747
	// version is the version of the format that is read here.
	version = 3
	// alignment is what the place of the numbers is rounded up to.
	alignment = 32
	// typeFloat32 is the one type of number that is read here.
	typeFloat32 = 0
	// most bounds the counts and the lengths in a file, so that a broken one is
	// an error instead of a lot of memory.
	most = 1 << 28
)

// The types of metadata that do not have a fixed size.
const (
	typeString = 8
	typeArray  = 9
)

// sizes is how many bytes each type of metadata takes up.
var sizes = map[uint32]int64{0: 1, 1: 1, 2: 2, 3: 2, 4: 4, 5: 4, 6: 4, 7: 1, 10: 8, 11: 8, 12: 8}

// errBroken means that a file is not what it says.
var errBroken = errors.New("the file is damaged")

// Tensors are the numbers of a model by the names that the file gives them, each
// with its rows one after another.
type Tensors map[string][]float32

// place is where the numbers of a tensor are.
type place struct {
	name  string
	count int64
	start int64
}

// Read returns the tensors of the file at path, which all have to be of 32-bit
// numbers. The metadata is skipped.
func Read(path string) (Tensors, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	tensors, err := read(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return tensors, nil
}

// read is Read for a file that is open.
func read(file io.ReaderAt) (Tensors, error) {
	in := &reader{in: bufio.NewReader(io.NewSectionReader(file, 0, math.MaxInt64))}
	if in.uint32() != magic || in.uint32() != version {
		return nil, errors.New("this is not a GGUF file of version 3")
	}
	tensorCount, valueCount := in.count(), in.count()
	if in.err != nil {
		return nil, in.err
	}
	for range valueCount {
		in.string()
		in.skipValue(in.uint32())
		if in.err != nil {
			return nil, in.err
		}
	}
	places, err := in.places(tensorCount)
	if err != nil {
		return nil, err
	}
	base := (in.at + alignment - 1) / alignment * alignment
	tensors := make(Tensors, len(places))
	for _, from := range places {
		data := make([]byte, 4*from.count)
		if _, err := file.ReadAt(data, base+from.start); err != nil {
			return nil, errBroken
		}
		numbers := make([]float32, from.count)
		for i := range numbers {
			numbers[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
		}
		tensors[from.name] = numbers
	}
	return tensors, nil
}

// reader reads the parts of the file before the numbers. After an error it
// returns zeros, and err says what it was.
type reader struct {
	in  *bufio.Reader
	at  int64
	err error
}

// bytes reads the next length bytes.
func (r *reader) bytes(length int64) []byte {
	if r.err == nil && (length < 0 || length > most) {
		r.err = errBroken
	}
	if r.err != nil {
		return nil
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(r.in, data); err != nil {
		r.err = errBroken
		return nil
	}
	r.at += length
	return data
}

// uint32 reads a number of four bytes.
func (r *reader) uint32() uint32 {
	if data := r.bytes(4); data != nil {
		return binary.LittleEndian.Uint32(data)
	}
	return 0
}

// count reads a number of eight bytes that says how much there is of something.
func (r *reader) count() int64 {
	data := r.bytes(8)
	if data == nil {
		return 0
	}
	count := binary.LittleEndian.Uint64(data)
	if count > most {
		r.err = errBroken
		return 0
	}
	return int64(count)
}

// string reads a text.
func (r *reader) string() string {
	return string(r.bytes(r.count()))
}

// skipValue passes over one piece of metadata.
func (r *reader) skipValue(kind uint32) {
	switch kind {
	case typeString:
		r.string()
	case typeArray:
		kind := r.uint32()
		for range r.count() {
			if r.err != nil {
				return
			}
			r.skipValue(kind)
		}
	default:
		size, ok := sizes[kind]
		if !ok && r.err == nil {
			r.err = errBroken
		}
		r.bytes(size)
	}
}

// places reads where the numbers of count tensors are.
func (r *reader) places(count int64) ([]place, error) {
	var places []place
	for range count {
		next := place{name: r.string(), count: 1}
		for range r.uint32() {
			next.count *= r.count()
			if r.err != nil || next.count > most {
				return nil, errBroken
			}
		}
		kind := r.uint32()
		next.start = r.count()
		if r.err != nil {
			return nil, r.err
		}
		if kind != typeFloat32 {
			return nil, fmt.Errorf("%s does not have 32-bit numbers", next.name)
		}
		places = append(places, next)
	}
	return places, nil
}
