# Test desktop

A real GNOME desktop inside the dev container, on a web page. It is for trying
the extension without logging out of your own desktop.

```
make desktop          # build, install and (re)start; takes a few seconds
make desktop-stop
```

Then open <http://localhost:6080>. In fleet, `b` on the instance opens it.

```
browser                              dev container
  page/screen.js     ◄─ pictures ──    server/screen.py      ◄─ GNOME Shell
  page/keyboard.js   ── keys, mouse ─► server/screen.py      ─► GNOME Shell
  page/microphone.js ── sound ───────► server/microphone.py  ─► "Browser" microphone
  page/speakers.js   ◄─ sound ───────  server/speakers.py    ◄─ "Browser" speakers
```

- Keys are sent as they go down and up, so holding the space bar works as it
  does on a real keyboard.
- The microphone is the browser's. Press **Microphone** on the page once.
- **Sound** plays what the test desktop plays. With both on, and no headphones, the
  microphone hears videos in the test desktop as it would on a real one, which is
  how to try echo cancellation.
- Your own desktop may take some keys for itself, so the page has buttons for
  Super+Space and Shift+Super+Space.
- Computer control works too. Its ChatGPT login is kept in the dev container.
- There is no graphics card, so GNOME leaves out animations such as those of the
  glass and of the agent's clicks.
- The dev container is Fedora 44, for its GNOME version. Running `make desktop`
  again is the equivalent of logging out and in, and the page reconnects by
  itself.
- `make desktop` also runs yap-server, with the settings in `server.env`.
- Logs are in `/tmp/yap-desktop`.
