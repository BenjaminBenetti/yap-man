# Local AI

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
  mistakes. What does not fit on the card runs on the processor. The install script takes
  them by itself on such a computer, or if you put `-s -- --small` after `bash`.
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

## Without the install script

Download `yap-man-gnome-extension.zip` from the
[latest release](https://github.com/BenjaminBenetti/yap-man/releases/latest), then:

```
gnome-extensions install --force yap-man-gnome-extension.zip
```

Log out and back in, so that GNOME finds it. The first time, turn it on:

```
gnome-extensions enable yap-man@benjaminbenetti.github.com
```

Then click the YM icon in the top bar, open **Settings** and turn on **Local AI**.

## Removing it

Delete the models under **Local AI** in the settings, after turning it off. Then:

```
gnome-extensions uninstall yap-man@benjaminbenetti.github.com
```
