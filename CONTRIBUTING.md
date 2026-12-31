# Contributing

Daifuku is a pure Go terminal library. Cgo stays off.

## Build and test

Go 1.27 or newer.

```bash
gofmt -w .
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
```

`gofmt -l .` should print nothing. CI runs fmt, vet, tests, and a cgo-disabled build on Linux, macOS, and Windows, plus a Windows cross-compile from Linux. The repository is SHA-256, so the checkout action must be v7 or newer. The Windows job uses bash so the fmt check is the same script. Console-mode tests allocate a console when the runner allows it and skip when `AllocConsole` fails. Record translation tests do not need a console and run everywhere.

Tests for the cell diff, the compositor, and the input parser do not need a terminal. They write to a buffer or push bytes into the parser. Screen tests use `os.Pipe` with `WithoutTTY`. A separate pty test (`pty_unix_test.go`) checks raw mode, resize, panic restore, and SIGINT on Linux and macOS. It skips if `/dev/ptmx` cannot be opened.

`examples/demo` has headless tests that draw every page at a few sizes, including 1×1. Run the programs themselves in a real terminal:

```bash
go run ./examples/hello
go run ./examples/demo
```

### Golden output

Cursor motion and SGR are part of the contract. `internal/cell/diff_test.go` and `internal/profile/profile_test.go` compare exact byte strings. If you change a sequence, update the golden string and say why in the commit. Profile enter and exit sequences are golden too, including "mouse stays off unless the test sets it".

### Property tests

`testing/quick` covers two invariants that table tests miss:

- `internal/width`: cluster widths sum to the string width.
- `internal/plane`: for stacks of width-1 cells, the composite matches an independent topmost-opaque oracle; a passthrough plane with nothing drawn changes nothing; random stacks that include wide graphemes stay well formed (no orphan continuation, no wide glyph past the edge of its row).

A new compositing rule needs a property, not only a fixture. The oracle must not call `Composite`.

## Dependency licenses

Every module in `go.mod`, direct and transitive, must use a permissive license that stays compatible with this project's MIT license. Allowed names are MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, MIT-0, 0BSD, Unlicense, and Zlib. GPL, LGPL, AGPL, MPL, and any other copyleft are rejected. A missing or unrecognized license fails the check too. The Go standard library is not a module and is not part of the list.

CI uses [google/go-licenses](https://github.com/google/go-licenses) v1.6.0, which is Apache-2.0. It is installed with `go install` and is not a dependency of the library. Check locally with:

```bash
go install github.com/google/go-licenses@v1.6.0
allowed=MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC,MIT-0,0BSD,Unlicense,Zlib
go-licenses check ./... --allowed_licenses=$allowed
GOOS=windows go-licenses check ./... --allowed_licenses=$allowed
```

The Windows invocation covers packages that the Linux build does not import. `go-licenses csv .` prints the license it recognized for each package.

## Go version in go.mod

The `go` line in every `go.mod` (this module, nested modules, and examples) is a major.minor version, for example `go 1.27`. Do not write a patch (`go 1.27.4`). Do not add a `toolchain` line.

A patch, or a `toolchain` line that names a newer release, makes `GOTOOLCHAIN=local` fail on an older Go (`go.mod requires go >= 1.27.4`). The default `GOTOOLCHAIN=auto` then downloads a toolchain. Offline distro builds (sbuild, OBS, Koji) cannot do that. A major.minor line stays portable and still uses patch fixes from the Go that is already installed.

CI builds and tests with `GOTOOLCHAIN=local`, and rejects a patch `go` line or a `toolchain` line.

## Layout

The public API is the module root. New features should land in `internal/` unless a program needs to name the type.

- `internal/term` — raw mode, size, poll
- `internal/caps` — escape sequences
- `internal/cell` — grid and diff
- `internal/plane` — z-order, clipping, compositor
- `internal/input` — key, mouse, paste, and focus decoding
- `internal/width` — column width
- `internal/profile` — the capability table
- `internal/gfx` — Kitty, Sixel, and iTerm2 encoders. No terminal I/O.

User-facing docs are `docs/getting-started.md`, `docs/api.md`, `docs/compatibility.md`, and `docs/architecture.md`. Godoc on every exported identifier is required; `TestExportedDocs` fails the build otherwise.

Do not add files under `docs/compat/`. That directory is a separate terminal-quirks workstream. Workarounds from it should show up later as data or branches inside `internal/caps` and `internal/input`, with a test that names the quirk.

## Design notes

- Keep `CGO_ENABLED=0`. Do not import `C` or add a dependency that does.
- Dependencies beyond `golang.org/x/sys` and `golang.org/x/term` need a reason. Prefer the standard library.
- Diff output is part of the contract. If you change cursor motion or SGR, update the golden strings in `internal/cell/diff_test.go` and say why in the commit.
- Column width comes from `github.com/rivo/uniseg` (Unicode 15.0.0). Do not call C `wcwidth`. Property tests live in `internal/width`.
- `Close` must stay idempotent and must keep restoring the terminal on panic and on SIGINT/SIGTERM. Add a test if you change that path.
- One `Screen` per process.

## Real-terminal matrix

`docs/compat/` is the literature review. Do not add files there. `docs/compatibility.md` is the user-facing summary of what the code actually does.

The research notes describe three layers. This is the plan, and how much of it exists:

1. **Encoder fixtures.** In CI today. `internal/profile` checks enter, exit, color syntax, and that mouse modes are absent until a test turns them on. There is no SGR 10, SI, or `ESC ( B` on that path.
2. **A strict reader for our own output.** Not built as a separate VT checker. The diff tests and the plane well-formed checks cover the sequences we generate, including wide cells and the last-column pending wrap (the cursor is treated as unknown after that write). They do not prove an emulator agrees.
3. **Recorded probes, then optional live jobs.** Not in CI. A future `daifuku-probe` would send DA1/DA2/DA3, XTVERSION, XTGETTCAP, and a cursor-position check for a space, a CJK ideograph, an emoji, and a ZWJ sequence, with a deadline, and check the text report into the research notes. Live jobs (tmux and screen in a pty, xterm under Xvfb, the others only when a runner has them) stay optional. Do not wait on DA1 with no deadline. Do not enable 1003 in CI. Screenshot diffs of a full TUI are not the plan.

Until a probe is checked in, treat the matrix as literature. `examples/demo` is the manual harness: it shows the detected profile and logs keys, mouse, paste, focus, and resize.

## Changelog

`CHANGELOG.md` is a running log. The format is [Keep a Changelog](https://keepachangelog.com/en/1.1.0/): an `## [Unreleased]` section at the top, a dated heading for every tagged version newest first, Added/Changed/Deprecated/Removed/Fixed/Security groups as applicable, and compare links at the bottom.

Every pull request that changes user-visible behavior, the public API, or notable project docs adds a bullet under Unreleased. Keep the existing file and keep older version sections.

A release moves those Unreleased entries under a new `## [vX.Y.Z] - YYYY-MM-DD` heading, leaves Unreleased in place for the next cycle, and updates the compare links. GitHub release notes can copy that version section. `CHANGELOG.md` remains the running log.

No workflow or script currently writes `CHANGELOG.md`. If one is added later, it keeps the running log and every earlier version.

## Commit and review

Prefer a short subject line and a body that says what changed for a caller. The PR description should name API and behavior changes, not only the files touched.
