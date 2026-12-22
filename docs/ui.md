# UI primitives

Package `github.com/IMetZach/daifuku/ui` holds shared terminal widgets a program can compose: a titled panel, a full-width bar, a progress bar, a checklist, a button bar, and a modal overlay. The core module does not import this package.

These primitives are independent of the notcurses-style set in [Widgets](widgets.md). Styles default to terminal attributes and the ANSI palette. Pass your own `Style` values for a theme. Mouse handling is opt-in: `Offer` ignores `MouseEvent` unless the screen was opened with `WithMouse`.

## Panel

`Panel` draws a single-line box, or no box when `Border` is `BorderNone`. An optional title sits on the top edge. Focused and unfocused borders and titles use different styles. `InnerRect` is the content rectangle so a child plane does not overwrite the frame.

## Bar

`Bar` fills one row. `Left`, `Middle`, and `Right` are status segments. `Items` are interactive labels with an active highlight. Left and Right move, Enter or Space chooses, and a click does the same when mouse tracking is on. Use one bar for a top menu and another for a bottom status line.

## ProgressBar

`Set` takes a fraction from 0 to 1. `SetCount` takes current and total. `ShowPercent` and `Status` label the bar. `SetIndeterminate` draws a moving block whose position comes from `SetTick`.

## CheckList

Rows are `[x]` or `[ ]`. Up, Down, `j`, `k`, Page Up, Page Down, Home, and End move. Space and Enter toggle. `a` toggles every item. `n` clears every item. The focused cursor row is reverse. A click toggles and the wheel scrolls when mouse tracking is on.

## ButtonBar

Buttons sit in a horizontal row. Tab, Shift-Tab, Left, and Right move. Enter and Space activate. A click focuses and activates when mouse tracking is on.

## Modal

`Modal` owns one child plane on a `Screen`. `Show` mounts it centered, or at the origin set by `Place`. `Hide` closes the plane. `Resize` remounts a visible overlay for the current screen size and closes the previous plane first. `Draw` paints a titled panel and never calls `NewPlane`.

```go
modal, err := ui.NewModal(scr, ui.ModalOptions{Title: "Confirm", Width: 36, Height: 8})
modal.Show()
modal.Draw()
// after a ResizeEvent:
modal.Resize()
modal.Hide()
```

`go run ./examples/ui` shows the set. Tab cycles focus. `m` opens the modal. `q` quits.
