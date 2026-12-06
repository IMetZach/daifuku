# Capability layer and test plan

These recommendations follow the quirks catalog and the matrix. They are
design input for daifuku’s terminal-control and capability layer. They are
not an API spec.

The library is pure Go and CGO-free, and it has to run where there is no
terminfo database (Windows, scratch containers) and where `TERM` is wrong
(tmux’s default is `screen`, Konsole and several others advertise
`xterm-256color`). The capability layer should be a table the program owns,
updated by detection, and covered by byte-level tests that do not need a
window system.

## Recommendation

Use a curated built-in table as the source of sequences, and treat compiled
terminfo and runtime queries as optional corrections with deadlines. Do not
make any one of the three mechanisms the only one.

| Mechanism | What it is good for | Where it fails |
| --- | --- | --- |
| Curated table, keyed by terminal identity | Known sequences for the emulators in `matrix.md`. Works with no filesystem database and on Windows. Can encode quirks that terminfo cannot, such as “do not emit SGR 10” and “kitty has no `bce`.” | A new or unusual terminal gets the conservative row until someone adds it. |
| Compiled terminfo (`TERM` → `TERMINFO` / `/usr/share/terminfo`) | Filling key strings and `cup` for a weird but correctly installed description. Useful as an overlay when the file parses and its names match the identity. | `TERM` is often a lie. The database is missing on Windows. Entries lag the emulator (Apple Terminal direct color, screen italics, Konsole colon syntax). `sgr0` strings contain ACS resets and, on the Linux console, SGR 10. |
| Runtime queries (DA1, DA2, DA3, XTVERSION, XTGETTCAP, DECRQM) | Distinguishing two emulators that share `TERM=xterm-256color`, and confirming `RGB` or mode 2026 when the table is unsure. | A read with no deadline hangs. notcurses documents that hang for a terminal that does not answer DA1. Multiplexers answer as themselves. ConPTY answers DA1 before the outer terminal’s XTVERSION. Some emulators do not consume DECRQM and the bytes leak into the session. |

tcell’s practical approach, visible in `tscreen.go`, is the right shape for
color count: environment overrides (`COLORTERM`, `NO_COLOR`, a library
specific disable flag), then suffixes of `TERM` (`-direct`, `-256color`),
then a small built-in list, and on Windows an assumption of 24-bit color.
Daifuku should keep that for the unknown-terminal fallback and replace the
`TERM` suffix guess once identity is known. notcurses’ query-first startup is
the right idea and the wrong default, because it blocks.

## Identity, in order

Apply the first match. Later signals do not upgrade a multiplexer into the
outer emulator.

1. An explicit API override, then an environment override such as a
   daifuku-specific variable. Document the variable next to `NO_COLOR`.
2. `NO_COLOR` set to any value: monochrome. tcell does this in `tscreen.go`.
   Do not let `COLORTERM` override it.
3. Multiplexer. tmux.1 says tmux sets `TMUX` and sets `TERM` to `screen`
   unless the user’s configuration changes `default-terminal`. `TMUX_PANE` is
   also set. GNU screen.texinfo uses `$STY` for an existing session. `TERM`
   values `screen`, `screen-*`, `tmux`, and `tmux-*` are the same class of
   signal. Load the multiplexer profile. Truecolor, mouse encoding, and
   queries are the multiplexer’s, not kitty’s or xterm’s, even if the outer
   environment still mentions those programs.
4. Strong environment identity, where a project documents it:
   - `TERM_PROGRAM=Apple_Terminal` and `TERM_PROGRAM_VERSION` (ncurses
     `nsterm` header and notcurses).
   - `TERM_PROGRAM=mintty` on Windows (notcurses `windows.c`), which is not
     one of the thirteen matrix columns but is how ConPTY hosts are told
     apart.
5. `TERM` mapped through the built-in table: `xterm-kitty` / `kitty`,
   `alacritty`, `foot`, `wezterm`, `iterm2` / `iTerm2.app`, `vte` /
   `gnome`, `konsole`, `ms-terminal`, `nsterm`, `linux`, `xterm` /
   `xterm-256color` / `xterm-direct`. Prefer the most specific name.
   `xterm-256color` is the fallback row, not proof of xterm.
6. Optional timed queries, only if stdin and stdout are a terminal and the
   profile says queries are safe (not inside screen or tmux unless a future
   probe shows a query that multiplexer forwards unchanged). Budget a small
   deadline (start at 50–100 ms, make it configurable). Send the queries in
   one write. Parse replies from the normal input loop. On deadline, keep the
   table’s conservative row. A late reply can upgrade the profile for the
   rest of the session. It must not block `Init`.

Query set, when step 6 runs:

| Query | Send | Use the answer for |
| --- | --- | --- |
| XTVERSION `CSI > 0 q` | Yes | xterm, WezTerm, kitty’s terminfo expression, others that match `DCS > \| … ST`. |
| XTGETTCAP `DCS + q` for `TN` (`544e`) and `RGB` (`524742`) | Only if the table does not already mark XTGETTCAP unsupported | Name and a boolean for direct color. xterm documents that this interface does not return arbitrary capabilities. |
| DA2 `CSI > c` | Yes | Alacritty’s version style, screen’s `83;4…` / `83;5…`, VTE when combined with other answers. DA2 alone is not unique (notcurses says so). |
| DA3 `CSI = c` | Yes | VTE and foot, per notcurses. |
| DA1 `CSI c` | Yes, as a non-blocking “something answered” signal | Not for identity. ConPTY answers it. |
| DECRQM `CSI ? 2026 $ p` and `CSI ? 1016 $ p` | Only for profiles that already claim the feature, as a confirmation | Silence is inconclusive. notcurses notes that Konsole and Terminal.app mishandle the 2026 form. |

On Windows, enable `ENABLE_VIRTUAL_TERMINAL_PROCESSING` on the output handle
and `ENABLE_VIRTUAL_TERMINAL_INPUT` on the input handle before any query or
any drawing sequence. If `SetConsoleMode` fails, the profile is “no VT
sequences,” not “try terminfo.”

## Sequences the table should emit

These are the defaults for a known modern emulator. The Linux console, screen,
and tmux rows override them as noted.

**Attribute reset.** `CSI 0 m`. Do not emit the terminfo `sgr0` string. That
string is where SGR 10, SI, and `ESC ( B` come from (quirks Q-SGR-1).

**Individual exits.** Bold and faint off: SGR 22. Italic off: 23. Underline
off: 24. Blink off: 25. Reverse off: 27. Strike off: 29. Double underline, if
the profile lists it, is SGR 21 and means the xterm / ECMA-48 3rd edition
behavior. Do not send 21 to turn bold off (quirks Q-SGR-2).

**Colors.** Indexed 0–7: `CSI 3 Nm` / `CSI 4 Nm`. Indexed 8–15: `CSI 9 Nm` /
`CSI 10 Nm`, except on the Linux console, where bright background is
documented as unsupported. Indexed 16–255: `CSI 38 ; 5 ; N m` and
`CSI 48 ; 5 ; N m`. Default colors: `CSI 39 ; 49 m`, not `CSI 37 ; 40 m`.

**Direct color.** Per profile, from the matrix:

- Semicolon `CSI 38 ; 2 ; R ; G ; B m` for Alacritty, VTE, and any
  `COLORTERM`-only fallback. This is also the example in tmux.1.
- Colon with an empty color-space field, `CSI 38 : 2 : : R : G : B m`, for
  xterm-direct, foot, WezTerm, Konsole (current ncurses entry), iTerm2’s
  `iterm2-direct`, tmux-direct, and Windows Terminal’s direct entry.
- Kitty’s ncurses entry uses `38:2:R:G:B` without the empty field
  (`xterm+direct2`). Prefer that form for kitty until a probe says the empty
  field is accepted. Kitty also needs the default-background adjustment in
  quirks Q-COLOR-4 when transparency matters.
- Unknown terminal that claims truecolor: semicolon.
- Linux console: do not advertise truecolor. Quantization is real and the
  sources disagree on the palette size (quirks Q-COLOR-5).
- Apple Terminal: 256 colors until a recorded macOS 26 probe says otherwise
  (quirks Q-COLOR-6).

**Erase.** If the profile says `bce` is present, EL and ED may be used while
the current background is the desired one. If `bce` is absent or unverified
(kitty, default screen, default tmux, unknown), write spaces with the cell’s
attributes. That is what notcurses does by refusing to depend on `bce`.

**Alternate screen.** `CSI ? 1049 h` on enter and `CSI ? 1049 l` on leave, for
every profile marked `yes` in the matrix. Skip it for the Linux console. Do
not also send mode 47 or 1047. xterm’s `titeInhibit` can make 1049 a no-op;
there is no terminfo query for that resource.

**Bracketed paste.** `CSI ? 2004 h` / `l` for profiles marked `yes`. Deliver
the bytes between `CSI 200 ~` and `CSI 201 ~` as one paste event.

**Mouse.** One tracking mode and one encoding:

- Default tracking: 1002 (button-event). 1003 only if the application asks
  for motion with no button down.
- Encoding: 1006. `CSI ? 1006 h` together with the tracking mode.
- Do not enable 9, 1001, 1005, or 1015.
- 1016 only after a positive DECRQM and only when the application asked for
  pixels. Coordinates are then pixels, and the cell layer must convert using
  the current cell size.
- On shutdown, reset every mode that was set, including 1006.
- Linux console: do not enable xterm mouse reporting. Reports exist only when
  a daemon such as gpm is injecting them, and the documented encoding is the
  legacy one.

**Cursor keys.** After `smkx` (`CSI ? 1 h` and, for xterm, `ESC =`), accept
arrows as both `ESC O A` and `ESC [ A`. Send the matching `rmkx` on shutdown.

**Synchronized output.** For profiles the adoption table marks supported
(kitty, Alacritty, foot, WezTerm, iTerm2, Windows Terminal), wrap a frame in
`CSI ? 2026 h` … `CSI ? 2026 l`. Leave it off for VTE. Leave it off for xterm
until ctlseqs or a probe adds it. The emulator is responsible for a timeout
if the process dies; the library’s job is to send the reset on every normal
exit path, including panic recovery if the program installs any.

**Kitty keyboard.** For kitty, after a successful `CSI ? u` or because the
profile is kitty, push flags on the alternate screen and request flag 1
(disambiguate) first. Add flag 2 (repeat and release) only if the input API
can represent those events. Pop with `CSI < u` when leaving the alternate
screen. Do not send `modifyOtherKeys` in the same session. Other emulators
stay on legacy keys until a probe records a `CSI ? flags u` reply.

**Line drawing.** UTF-8 box drawing for every profile except the Linux
console, where the `U8` capability says ACS and UTF-8 disagree. Offer an
override. Do not put `ESC ( 0` in the attribute-reset path.

**Padding.** No pad characters and no `napms` delays for the emulator rows
that set `npc` or are otherwise known fast terminals. The Linux console
`flash` capability’s `$<200/>` is a real 200 ms delay; either honor it or do
not emit `flash`.

**Width.** Ship one implementation of Unicode East Asian Width plus emoji
presentation, name the Unicode version in the package docs, and use it for
cursor accounting. When the kitty text-sizing protocol is confirmed, send the
library’s widths so the emulator does not apply a second algorithm. Do not
call C `wcwidth` via cgo. A pure-Go table will still disagree with some
emulators; that is a documented limitation, not a bug to paper over with a
per-character guess. The tcell mitigation (write two spaces and two
backspaces before a wide rune) is worth a flag, default off until a probe
shows a terminal that still needs it.

## What the first profile table should contain

One record per matrix column, plus `unknown` and `screen` / `tmux` as
separate records from the outer terminal. Fields that pay for themselves
immediately:

- `identity` string and the `TERM` / env predicates that select it
- `colors`: 0, 8, 16, 256, or direct, and which direct syntax
- `bce` bool
- `alt_screen` bool (1049)
- `bracketed_paste` bool
- `mouse`: none, legacy-1000, or sgr-1006; optional pixel
- `focus` bool
- `sync_output` bool
- `keyboard`: legacy or kitty, with the flag mask
- `queries_ok` bool (false for screen, tmux, and the Linux console)
- `sgr0`: always the internal `CSI 0 m`, not a loaded string
- `cup`, `el`, `ed`, `civis`, `cnorm` either from the table or from terminfo
  when step “compiled terminfo” is implemented

Terminfo overlay, when added, may replace `cup` and function-key strings. It
must not replace `sgr0`, mouse, 1049, or the direct-color syntax chosen above.
If the overlay’s `sgr0` is needed for a hardware terminal someday, gate it
behind the unknown-and-slow profile.

## Test plan

Three layers. The first two run in ordinary CI without a display. The third
is optional and is how the matrix stops being a literature review.

### Layer 1. Encoder fixtures

For each profile, assert the exact bytes for:

- enter and leave alternate screen
- attribute reset and each attribute exit (22, 23, 24, 25, 27, 29)
- indexed colors 1, 9, and 200, and one RGB triple in that profile’s syntax
- default color `CSI 39 ; 49 m`
- mouse enable and disable for the profile’s encoding
- bracketed paste enable
- a frame wrapped in mode 2026 when the profile allows it, and the same frame
  without 2026 when it does not
- no SGR 10, no SI, no `ESC ( B` in the reset path
- no mode 9, 1001, 1005, or 1015 in the mouse path

These are golden files. A change to a sequence is a visible diff. tcell and
the ncurses terminfo entries are oracles for the expected bytes, not
libraries to link.

### Layer 2. A small internal VT checker

Parse the library’s own output with a strict reader that understands the
sequences daifuku emits. Property tests: random cell buffers, including
double-width runes and default colors, produce a diff that the reader accepts,
and the reader’s cursor matches the library’s cursor under the library’s width
table. This catches xenl handling and wide-character accounting bugs without
an emulator. It does not catch emulator disagreement. That is layer 3.

Include a regression for the WezTerm note that erase does not cancel a
pending wrap: the diff generator should not assume EL clears the
eat-newline state unless the profile says it does. The xterm profile can say
it does; the WezTerm profile should say “unknown” until a probe exists, and
the generator should then avoid the last-column weird state by emitting the
explicit CR LF from quirks Q-PAD-2.

### Layer 3. Recorded probes, then optional live jobs

Ship a `daifuku-probe` program that:

1. Puts the terminal in raw mode.
2. Writes one script: DA1, DA2, DA3, XTVERSION, XTGETTCAP for `TN` and `RGB`,
   DECRQM for 1006, 1016, 1049, 2004, 2026, and `CSI 6 n` (cursor position)
   after printing a single test rune.
3. Reads until a deadline (150 ms after the last byte of a reply burst, with
   a 500 ms overall cap).
4. Prints a stable text report: which replies arrived, the decoded identity,
   and the column delta for the test rune.

Check recorded reports into `docs/compat/probes/` when someone runs the probe.
CI on every pull request does not need the emulators. CI fails if a probe
file is updated without a matching matrix footnote, once those files exist.
Until the first probe is checked in, the matrix stays marked as literature.

Live jobs, optional, Linux first:

| Target | How to run it headless | What it can prove |
| --- | --- | --- |
| tmux | `tmux -L daifuku -f /dev/null` with a known `default-terminal`, inside a PTY. No display. | Inner `TERM`, which queries tmux answers, whether SGR mouse survives `set -g mouse on`. |
| GNU screen | `screen -D -m` inside a PTY. | Same class of facts. Confirms screen 4 versus 5 if both packages are installed. |
| xterm | `xvfb-run xterm -e daifuku-probe`. | DA replies, 1049, 1006, direct color if the build has it. Closest thing to a ground truth for ctlseqs. |
| kitty, foot, Alacritty, WezTerm | A dummy X or Wayland backend (`xvfb-run`, or a headless compositor). These are package-dependent and several need a GPU or a software renderer. Keep them out of the default CI job. | Identity strings and the open cells: 1016, kitty keyboard outside kitty, mode 2026. |
| VTE / Konsole | Same constraint, plus a session bus. Optional, nightly at most. | The cells marked unverified for focus, 1002, and XTGETTCAP. |
| Linux console | A VM with a real VT, or `openvt`. Not a container without `/dev/tty0`. | `bce` on the current kernel, SGR 10 behavior, whether Linux 7.x alternate screen exists. |
| Windows Terminal | A Windows runner. Enable VT processing in the probe. | The CR/LF `cud1` question and ConPTY’s DA1 behavior. |
| Apple Terminal, iTerm2 | A macOS runner or a manual probe. There is no faithful headless Apple Terminal. | Direct color on macOS 26, and whether 1049 still drops the screen contents. |

Cursor-position width checks, when a live terminal exists: write the rune at
a known column, send `CSI 6 n`, and compare the reported column with the
library’s width table. Do this for a space, a CJK ideograph, U+00AD, an emoji
with VS16, and a ZWJ sequence. Record the deltas. That is the method Kitty’s
text-sizing document is trying to make unnecessary, and it is the right way
to fill the Unicode rows of the matrix.

### What not to automate yet

- Screenshot diffs of full-screen TUIs. They fail on font hinting and they do
  not tell you which sequence was wrong.
- A test that waits for DA1 with no deadline. That is the notcurses hang.
- Enabling 1003 in CI. Any-event tracking floods logs and races the deadline.

## First milestones

1. The profile table and the encoder fixtures, including the Linux console,
   screen, and tmux overrides. No queries yet.
2. Input parser for 1006 mouse, bracketed paste, focus, and both arrow
   encodings.
3. Timed queries behind a flag, default on only when `queries_ok` is true,
   upgrading direct color and sync output when the reply is positive.
4. The probe program and the first checked-in xterm and tmux reports, then a
   pass over the matrix that replaces `unverified` with the probe result and
   a date.
