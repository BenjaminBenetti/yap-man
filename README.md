<img src="extension/src/icons/yap-man.svg" alt="" width="96">

# yap-man

Yap Manager: self-hosted voice dictation for Linux. You ramble, it types.

- **Hold the space bar and talk.** It types about four spaces first, takes them
  back and starts listening. Let go, and the text goes into whatever has keyboard
  focus. Tapping it, or holding it for less, still types spaces.
- **Super+Space** turns hands-free mode on and off: talk, and when you are done
  the text is typed and Enter is pressed. If you go on before the text is there,
  it all becomes one text.
- **The words show up as you say them**, at the text cursor, with a small block
  that moves with your voice. Once you are done it becomes a spinner, until the
  tidied text takes their place. Apps that cannot show this get a bubble at the
  bottom of their window.
- The YM icon in the top bar has switches for both, and opens the settings. It
  turns red while it listens, and yellow while it works out the text.
- **Clean up**, in the same menu, says what happens to your words:

  | | What you get |
  |---|---|
  | Off | Every word as you said it |
  | Tidy | Your words, without the ums, false starts and repetition |
  | Convey | What you meant: ramble as long as you like, and it writes the message |

The recording goes to your own server, which turns it into text and cleans it up.

## Install

Needs GNOME 50, on Intel, AMD or ARM. Download `yap-man-gnome-extension.zip`
from the [latest release](https://github.com/BenjaminBenetti/yap-man/releases/latest),
then:

```
gnome-extensions install --force yap-man-gnome-extension.zip
```

Log out and back in, so that GNOME finds it. The first time, turn it on:

```
gnome-extensions enable yap-man@benjaminbenetti.github.com
```

Then click the YM icon in the top bar, open **Settings**, and enter the address
of your server and its API key. "Save and test" says whether they work.

Super+Space switches keyboard layouts in GNOME by default. Yap Man takes it over;
layouts can be given another key in GNOME's keyboard settings.

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```

The settings are also the place to change how many spaces it takes until it
listens.

## Server

The app knows one address and one API key. Everything else is up to the server,
which reads it from environment variables: put `compose.yaml` and
`server.env.example` from the release in a folder, copy the latter to
`server.env`, fill it in and run `docker compose up`.

An address that tries 10 different wrong API keys within ten minutes is shut out
for 15 minutes. If the server is behind a reverse proxy, every request seems to
come from that proxy. So that one guesser does not get everybody shut out, put
the proxy's address in `YAP_TRUSTED_PROXIES`: the server then goes by the
`X-Forwarded-For` header it sends. Without that the header is ignored, because
anyone can make one up. Use HTTPS outside your own network, or others can read
the key.

## Parts

- `cmd/yap-man`: the desktop app, which comes with the extension. `yap-man
  engine` records and talks to the server.
- `extension/`: the GNOME Shell extension: keys, typing,
  what shows at the text cursor, the top bar, and the settings window.
- `cmd/yap-server`: receives recordings and returns text. Runs in a container
  and needs two addresses: a transcription API and a chat API, both
  OpenAI-compatible.
- `speech/`: a transcription API for speech models that have none, running them
  with transcribe.cpp on the GPU.
- `deploy/ai-box/`: runs `speech/` on a machine with a GPU.

## Development

Open the repo in its dev container, which has all the tools.

| Command | What it does |
|---|---|
| `make build` | Builds static binaries for Intel/AMD and ARM into `dist/` |
| `make extension` | Puts them into `dist/yap-man-gnome-extension.zip` with the extension |
| `make desktop` | Tries it all in a GNOME on a web page: see `testdesktop/` |
| `make test` | Lints, then runs the tests |
| `make check-static` | Checks that the binaries need no system libraries |

The desktop app must stay a single static file that runs on any distro, so
nothing in it may need cgo.

### Releases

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
