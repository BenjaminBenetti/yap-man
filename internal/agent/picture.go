package agent

import (
	"bytes"
	"errors"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"slices"
	"sync"
)

// quality is how good the JPEG files are, up to 100. Small text stays readable.
const quality = 85

// How many files are shown as pictures at once, and how large each can be.
const (
	mostPictures   = 4
	largestPicture = 10 << 20
)

// pictureTypes are the kinds of pictures that a model can see.
var pictureTypes = []string{"image/png", "image/jpeg", "image/webp", "image/gif"}

// picture is an image as Pi takes it.
type picture struct {
	Type     string `json:"type"`
	Data     []byte `json:"data"`
	MimeType string `json:"mimeType"`
}

// takePictures reads some screenshots and deletes them.
func takePictures(paths []string) ([]*picture, error) {
	pictures := make([]*picture, len(paths))
	errs := make([]error, len(paths))
	var all sync.WaitGroup
	for i, path := range paths {
		all.Go(func() { pictures[i], errs[i] = takePicture(path) })
	}
	all.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return pictures, nil
}

// dropPictures deletes screenshots that nobody needs.
func dropPictures(paths []string) {
	for _, path := range paths {
		_ = os.Remove(path)
	}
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
		return &picture{Type: "image", Data: smaller.Bytes(), MimeType: "image/jpeg"}, nil
	}
	return &picture{Type: "image", Data: data, MimeType: "image/png"}, nil
}

// readPictures returns those of the files that are pictures, and leaves them there.
func readPictures(paths []string) []*picture {
	var pictures []*picture
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || info.Size() > largestPicture || len(pictures) == mostPictures {
			continue
		}
		// Not everything with a path can be read, such as a folder.
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if kind := http.DetectContentType(data); slices.Contains(pictureTypes, kind) {
			pictures = append(pictures, &picture{Type: "image", Data: data, MimeType: kind})
		}
	}
	return pictures
}
