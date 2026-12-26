# yap-man

Yap Manager: self-hosted voice dictation for Linux. You ramble, it types.

Press a key, talk, press it again. The recording goes to your own server, which
turns it into text and tidies it up, and the result lands wherever your cursor
is.

```
desktop (yap-man) ──audio──► server: speech to text → cleanup
                  ◄──text───
```

## Development

Open the repo in its dev container, which has all the tools.

| Command | What it does |
|---|---|
| `make build` | Builds static binaries for Intel/AMD and ARM into `dist/` |
| `make test` | Lints, then runs the tests |
| `make check-static` | Checks that the binaries need no system libraries |

The desktop app must stay a single static file that runs on any distro, so
nothing in it may need cgo.
