# Compatibility

This is the user-facing summary of how daifuku treats terminals. The research notes, the matrix, and the source citations live in [docs/compat/](compat/recommendations.md). Those files are a literature review, not a log of emulators this repository ran. Where a cell there says unverified or disputed, the library picks the conservative behavior described below and does not guess.

## Which terminal you get

`Open` chooses a profile in this order:

1. `WithProfile` or `DAIFUKU_PROFILE` (`kitty`, `alacritty`, `wezterm`, `iterm2`, `vte`, `konsole`, `foot`, `xterm`, `xterm-direct`, `windows-terminal`, `tmux`, `screen`, `linux`, `apple-terminal`, `mintty`, `unknown`).
2. `NO_COLOR`, any value including empty, forces monochrome. It does not disable the alternate screen, paste, or mouse.
3. A multiplexer wins over the outer emulator. `TMUX`, `TMUX_PANE`, `STY`, or a `TERM` of `tmux*` / `screen*` selects tmux or screen even when `TERM_PROGRAM` says something else.
4. `TERM_PROGRAM` (`Apple_Terminal`, `iTerm.app`, `WezTerm`, `mintty`) and `WT_SESSION`.
5. `TERM`. `xterm-256color` is 256 colors, not proof of truecolor. `COLORTERM=truecolor` upgrades only the unknown row, and only to semicolon RGB.

`Screen.Info` is the row that won. `Info.Graphics` is the pixel protocol, chosen by `WithGraphics`, then the graphics queries in that same budget (Kitty `a=q`, a placeholder feature query, XTSMGRAPHICS, CSI 16 t, and DA1 feature 4), then the profile. Details, tmux passthrough, and the text fallbacks are in [Graphics](graphics.md).

Identity queries (XTVERSION, XTGETTCAP, DA1, DA2, DA3) and a DECRQM for mode 2027 run only when the row allows them, in one write, with an 80ms budget (`WithQueryTimeout`). Screen, tmux, the Linux console, and Apple Terminal are not queried. Silence never downgrades a row. A late reply is ignored. A mode-2027 reply of set or permanently set turns grapheme clustering on. Reset, permanently reset, "not recognized", and silence leave the profile default.

## Color

Every SGR sequence starts with `CSI 0 m`. The library does not emit the terminfo `sgr0` string, SGR 10, SI, or `ESC ( B`. Bold is not turned off with SGR 21. SGR 21 is sent only as double underline, and only on profiles that use the ECMA-48 meaning.

RGB is emitted in the profile's syntax: semicolon `38;2;R;G;B`, colon with an empty color-space field `38:2::R:G:B`, or kitty's `38:2:R:G:B`. If the terminal is not truecolor, RGB is quantized down. Indexes 0–7 use the classic SGR numbers, 8–15 use the bright range when the profile has a bright background, and 16–255 use `38;5`.

The Linux console does not get a bright background. Underline and dim on that console are dropped when the cell also has an explicit color, because those attributes are simulated with color there. GNU screen does not get italics.

`bce` (background-color erase) is trusted only for profiles that list it. Everyone else gets spaces instead of `EL`, so an erase cannot ignore the cell background. Kitty's "nudge the default background by one" trick is not implemented. It needs the user's background color, which is not queried.

## Mouse, paste, and focus

Mouse reporting is off until `WithMouse`. `MouseButtons` enables 1002 and 1006. `MouseAny` enables 1003 and 1006. Modes 9, 1001, 1005, and 1015 are never turned on. Pixel encoding (1016) is not enabled.

The Linux console and GNU screen do not support SGR mouse. `WithMouse` does not turn it on there. tmux can. Shutdown sends the matching disable sequences when tracking was enabled, so the next process does not inherit it.

Bracketed paste and focus follow the profile. A paste that never closes is delivered when the escape timer fires (50ms of silence), so a missing terminator cannot stall the read loop.

GNU screen does not get bracketed paste. Screen 4.09.01 accepts `CSI ? 2004 h` and still delivers a paste as ordinary text, so the screen profile leaves the mode off. `Info.BracketedPaste` is false there, and a paste is not reported as a `PasteEvent`. The parser still understands the brackets if some other terminal sends them.

## Unicode

Column width is Unicode 15.0.0. Ambiguous East Asian width is 1. This is not C `wcwidth`.

Grapheme clustering is per profile. When it is on, a ZWJ sequence and a variation selector stay on one cell (a family emoji is 2 columns). When it is off, each code point is measured on its own, and a zero-width scalar does not add a column, so the same family is 6 columns. That is where a terminal that does not cluster leaves the cursor. Combining marks stay width 0 either way, so `e` plus U+0301 is still 1 column.

WezTerm, foot, and tmux cluster by default. Screen, xterm, kitty, alacritty, and conhost do not, unless a mode-2027 query says the mode is set. The other rows start off and can be turned on by that same reply. tmux is not queried; its default is the measured one (clusters, width 2). `WithGraphemeClustering` overrides the profile and the query. `Screen.StringWidth` is the width `SetString` will use. Package `StringWidth` stays the clustered count.

A wide glyph is never split across a plane edge. If something covers part of it, the leftover column is a space.

## Windows

Windows 10 or newer uses the console host's virtual-terminal mode. `Open` saves console modes and code pages, enables `ENABLE_VIRTUAL_TERMINAL_PROCESSING` and `ENABLE_VIRTUAL_TERMINAL_INPUT`, turns off line input, echo, and processed input, and sets the input and output code pages to UTF-8 (65001). The same escape sequences as on Unix draw the screen, including the alternate screen. Restore runs on `Close`, on panic, and from `SetConsoleCtrlHandler` for Ctrl-Break, console close, logoff, and shutdown. A typed Ctrl-C is a key, because processed input is off. Ctrl-C delivered as a control event still restores the console.

`WT_SESSION` selects the Windows Terminal row: direct color in the colon-empty form, no `bce`, synchronized output, no focus events. Without `WT_SESSION`, a generic `TERM` (`xterm-256color` and the other plain xterm names, or an empty `TERM`) selects `conhost`. That row uses the same color syntax and does not advertise `bce` or synchronized output. ConPTY answers DA1 itself; the probe may see that reply inside its deadline and does not treat it as the terminal's name. `TERM_PROGRAM=mintty` stays the mintty row.

If virtual-terminal input is unavailable, key and mouse records are translated into the sequences the parser already accepts. Mouse records are translated only when the program passed `WithMouse`. Resize comes from polling the visible console window.

`Open` returns `ErrNoVirtualTerminal` when the console output handle exists and refuses virtual-terminal processing. There is no second renderer for legacy consoles: the diff is escape sequences, and showing those bytes as text is worse than a clear error. Windows 10 version 1511 is when that processing shipped. Piped output is not a console, so it does not raise this error.

## Graphics

Pictures use Kitty graphics, Sixel, or iTerm2 OSC 1337. The choice and the wire format are in [Graphics](graphics.md). The literature is in [docs/compat/matrix.md](compat/matrix.md).

Silent defaults: kitty and WezTerm use Kitty; iTerm2 uses OSC 1337; foot, Konsole, and mintty use Sixel; everyone else uses text until a query says otherwise. `WithGraphics` wins over the query and the profile, the same way `WithGraphemeClustering` wins over the width probe.

tmux wraps Kitty and OSC 1337 for `allow-passthrough` and uses Unicode placeholders for Kitty, so a pane redraw keeps the picture. Sixel is left for tmux's own Sixel forwarding (3.3+). GNU screen is not wrapped and stays on text unless `WithGraphics` forces a protocol. Cell size comes from `TIOCGWINSZ` or CSI 16 t. Unknown cells are treated as 8×16 for scaling.

## Known limitations

- One `Screen` per process. Signal handlers and the console control handler are process-wide.
- Consoles older than Windows 10 version 1511 cannot run the renderer (`ErrNoVirtualTerminal`).
- No widget toolkit, line wrapping, or scrolling region.
- Kitty keyboard flags, event types, and report-all-keys are not negotiated. The `CSI u` form is decoded when a terminal sends it.
- No cursor-position probe in the library itself. The matrix in `docs/compat/` is still a literature review. Two cells were changed from a live run: GNU screen does not bracket pastes, and ZWJ width follows the clustering mode above.
- Synchronized output (mode 2026) wraps a frame only for profiles that list it.
- The hardware cursor is hidden until `SetCursor`. The diff's own cursor and the parked cursor are the same cell after a flush that shows it.
- GNU screen does not get a graphics passthrough. A `WithGraphics` override on that row is sent raw and is not reliable.
- Kitty animation frames (`a=f`) are not sent. An animation is a series of still images the application steps.
- No bundled video decoder. `examples/graphics` can shell out to ffmpeg when that binary is on `PATH`.

## Trying it on a real terminal

`examples/demo` prints the detected profile and whether mouse, paste, focus, bce, and synchronized output are on. That panel is the manual check. `DAIFUKU_PROFILE=linux go run ./examples/demo` shows the conservative row without a Linux console. A real check still means running the demo in the emulator you care about. The contributing guide describes the three-layer plan for making that systematic.
