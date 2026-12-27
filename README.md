<img src="extension/src/icons/yap-man.svg" alt="" width="96">

# yap-man

Yap Manager: self-hosted voice dictation for Linux. You ramble, it types.

- **Hold the space bar and talk.** Let go, and the text goes into whatever has
  keyboard focus. A tap is still a space.
- **Super+Space** turns hands-free mode on and off: talk, and when you are done
  the text is typed and Enter is pressed. If you go on before the text is there,
  it all becomes one text.
- The YM icon in the top bar has switches for both. It turns red while it
  listens, and yellow while it works out the text.

The recording goes to your own server, which turns it into text and tidies it up.

## Install

Needs GNOME 50. Copy the `yap-man` binary to the computer, then:

```
./yap-man setup -server http://your-server:8091
./yap-man install
```

Log out and back in once, so that GNOME loads the extension.

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```

## Parts

- `cmd/yap-man`: the desktop app. `yap-man engine` records and talks to the
  server, and `yap-man install` installs the extension that runs it.
- `extension/`: the GNOME Shell extension: keys, pasting and the top bar.
- `cmd/yap-server`: receives recordings and returns text. Runs in a container
  and needs two addresses: a transcription API and a chat API, both
  OpenAI-compatible. Copy `server.env.example` to `server.env`, fill it in and
  run `docker compose up --build`.
- `speech/`: a transcription API for speech models that have none, running them
  with transcribe.cpp on the GPU.
- `deploy/ai-box/`: runs `speech/` on a machine with a GPU.

## Development

Open the repo in its dev container, which has all the tools.

| Command | What it does |
|---|---|
| `make build` | Builds static binaries for Intel/AMD and ARM into `dist/` |
| `make test` | Lints, then runs the tests |
| `make check-static` | Checks that the binaries need no system libraries |

The desktop app must stay a single static file that runs on any distro, so
nothing in it may need cgo.
