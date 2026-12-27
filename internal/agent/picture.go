package agent

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"os"
)

// quality is how good the JPEG files are, up to 100. Small text stays readable.
const quality = 85

// picture is an image as Pi takes it.
type picture struct {
	Data     []byte `json:"data"`
	MimeType string `json:"mimeType"`
}

// takePicture reads a screenshot and deletes it. It becomes a JPEG file if that
// is smaller, as it is sent again with each request that follows.
func takePicture(path string) (*picture, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil {
		return nil, err
	}
	image, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var smaller bytes.Buffer
	if err := jpeg.Encode(&smaller, image, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	if smaller.Len() < len(data) {
		return &picture{Data: smaller.Bytes(), MimeType: "image/jpeg"}, nil
	}
	return &picture{Data: data, MimeType: "image/png"}, nil
}
