package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/BenjaminBenetti/yap-man/internal/download"
)

// spare is how much room the downloads leave on the disk.
const spare = 1 << 30

// Status is what there is of the downloads.
type Status struct {
	Installed bool `json:"installed"`
	// Total is how many bytes all of it takes up.
	Total int64 `json:"total"`
	// Missing is how many bytes are still to be downloaded.
	Missing int64 `json:"missing"`
	// Used is how many bytes there are on the disk, of all sizes together.
	Used int64 `json:"used"`
	// Card is whether there is a graphics card to run it on. Without one, it takes
	// longer. This is only known once it is installed.
	Card bool `json:"card"`
}

// Status returns what is there.
func (h Home) Status(ctx context.Context) Status {
	status := Status{Installed: h.IsInstalled(), Total: h.total(), Missing: h.missing(), Used: h.used()}
	status.Card = status.Installed && h.hasCard(ctx)
	return status
}

// hasCard reports whether llama.cpp finds a graphics card. It lists them as
// "Vulkan0: AMD Radeon RX 9070 XT (16304 MiB, 15000 MiB free)".
func (h Home) hasCard(ctx context.Context) bool {
	said, err := exec.CommandContext(ctx, h.llama(), "--list-devices").Output() //nolint:gosec // it is the program from Install
	return err == nil && bytes.Contains(said, []byte("Vulkan0:"))
}

// total is how many bytes there are to download from nothing.
func (h Home) total() int64 {
	bytes := h.builds[runtime.GOARCH].Size
	for _, file := range h.models {
		bytes += file.Size
	}
	return bytes
}

// Install downloads what is missing. progress is told how many bytes of the
// total are there. What an older version of yap-man left is deleted.
func (h Home) Install(ctx context.Context, client *http.Client, progress func(done, total int64)) error {
	build, ok := h.builds[runtime.GOARCH]
	if !ok {
		return fmt.Errorf("Local AI does not run on %s processors", runtime.GOARCH) //nolint:staticcheck // it is shown to people as it is
	}
	if err := os.MkdirAll(h.dir, 0o700); err != nil {
		return err
	}
	if err := h.checkRoom(); err != nil {
		return err
	}
	total := h.total()
	done := total - h.missing()
	progress(done, total)
	next := func(size int64, fetch func(progress func(int64)) error) error {
		if err := fetch(func(part int64) { progress(done+part, total) }); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("the download broke off: %w", err)
		}
		done += size
		return nil
	}
	if _, err := os.Stat(h.llama()); err != nil {
		err := next(build.Size, func(progress func(int64)) error {
			return download.FetchFolder(ctx, client, build, h.llamaDir(), progress)
		})
		if err != nil {
			return err
		}
	}
	if err := h.tryLlama(ctx); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(h.models)) {
		if _, err := os.Stat(h.path(name)); err == nil {
			continue
		}
		err := next(h.models[name].Size, func(progress func(int64)) error {
			return download.Fetch(ctx, client, h.models[name], h.path(name), progress)
		})
		if err != nil {
			return err
		}
	}
	return h.tidy()
}

// checkRoom makes sure that the disk can take what is missing.
func (h Home) checkRoom() error {
	var disk syscall.Statfs_t
	if err := syscall.Statfs(h.dir, &disk); err != nil {
		return err
	}
	free := int64(disk.Bavail) * disk.Bsize //nolint:gosec // no disk is that large
	if need := h.missing() + spare; h.missing() > 0 && free < need {
		return fmt.Errorf("Local AI needs %.0f GB on the disk, and %.0f GB are free", gigabytes(need), gigabytes(free)) //nolint:staticcheck // it is shown to people as it is
	}
	return nil
}

// gigabytes returns a number of bytes as people say it.
func gigabytes(bytes int64) float64 {
	return float64(bytes) / 1e9
}

// tryLlama makes sure, before gigabytes of models are downloaded, that llama.cpp
// runs here: it uses a few libraries that nearly every Linux has.
func (h Home) tryLlama(ctx context.Context) error {
	said, err := exec.CommandContext(ctx, h.llama(), "--version").CombinedOutput() //nolint:gosec // it was just downloaded, and checked
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("llama.cpp does not run on this system: %s", firstLine(said, err))
	}
	return ctx.Err()
}

// firstLine returns the first thing that a program said, or its error.
func firstLine(said []byte, err error) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(said)), "\n")
	if line == "" {
		return err.Error()
	}
	return line
}

// tidy deletes what no size needs, or no longer.
func (h Home) tidy() error {
	entries, err := os.ReadDir(h.dir)
	if err != nil {
		return err
	}
	var problems error
	for _, entry := range entries {
		_, isMine := h.models[entry.Name()]
		_, isKnown := models[strings.TrimSuffix(entry.Name(), download.Partial)]
		if !isMine && !isKnown && h.path(entry.Name()) != h.llamaDir() {
			problems = errors.Join(problems, os.RemoveAll(h.path(entry.Name())))
		}
	}
	return problems
}
