# Notes for coding agents

## Rebuild the binary after every code change

Any time you change Go code in this repo, rebuild the `ti` binary from the repo
root before you finish:

```bash
go build -o ti ./app
```

Also run `go build ./...` and `go vet ./...` to catch errors in packages that
`app` doesn't import (see `README.md`).
