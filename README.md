<img src="extension/src/icons/yap-man.svg" alt="" width="96">

# yap-man

Yap Manager: private voice dictation for Linux. You ramble, it types. It runs on
your own server, or on the computer that you talk to.

- **Hold the space bar and talk.** It types about four spaces first, takes them
  back and starts listening. Let go, and the text goes into whatever has keyboard
  focus. Tapping it, or holding it for less, still types spaces. It works like that
  in hands-free mode and computer control too, which pause meanwhile.
- **Super+Space** turns hands-free mode on and off: talk, and when you are done
  the text is typed and Enter is pressed. If you go on before the text is there,
  it all becomes one text; a noise does not count. Turning it off drops what you
  said last, if that is not typed yet.
- **Super+X** changes the text that is in a text box already. Its words fly into
  the bubble; say what should change, such as "make it friendlier" or "add a
  paragraph about the budget", and the new text takes their place. See
  [below](#editing).
- **The words show up as you say them**, in a bubble at the bottom of the screen
  and, in most apps, the last few at the text cursor too. A small block moves with
  your voice. Once you are done it becomes a spinner, until the tidied text takes
  their place.
- The YM icon in the top bar has switches for both, and opens the settings. It
  turns red while it listens, and yellow while it works out the text.
- **Shift+Super+Space** turns computer control on and off: an agent does what you
  say. See [below](#computer-control).
- **Other keys?** Click a shortcut under **Shortcuts** in the settings and press the
  new ones. It says so if they are used for something else already.
- **Too fast or too slow for you?** The **Submit delay** in the settings is how long
  hands-free mode and computer control wait after you stop talking, from quick to
  relaxed. If what you said sounds unfinished, they always wait longer.
- **Watching a video?** No need to pause it: what the computer plays is left out, and
  not taken for you talking. The louder it is, the more words talking over it costs.
  **Echo cancellation** in the settings turns this off, once for the space bar, and
  once for hands-free mode and computer control. With headphones it is off by itself,
  as the microphone does not hear the video then. It uses most of one processor core,
  and only while something plays.
- **Clean up**, in the same menu, says what happens to your words:

  | | What you get |
  |---|---|
  | Off | Every word as you said it |
  | Tidy | Your words, without the ums, false starts and repetition |
  | Convey | What you meant: ramble as long as you like, and it writes the message |

Your voice is turned into text and cleaned up on this computer, or by a server of
your own. You choose which in the settings.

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

Then click the YM icon in the top bar and open **Settings**. Either turn on
**Local AI**, or enter the address of your [server](#server) and its API key.
"Save and test" says whether they work.

Super+Space switches keyboard layouts in GNOME by default. Yap Man takes it over.
Either give it other keys, or give layouts others in GNOME's keyboard settings.

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```

The settings are also the place to change how many spaces it takes until it
listens.

## Editing

Click into a text box, press **Super+X** and say what to change. Works in most apps,
such as Slack, mail and anything on a web page.

- **Super+X once more**, before the new text is there, cancels it.
- **Ctrl+Z** in the app brings the old text back.
- The text stays in the box until there is a new one. If it is another one by then,
  or you are in another window, nothing is replaced: the new text is copied, to
  paste it yourself.
- What you had copied before is still copied afterwards.
- It changes plain text: bold words, links and mentions lose what makes them special.
- It does not work in terminals, where the keys for it mean something else, nor with
  more than 8000 characters.

It selects all of the text and copies it, as Ctrl+A and Ctrl+C do. The language model
gets that and your words. It may think about them first, but only what it marks as the
new text goes into the box; if it marks none, nothing changes.

## Local AI

With Local AI on, there is no server: this computer does all of it. The first
time, that downloads 5 GB, which takes a while; if it breaks off, it goes on
from there the next time.

- **It uses your graphics card**, of any maker, if it has about 6 GB of memory
  free. Otherwise it uses the processor. On a fast one, a sentence takes two to
  four seconds that way.
- **It takes up memory only while you use it.** The models are loaded when you
  start to talk, and leave 15 minutes after you last did.
- **Smaller models** is for a weaker computer: a 2.8 GB download, and about 3.5 GB
  of memory, so that a graphics card with 4 GB can do. They make a few more
  mistakes. What does not fit on the card runs on the processor.
- **Run on** chooses between the graphics cards and the CPU. **Automatic** takes a
  dedicated card before the one in the processor. If a card cannot do it, the
  processor does.
- Turning it off goes back to the server and frees the memory within seconds. It
  keeps the download. **Delete** gets the space back.

What it downloads, to `~/.local/share/yap-man/local`:

| | What for | Size | Smaller | License |
|---|---|---|---|---|
| [llama.cpp](https://github.com/ggml-org/llama.cpp) | Runs the models | 0.03 GB | the same | MIT |
| [Cohere Transcribe 2.0](https://huggingface.co/CohereLabs/cohere-transcribe-2.0) | Speech to text | 2.2 GB | [nano](https://huggingface.co/CohereLabs/cohere-transcribe-2.0-nano), 0.4 GB | Apache 2.0 |
| [Qwen3.5 4B](https://huggingface.co/Qwen/Qwen3.5-4B) | Cleaning up | 4 bits, 2.7 GB | 3 bits, 2.3 GB | Apache 2.0 |
| [Smart Turn v3](https://huggingface.co/pipecat-ai/smart-turn-v3) | Hearing that you are done | 0.03 GB | the same | BSD 2-Clause |

llama.cpp needs a few libraries that nearly every desktop has: OpenSSL 3, libgomp
and libstdc++, and for the graphics card the Vulkan driver.

Computer control works with it too, but what you say to the agent still goes to
OpenAI, as text.

## Computer control

"Open the browser and look up the weather." "Click the second one." "Put that in
a file on my desktop." While computer control is on, what you say is not typed
but goes to two agents, which work as one:

| | What it does | Best with |
|---|---|---|
| Computer control | Talks to you, sees the screen, uses the mouse and the keyboard, opens apps, looks things up on the web | A fast model |
| Thinking agent | Runs commands, reads and writes files, writes code, does research, uses your skills and MCP servers | A smart model |

You talk to the first one. It hands over what takes longer, with your exact words
and, if it matters, the picture of your screen. You can go on talking meanwhile, and
it tells you when there is a result.

Sign in with your ChatGPT account under **Computer control** in the settings. The
first time, that downloads the program that runs them, [Pi](https://pi.dev). Then
choose for each the model, how hard it thinks and how fast it runs, from what your
account has.

- **The YM sign at the top of the screen** is there while it is on, and says what
  the agent is doing: listening, thinking, or using a tool. Its answers show up
  there too, and below them what the thinking agent is doing in the background.
- **It sees what you see.** Pictures of all your monitors go along with
  everything you say, so "that one" is enough.
- **It can show you things**: a page in the middle of the screen that looks like a
  program in a terminal, for a comparison, a chart or a list. Escape, a click beside
  it or "close that" closes it.
- **It can fill your screens with panels**: "keep the weather in the top right
  corner", "put those two side by side", "show me the build at the bottom until it is
  done", "make that full screen". Panels can be anywhere, of any size, on any monitor.
  Those that are there to stay do so while you work, also after you turn computer
  control off, and can keep themselves up to date. Point at one for the cross that
  closes it.
- **It can point at things**: small notes beside what they are about, to explain
  an app or teach you a game. They stay until it changes them or you click them.
- **Go on talking while it works**, and it takes that into account. Say "stop",
  and both agents stop.
- **Super+Space** mutes the microphone and unmutes it. The agent goes on with its
  work meanwhile. Once there is nothing to show, only a small, faint logo with a
  slash stays in the top left corner.
- **Holding the space bar still types**, whether the microphone is muted or not. What
  you say that way goes into whatever has keyboard focus, and the agent does not
  hear it.
- **It gets out of the way of a video.** After 20 seconds without a word, the sign
  over a full-screen window shrinks to that small logo too. It comes back when you
  say something of two words or more.
- **Shift+Super+Space** ends it at once, whatever it is doing.
- **It remembers.** The next time goes on with the same conversation, also after
  a restart. To start with a clean slate, say "new conversation", or choose **New
  conversation** in the menu of the YM icon.
- **Take your time.** It waits until you have been quiet for a few seconds, so
  you can think in the middle of a sentence. How long is up to the **Submit delay**
  in the settings. "Stop" does not wait.

The files it makes go to the folder `yap` in your home folder, unless you say where.
Conversations are kept in `~/.local/share/yap-man/agent/conversations`: what was
said and done in words, and never the pictures of your screen. Delete that folder
to be rid of them all.

Turn off **Shell** in the settings if it should not run commands. It still has the
screen, the keyboard, the mouse and your files then, so this is no lock: it is told
not to use a terminal window instead, but nothing keeps it from doing so.

### Skills and MCP servers

The thinking agent can learn more. Put these into the folder `yap` in your home
folder, or ask it to do that for you. They count from the next time that you turn
computer control on.

- **Skills** go into `yap/skills`, as folders with a file `SKILL.md`: instructions
  for a kind of work, in the [usual form](https://agentskills.io).
- **MCP servers** connect it to other services. They go into `yap/mcp`, in files that
  end with `.json`, one for each:

  ```json
  {"mcpServers": {"tickets": {"command": "npx", "args": ["-y", "some-mcp-server"]}}}
  ```

  or, for one on the web, `{"mcpServers": {"tickets": {"url": "https://example.com/mcp"}}}`.
  If it wants you to sign in, ask the agent to do that: it opens your browser.

Only add what you trust: both can do whatever you can do on your computer.

The agents can do whatever you can do on your computer, without asking first. What
you say to them, pictures of your screen and what they read in files go to OpenAI, and
what is on the screen may mislead them, so keep an eye on them.

Pages and notes need WebKitGTK 6.0, which most GNOME desktops have: the package is
called `webkitgtk6.0` on Fedora and `gir1.2-webkit-6.0` on Debian and Ubuntu.

## Server

One server can do the work for several computers, with larger models. The app knows
one address and one API key. Everything else is up to the server, which reads it
from environment variables: put `compose.yaml` and `server.env.example` from the
release in a folder, copy the latter to `server.env`, fill it in and run
`docker compose up`.

An address that tries 10 different wrong API keys within ten minutes is shut out
for 15 minutes. If the server is behind a reverse proxy, every request seems to
come from that proxy. So that one guesser does not get everybody shut out, put
the proxy's address in `YAP_TRUSTED_PROXIES`: the server then goes by the
`X-Forwarded-For` header it sends. Without that the header is ignored, because
anyone can make one up. Use HTTPS outside your own network, or others can read
the key.

## Parts

- `cmd/yap-man`: the desktop app, which comes with the extension. `yap-man
  engine` records and has the server or Local AI turn that into text, `yap-man
  local` downloads the models for the latter, and `yap-man agent` runs Pi for
  computer control: once for each of the two agents. See `internal/agent` for how
  they talk to each other.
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

## Development

Open the repo in its dev container, which has all the tools.

| Command | What it does |
|---|---|
| `make build` | Builds static binaries for Intel/AMD and ARM into `dist/` |
| `make echo` | Builds yap-echo and downloads its models |
| `make extension` | Puts them into `dist/yap-man-gnome-extension.zip` with the extension |
| `make desktop` | Tries it all in a GNOME on a web page: see `testdesktop/` |
| `make test` | Lints, then runs the tests |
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
