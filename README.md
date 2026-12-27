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

Needs GNOME 50. Copy the `yap-man` binary to the computer, then:

```
./yap-man install
```

Log out and back in once, so that GNOME loads the extension. Then click the YM
icon in the top bar, open **Settings**, and enter the address of your server and
its API key. "Save and test" says whether they work.

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```

The settings are also the place to change how many spaces it takes until it
listens. Without a desktop, `yap-man setup -server URL` and `yap-man check` do
the same as "Save and test".

## Server

The app knows one address and one API key. Everything else is up to the server,
which reads it from environment variables: copy `server.env.example` to
`server.env`, fill it in and run `docker compose up --build`.

An address that tries 10 different wrong API keys within ten minutes is shut out
for 15 minutes. If the server is behind a reverse proxy, every request seems to
come from that proxy. So that one guesser does not get everybody shut out, put
the proxy's address in `YAP_TRUSTED_PROXIES`: the server then goes by the
`X-Forwarded-For` header it sends. Without that the header is ignored, because
anyone can make one up. Use HTTPS outside your own network, or others can read
the key.

## Parts

- `cmd/yap-man`: the desktop app. `yap-man engine` records and talks to the
  server, and `yap-man install` installs the extension that runs it.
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
| `make test` | Lints, then runs the tests |
| `make check-static` | Checks that the binaries need no system libraries |

The desktop app must stay a single static file that runs on any distro, so
nothing in it may need cgo.
