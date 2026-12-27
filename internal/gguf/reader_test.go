package gguf

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// text returns a text as it is in a file.
func text(s string) []byte {
	return append(binary.LittleEndian.AppendUint64(nil, uint64(len(s))), s...)
}

// numbers returns numbers of the given width as they are in a file.
func numbers(width int, values ...uint64) []byte {
	var out []byte
	for _, value := range values {
		out = append(out, binary.LittleEndian.AppendUint64(nil, value)[:width]...)
	}
	return out
}

// file returns a file with metadata of all sorts and two tensors, the second of
// which has the given type.
func file(kind uint64) []byte {
	head := bytes.Join([][]byte{
		numbers(4, magic, version), numbers(8, 2, 4),
		text("name"), numbers(4, typeString), text("a model"),
		text("size"), numbers(4, 4, 384),
		text("sure"), numbers(4, 7),
		{1},
		text("tags"), numbers(4, typeArray, typeString), numbers(8, 2), text("one"), text("two"),
		text("table"), numbers(4, 2), numbers(8, 3, 2), numbers(4, typeFloat32), numbers(8, 0),
		text("bias"), numbers(4, 1), numbers(8, 1), numbers(4, kind), numbers(8, 32),
	}, nil)
	for len(head)%alignment != 0 {
		head = append(head, 0)
	}
	for _, x := range []float32{1, 2, 3, 4, 5, 6, 0, 0, -0.5} {
		head = binary.LittleEndian.AppendUint32(head, math.Float32bits(x))
	}
	return head
}

// TestRead finds the tensors behind metadata of all sorts.
func TestRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(path, file(typeFloat32), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil || len(got) != 2 || !slices.Equal(got["table"], []float32{1, 2, 3, 4, 5, 6}) || !slices.Equal(got["bias"], []float32{-0.5}) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := Read(path + "x"); err == nil {
		t.Error("no error without a file")
	}
}

// TestReadBroken returns an error for a file that ends at any place, or is wrong.
func TestReadBroken(t *testing.T) {
	whole := file(typeFloat32)
	for length := range whole {
		if got, err := read(bytes.NewReader(whole[:length])); err == nil {
			t.Fatalf("the first %d bytes gave %v", length, got)
		}
	}
	if _, err := read(bytes.NewReader(file(1))); err == nil {
		t.Error("16-bit numbers were accepted")
	}
	huge := slices.Clone(whole)
	copy(huge[24:], numbers(8, 1<<60)) // the length of the first name
	if _, err := read(bytes.NewReader(huge)); err == nil {
		t.Error("a name of an exabyte was accepted")
	}
}
