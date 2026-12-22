# API overview

The public API is the module root, `github.com/IMetZach/daifuku`. Godoc on each exported name is the detailed reference (`go doc github.com/IMetZach/daifuku`). This page is the map. A test fails the build when a new export has no doc comment.

Programs should not import `internal/`.

Widgets are not part of this package. They live in [`github.com/IMetZach/daifuku/widgets`](widgets.md), which the core does not import. That split is the same one ncurses uses for libpanel, libmenu, and libform, and the same one notcurses uses between notcurses-core and its widgets. The list, the keyboard and mouse rules, and what was left out are in [Widgets](widgets.md).

Shared chrome primitives — panel, bar, progress, checklist, buttons, modal, layout, viewport, text input, select, toggle, form, and table — live in [`github.com/IMetZach/daifuku/ui`](ui.md). The core does not import that package either.

## Screen

`Open(opts ...Option) (*Screen, error)` takes the terminal. Useful options:

| Option | Effect |
| --- | --- |
| `WithMouse(MouseButtons)` | Press, release, and drag. Off unless you pass this. |
| `WithMouse(MouseAny)` | Also motion with no button. |
| `WithMouse(MouseOff)` | Same as omitting `WithMouse`. |
| `WithProfile(name)` | Force a capability row. Unknown names are ignored. |
| `WithGraphics(p)` | Force Kitty, Sixel, iTerm2, or text. `GraphicsAuto` queries, then uses the profile. |
| `WithQueryTimeout(d)` | Cap identity queries. Zero disables them. |
| `WithSize(w, h)` | Skip the size probe. A later resize still applies on a real terminal. |
| `WithInput`, `WithOutput` | Replace stdin and stdout. Input must be an `*os.File`. |
| `WithoutTTY` | Skip raw mode and signals. Tests use this. |
| `WithTick(d)` | Deliver `TickEvent` every `d`. Off unless you pass this. |

`Close` is idempotent and safe on a nil `Screen`. `Flush` returns `ErrClosed` after `Close` or after a signal has restored the terminal. `ErrNotATerminal` and `ErrUnsupportedOS` come from `Open`.

`Size` is the grid in cells. `Terminal` is the profile name and color count. `Info` is the rest of the row: paste, focus, synchronized output, bce, italics, underline styles, and whether mouse tracking is actually on. `ColorDirect` (`1 << 24`) is the truecolor sentinel.

`Events` is the stream. The channel closes after the input loop, the signal watcher, and the optional tick loop have all stopped. Do not close it yourself. An idle application does not wake unless it passed `WithTick`.

`SetCursor` and `HideCursor` control the hardware cursor. `Open` hides it.

## Drawing

`SetCell`, `SetString`, and `Clear` target the root plane. `Screen.StringWidth` is the column count `SetString` uses on that screen (Unicode 15.0.0, ambiguous width 1, grapheme clusters or per code point according to the profile). Package `StringWidth` is the clustered count. `Columns` takes the mode explicitly. `WithGraphemeClustering` overrides the profile.

`Style` is the zero value for "terminal default". Chain `WithAttr`, `WithFG`, `WithBG`, and `WithUnderline`. Attributes are `Bold`, `Dim`, `Italic`, `Underline`, `Blink`, `Reverse`, and `Strike`. Underline variants are `UnderlineSingle`, `UnderlineDouble`, `UnderlineCurly`, `UnderlineDotted`, and `UnderlineDashed`. The profile may downgrade a variant to a single underline.

`Indexed` and `RGB` build colors. Palette names `Black` through `BrightWhite` are the 0–15 indexes.

## Planes

`Root` is the full-screen opaque plane. `NewPlane(x, y, w, h)` adds a child of the root, in the default pile. `Plane.NewPlane` adds a child clipped to that plane. `NewPile(x, y, w, h)` starts another pile.

| Method | Behavior |
| --- | --- |
| `Move`, `Origin` | Position relative to the parent. The root ignores `Move`. |
| `Resize`, `Size` | Grid size. The top-left content is kept. A wide glyph that no longer fits becomes one space. |
| `SetZ`, `Z`, `Raise`, `Lower` | Stacking among non-root planes. Higher Z paints later. The root stays at the bottom. |
| `SetBase`, `SetPassthrough`, `Passthrough` | Undrawn cells are either an opaque style or a window onto the planes below. New planes pass through. |
| `Fill`, `Clear`, `Erase` | Cover with a style, return to the base, or punch a transparent hole. |
| `SetCell`, `SetString` | Draw in local coordinates. |
| `Parent`, `Close` | The clip parent, and removing a plane and its children. |
| `Cell` | Read one local column back as a `CellView` (text, style, width, drawn, hole). |
| `Snapshot`, `Restore` | Copy the grid, then put it back. Restore resizes to the snapshot. |
| `Fade`, `FadeOut`, `FadeIn` | Blend colors toward black or back. Glyphs stay. `t` is 0–1. |

`Flush` flattens the stack, then diffs. Wide graphemes that would be torn by a higher plane or a clip edge are repaired before any bytes are written.

## Piles

A pile is an independent stack. Planes created with `Screen.NewPlane` stay in the default pile. `NewPile` returns a `Pile` with `NewPlane`, `Move`, `Resize`, `Raise`, `Lower`, `Close`, and `Planes`. The compositor paints piles in pile order. A higher pile covers a lower one wherever it has an opaque cell. Raise and Lower on a plane stay inside that plane's pile. Existing programs that never call `NewPile` keep the old stacking.

## Palettes and fades

`Palette` is `[256]Color`. `DefaultPalette` is the xterm table as RGB. `Blend(a, b, t)` mixes two colors. Plane fades resolve indexed and default colors through that palette and write RGB. There is no ffmpeg and no video path.

## Events

Every value on `Events` implements `Event`.

| Type | When |
| --- | --- |
| `KeyEvent` | A decoded key. `Key.Code`, `Key.Rune`, `Key.Mod`. `Key.String` is a readable name. `Key.IsCtrl` matches a control letter. |
| `ResizeEvent` | The grid already has `Width` and `Height`. |
| `SignalEvent` | `SIGINT` or `SIGTERM`. The terminal is already restored. |
| `MouseEvent` | SGR 1006. `X`, `Y`, `Button`, `Action`, `Mod`. Absent until `WithMouse`. |
| `PasteEvent` | The text between bracketed-paste markers. |
| `FocusEvent` | `Focused` for `CSI I` / `CSI O`. |
| `TickEvent` | A `WithTick` pulse. Absent unless the program asked. |

`MouseAction` is `MousePress`, `MouseRelease`, `MouseDrag`, `MouseMove`, or `MouseWheel`. `MouseButton` includes `ButtonLeft`, `ButtonMiddle`, `ButtonRight`, `ButtonNone`, and the four wheel directions.

`ModShift`, `ModAlt`, and `ModCtrl` are the modifier bits. Key codes run from `KeyRune` and `KeyEnter` through the arrows, editing keys, and `KeyF1`–`KeyF12`.

## Graphics

`WithGraphics` overrides detection the way `WithGraphemeClustering` overrides width. `Info.Graphics` is the resolved protocol. `CellPixels` is the cell size in pixels, or 8×16 when the terminal did not report one.

`Plane.PutImage` copies an RGBA buffer and a cell rectangle. `Flush` transmits it after the text diff. `DeleteImage` drops one picture; `DeleteImages` drops them all. `Close` deletes Kitty images it transmitted. The wire format, tmux placeholders, and Sixel quantization are in [Graphics](graphics.md). Widgets that draw pictures (`Visual`, pixel plots) call `PutImage` themselves.

## What is not in the API

There is no text layout in the core beyond one row. Multi-line editing is `widgets.Reader`. Pixel mouse (1016) and the full Kitty keyboard protocol are not enabled. Planes are one cell grid each; they are not a retained scene graph beyond z-order, pile order, and the parent clip. There is no ffmpeg and no video fade. On Windows, `Open` returns `ErrNoVirtualTerminal` when the console cannot enable virtual-terminal processing.
