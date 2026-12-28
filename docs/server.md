# Server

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

On the desktop, click the YM icon in the top bar, open **Settings** and enter the
server's address and its API key, with **Local AI** turned off. "Save and test" says
whether they work. To install only the app there, without the models:

```
curl -fsSL https://raw.githubusercontent.com/BenjaminBenetti/yap-man/main/install.sh | bash -s -- --no-models
```

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```
