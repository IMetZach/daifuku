# Getting started

Daifuku is a terminal UI library. One `Screen` owns the alternate screen, the input loop, and a stack of planes. You draw cells, call `Flush`, and read `Events`.

```bash
go get github.com/IMetZach/daifuku
```

The module builds with `CGO_ENABLED=0`. Linux, macOS, and Windows 10 or newer are the tested targets. On Windows, `Open` enables virtual-terminal mode and UTF-8 output. A legacy console that cannot do that returns `ErrNoVirtualTerminal`. Windows Terminal is detected from `WT_SESSION`. A generic `TERM` becomes the conhost/ConPTY row only when stdin is a Windows console. Mouse tracking stays opt-in there too.

## Open and draw

```go
scr, err := daifuku.Open()
if err != nil {
    log.Fatal(err)
}
defer scr.Close()

scr.SetString(0, 0, "hello", daifuku.Style{}.WithAttr(daifuku.Bold))
if err := scr.Flush(); err != nil {
    return
}
```

`Open` puts the terminal in raw mode, switches to the alternate screen, and hides the cursor. `Close` restores all of that, including when the calling goroutine panics. Do not call `os.Exit` while a screen is open; it skips the deferred `Close`.

Coordinates are zero-based, origin at the top left. `SetString` does not wrap. It measures text the way that screen's terminal does: grapheme clusters when the profile clusters, each code point otherwise. `Screen.StringWidth` reports that width. Package `StringWidth` is always the clustered count, so a ZWJ family is 2 there and may be 6 on the screen. A run that does not fit on the rest of the row is left out.

`Flush` writes only the cells that changed.

`SetCursor(x, y)` shows the hardware cursor and parks it on the next flush. Until you call it, the cursor stays hidden. `HideCursor` puts it away again.

## Events

```go
for ev := range scr.Events() {
    switch ev := ev.(type) {
    case daifuku.KeyEvent:
        if ev.Key.Rune == 'q' {
            return
        }
    case daifuku.ResizeEvent:
        // The grid is already the new size. Redraw, then Flush.
    case daifuku.SignalEvent:
        return
    case daifuku.TickEvent:
        // Only after Open with WithTick. Idle programs do not get ticks.
    }
}
```

`ResizeEvent` means the buffer was resized. Content that still fits is kept, and the next `Flush` clears the physical screen because the emulator's reflow is not something the diff can trust.

Ctrl-C from the keyboard is a `KeyEvent` (`Key.IsCtrl('c')`), because raw mode does not generate `SIGINT`. A `SIGINT` or `SIGTERM` from outside the process restores the terminal first and then arrives as a `SignalEvent`. After that, `Flush` returns `ErrClosed`.

## Mouse is opt-in

`Open` does not enable mouse tracking. The terminal keeps text selection and copy-paste until the program asks:

```go
scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
```

`MouseButtons` is press, release, and drag (modes 1002 and 1006). `MouseAny` adds motion with no button (1003). Reports are `MouseEvent` values with zero-based cell coordinates. Bracketed paste is a `PasteEvent`. Focus is a `FocusEvent`.

The Linux console and GNU screen cannot do SGR mouse, so `WithMouse` leaves them off. `Info().MouseEnabled` is the actual state. `Info().SGRMouse` is only whether the terminal could do it.

## Planes

`SetCell`, `SetString`, and `Clear` draw on the root plane, which covers the screen and is opaque. Extra planes sit above it:

```go
card := scr.NewPlane(4, 2, 20, 6)
card.SetBase(daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue)))
card.SetString(1, 1, "mochi", daifuku.Style{}.WithAttr(daifuku.Bold))
card.Move(6, 3)
```

A new plane's undrawn cells are transparent, so the layers below show through. `SetBase` makes that background opaque. `Erase` punches a hole even then. `NewPlane` on a plane creates a child clipped to its parent. `Raise`, `Lower`, and `SetZ` change stacking. The root stays underneath.

A wide character that a higher plane or a clip edge would cut in half is drawn as a single-column space in that glyph's style. You never get a continuation cell with no primary.

## Color and profiles

`Style` carries attributes and a foreground and background. Colors are the terminal default, `Indexed(n)` for 0–255, or `RGB(r, g, b)`. `Open` downgrades RGB to the profile: 256, then 16, then 8, then default when `NO_COLOR` is set. `NO_COLOR` does not turn off mouse or the alternate screen.

`DAIFUKU_PROFILE` (or `WithProfile`) forces a row: `kitty`, `xterm`, `tmux`, `linux`, and the other names in the profile table. A multiplexer is detected before the outer emulator.

`Info` reports the row that was selected: name, color depth, paste, focus, synchronized output, and whether mouse tracking is on.

## Examples

| Program | What it shows |
| --- | --- |
| `examples/hello` | Title, size, keys, resize |
| `examples/keys` | The same loop, smaller |
| `examples/showcase` | Color, underline styles, wide text, paste, focus |
| `examples/demo` | The full tour: cursor, planes, mouse, Unicode, a profile panel |
| `examples/paint` | Mouse painting (`WithMouse`) |
| `examples/split` | Two planes that reflow on resize |
| `examples/unicode` | Samples and `Screen.StringWidth` |
| `examples/ui` | Shared primitives: panel, bar, checklist, progress, buttons, modal |

```bash
go run ./examples/demo
```

Run that in a real terminal. `1`–`4` change pages. On the planes page, arrows move the selected card.

## Where to read next

- [API overview](api.md) and the godoc on the `daifuku` package
- [Compatibility](compatibility.md) for what each terminal is trusted to do
- [Architecture](architecture.md) for the diff, the planes, and the restore paths
