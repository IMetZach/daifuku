# daifuku

A pure Go, cgo-free terminal UI library. Daifuku is named after [daifuku mochi](https://en.wikipedia.org/wiki/Daifuku): cute and delicious, small enough to hold in one hand, with more going on inside than the wrapper suggests. The library is the core of ncurses and notcurses — screen management, input, color, mouse, and resize — with ordinary Go types.

## Status

**Phase 2, in progress.** Raw mode, the alternate screen, diff-based updates, keyboard and resize events, Unicode column width, and a curated terminal profile table are implemented. Profiles follow `docs/compat`: multiplexers win over the outer emulator, `NO_COLOR` forces monochrome, and identity queries give up after 80ms. The API is still young and may change.

Colors follow the profile: 16, 256, or 24-bit, with semicolon or colon truecolor syntax and a downgrade when the terminal cannot show the requested depth. SGR 1006 mouse is off until the application calls `WithMouse` (`MouseButtons` for press, release, and drag; `MouseAny` to add hover). Bracketed paste and focus events are delivered on the same channel. Planes and layers are phase 3. See [docs/architecture.md](docs/architecture.md).

`CGO_ENABLED` stays `0`. The module does not import C.

## Platforms

Linux and macOS are the tested targets. Other Unix systems compile the same POSIX backend but are not in CI. Windows builds, and `Open` returns an error instead of touching the console. What a Windows backend needs is written up in the architecture doc.

## Quick start

From a clone, in a real terminal:

```bash
go run ./examples/hello
```

The demo draws a title, shows the terminal size, updates that size when you resize the window, echoes each key, and quits on `q`, `Q`, or Ctrl-C.

Use it as a library:

```go
package main

import (
    "fmt"
    "os"

    "github.com/IMetZach/daifuku"
)

func main() {
    scr, err := daifuku.Open()
    if err != nil {
        fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
        os.Exit(1)
    }
    // Close restores the terminal on return and on panic.
    defer scr.Close()

    w, h := scr.Size()
    scr.SetString(0, 0, "hello from daifuku", daifuku.Style{}.WithAttr(daifuku.Bold))
    scr.SetString(0, 1, fmt.Sprintf("size %dx%d", w, h), daifuku.Style{})
    if err := scr.Flush(); err != nil {
        return
    }

    for ev := range scr.Events() {
        if key, ok := ev.(daifuku.KeyEvent); ok && key.Key.Rune == 'q' {
            return
        }
    }
}
```

Coordinates are zero-based, origin at the top left. `Flush` writes only the cells that changed.

## Layout

The public API is this module root: `Open`, `Screen`, styles, keys, and events. Terminal control, capability sequences, the cell engine, input parsing, and Unicode width live in `internal/`.

| Package | Role |
| --- | --- |
| `daifuku` | Screen, events, styles, keys |
| `internal/term` | Raw mode, window size, timed reads |
| `internal/caps` | xterm/DEC sequences; the seam for terminfo later |
| `internal/cell` | Cell grid and diff |
| `internal/input` | Byte stream to key events |
| `internal/width` | Unicode 15.0.0 column width (grapheme clusters) |

## License

[MIT](LICENSE)
