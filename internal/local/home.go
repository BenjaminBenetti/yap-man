// Package local turns speech into text on this computer, without a server. It
// does what yap-server does, with the same speech model and a small language
// model, which run in llama.cpp: https://github.com/ggml-org/llama.cpp.
//
//	Install ─► llama.cpp, the models ─► Server ─► speech   ─► text
//	                                          ├─► cleanup  ─► tidier text
//	                                          └─► turns    ─► done talking?
//
// The models take gigabytes of memory, so they are there only while they are
// used; see onDemand.
package local

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/BenjaminBenetti/yap-man/internal/download"
	"github.com/BenjaminBenetti/yap-man/internal/userdata"
)

// ErrNotInstalled means that something has not been downloaded yet.
var ErrNotInstalled = errors.New("Local AI has to be downloaded first: open the settings of Yap Man") //nolint:staticcheck // it is shown to people as it is

// llamaVersion is the llama.cpp that yap-man is made for: 1.2.0. Change it
// together with llamaBuilds.
const llamaVersion = "b13368"

// llamaAddress is where the builds of that version are.
const llamaAddress = "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaVersion + "/llama-" + llamaVersion

// llamaBuilds has the builds by processor, as Go names those. They work with
// graphics cards of all makers, and without one.
var llamaBuilds = map[string]download.File{
	"amd64": {
		URL:  llamaAddress + "-bin-ubuntu-vulkan-x64.tar.gz",
		Sum:  "cf3808175fe69d93f2b5283a9585638603cb61a7b4e6bb7e03fc2f8994ebddd5",
		Size: 29003767,
	},
	"arm64": {
		URL:  llamaAddress + "-bin-ubuntu-vulkan-arm64.tar.gz",
		Sum:  "fc115b1915440b027e787cbeb323afca71c79f461ac3e264f0df744b0c4f31be",
		Size: 24392530,
	},
}

// The models, by the names of their files.
const (
	speechModel  = "cohere-transcribe-2.0-Q4_K_M.gguf"
	speechEars   = "mmproj-cohere-transcribe-2.0-Q8_0.gguf"
	cleanupModel = "Qwen3.5-4B-Q4_K_M.gguf"
	turnModel    = "smart-turn-v3.2-F32.gguf"
)

// models has where the models come from. The addresses name one version of them.
var models = map[string]download.File{
	speechModel: {
		URL:  "https://huggingface.co/ggml-org/cohere-transcribe-2.0-GGUF/resolve/b26fe47af11efd31155c56ae45299a56840fcfb8/" + speechModel,
		Sum:  "e4a27022abd7320eca048ffdb2f927d84094e0dec74d54d82e332e33787e1908",
		Size: 94624832,
	},
	speechEars: {
		URL:  "https://huggingface.co/ggml-org/cohere-transcribe-2.0-GGUF/resolve/b26fe47af11efd31155c56ae45299a56840fcfb8/" + speechEars,
		Sum:  "0e454afa0be67a1bd0b9bd9ee04ddd3edaec613a0ba709d0ef9b067000b94a7a",
		Size: 2105130240,
	},
	cleanupModel: {
		URL:  "https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/resolve/e87f176479d0855a907a41277aca2f8ee7a09523/" + cleanupModel,
		Sum:  "00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4",
		Size: 2740937888,
	},
	turnModel: {
		URL:  "https://huggingface.co/handy-computer/smart-turn-v3.2-gguf/resolve/c298dfe77553dc2f15a2b2ffee6d256abf96e82a/" + turnModel,
		Sum:  "7c3d8410ed81d11380e47eb8bde21b8277573f36827f09ed841b62cce9e4135d",
		Size: 32075328,
	},
}

// Home is where the downloads are kept.
type Home struct {
	dir string
	// builds and models are what belongs there.
	builds map[string]download.File
	models map[string]download.File
}

// NewHome returns the Home in dir.
func NewHome(dir string) Home {
	return Home{dir: dir, builds: llamaBuilds, models: models}
}

// DefaultHome returns the Home of the current user.
func DefaultHome() (Home, error) {
	dir, err := userdata.Dir()
	return NewHome(filepath.Join(dir, "local")), err
}

// llamaDir is where llama.cpp is unpacked. It names the version, so that a new
// one is downloaded beside the old one, which may be running.
func (h Home) llamaDir() string {
	return h.path("llama-" + llamaVersion)
}

// llama is the path of llama.cpp's server.
func (h Home) llama() string {
	return filepath.Join(h.llamaDir(), "llama-"+llamaVersion, "llama-server")
}

// path is where a download goes.
func (h Home) path(name string) string {
	return filepath.Join(h.dir, name)
}

// IsInstalled reports whether everything is there.
func (h Home) IsInstalled() bool {
	return h.missing() == 0
}

// missing returns how many bytes are still to be downloaded, not counting what
// has arrived of a file that is not complete.
func (h Home) missing() int64 {
	var bytes int64
	if _, err := os.Stat(h.llama()); err != nil {
		bytes += h.builds[runtime.GOARCH].Size
	}
	for name, file := range h.models {
		if _, err := os.Stat(h.path(name)); err != nil {
			bytes += file.Size
		}
	}
	return bytes
}

// Remove deletes the downloads.
func (h Home) Remove() error {
	return os.RemoveAll(h.dir)
}
