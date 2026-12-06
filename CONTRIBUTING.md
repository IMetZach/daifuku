# Contributing

Daifuku is a pure Go terminal library. Cgo stays off.

## Build and test

Go 1.22 or newer.

```bash
gofmt -w .
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
```

`gofmt -l .` should print nothing. CI runs fmt, vet, tests, and a cgo-disabled build on Linux and macOS.

Tests for the cell diff and the input parser do not need a terminal. They write to a buffer or push bytes into the parser. Screen tests use `os.Pipe` with `WithoutTTY`. A separate pty test (`pty_unix_test.go`) checks raw mode, resize, panic restore, and SIGINT on Linux and macOS. It skips if `/dev/ptmx` cannot be opened.

Run the demo in a real terminal:

```bash
go run ./examples/hello
```

## Layout

The public API is the module root. New features should land in `internal/` unless a program needs to name the type.

- `internal/term` — raw mode, size, poll
- `internal/caps` — escape sequences
- `internal/cell` — grid and diff
- `internal/input` — key decoding
- `internal/width` — column width

Do not add files under `docs/compat/`. That directory is a separate terminal-quirks workstream. Workarounds from it should show up later as data or branches inside `internal/caps` and `internal/input`, with a test that names the quirk.

## Design notes

- Keep `CGO_ENABLED=0`. Do not import `C` or add a dependency that does.
- Dependencies beyond `golang.org/x/sys` and `golang.org/x/term` need a reason. Prefer the standard library.
- Diff output is part of the contract. If you change cursor motion or SGR, update the golden strings in `internal/cell/diff_test.go` and say why in the commit.
- Phase 1 width is intentionally wrong for wide Unicode. `TestPhase1PrintableIsOneColumn` exists so a real width implementation has to update it on purpose, together with property tests.
- `Close` must stay idempotent and must keep restoring the terminal on panic and on SIGINT/SIGTERM. Add a test if you change that path.
- One `Screen` per process.

## Commit and review

Prefer a short subject line and a body that says what changed for a caller. The PR description should name API and behavior changes, not only the files touched.
