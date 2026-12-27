# The AI box

What Yap Man's server uses on the machine with the graphics card:

| | What for | Set up with |
|---|---|---|
| yap-man-speech, port 8090 | Speech to text | `compose.yaml` |
| [Strata](https://github.com/Niko1221/Strata), port 8080 | Cleaning up, with Qwen4 35B | `strata.service`, `strata-service.json` |

To set up Strata again, as root:

1. Install it with the command from its page, and let it download the model
   (37 GB). This also writes the settings that `strata-service.json` was made from:

   ```
   strata launch --family qwen4-35b-a3b --model Balanced --context 32k --parallel 2 --vision off --yes --no-tui
   strata launch --stop
   ```

2. Copy `strata-service.json` to `/root`, with an API key in `api_key`, and
   `chmod 600` it. The same key goes into `server.env` as `YAP_CLEANUP_KEY`. The paths
   and versions in it are those of Strata 0.2.44; after another one, compare it with
   `~/.local/state/strata/launch/balanced-32k.json`.
3. Copy `strata.service` to `/etc/systemd/system`, and run
   `systemctl daemon-reload && systemctl enable --now strata`.

It takes about 32 GB of memory. Port 8080 should only be open to your own network.
