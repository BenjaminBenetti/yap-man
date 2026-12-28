# Computer control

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

- **The YM sign at the top of the screen** is there while it is on, and goes along with
  the mouse to another monitor. It says what the agent is doing: listening, thinking,
  or using a tool. Its answers show up there too, and below them what the thinking
  agent is doing in the background.
- **It sees what you see.** Pictures of all your monitors go along with
  everything you say, so "that one" is enough.
- **It can show you things**: a page in the middle of the screen that looks like a
  program in a terminal, for a comparison, a chart or a list. Escape, a click beside
  it or "close that" closes it.
- **It can fill your screens with panels**: "keep the weather in the top right
  corner", "put those two side by side", "show me the build at the bottom until it is
  done", "make that full screen". Panels can be anywhere, of any size, on any monitor.
  Those that are there to stay do so while you work, also after you turn computer
  control off, and can keep themselves up to date. Drag one by its title to put it
  somewhere else, and point at it for the cross that closes it.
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

## Skills and MCP servers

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
