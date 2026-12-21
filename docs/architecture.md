# Architecture

Daifuku is a terminal UI foundation. Phase 1 is one vertical slice: take the terminal, draw a grid of cells, read keys, and notice resizes. Later phases add the rest of the ncurses/notcurses surface without replacing this core.

The public API is the module root. Everything else is internal so the root can stay small.

```
program
  |
  v
daifuku.Screen          Open, Close, SetCell, SetString, Flush, Events
  |            |            |
  v            v            v
internal/term  internal/cell  internal/input
raw, size,     grid + diff    bytes -> keys
poll           |              |
               v              v
         internal/width   (no deps)
         column width
               |
               v
         internal/caps
         sequences (xterm/DEC today, terminfo later)
```

`docs/compat/` is reserved for terminal-quirks research (padding, attribute resets, mouse variants, DEC private modes, emulator bugs). This phase does not create files there. When that work lands, the fixes plug into `internal/caps` and the input decoder rather than into application code.

## Public API

`Open` is the only constructor. It returns a `Screen`:

- `SetCell` / `SetString` / `Clear` edit a front buffer. They do not touch the terminal.
- `Flush` diffs the front buffer against the last successful frame and writes the update.
- `Events` is a buffered channel of `KeyEvent`, `ResizeEvent`, and `SignalEvent`.
- `Close` leaves the alternate screen and restores termios. It is idempotent, nil-safe, and is what a `defer` runs on panic.

Options exist for tests: `WithInput`, `WithOutput`, `WithSize`, and `WithoutTTY`. `WithoutTTY` still writes the enter and exit sequences, so a test can assert them, but it does not change termios or install signal handlers.

Input has to be an `*os.File` (stdin, or one end of `os.Pipe`). The read loop uses `poll` so `Close` can return without abandoning a permanently blocked `read`. A generic `io.Reader` cannot be polled.

One `Screen` per process. Signal handlers are process-wide.

Coordinates are zero-based. The origin is the top left. `SetString` writes a single row, skips control characters, and clips at the right edge. It does not wrap.

## Layers

### Terminal control (`internal/term`)

POSIX raw mode goes through `golang.org/x/term`. `MakeRaw` matches `cfmakeraw`: no echo, non-canonical input (`VMIN=1`, `VTIME=0`), no `ISIG`, no output post-processing. Ctrl-C is therefore a byte (`0x03`), which the input layer reports as a key. A real `SIGINT` or `SIGTERM` from outside the process is still caught.

Window size is `TIOCGWINSZ` via `x/term.GetSize`. Reads use `poll` plus `read` so a timeout can separate a lone ESC from the start of a CSI sequence, and so `Close` unblocks within one poll interval (50ms).

`//go:build unix` covers Linux, macOS, and other Unix. CI runs Linux and macOS. `//go:build !unix` (including Windows) returns `ErrUnsupported`.

### Capabilities (`internal/caps`)

Phase 1 speaks one vocabulary, `caps.XTerm()`:

| Action | Sequence | Why |
| --- | --- | --- |
| Alternate screen | `CSI ? 1049 h/l` | DECSET 1049 saves the cursor and switches buffers. This is `smcup`/`rmcup` on current xterm. |
| Cursor hide/show | `CSI ? 25 l/h` | A screen library should not leave a cursor in the last cell it wrote. |
| Clear | `CSI 2 J` plus home | Used on enter and on resize. |
| Reset | `CSI 0 m` | Drops attributes before clear and on exit. |
| Erase to end of line | `CSI K` | Cheaper than writing spaces when a row returns to the default blank. |

Cursor motion (`CUP`, `CUF`, `CUB`, `CUU`, `CUD`) is computed, not stored. A later terminfo parser should fill the same `caps.Set` and fall back to these strings when a capability is absent. Application code and the diff never embed sequences except by calling this package.

### Cell engine (`internal/cell`)

A cell is a rune, an attribute bitmask, a foreground, a background, and a column width. Colors are default, an index (0-255), or 24-bit RGB. The zero `Style` is "terminal default".

`Display` keeps two grids:

- **front** — what the program asked for
- **back** — what the last successful `Flush` put on the glass

`Flush` walks the grid in row-major order and emits bytes only for cells that differ. A space that is already on the screen (the usual case right after a clear) is not rewritten; the cursor jumps over it. The pen (current SGR) and the cursor are remembered across flushes.

Cursor jumps pick the shortest of CUP, a same-row `CUF`/`CUB`, a same-column `CUU`/`CUD`, CR back to column 0, and CR plus a vertical move. Equal lengths keep CUP, which is absolute. SGR is emitted only when the pen changes, and every SGR starts with reset (`0`) so attributes cannot leak.

Two terminal facts shape the diff:

- Writing the last column of a row arms xterm's pending wrap. After that write the cursor is treated as unknown, and the next update is an absolute CUP. CUP also cancels the pending wrap, which is what keeps the bottom-right cell from scrolling the screen.
- A row that has become blank from some column to the right edge is erased with `EL` (`CSI K`) instead of a run of spaces.

If the write fails, the back buffer is left unchanged and the display is marked invalid. The next successful flush clears the physical screen and redraws, so a short write cannot desynchronize the diff forever.

`Resize` keeps the overlapping front-buffer rectangle, throws away the back buffer, and invalidates. The emulator's own reflow is not something we can diff against, so the next flush sends a full clear. `ResizeEvent` is delivered after the grid has changed; the program redraws and calls `Flush`. There is no synthetic resize at startup — call `Size`.

Planes composite into this grid and keep using `Flush`. `Display` is still one plane: the flattened result. `internal/plane` owns z-order, parent clipping, and passthrough. Wide graphemes that a higher plane or a clip edge would tear become a single-column space in the glyph's style.

### Input (`internal/input`)

The parser is a pure function of bytes plus `Flush`. It understands:

- UTF-8
- Enter (`CR`, `LF`, `CR LF`), Tab, Backspace (`BS` and `DEL`)
- C0 controls as Ctrl-letter keys. Ctrl-C is rune `c` with `ModCtrl`.
- CSI and SS3 arrows, Home/End, Insert/Delete, Page Up/Down, F1–F12
- xterm modifyOtherKeys-style parameters (`CSI 1 ; 5 A` is Ctrl-Up)
- Alt as ESC plus a rune
- Shift-Tab (`CSI Z`)
- Kitty's `CSI codepoint ; mod u` form, enough to round-trip a printable key

A lone ESC is not a key until `Flush`. The screen calls `Flush` after 50ms of silence. That is the usual xterm compromise between "ESC is a key" and "ESC starts a sequence". The timeout restarts on every new chunk so a slow but continuous sequence is not cut in half.

SGR mouse (`CSI < … M` / `m`), bracketed paste, and focus (`CSI I` / `CSI O`) are decoded. Mouse tracking stays off until `WithMouse`, so those reports do not arrive unless the application asked. Other private-parameter sequences are consumed and dropped so the parser stays aligned. Legacy mouse (`CSI M` plus three raw bytes) is not decoded.

The full Kitty keyboard protocol (flags, event types, report-all-keys) is not implemented.

### Unicode width (`internal/width`)

Column width follows Unicode 15.0.0 via `github.com/rivo/uniseg`: UAX #29 grapheme clusters, East Asian Width (ambiguous = 1), and emoji presentation. The dependency is pure Go. It is not C `wcwidth`, and `docs/compat/quirks.md` Q-UTF-8-2 notes that emulators disagree with each other anyway. A probe can record those deltas later; the library does not guess per terminal.

`SetString` stores one grapheme per primary cell. Width 2 or more (CJK, emoji, ZWJ sequences, VS16, the two-em dash) fills the following cells with continuations (`Width == 0`). The diff emits the cluster once and advances the cursor by its width. A cluster that does not fit on the rest of the row is clipped. Combining marks do not add a column. `testing/quick` checks that cluster widths sum to the string width.

## Terminal safety

Enter order:

1. Save termios and switch to raw mode, so the enter sequences are not echoed.
2. Write alternate-screen enter, hide cursor, reset SGR, clear, cursor home.
3. Start the input loop and, on a real terminal, the signal loop.

`signal.Notify` runs before `Open` returns.

Exit order, inside a `sync.Once`:

1. Mark the screen closed so later `Flush` calls return `ErrClosed`.
2. Write reset, show cursor, leave the alternate screen, while termios is still raw.
3. Restore termios.

`Close` closes the quit channel, waits for the input and signal loops, then runs that sequence. The input loop closes `Events` only after the signal watcher has stopped, so a `SIGINT`, `SIGTERM`, or `SIGWINCH` that is already being handled cannot send on a closed channel. Paths:

| Cause | What happens |
| --- | --- |
| `Close`, including `defer scr.Close()` during a panic on that goroutine | Full restore. |
| `SIGINT` / `SIGTERM` | Restore runs immediately, then a `SignalEvent` is sent. The program should exit and not draw. A second delivery does not write the exit sequence twice. |
| Panic inside the input or signal goroutine | That goroutine restores, then re-panics. A panic on another goroutine does not run `main`'s defers, which is why the restore is inside the goroutine. |
| `os.Exit` | Defers do not run. Don't. |
| `SIGKILL` | The process cannot restore. The terminal stays in raw mode. |

Ctrl-C from the keyboard is a `KeyEvent`, because raw mode clears `ISIG`. The hello example quits on that key and on `SignalEvent`.

## Dependencies

Direct dependencies:

- `golang.org/x/term` — `MakeRaw`, `Restore`, `IsTerminal`, `GetSize` on Unix. This is the maintained form of the old `syscall` terminal helpers.
- `golang.org/x/sys/unix` — `poll` and, on the test path, pty ioctls.
- `golang.org/x/sys/windows` — console modes, code pages, and waits. A few calls that package does not wrap (ReadConsoleInput, the control handler) go through `NewLazySystemDLL`. No cgo.
- `golang.org/x/image` — WebP, BMP, and TIFF in `widgets` only. BSD-3-Clause. PNG, JPEG, and GIF stay in the standard library. The core does not import it.

Cgo stays off so a program that imports daifuku does not grow a C toolchain requirement.

`internal/gfx` encodes Kitty graphics, Sixel, and iTerm2 OSC 1337, and parses the replies used at startup. It does not write to the terminal. `Flush` appends those bytes after the cell diff. Placeholder cells are ordinary clusters with an exact 24-bit foreground so the image id is not quantized. Sixel quantization is pure Go. There is no ffmpeg and no cgo on this path.

## Windows

`Open` on Windows 10 or newer uses the same `Screen` API. `internal/term` under the `windows` build tag saves the input and output console modes and both code pages, then:

- Output: `ENABLE_VIRTUAL_TERMINAL_PROCESSING`, `ENABLE_PROCESSED_OUTPUT`, `ENABLE_WRAP_AT_EOL_OUTPUT`, and `DISABLE_NEWLINE_AUTO_RETURN` when the console accepts that last flag. `SetConsoleOutputCP(65001)` so the escape-sequence renderer writes UTF-8. The same DEC sequences (1049, SGR, CUP) are what Unix writes.
- Input: drop `ENABLE_LINE_INPUT`, `ENABLE_ECHO_INPUT`, and `ENABLE_PROCESSED_INPUT`. Prefer `ENABLE_VIRTUAL_TERMINAL_INPUT` and read bytes with `ReadFile`, so the existing key, mouse, paste, and focus parser is unchanged. If the console refuses VT input, `ReadConsoleInput` records are translated into those same sequences. Mouse records are translated only after `WithMouse`; otherwise quick-edit stays on and selection stays with the console.
- A typed Ctrl-C is a `KeyEvent`, matching raw mode on Unix. `SetConsoleCtrlHandler` restores the console on Ctrl-Break, close, logoff, and shutdown, and on `CTRL_C_EVENT` when a host still delivers it, then the screen emits `SignalEvent`. `Close` and a panic restore as well. Restore is idempotent.
- Resize is not `SIGWINCH`. A goroutine polls `GetConsoleScreenBufferInfo` for the visible window (not the scrollback) and emits `ResizeEvent`. `WINDOW_BUFFER_SIZE_EVENT` is therefore covered without a second path into the parser.

If the stdout handle is a console and `ENABLE_VIRTUAL_TERMINAL_PROCESSING` cannot be turned on, `Open` returns `ErrNoVirtualTerminal`. That is a hard error rather than a cell-by-cell `WriteConsoleOutput` fallback: the renderer is the escape-sequence diff, and a legacy console would display those bytes as text. Windows 10 version 1511 (2016) is when VT processing shipped; the supported target is Windows 10 or newer, including Windows Terminal, conhost, and ConPTY hosts. Piped stdout is not a console, so its mode is left alone and the error is not raised.

Windows Terminal (`WT_SESSION`) keeps the colon-empty direct-color row, no `bce`, synchronized output, and no focus events. When `Open` sees a Windows console and the table only produced a generic row (`xterm`, `xterm-direct`, or `unknown`), that row becomes `conhost`: the same color syntax, no `bce`, no synchronized output. The environment table itself stays portable, so `TERM=xterm-256color` is still the xterm row until a console is actually open. ConPTY answers DA1 itself. The probe still sends DA1 inside the usual deadline, and `ApplyReplies` does not use that answer as an identity. Mintty (`TERM_PROGRAM`) and a specific `TERM` such as `xterm-kitty` still win.

## Mouse, paste, and focus

SGR 1006 is the only mouse encoding, and it is opt-in. `Open` does not enable tracking on any profile, so the terminal keeps text selection and copy-paste until the application asks. `WithMouse(MouseButtons)` enables button-event tracking (`CSI ? 1002 h`) together with `CSI ? 1006 h`. `WithMouse(MouseAny)` uses 1003 instead. `WithMouse(MouseOff)` is the same as omitting the option. The Linux console and GNU screen have no SGR mouse, so `WithMouse` does not enable it there. Modes 9, 1001, 1005, and 1015 are never turned on. When tracking was enabled, shutdown sends the matching `l` sequences, including 1003 and 1006, so the next process does not inherit reporting.

Reports are `MouseEvent`s: press, release (`m` rather than a shared release code), drag (button plus the 32-bit), motion with no button, and wheel (button values 64–67). Coordinates are zero-based cells. Shift, Alt, and Ctrl are the xterm bits 4, 8, and 16. Pixel encoding (1016) waits for a positive DECRQM and is not enabled in this phase.

Bracketed paste (`CSI ? 2004 h` on profiles that list it) arrives as one `PasteEvent` between `CSI 200 ~` and `CSI 201 ~`. Focus (`CSI ? 1004 h`) is `FocusEvent` for `CSI I` and `CSI O` with no parameters. A paste that never closes is flushed when the escape timer fires, so it cannot stall the read loop.

## Color and attributes

Every SGR sequence the diff emits starts with `CSI 0 m`. That is the whole reset: bold is not cleared with SGR 21, and the bytes never include SGR 10, SI, or `ESC ( B`. SGR 21 is sent only for double underline, and only when the profile says the terminal uses the ECMA-48 meaning. Curly, dotted, and dashed underlines are `CSI 4 : 3 m`, `4 : 4`, and `4 : 5` when the profile lists them, otherwise a single underline.

Default colors stay default (`CSI 0 m`, not `CSI 37 ; 40 m`). Indexed 0–7 use `30–37` / `40–47`, 8–15 use `90–97` / `100–107`, and 16–255 use `38 ; 5` / `48 ; 5`. The Linux console does not get a bright background, so indexes 8–15 in the background become 0–7. RGB is emitted in the profile's syntax:

- semicolon `38 ; 2 ; R ; G ; B` for Alacritty, VTE, mintty, and unknown/`COLORTERM` terminals
- colon with an empty color-space field `38 : 2 : : R : G : B` for xterm-direct, foot, WezTerm, Konsole, iTerm2, and Windows Terminal
- kitty's `38 : 2 : R : G : B` without the empty field

If the profile's depth is lower, RGB is quantized to the 256-color cube, then to 16, then to 8. `NO_COLOR` drops color and keeps attributes. Screen 4 strips italics. The Linux console strips underline and dim when the cell also has an explicit color, because those attributes are simulated with color there.

When the profile has `bce`, a run of default blanks is erased with EL. Kitty, tmux, screen, the Linux console, and any unverified row do not: the diff writes spaces so the erase does not ignore the cell background. Kitty's "nudge the default background RGB by one" trick is not implemented; it needs the user's default background, which we do not query.

## Terminal profiles (`internal/profile`)

The capability layer is a table this program owns, not a terminfo lookup.
`Detect` follows `docs/compat/recommendations.md`:

1. `WithProfile` or `DAIFUKU_PROFILE`.
2. `NO_COLOR` (any value, including empty) forces monochrome. It does not turn off mouse or the alternate screen, and `COLORTERM` cannot override it.
3. A multiplexer (`TMUX`, `TMUX_PANE`, `STY`, or a `tmux*` / `screen*` `TERM`) wins over the outer emulator.
4. `TERM_PROGRAM` (`Apple_Terminal`, `iTerm.app`, `WezTerm`, `mintty`) and `WT_SESSION`.
5. `TERM` through the built-in rows. `xterm-256color` is the xterm row at 256 colors, not proof of direct color. `COLORTERM=truecolor` upgrades only the unknown row, and only to the semicolon RGB form.

Direct-color syntax is per row: semicolon for Alacritty, VTE, mintty, and unknown; colon with an empty color-space field for xterm-direct, foot, WezTerm, Konsole, iTerm2, and Windows Terminal; kitty's form without the empty field. The Linux console does not advertise direct color, has no alternate screen, and does not get a bright background. Kitty has no `bce`. Screen 4 does not get italics.

Enter and exit use `CSI 0 m` only. They do not emit SGR 10, SI, or `ESC ( B`. Mouse reporting is off until `WithMouse`; terminals that support SGR then get 1002 plus 1006 (or 1003 for `MouseAny`), never 9, 1001, 1005, or 1015. Synchronized output (2026) wraps a non-empty frame only for profiles the adoption table marks.

`internal/terminfo` optionally overlays key strings from the compiled description. It does not load `sgr0`.

Queries (XTVERSION, XTGETTCAP for `TN` and `RGB`, DA2, DA3, DA1) run only when `QueriesOK` is set, which is false for screen, tmux, the Linux console, and Apple Terminal. The budget defaults to 80ms (`WithQueryTimeout` changes or disables it). A late or missing reply does not block `Open`. Positive replies can upgrade an unknown or generic xterm row; silence never downgrades.

## Planes

`Screen.Root` is an opaque plane the size of the terminal. `SetCell`, `SetString`, and `Clear` draw there, so a program that never creates another plane behaves as before. `NewPlane` adds a child clipped to its parent. The child's origin is the parent's top left. Undrawn cells on a new plane are passthrough. `SetBase` fills that base with an opaque style, and `Erase` punches a hole. `Move`, `Resize`, `SetZ`, `Raise`, and `Lower` change geometry and stacking. The root stays underneath every other plane.

`Flush` flattens the tree into `cell.Display` and diffs that. A wide cluster is copied only when every column is free and inside the clip. Otherwise the primary becomes a space and no orphan continuation is emitted.

`SetCursor` shows the hardware cursor and parks it after the diff. `HideCursor` puts it back. Open still hides the cursor, and mouse tracking stays off until `WithMouse`.

## Documentation and examples

[Getting started](getting-started.md), the [API overview](api.md), and [compatibility](compatibility.md) are the user-facing docs. Godoc on the `daifuku` package is the identifier reference. `examples/demo` is the manual harness: profile panel, event log, planes, mouse, and wide text. `examples/keys`, `examples/paint`, `examples/split`, and `examples/unicode` are the small ones.

## Still open


- Kitty keyboard flags beyond the `CSI u` hook, and pixel mouse (1016) after a positive DECRQM.
- Kitty's default-background RGB nudge. It needs the user's background color, which is not queried.
- Recorded probes under `docs/compat/probes/` and a pass that replaces matrix cells marked unverified.
- Ambiguous East Asian width as a profile switch (xterm `cjkWidth`). The default remains 1.
