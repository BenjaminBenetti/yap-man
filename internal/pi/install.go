package pi

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"runtime"

	"github.com/BenjaminBenetti/yap-man/internal/download"
)

// version is the Pi that yap-man is made for. Change it together with releases.
const version = "1.12.0"

// address is where the downloads of that version are.
const address = "https://github.com/earendil-works/pi/releases/download/v" + version

// releases has the downloads by processor, as Go names those. The sums are from
// SHA256SUMS on the page of the release.
var releases = map[string]download.File{
	"amd64": {
		URL:  address + "/pi-linux-x64.tar.gz",
		Sum:  "993e539ef8b49a0b90e6ea2bf343521af1f340917e4bbeef66c30b71711a0966",
		Size: 59087655,
	},
	"arm64": {
		URL:  address + "/pi-linux-arm64.tar.gz",
		Sum:  "5c3c02ebf6df79153b7dba9642b57f42868e00bc6439f43c258b80bb6ac270b7",
		Size: 58951627,
	},
}

// Install downloads Pi, unless it is there already.
func (h Home) Install(ctx context.Context, client *http.Client) error {
	from, ok := releases[runtime.GOARCH]
	if !ok {
		return fmt.Errorf("there is no Pi for %s processors", runtime.GOARCH)
	}
	place := filepath.Dir(filepath.Dir(h.program()))
	if err := download.FetchFolder(ctx, client, from, place, func(int64) {}); err != nil {
		return fmt.Errorf("downloading Pi: %w", err)
	}
	return nil
}
