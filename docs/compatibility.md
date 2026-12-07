# Compatibility

This is the user-facing summary of how daifuku treats terminals. The research notes, the matrix, and the source citations live in [docs/compat/](compat/recommendations.md). Those files are a literature review, not a log of emulators this repository ran. Where a cell there says unverified or disputed, the library picks the conservative behavior described below and does not guess.

## Which terminal you get

`Open` chooses a profile in this order:

1. `WithProfile` or `DAIFUKU_PROFILE` (`kitty`, `alacritty`, `wezterm`, `iterm2`, `vte`, `konsole`, `foot`, `xterm`, `xterm-direct`, `windows-terminal`, `tmux`, `screen`, `linux`, `apple-terminal`, `mintty`, `unknown`).
2. `NO_COLOR`, any value including empty, forces monochrome. It does not disable the alternate screen, paste, or mouse.
3. A multiplexer wins over the outer emulator. `TMUX`, `TMUX_PANE`, `STY`, or a `TERM` of `tmux*` / `screen*` selects tmux or screen even when `TERM_PROGRAM` says something else.
4. `TERM_PROGRAM` (`Apple_Terminal`, `iTerm.app`, `WezTerm`, `mintty`) and `WT_SESSION`.
5. `TERM`. `xterm-256color` is 256 colors, not proof of truecolor. `COLORTERM=truecolor` upgrades only the unknown row, and only to semicolon RGB.

`Screen.Info` is the row that won.

Identity queries (XTVERSION, XTGETTCAP, DA1, DA2, DA3) run only when the row allows them, with an 80ms budget (`WithQueryTimeout`). Screen, tmux, the Linux console, and Apple Terminal are not queried. Silence never downgrades a row. A late reply is ignored.

## Color

Every SGR sequence starts with `CSI 0 m`. The library does not emit the terminfo `sgr0` string, SGR 10, SI, or `ESC ( B`. Bold is not turned off with SGR 21. SGR 21 is sent only as double underline, and only on profiles that use the ECMA-48 meaning.

RGB is emitted in the profile's syntax: semicolon `38;2;R;G;B`, colon with an empty color-space field `38:2::R:G:B`, or kitty's `38:2:R:G:B`. If the terminal is not truecolor, RGB is quantized down. Indexes 0–7 use the classic SGR numbers, 8–15 use the bright range when the profile has a bright background, and 16–255 use `38;5`.

The Linux console does not get a bright background. Underline and dim on that console are dropped when the cell also has an explicit color, because those attributes are simulated with color there. GNU screen does not get italics.

`bce` (background-color erase) is trusted only for profiles that list it. Everyone else gets spaces instead of `EL`, so an erase cannot ignore the cell background. Kitty's "nudge the default background by one" trick is not implemented. It needs the user's background color, which is not queried.

## Mouse, paste, and focus

Mouse reporting is off until `WithMouse`. `MouseButtons` enables 1002 and 1006. `MouseAny` enables 1003 and 1006. Modes 9, 1001, 1005, and 1015 are never turned on. Pixel encoding (1016) is not enabled.

The Linux console and GNU screen do not support SGR mouse. `WithMouse` does not turn it on there. tmux can. Shutdown sends the matching disable sequences when tracking was enabled, so the next process does not inherit it.

Bracketed paste and focus follow the profile. A paste that never closes is delivered when the escape timer fires (50ms of silence), so a missing terminator cannot stall the read loop.

## Unicode

Column width is Unicode 15.0.0 grapheme clusters. Ambiguous East Asian width is 1. Emoji, ZWJ sequences, and variation selectors stay on one cell. This is not C `wcwidth`, and emulators disagree with each other. There is no per-terminal width override yet.

A wide glyph is never split across a plane edge. If something covers part of it, the leftover column is a space.

## Known limitations

- One `Screen` per process. Signal handlers are process-wide.
- No Windows console backend. `Open` returns `ErrUnsupportedOS`.
- No widget toolkit, line wrapping, or scrolling region.
- Kitty keyboard flags, event types, and report-all-keys are not negotiated. The `CSI u` form is decoded when a terminal sends it.
- No cursor-position probe, and no recorded emulator logs in this repository yet. The matrix in `docs/compat/` stays marked as literature until those probes exist.
- Synchronized output (mode 2026) wraps a frame only for profiles that list it.
- The hardware cursor is hidden until `SetCursor`. The diff's own cursor and the parked cursor are the same cell after a flush that shows it.

## Trying it on a real terminal

`examples/demo` prints the detected profile and whether mouse, paste, focus, bce, and synchronized output are on. That panel is the manual check. `DAIFUKU_PROFILE=linux go run ./examples/demo` shows the conservative row without a Linux console. A real check still means running the demo in the emulator you care about. The contributing guide describes the three-layer plan for making that systematic.
