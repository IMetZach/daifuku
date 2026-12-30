# UI primitives

Package `github.com/IMetZach/daifuku/ui` holds shared terminal widgets a program can compose: a titled panel, a full-width bar, a progress bar, a checklist, a button bar, a modal overlay, rectangle layout, a scrolling viewport, form controls, and a table. The core module does not import this package.

These primitives are independent of the notcurses-style set in [Widgets](widgets.md). Styles default to terminal attributes and the ANSI palette. Pass your own `Style` values for a theme. Mouse handling is opt-in: `Offer` ignores `MouseEvent` unless the screen was opened with `WithMouse`. Piles, palette fades, and `WithTick` are core screen features; see [API overview](api.md).

## Panel

`Panel` draws a single-line box, or no box when `Border` is `BorderNone`. An optional title sits on the top edge. Focused and unfocused borders and titles use different styles. `InnerRect` is the content rectangle so a child plane does not overwrite the frame.

## Bar

`Bar` fills one row. `Left`, `Middle`, and `Right` are status segments. `Items` are interactive labels with an active highlight. Left and Right move, Enter or Space chooses, and a click does the same when mouse tracking is on. Use one bar for a top menu and another for a bottom status line.

`Left()`, `Middle()`, `Right()`, `Items()`, `Active()`, and `Chosen()` read the live segments, labels, highlight, and last activated item. `Style()`, `ActiveSt()`, and `Disabled()` return the resolved styles. `Options()` is a snapshot a caller can pass to `NewBar` after a theme change, replacing the style fields and keeping the same text, items, active index, and choice. `HasChosen` is false until an item has been activated; the zero values leave nothing chosen.

## ProgressBar

`Set` takes a fraction from 0 to 1. `SetCount` takes current and total. `ShowPercent` and `Status` label the bar. `SetIndeterminate` draws a moving block whose position comes from `SetTick`. Drive that tick from `TickEvent` after `Open` with `WithTick`; without that option the screen does not emit ticks.

## CheckList

Rows are `[x]` or `[ ]`. Up, Down, `j`, `k`, Page Up, Page Down, Home, and End move. Space and Enter toggle. `a` toggles every item. `n` clears every item. The focused cursor row is reverse. A click toggles and the wheel scrolls when mouse tracking is on.

## ButtonBar

Buttons sit in a horizontal row. Tab, Shift-Tab, Left, and Right move. Enter and Space activate. A click focuses and activates when mouse tracking is on.

## Modal

`Modal` owns an overlay plane on a `Screen` and an inner content plane clipped to the panel's `InnerRect`. `Show` mounts both, centered or at the origin set by `Place`. `Hide` closes both. `Resize` remounts a visible overlay for the current screen size and closes the previous planes first, so `Plane` and `Content` return new handles after a remount. While the overlay stays mounted at the same geometry, `Show` reuses both handles. `Draw` paints a titled panel and never calls `NewPlane`.

`ModalOptions.Panel` takes the same frame and fill styles as `PanelOptions`. A zero `Panel` keeps the default focused box. `SetPanel` replaces those styles on a live overlay. Draw content on `Content()` so it cannot cover the frame. Drawing on `Plane` inside `InnerRect` still works: the content plane is passthrough.

```go
fill := daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue))
border := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan)).WithAttr(daifuku.Bold)
modal, err := ui.NewModal(scr, ui.ModalOptions{
    Title: "Confirm", Width: 36, Height: 8,
    Panel: ui.PanelOptions{Fill: fill, FocusBorder: border},
})
modal.Show()
modal.Draw()
if body := modal.Content(); body != nil {
    body.SetString(0, 0, "Save changes?", daifuku.Style{})
}
// after a ResizeEvent:
modal.Resize()
modal.Hide()
```

`go run ./examples/ui` shows the set. Tab cycles focus. `m` opens the modal. `q` quits.

## Layout

`Split` divides a `Rect` with `Fixed`, `Percent`, and `Flex` tracks. `Min` and `Max` clamp a track. `gap` is the space between neighbors. Horizontal splits left to right; Vertical splits top to bottom. The math never allocates a plane. Integer leftover goes to flex tracks, then to percent tracks that fill the area, and the last track stays inside the rectangle.

`Grid` takes `Rows` and `Cols`. `Gap` applies on an axis whose `RowGap` or `ColGap` is 0. `Cells` returns the track intersections. `Place` returns one rectangle per child, or every cell when `Children` is empty. A child may span tracks and nest another `Grid`.

`NewLayout` creates child planes once. `Sync` (`SyncPlanes`) moves and resizes those planes in place. A collapsed rectangle is clipped outside the parent instead of closing the plane, so a later grow reuses it.

```go
rows := ui.Split(ui.Rect{W: w, H: h}, ui.Vertical, []ui.Constraint{
    ui.Fixed(1), ui.Flex(1), ui.Fixed(1),
}, 0)
layout.Sync(rows)
```

## Viewport

`NewViewport` draws on a plane the caller owns. `SetLines`, `SetSpans`, `AppendLine`, `Append`, and `Write` fill the buffer. `Wrap` breaks long lines. `Follow` pins the view to the newest line until the user scrolls. `MaxLines` drops the oldest lines. `Scrollbars` draws a track when content overflows.

Arrows, `j`/`k`/`h`/`l`, Page Up, Page Down, Home, End, `g`, and `G` scroll. Left, Right, and Shift-Left or Shift-Right pan when wrap is off. The wheel scrolls only when the screen was opened with `WithMouse`. `Resize` re-clamps after the plane changes size. `Draw` clears the plane first.

`go run ./examples/layout` splits a header, sidebar, log, and status line, then reflows those planes on resize.

## TextInput

`NewTextInput` draws one line on a plane the caller owns. `Placeholder` shows while the value is empty. `Mask` draws one rune in place of each character. `MaxLen` of 0 is unlimited. Printable keys and paste insert. Editing keys match `widgets.Reader`: arrows, Home, End, Ctrl-A/E/K/U/W, word motion, Backspace, and Delete. `PassKeys` lists chords that `Offer` leaves unconsumed so a host can handle them; the default still treats Ctrl-K as kill-to-end. The view scrolls horizontally. Enter and Tab are left for the caller. A click places the cursor when mouse tracking is on.

`Value`, `SetValue`, `Validate`, `Focused`, and `SetFocused` read and write the field. A zero `Style` uses the widget default.

## Select

`Select` is an inline cycle picker drawn as `‹ Label: Value ›`. Left moves to the previous value. Right, Space, Enter, and a click move to the next value. `Selected`, `SetSelected`, and `Value` read the choice. Mouse handling stays off unless the screen was opened with `WithMouse`.

## Toggle

`Toggle` is a compact checkbox that reuses the CheckList glyphs `[x]` and `[ ]`. Space, Enter, and a click flip it. `Checked` and `SetChecked` read and write the state.

## Form

`NewForm` takes `FormOptions{Fields, LabelWidth, Styles}`. Each field is a `TextInput`, `Select`, `Toggle`, or a custom `Field`. Validators include `Required`, `Int` and `Float` with inclusive min and max, `Regexp`, `OneOf`, and the combinations `All` and `Any`.

Tab, Shift-Tab, Up, and Down move between fields. **Enter submits the form from any field**, including the last one. Space still cycles a focused Select and toggles a focused Toggle. A failed `Submit` returns `FieldErrors` and draws the message under the field. A successful `Submit` returns the values keyed by field name. `Reset` restores the defaults captured at construction.

`NewForm` creates one child plane per field. `Resize` moves and resizes those planes in place. A collapsed row is clipped outside the parent. `Close` closes the child planes. `Draw` clears the parent first and never calls `NewPlane`.

```go
form, err := ui.NewForm(plane, ui.FormOptions{
    LabelWidth: 10,
    Fields: []ui.FormField{
        {Name: "name", Label: "Name", Text: ui.TextInputOptions{Validate: ui.Required()}},
        {Name: "color", Label: "Color", Kind: ui.FieldSelect, Select: ui.SelectOptions{Values: []string{"red", "blue"}}},
        {Name: "ok", Label: "OK", Kind: ui.FieldToggle, Toggle: ui.ToggleOptions{Checked: true}},
    },
})
form.Draw()
vals, err := form.Submit()
form.Close()
```

`go run ./examples/form` is a small labeled form. Tab moves. Enter submits. Ctrl-R resets. Esc quits.

## Table

`NewTable` draws on a plane the caller owns. `TableOptions` takes `Columns`, `Rows` (`[][]Cell`), `Header`, `Zebra`, `Selection` (`SelectNone`, `SelectRow`, `SelectMulti`), `Sortable`, `Scrollbars`, and the styles `Style`, `HeaderStyle`, `SelectedStyle`, and `ZebraStyle`. A zero `Style` uses the widget default.

A `Cell` is plain text, or text plus a `Style`. A zero cell `Style` uses the table or row style. `SetStringRows` fills unstyled cells. Each `Column` has a `Title`, an optional `Width` (`Fixed`, `Flex`, `Percent`, `Min`, `Max`; a zero `Width` is `Flex(1)`), `Align` (`AlignLeft`, `AlignCenter`, `AlignRight`), and an optional `Less`. A nil `Less` compares `Text`.

The header stays on the first row while the body scrolls. Header click, or `[` / `]` to focus a column and `s` to cycle it, sorts ascending, then descending, then off. Up, Down, `j`, `k`, Page Up, Page Down, Home, End, `g`, and `G` move the cursor. Left, Right, `h`, `l`, and Shift-Left or Shift-Right pan. Space and Enter select in `SelectRow` and toggle in `SelectMulti`. `a` selects every row and `n` clears the selection in `SelectMulti`. The wheel, header click, and body click work only when the screen was opened with `WithMouse`. `Resize` re-clamps after the plane changes size. `Draw` clears the plane first and never calls `NewPlane`.

```go
table, err := ui.NewTable(plane, ui.TableOptions{
    Header:    true,
    Sortable:  true,
    Selection: ui.SelectRow,
    Columns: []ui.Column{
        {Title: "Name", Width: ui.Flex(1)},
        {Title: "Qty", Width: ui.Fixed(5), Align: ui.AlignRight},
    },
    Rows: [][]ui.Cell{
        {{Text: "apple"}, {Text: "10"}},
        {{Text: "pear"}, {Text: "2"}},
    },
})
table.Draw()
```

`go run ./examples/table` is a sortable inventory. `s` cycles sort. Space toggles a row. `q` quits.
