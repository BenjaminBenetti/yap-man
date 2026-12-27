package download

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// FetchFolder downloads a .tar.gz file and unpacks it into dir, which appears in
// one go. If dir is there already, nothing happens.
func FetchFolder(ctx context.Context, client *http.Client, from File, dir string, progress func(done int64)) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	archive := dir + ".tar.gz"
	if err := Fetch(ctx, client, from, archive, progress); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(dir), ".unpack-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()
	unpacked := filepath.Join(work, "unpacked")
	if err := unpack(archive, unpacked); err != nil {
		return errors.Join(fmt.Errorf("unpacking: %w", err), os.Remove(archive))
	}
	if err := os.Rename(unpacked, dir); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return os.Remove(archive)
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

// extract makes the folder, the file or the link that entry describes.
func extract(root *os.Root, entry *tar.Header, content io.Reader) error {
	name := filepath.Clean(entry.Name)
	switch entry.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, 0o700)
	case tar.TypeSymlink:
		// Libraries have links beside them, for the names that they go by.
		if entry.Linkname != filepath.Base(entry.Linkname) || !filepath.IsLocal(entry.Linkname) {
			return fmt.Errorf("%s leads somewhere else", entry.Name)
		}
		return root.Symlink(entry.Linkname, name)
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
