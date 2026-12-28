# Development

Open the repo in its dev container, which has all the tools.

| Command | What it does |
|---|---|
| `make build` | Builds static binaries for Intel/AMD and ARM into `dist/` |
| `make echo` | Builds yap-echo and downloads its models |
| `make extension` | Puts them into `dist/yap-man-gnome-extension.zip` with the extension |
| `make desktop` | Tries it all in a GNOME on a web page: see `testdesktop/` |
| `make test` | Lints, then runs the tests. Needs Node.js for those of the extension |
| `make check-static` | Checks that the binaries need no system libraries |

The tests with the real models of Local AI are skipped unless they can find them:

```
YAP_SMART_TURN=<folder> go test ./internal/smartturn
YAP_LOCAL=~/.local/share/yap-man/local YAP_LOCAL_CLIPS=<folder> go test ./internal/local
```

This one has a language model make changes to texts, to see how good it is at that:

```
YAP_EDIT_URL=http://ai-machine:8080/v1 YAP_EDIT_KEY=... YAP_EDIT_MODEL=... go test -v ./internal/edit
```

The desktop app must stay a single static file that runs on any distro, so
nothing in it may need cgo. That is why yap-echo is a program of its own.

## Parts

- `cmd/yap-man`: the desktop app, which comes with the extension. `yap-man
  engine` records and has the server or Local AI turn that into text, `yap-man
  local` downloads the models for the latter, and `yap-man agent` runs Pi for
  computer control: once for each of the two agents. See `internal/agent` for how
  they talk to each other.
- `install.sh`: puts the extension and the models of Local AI on a computer, from the
  latest release. It counts as soon as it is on `main`.
- `extension/`: the GNOME Shell extension: keys, typing, the words as they are
  said, the top bar, the settings window, and the hands and eyes of the agents.
- `echo/`: yap-echo, a small C++ program that takes what the computer plays out of the
  microphone, with two models of [LocalVQE](https://github.com/localai-org/LocalVQE):
  a strict one, which tells whether you talk, and a gentle one, for what you say. It
  comes with the extension, and `internal/echo` runs it.
- `cmd/yap-server`: receives recordings and returns text. Runs in a container
  and needs two addresses: a transcription API and a chat API, both
  OpenAI-compatible.
- `speech/`: a transcription API for speech models that have none, running them
  with transcribe.cpp on the GPU.
- `deploy/ai-box/`: runs `speech/` on a machine with a GPU.

## Releases

Tag a commit on `main`, and GitHub does the rest:

```
git tag v1.2.3
git push origin v1.2.3
```

The same works without a terminal: make a release with a new tag on GitHub's
[release page](https://github.com/BenjaminBenetti/yap-man/releases/new). Once the
tests pass, it publishes:

- `yap-man-gnome-extension.zip`, `compose.yaml` and `server.env.example`, on the
  release page
- `ghcr.io/benjaminbenetti/yap-man-server`, for Intel, AMD and ARM
- `ghcr.io/benjaminbenetti/yap-man-speech`, for Intel and AMD

The images are tagged `1.2.3`, `1.2` and `latest`. A tag such as `v1.2.3-rc.1`
makes a pre-release, which leaves the last two alone. To see whether a release
would build, start the Release workflow by hand: that publishes nothing.
