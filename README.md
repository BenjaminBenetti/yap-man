<img src="extension/src/icons/yap-man.svg" alt="" width="96">

# yap-man

Yap Manager: private voice dictation for Linux. You ramble, it types. The AI runs on
your own computer, so there is no account, no subscription and no cloud.

```
curl -fsSL https://raw.githubusercontent.com/BenjaminBenetti/yap-man/main/install.sh | bash
```

Log out and back in, click into a text box, **hold the space bar and talk**.

That needs GNOME 50, as in Fedora 44 or Ubuntu 26.04, and downloads 5 GB, or 2.8 GB on a
weaker computer. Run it again to update.

## What it does

| Keys | |
|---|---|
| Hold **space** | Types what you say into whatever has focus: chats, mail, terminals |
| **Super+Space** | Hands-free: talk, and when you are done it types that and presses Enter |
| **Super+X** | Changes the text in a text box: "make it friendlier" |
| **Shift+Super+Space** | Computer control: an agent sees your screen and does what you say |

- **It tidies up**: the ums, false starts and repetition are gone. Or have it write the
  message that you meant, or leave every word as you said it.
- **No need to pause the video.** What your computer plays is left out.
- **You see the words as you say them**, and the other keys, the speed, the models and
  57 color themes, from Gruvbox to Nord, are in the settings: click the YM icon in the
  top bar.

Computer control is the one part that is not private: it uses your ChatGPT account, and
what you say to it and pictures of your screen go to OpenAI. It is off until you turn it on.

## More

- [Using it](docs/using.md): all that it can do, and editing by voice
- [Computer control](docs/computer-control.md): the agents, panels, skills and MCP servers
- [Local AI](docs/local-ai.md): the models, what they need, and installing by hand
- [Your own server](docs/server.md): larger models for several computers
- [Development](docs/development.md): how it is built, tested and released
