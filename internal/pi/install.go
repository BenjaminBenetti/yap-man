package pi

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

// version is the Pi that yap-man is made for. Change it together with releases.
const version = "1.12.0"

// maxArchiveBytes bounds a download, which is about 56 MB.
const maxArchiveBytes = 512 << 20

// release is a download of Pi for one type of processor.
type release struct {
	url string
	// sum is the SHA-256 of the file, from SHA256SUMS on the page of the release.
	sum string
}

// releases has the downloads by processor, as Go names those.
var releases = map[string]release{
	"amd64": {
		url: "https://github.com/earendil-works/pi/releases/download/v" + version + "/pi-linux-x64.tar.gz",
		sum: "993e539ef8b49a0b90e6ea2bf343521af1f340917e4bbeef66c30b71711a0966",
	},
	"arm64": {
		url: "https://github.com/earendil-works/pi/releases/download/v" + version + "/pi-linux-arm64.tar.gz",
		sum: "5c3c02ebf6df79153b7dba9642b57f42868e00bc6439f43c258b80bb6ac270b7",
	},
}

// Install downloads Pi, unless it is there already.
func (h Home) Install(ctx context.Context, client *http.Client) error {
	from, ok := releases[runtime.GOARCH]
	if !ok {
		return fmt.Errorf("there is no Pi for %s processors", runtime.GOARCH)
	}
	return h.install(ctx, client, from)
}

// install downloads and unpacks one release. Pi appears in its place in one go,
// so that a download that breaks off leaves nothing behind that looks complete.
func (h Home) install(ctx context.Context, client *http.Client, from release) error {
	if _, err := os.Stat(h.program()); err == nil {
		return nil
	}
	place := filepath.Dir(filepath.Dir(h.program()))
	if err := os.MkdirAll(filepath.Dir(place), 0o700); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(place), ".download-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()
	archive := filepath.Join(work, "pi.tar.gz")
	if err := download(ctx, client, from, archive); err != nil {
		return fmt.Errorf("downloading Pi: %w", err)
	}
	unpacked := filepath.Join(work, "unpacked")
	if err := unpack(archive, unpacked); err != nil {
		return fmt.Errorf("unpacking Pi: %w", err)
	}
	if err := os.Rename(unpacked, place); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// download saves a release to path, and fails if it is not the expected file.
func download(ctx context.Context, client *http.Client, from release, path string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, from.url, nil)
	if err != nil {
		return err
	}
	reply, err := client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = reply.Body.Close() }()
	if reply.StatusCode != http.StatusOK {
		return fmt.Errorf("%s says %s", from.url, reply.Status)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, hash), io.LimitReader(reply.Body, maxArchiveBytes))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != from.sum {
		return errors.New("the file is not the one that was expected")
	}
	return nil
}

// unpack extracts a .tar.gz file into dir, which it makes. Nothing in the file
// can end up outside of it.
func unpack(archive, dir string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	plain, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for entries := tar.NewReader(plain); ; {
		entry, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := extract(root, entry, entries); err != nil {
			return err
		}
	}
}

// extract makes the folder or the file that entry describes.
func extract(root *os.Root, entry *tar.Header, content io.Reader) error {
	name := filepath.Clean(entry.Name)
	switch entry.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, 0o700)
	case tar.TypeReg:
		if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			return err
		}
		mode := os.FileMode(0o600) | os.FileMode(entry.Mode)&0o100
		file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(file, content)
		return errors.Join(err, file.Close())
	default:
		return fmt.Errorf("%s is neither a file nor a folder", entry.Name)
	}
}
