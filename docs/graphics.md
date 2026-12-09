# Graphics

daifuku can place a picture with the Kitty graphics protocol, DEC Sixel, or iTerm2 inline images (OSC 1337, which WezTerm also accepts). When none of those is available, `widgets.Visual` and the plot pixel blitter draw with text.

The encoders live in `internal/gfx`. Programs use `WithGraphics`, `Info`, `Plane.PutImage`, and the `widgets` package. The core does not import the widgets, and it does not link ffmpeg or any other decoder.

## Choosing a protocol

`Open` decides in this order:

1. `WithGraphics`. `GraphicsNone` forces text. `GraphicsKitty`, `GraphicsSixel`, and `GraphicsITerm2` force that protocol. `GraphicsAuto`, and omitting the option, does not.
2. A query, when the profile allows queries and `WithQueryTimeout` is not zero. The same 80ms budget as the identity probe covers a Kitty support query (`a=q`), a placeholder feature query (`e=T,U=1`), XTSMGRAPHICS for Sixel registers and geometry, and CSI 16 t for the cell size. DA1 is already in that probe. Feature 4, not the service class, means Sixel. `CSI ? 64 ; … c` is not Sixel.
3. The profile, if the query was silent. Silence never turns a protocol off.

| Profile | Silent protocol |
| --- | --- |
| kitty, wezterm | Kitty |
| iterm2 | OSC 1337 |
| foot, konsole, mintty | Sixel |
| xterm, alacritty, vte, windows-terminal, conhost, apple-terminal, linux, tmux, screen, unknown, headless | none |

A Kitty OK upgrades any queried row to Kitty, including one whose silent choice was Sixel or OSC 1337. Sixel evidence upgrades only a row that was none, so an iTerm2 that also answers Sixel stays on OSC 1337 until a Kitty OK arrives. The per-terminal literature is in [docs/compat/matrix.md](compat/matrix.md).

`Info.Graphics` is the protocol `Flush` will use. It is never `GraphicsAuto`.

## What gets sent

`Plane.PutImage` copies an RGBA buffer and remembers a cell rectangle on that plane. `Flush` composites the text first, then writes the pictures that changed.

Kitty, outside tmux:

- `a=t` transmits 8-bit RGBA (`f=32`) in base64 chunks of 4096 characters. `q=2` asks the terminal not to reply.
- `a=p` places it at the cursor in `c` columns and `r` rows, with `C=1` so the cursor does not move, and `z` for stacking. Negative `z` is under the text.
- `a=d,d=I` deletes one image and frees it. `Close` sends `a=d,d=A` if any Kitty image was transmitted, before leaving the alternate screen.

Kitty inside tmux uses Unicode placeholders instead of a cursor placement. The image is transmitted quietly, a virtual placement is created with `U=1`, and each cell of the rectangle is U+10EEEE plus the row and column diacritics from the protocol. The image id is the cell's foreground color (red is the high byte, blue is the low byte) and is emitted as truecolor even on the 8-color tmux row, because quantizing it would point the cell at a different picture. The placeholder is stored as one column. The Unicode width tables call U+10EEEE two columns; Kitty draws it as one.

Every Kitty sequence inside tmux is wrapped:

```
ESC P tmux; <sequence with ESC doubled> ESC \
```

That requires `set -g allow-passthrough on` (tmux 3.3a or later) and a truecolor outer terminal. A probe that gets no answer leaves graphics off, which is what a tmux without passthrough does. tmux 3.4 drops a passthrough DCS that arrives in the same read as the enter sequences, so the query is written on its own after a short pause. Sixel is not wrapped: tmux 3.3 forwards a Sixel DCS itself, and a wrapper would hide it. OSC 1337 is wrapped.

GNU screen is not probed and not wrapped. Graphics stay off unless `WithGraphics` names a protocol, and that override is sent raw. Screen does not reliably deliver these sequences.

Sixel is quantized in pure Go to at most 256 colors, or fewer when XTSMGRAPHICS reports a smaller register count. Alpha below 128 is left transparent. A band ends with `-` and no `$` in front of it; foot keeps only the last band when the carriage return and the next-band command are adjacent. The cursor address and the DCS are separate writes. Foot draws the picture a few pixels wide when they arrive in the same read. There is no delete command. Moving or removing a Sixel or iTerm2 image clears the screen once and redraws, so the old pixels do not stay behind. A change at the same cell rectangle is painted over the old picture.

iTerm2 is a PNG inside `OSC 1337 ; File = inline=1 ; width=<cells> ; height=<cells> ; preserveAspectRatio=0`. The widget has already scaled the bitmap, so the terminal is asked not to preserve aspect again.

`Info.CellWidthPx` and `CellHeightPx` are one cell in pixels. They come from `TIOCGWINSZ` when the terminal fills in the pixel fields, otherwise from CSI 16 t. Both zero means unknown. `CellPixels` then returns 8 and 16 and `known == false`.

## Widgets

`widgets.Visual` loads a picture onto a plane.

```go
frames, err := widgets.Decode(f) // PNG, JPEG, GIF, WebP, BMP, TIFF
vis, err := widgets.NewVisualFrames(plane, frames, widgets.VisualOptions{
    Scale: widgets.ScaleFit,
})
vis.Draw()
scr.Flush()
vis.Step() // the application owns the clock; Delay is only a hint
```

`Decode` uses the standard library for PNG, JPEG, and GIF, and `golang.org/x/image` (BSD) for WebP, BMP, and TIFF. GIF frames are composited, including disposal. `NewVisualStream` takes a `FrameSource` whose `Next` returns one `image.Image`. That is the video interface. The module does not decode video and does not link ffmpeg. `examples/graphics` can shell out to an ffmpeg binary when one is on `PATH`; without it, the example plays a generated animation.

Scale modes:

| Mode | Result |
| --- | --- |
| `ScaleNone` | One image pixel per terminal pixel, clipped, padded to whole cells. |
| `ScaleFit` | Fit inside the plane, keep aspect, transparent bars. |
| `ScaleStretch` | Fill the plane. |
| `ScaleCells` | Largest whole-cell rectangle that keeps the aspect, centered. |

The text fallbacks are the same glyphs the plots use:

| Blitter | Cells |
| --- | --- |
| half | upper and lower halves, two colors |
| quadrant | 2×2, two colors |
| sextant | 2×3, two colors |
| braille | 2×4 |

The zero `VisualOptions.Blitter` is half blocks. Eighths encode a bar, not a picture. `BlitterPixel` on a visual uses sextants when the screen has no protocol.

`Plot` and `IntPlot` grow `BlitterSextant` and `BlitterPixel`. The pixel blitter uploads one RGBA picture in the plot style. With no protocol it draws sextants. A line on either of those blitters is a line; eighths are still bars, because an eighth cannot sit in the middle of a cell.

`go run ./examples/graphics` prints the detected protocol and draws the generated frames. `n` or space steps. `q` quits.

## What is not included

- No ffmpeg, no other video codec, and no cgo.
- No Kitty animation protocol (`a=f`). A GIF is a sequence of still placements the application steps.
- No graphics inside GNU screen.
- Pixel mouse (1016) is unchanged and still off.
