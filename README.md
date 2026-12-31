# daifuku

A pure Go, cgo-free terminal UI library. Daifuku is named after [daifuku mochi](https://en.wikipedia.org/wiki/Daifuku): cute and delicious, small enough to hold in one hand, with more going on inside than the wrapper suggests. The library is the core of ncurses and notcurses — screen management, input, color, mouse, and resize — with ordinary Go types.

## Status

**Phase 4.** Raw mode, the alternate screen, diff updates, keyboard and resize, Unicode width, terminal profiles, color downgrades, and opt-in SGR mouse are implemented. Planes stack, clip, and pass undrawn cells through, then flatten into the same cell diff. Extra piles, palette fades, and opt-in ticks sit on that core. Kitty graphics, Sixel, and iTerm2 inline images are optional on top of that diff; without a protocol, pictures use text blitters. The API can still change.

- [Getting started](docs/getting-started.md)
- [API overview](docs/api.md) (godoc is the detailed reference)
- [Widgets](docs/widgets.md) (menu, selector, reel, tree, tabs, plots, reader, subprocess, pictures, file browser)
- [UI primitives](docs/ui.md) (panel, bar, progress, checklist, buttons, modal, layout, viewport, form, table)
- [Graphics](docs/graphics.md) (Kitty, Sixel, iTerm2, text blitters)
- [Compatibility](docs/compatibility.md)
- [Architecture](docs/architecture.md)
- [Changelog](CHANGELOG.md)

`CGO_ENABLED` stays `0`. The module does not import C.

## Platforms

Linux, macOS, and Windows are the tested targets. Other Unix systems compile the same POSIX path but are not in CI. On Windows 10 or newer, `Open` enables virtual-terminal processing on conhost, Windows Terminal, and ConPTY. A console that cannot do that returns `ErrNoVirtualTerminal` instead of printing escape sequences as text. Details are in [docs/compatibility.md](docs/compatibility.md).

## Getting started

From a clone, in a real terminal:

```bash
go run ./examples/hello
go run ./examples/demo
```

`hello` draws a title, shows the terminal size, updates it on resize, echoes keys, and quits on `q`, `Q`, or Ctrl-C.

`demo` is the tour: a mochi, stacked planes you can move, mouse painting, a Unicode table, and a side panel with the detected profile and a live event log. It calls `WithMouse(MouseButtons)`. `Open` alone does not enable mouse tracking.

`widgets` tours the companion widget set: menu, selectors, reel, tree, tabs, progress bar, plots, reader, a subprocess plane, and a file browser. `[` and `]` change pages. `examples/files` is a standalone directory picker. `Selector.SetItems` replaces a list without dropping a still-present selection, `SelectorOptions.HideBox` draws the list without its own frame, and `FileBrowser.Focus` highlights a named row.

`ui` tours the shared primitives: a titled panel, a menu bar, a status bar, a checklist, a progress bar, buttons, and a modal that remounts on resize. The modal paints a titled panel and exposes an inner content plane. `Bar` getters (`Left`, `Middle`, `Right`, `Items`, `Active`, `Chosen`, `Options`) read back the live state so a caller can rebuild the bar after a theme change.

`layout` splits a header, sidebar, scrolling log, and status line, then reflows those planes on resize.

`form` is a labeled form of text inputs, a cycle picker, and a toggle. Tab moves. Enter submits. Ctrl-R resets.

`table` is a scrolling grid with a sticky header, column sort, and row selection.

`subprocess` runs a child on a plane and shows its pid and exit status. `piles` stacks two independent piles. `fades` blends a plane toward black and back.

`graphics` draws a picture with the detected pixel protocol, or a text blitter when the terminal has none. An image path is decoded in-process. A video path is decoded only when `ffmpeg` is on `PATH`; that binary is not linked.

```bash
go run ./examples/graphics
```

```bash
go run ./examples/widgets
go run ./examples/ui
go run ./examples/layout
go run ./examples/form
go run ./examples/table
go run ./examples/subprocess
go run ./examples/piles
go run ./examples/fades
```

Smaller programs: `examples/keys`, `examples/showcase`, `examples/paint`, `examples/split`, `examples/unicode`, `examples/files`, `examples/ui`, `examples/layout`, `examples/form`, `examples/table`, `examples/subprocess`, `examples/piles`, `examples/fades`.

`DAIFUKU_PROFILE` forces a row from the compatibility table (`kitty`, `xterm`, `tmux`, `linux`, …). `NO_COLOR` set to any value, including empty, drops color and leaves the other capabilities alone. A multiplexer (`TMUX`, `STY`, or a `screen`/`tmux` `TERM`) is matched before the outer emulator. Mouse reporting stays off unless the program passes `WithMouse(MouseButtons)` or `WithMouse(MouseAny)`. The Linux console and GNU screen ignore that request.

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

The public API is this module root: `Open`, `Screen`, styles, keys, and events. Widgets are a separate package, the way ncurses ships libmenu, libform, and libpanel beside libcurses and the way notcurses keeps its widgets off notcurses-core. The rationale and the list are in [docs/widgets.md](docs/widgets.md). Terminal control, capability sequences, the cell engine, input parsing, and Unicode width live in `internal/`.

| Package | Role |
| --- | --- |
| `daifuku` | Screen, planes, events, styles, keys |
| `widgets` | Menu, selectors, reel, tree, tabs, progress bar, plots, reader, pictures, file and subprocess planes. The core does not import this package. |
| `ui` | Shared primitives: titled panel, full-width bar, progress bar, checklist, button bar, a resize-safe modal, rectangle layout, a scrolling viewport, form controls, and a table. The core does not import this package. |
| `internal/term` | Raw mode, window size, timed reads |
| `internal/caps` | xterm/DEC sequences; the seam for terminfo later |
| `internal/cell` | Cell grid and diff |
| `internal/plane` | Z-order, clipping, and the compositor |
| `internal/input` | Keys, SGR mouse, paste, and focus |
| `internal/profile` | Capability table |
| `internal/gfx` | Kitty, Sixel, and iTerm2 bytes. Not imported by programs. |
| `internal/width` | Unicode 15.0.0 column width (grapheme clusters) |

## License

[MIT](LICENSE)
