// Package download gets the programs and models that yap-man uses but does not
// come with. Each is one exact file: anything else is refused.
package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// stall is how long nothing may arrive before a download counts as broken off.
const stall = time.Minute

// pieceBytes is how much is read at once, and so how often progress is told.
const pieceBytes = 1 << 20

// errOther means that a file is there, but it is not the one that was meant.
var errOther = errors.New("the file is not the one that was expected")

// File is one file on the internet.
type File struct {
	URL string
	// Sum is the SHA-256 of the file, in hexadecimal.
	Sum string
	// Size is its length in bytes.
	Size int64
}

// Partial is the end of the name of a file that has not arrived completely.
const Partial = ".part"

// Fetch saves a file to path, where it appears in one go once it is complete.
// What has arrived when it breaks off is kept beside it, and the next Fetch goes
// on from there. progress is told how many bytes there are, now and then.
//
//	path.part ─► grows ─► checked ─► path
func Fetch(ctx context.Context, client *http.Client, from File, path string, progress func(done int64)) error {
	part, err := os.OpenFile(path+Partial, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = part.Close() }()
	hash := sha256.New()
	have, err := io.Copy(hash, part)
	if err != nil {
		return err
	}
	if have > from.Size {
		return errors.Join(errOther, os.Remove(part.Name()))
	}
	for have < from.Size {
		got, err := fetchRest(ctx, client, from, have, io.MultiWriter(part, hash), progress)
		have += got
		if err != nil && (got == 0 || ctx.Err() != nil) {
			return err
		}
	}
	if hex.EncodeToString(hash.Sum(nil)) != from.Sum {
		return errors.Join(errOther, os.Remove(part.Name()))
	}
	if err := errors.Join(part.Sync(), part.Close()); err != nil {
		return err
	}
	return os.Rename(part.Name(), path)
}

// fetchRest writes the bytes of a file from the given one on to out, and returns
// how many arrived. It is no more than the file should have.
func fetchRest(ctx context.Context, client *http.Client, from File, have int64, out io.Writer, progress func(done int64)) (int64, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, from.URL, nil)
	if err != nil {
		return 0, err
	}
	want := http.StatusOK
	if have > 0 {
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		want = http.StatusPartialContent
	}
	watchdog := time.AfterFunc(stall, cancel)
	defer watchdog.Stop()
	reply, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer func() { _ = reply.Body.Close() }()
	if reply.StatusCode != want {
		return 0, fmt.Errorf("%s says %s", from.URL, reply.Status)
	}
	var got int64
	for body := io.LimitReader(reply.Body, from.Size-have); ; {
		count, err := io.CopyN(out, body, pieceBytes)
		got += count
		watchdog.Reset(stall)
		progress(have + got)
		switch {
		case errors.Is(err, io.EOF) && have+got < from.Size:
			return got, io.ErrUnexpectedEOF
		case errors.Is(err, io.EOF):
			return got, nil
		case err != nil:
			return got, err
		}
	}
}
