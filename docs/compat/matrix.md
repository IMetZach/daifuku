# Compatibility matrix

This matrix is a reading of published descriptions and test notes, not a run
against live emulators. A cell is “known” only when a source below asserts
it. “Unverified” means this research did not find a source worth citing, or
the sources disagree and a probe has not been recorded.

Codes:

| Code | Meaning |
| --- | --- |
| yes | A cited source says the current or named version does this. |
| no | A cited source says it does not. |
| partial | It depends on a build flag, a config knob, a version, or only part of the feature works. |
| disputed | Cited sources disagree. See the footnote. |
| unverified | No source consulted here settles it. |

“Description” means the named entry in ncurses `misc/terminfo.src` from
snapshot `v6_6_20261205` (commit `6041783`). “ctlseqs” means xterm control
sequences for patch 413 (2026-12-01). Other sources are listed under
[Sources](#sources).

The terminals are the ones the daifuku brief names. Versions in the ncurses
notes are the versions Thomas Dickey recorded, not a claim about every later
release.

## How to read a row that says “description”

A terminfo flag is evidence about the description ncurses ships, which is
evidence about the emulator only to the extent the file’s comments say it was
tested. `use=` chains count. For example the current `vte` entry inherits
`bce` from `gnome-rh90` through `gnome-fc5`. Where the comments and the flags
disagree, the cell is `disputed`.

## Color

| Terminal | 8-color | 16-color | 256-color | Direct color | `bce` | Palette `initc` / OSC 4 |
| --- | --- | --- | --- | --- | --- | --- |
| xterm | yes | yes | yes | partial | yes | yes |
| kitty | yes | yes | yes | yes | no | partial |
| Alacritty | yes | yes | yes | yes | yes | no |
| WezTerm | yes | yes | yes | yes | yes | partial |
| iTerm2 | yes | yes | yes | yes | yes | yes |
| VTE / GNOME Terminal | yes | yes | yes | yes | yes | no |
| Konsole | yes | yes | yes | yes | yes | partial |
| foot | yes | yes | yes | yes | yes | yes |
| Windows Terminal | yes | yes | yes | yes | partial | no |
| tmux | yes | partial | partial | partial | unverified | no |
| GNU screen | yes | partial | partial | partial | partial | no |
| Linux console | yes | partial | partial | partial | disputed | yes, different sequence |
| Apple Terminal | yes | yes | yes | disputed | partial | no |

Notes for this table:

- **xterm direct color** is a compile-time and resource feature
  (`xterm-direct`, `--enable-direct-color`, `xterm*directColor`).
  `TERM=xterm-256color` does not include the `RGB` capability. The
  `xterm+direct` / `xterm+direct2` strings map values 0–7 through ANSI SGR
  and send the rest as direct color. notcurses `TERMINALS.md` warns that a
  low RGB value can come out as a bright ANSI color because of that.
- **xterm `bce`** is set on `xterm-basic`.
- **kitty direct color** is the `kitty-direct` entry (`xterm+direct2`, colon
  form without an empty color-space field). notcurses treats kitty RGB as
  always available. **kitty `bce`** is absent from `kitty+common`, and
  notcurses states that kitty lacks `bce`.
- **kitty palette.** The entry uses `xterm+256color`, which has `initc`.
  The kitty-specific notes in terminfo do not say the 2026 test rechecked
  OSC 4. notcurses’ table marks kitty `ccc` as yes. Cell is `partial`
  because the capability is inherited rather than retested in the kitty
  section.
- **Alacritty** `alacritty-direct` uses semicolon direct color
  (`xterm+indirect`). termstandard’s inventory says Alacritty accepts colon
  and semicolon. The 0.6.0-era vttest note says it passes the `bce` test.
  `initc` is not in `alacritty+common`; the copied xterm palette reset in
  `rs1` is not the same as supporting `initc`.
- **WezTerm** `wezterm-direct` uses colon direct color with an empty
  color-space field. The description sets `bce`. Tested builds set
  `TERM=xterm-256color`, so a library that looks only at `TERM` will miss
  the direct-color entry. `initc` is not separately confirmed; `rs1`
  includes OSC 104.
- **iTerm2** `iterm2-direct` uses `xterm+direct`. The base `iterm` entry sets
  `bce`. ncurses records that 256-color palette edit scripts worked on the
  original iTerm.app; iTerm2’s own terminfo notes do not repeat that test.
  termstandard lists iTerm2 truecolor since version 3, colon and semicolon.
- **VTE** `vte-direct` uses semicolon direct color. termstandard says libvte
  has accepted colon and semicolon since 0.36. `bce` is inherited from
  `gnome-rh90`. The current `vte` description cancels nothing that would
  remove it. `initc` is not set; GNOME Terminal’s notcurses row says `ccc`
  is available when `TERM=vte-256color`, which contradicts a flat “no.”
  The matrix cell stays `no` for OSC 4 / `initc` on the plain `vte` entry
  and the footnote records the notcurses exception.
- **Konsole** `konsole-direct` uses `xterm+direct` as of the early-2026
  ncurses update. Until mid-2022 Konsole accepted only semicolons
  (`terminfo.src` around the `xterm+indirect` comment). `konsole-base` sets
  `bce`. `initc` is not given its own test note in the 2026 update; the
  historical entry is based on `xterm-r6` plus 256-color blocks that cancel
  `initc` in some builds. Cell is `partial`.
- **foot** `foot-direct` uses `xterm+direct`. `foot+base` sets `bce` and
  `oc=\E]104\E\\` on the 256-color entry. termstandard says foot accepts
  colon and semicolon.
- **Windows Terminal** `ms-terminal` uses `xterm+256color`;
  `ms-terminal-direct` uses `xterm+direct`. termstandard says semicolon.
  The 2019 test (version 0.2) said direct color was unrecognized; the
  current description says otherwise. Trust the current description and
  treat the 2019 note as history. `oc` is cancelled. `bce` worked for ED/EL
  and failed for ECH in the 1903 notes (`partial`).
- **tmux** indexed color exists as `tmux-256color`. The default `TERM` tmux
  itself sets, per tmux.1, is `screen`, which has neither 256 nor `RGB`
  until the user changes `default-terminal`. Direct color needs the outer
  terminal plus tmux’s `Tc` or `RGB` feature. 16-color is whatever the
  `screen` base plus the active description provides (`partial` for the same
  reason). **`bce`** is not set on the ncurses `tmux` entry. notcurses names
  `tmux-256color-bce`, which this ncurses snapshot does not contain.
  Unverified on a live tmux.
- **GNU screen** 256-color entries exist and require a build with 256-color
  support (notcurses: `--enable-256color`; the terminfo header says screen
  4.02 `--enable-colors256`). Direct color does not work in screen 4.
  screen 5 has limited direct color and does not consult the outer `TERM`
  to decide (`terminfo.src` `screen5` comment). notcurses says screen 5
  needs `truecolor on` or `--truecolor`. `bce` is off in the default
  description and on when `.screenrc` sets `bce on` / `defbce on` and `TERM`
  is a `screen-bce` name. No `initc`.
- **Linux console** 16-color is partial: SGR 90–97 set bright foreground;
  SGR 100–107 do not set a bright background (`console_codes(4)`). 256-color
  and 24-bit parameters are accepted and then quantized; the man page, the
  notcurses writeup, and the termstandard inventory disagree on whether the
  result is 16/8 colors or a 256-slot palette (quirks Q-COLOR-5). `bce` is
  set on `linux-basic` and cleared on the separate `linux2.6.26` entry after
  a kernel regression. Which current kernels match which entry was not
  retested (`disputed`). Palette programming is OSC `\E]P` / `\E]R`, not
  xterm OSC 4 (`yes, different sequence`).
- **Apple Terminal** 256-color is the current `nsterm` / `nsterm-256color`
  alias. The El Capitan notes say the 256-color palette is hardcoded and
  dynamic colors are unsupported (`initc` = `no`). `bce` is in the chain
  from `nsterm-bce`, with a failed repeat test on that build (`partial`).
  Direct color is `disputed`: ncurses reviews through Catalina say no,
  notcurses says no RGB, termstandard says yes since macOS 26, and the
  macOS 26.6.2 description still does not select `xterm+direct`. See quirks
  Q-COLOR-6.

## Mouse

Encoding and tracking are separate. “SGR 1006” means the decimal
`CSI < … M` / `m` encoding. “1002” is button-event tracking. “1003” is
any-event tracking. “1016” is SGR with pixel coordinates.

| Terminal | X10 (9) | Normal (1000) | Button-event (1002) | Any-event (1003) | SGR 1006 | urxvt 1015 | SGR-pixels 1016 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| xterm | yes | yes | yes | yes | yes | yes, not recommended | yes |
| kitty | partial | yes | yes | yes | yes | unverified | unverified |
| Alacritty | no | yes | yes | yes | yes | unverified | unverified |
| WezTerm | no | yes | yes | yes | yes | unverified | unverified |
| iTerm2 | partial | yes | yes | yes | yes | unverified | unverified |
| VTE / GNOME Terminal | unverified | yes | unverified | unverified | yes | unverified | unverified |
| Konsole | unverified | yes | unverified | yes | yes | unverified | unverified |
| foot | unverified | yes | partial | partial | yes | unverified | unverified |
| Windows Terminal | no | partial | partial | partial | yes | unverified | unverified |
| tmux | unverified | partial | unverified | unverified | partial | unverified | unverified |
| GNU screen | unverified | partial | unverified | unverified | unverified | unverified | unverified |
| Linux console | yes | partial | unverified | unverified | unverified | no | no |
| Apple Terminal | unverified | yes | yes | yes | yes | unverified | unverified |

Notes:

- **xterm** rows match ctlseqs patch 413. 1015 is implemented and explicitly
  “not recommended.” Highlight tracking (1001) exists and is omitted from
  the table because a widget library should not enable it (quirks Q-MOUSE-1).
- **kitty** 0.13.3 notes: normal, any-event, and button-event mouse; no X10;
  highlight tracking hung the terminal. 0.19.1 notes: SGR mouse recognized;
  X10 “responds like any-event.” The current description `use=xterm+sm+1006`.
  1015 and 1016 are not mentioned. notcurses queries 1016 on whatever terminal
  it is attached to; that is not evidence kitty answers.
- **Alacritty** vttest notes from the 0.2–0.6 era: no X10; normal and
  highlight; any-event and button-event; SGR supported; focus in/out
  incorrect in 0.4.0. Description uses `xterm+sm+1006`.
- **WezTerm** vttest notes: normal, any-event, and button-event; “none of the
  rest.” The description still `use=xterm+sm+1006`. Read “none of the rest”
  as no X10 and no highlight tracking in that test. 1015/1016 unverified.
- **iTerm** (the 2009 application) notes: X11R5 mouse, no X10, plus
  button-event and any-event. **iTerm2** description uses the iTerm base.
  SGR 1006 was broken in 3.1.5 and working in 3.1.6beta (2018 note). Later
  builds were not given a fresh mouse note. 1016 unverified.
- **VTE** `vte-2014` uses `oldxterm+sm+1006`, and the current entry inherits
  it, so SGR 1006 and normal tracking (1000, inside that sequence) are what
  the description enables. The description’s `XM` string is
  `CSI ? 1006 ; 1000 h`, not 1002/1003. Separate test notes for 1002, 1003,
  X10, 1015, and 1016 were not found in the VTE section. Windows Terminal’s
  comment compares focus events to VTE and is not a mouse-mode test.
- **Konsole** gained SGR 1006 in the 2.10 note. The 2026 `konsole-base`
  update adds `xterm+sm+1003`, which is any-event plus SGR 1006 and focus.
  X10, 1002 as a distinct claim, 1015, and 1016 are unverified. 1000 is
  implied by the 1003/1006 building block.
- **foot** 1.8.2 notes: partial any-event and button-event (no focus reports,
  no buttons 6/7). The description uses `xterm+sm+1006` and
  `xterm+focus`. 1016 unverified.
- **Windows Terminal** 1.21 notes: some mouse controls work; highlight
  tracking and X10 do not. 1.9 notes: no X10, no highlight tracking, SGR
  1006 works, any-event shows no focus events. The current building block
  uses both `xterm+sm+1006` and `xterm+sm+1003`. “partial” on 1000/1002/1003
  is because the narrative tests and the description do not list every mode
  explicitly. 1015/1016 unverified.
- **tmux** description is built on `screen-base`, whose `kmous` is the legacy
  `CSI M` prefix, and it does not `use=xterm+sm+1006`. tmux.1 has a
  `terminal-features` flag `mouse` (“Supports xterm mouse sequences”) without
  naming 1006 in the sections read here. 1006 is `partial` for that reason.
  The other columns stay unverified.
- **GNU screen** `screen-base` sets `kmous=\E[M` and resets 1000 in `rs2`.
  No SGR building block is attached. Anything beyond “some legacy mouse
  prefix exists” is unverified here.
- **Linux console** implements X10 reports and documents normal tracking
  (1000) as not implemented in Linux 2.0.24 (`console_codes(4)`). The man
  page does not say 1000 arrived later. Reports appear only when a user-mode
  daemon issues the mouse ioctl. 1006 is not described. 1015 and 1016 are
  `no` because the documented encoder is the single-byte form.
- **Apple Terminal** El Capitan notes: normal, any-event, and button-event
  work. `nsterm-build400` adds `xterm+sm+1006`. X10 is not confirmed in
  those notes. 1015/1016 unverified.

## Alternate screen, paste, focus, sync, keyboard

| Terminal | 1049 alt screen | 47 / 1047 | Bracketed paste | Focus 1004 | Sync 2026 | Kitty keyboard |
| --- | --- | --- | --- | --- | --- | --- |
| xterm | yes | yes | yes | yes | unverified | unverified |
| kitty | yes | partial | yes | partial | yes | yes |
| Alacritty | yes | unverified | yes | partial | yes | unverified |
| WezTerm | yes | unverified | yes | yes | yes | unverified |
| iTerm2 | partial | partial | yes | unverified | yes | unverified |
| VTE / GNOME Terminal | yes | unverified | yes | unverified | no | unverified |
| Konsole | yes | partial | yes | yes | unverified | unverified |
| foot | yes | unverified | yes | yes | yes | unverified |
| Windows Terminal | yes | no | partial | partial | yes | unverified |
| tmux | yes | unverified | yes | yes | partial | unverified |
| GNU screen | yes | unverified | no | unverified | unverified | unverified |
| Linux console | no | no | no | no | no | no |
| Apple Terminal | partial | partial | yes | unverified | unverified | unverified |

Notes:

- **1049** means the description uses `xterm+alt1049` or a test note says
  mode 1049 works. **47 / 1047** is filled only where a note distinguishes
  those modes from 1049.
- **xterm** implements 47, 1047, 1048, and 1049, all subject to
  `titeInhibit`. Paste and focus are in ctlseqs. Mode 2026 does not appear
  in the patch 413 private-mode list that was searched, and the synchronized
  output adoption table does not list xterm. Left `unverified` rather than
  `no`, because absence from one table is not a negative test.
- **kitty** uses `xterm+alt1049`, `bracketed+paste`, and `xterm+focus`.
  Older notes said the original alternate screen was unrecognized (0.13.3)
  and later recognized (0.19.1), and that focus in/out did not work (0.19.1).
  The 2026 terminfo comment block does not repeat the focus bug. Cell is
  `partial` for focus and for mode 47. Sync 2026 is in the adoption table.
  Kitty keyboard is the protocol’s home specification.
- **Alacritty** uses `xterm+focus`, `xterm+sm+1006` (via the common
  fragment), `bracketed+paste`, and `xterm-basic`, which pulls
  `xterm+alt+title` (1049 plus title stack). The 0.4.0 note says focus
  in/out was incorrect and that cursor restoration after the alternate
  screen was fixed in 0.4.0. Mode 47 is not separately described. Sync 2026
  is in the adoption table. Kitty keyboard unverified.
- **WezTerm** uses `xterm+alt+title`, `bracketed+paste`, `xterm+focus`, and
  `xterm+sm+1006`. The description therefore claims 1049 and focus. The
  vttest notes do not itemize 47 versus 1049. Sync 2026 is in WezTerm’s
  escape-sequence document and in the adoption table. Kitty keyboard
  unverified. The 20230712 notes also say the terminal leaves debris when
  switching screens; that is a bug against a working 1049, not evidence the
  mode is missing.
- **iTerm** notes: alternate screen 47 and 1049, and explicitly no 1047/1048.
  **iTerm2** 3.0.15 notes say no improvement on 1047/1048. The current
  iTerm2 description `use=xterm+alt+title`, so it claims 1049. `partial`
  records the older negative 1047/1048 result beside the current 1049 claim.
  Paste is `bracketed+paste`. Focus was not called out in the iTerm2 test
  notes. Sync 2026 is in the adoption table (iTerm2 originated an earlier
  DCS-based form; the adoption text says iTerm2 now uses the private mode).
- **VTE** uses `xterm+alt+title` from `vte-2018`, and `bracketed+paste` from
  `vte-2014`. Sync 2026 is “not yet” in the adoption table, with a link to
  GNOME/vte issue 15. Kitty keyboard unverified. Focus is not given a
  dedicated VTE test note in the sections read.
- **Konsole** 1049 works in the post-1.3.2 note; an earlier note said 1049
  was implemented as a copy of mode 47 (`partial` for 47). The current base
  includes `bracketed+paste` and `xterm+sm+1003`, and 1003’s building block
  includes focus 1004. Sync 2026 is “unknown” in the adoption table, and
  notcurses says Konsole fails to consume the DECRQM probe. Unverified.
- **foot** notes say the alternate screen works (1.8.2) without separating
  47 and 1049. The description uses `xterm+alt+title`, `bracketed+paste`,
  and `xterm+focus`. Sync 2026 is in the adoption table. Kitty keyboard
  unverified.
- **Windows Terminal** 1049 works in the 1.9 and 1.21 notes; 47/48 and
  1047/1048 did not (1.9). Paste: the 1.9 test said `paste64.pl` failed, and
  the 1.21 notes say the changelog claims bracketed paste. The current
  description includes `bracketed+paste`. Cell is `partial` because the two
  notes disagree and no later test is recorded. Focus events “appear but not
  in the test screen” (1.21). Sync 2026 is in the adoption table.
- **tmux** description uses `screen-base` (which has `xterm+alt1049` and
  `bracketed+paste`) and `xterm+focus`. Sync is `partial`: tmux.1 can emit
  synchronized updates when the outer terminal’s `sync` / `Sync` feature is
  set. Inner mode 2026 was not verified.
- **GNU screen** `screen-base` uses `xterm+alt1049` and `bracketed+paste`.
  The terminfo fragment is why this cell used to say `yes`. A live run of
  GNU screen 4.09.01 accepted `CSI ? 2004 h` and still pasted plain text
  (`readbuf` / `paste .`, the same path as Ctrl-A `]`), with no `CSI 200 ~`
  brackets. The library therefore does not enable the mode on the screen
  profile and does not report a `PasteEvent` there. Focus and 2026 and the
  kitty keyboard are unverified. Screen’s own SGR and mouse limitations
  are in `quirks.md`.
- **Linux console** default `linux` entry has no alternate screen, no
  bracketed paste, and no focus capability. `linux-alt1049` exists and is
  not what `TERM=linux` selects. The maintainer’s 2026-11-28 note says the
  Linux 7.1 features are largely ignored. Keyboard protocol and 2026 are
  not described; `no` is the honest reading of the console documentation
  that was read, which stops at X10/1000 mouse and ECMA-48 SGR.
- **Apple Terminal** 1049 is `partial`: El Capitan notes say 1049 does not
  restore screen contents and 1047 does not restore the cursor, while 47/48
  work; `nsterm-build440` later adds `xterm+alt1049`. Paste is in the chain
  from `nsterm-build309`. Focus and 2026 are unverified. notcurses says
  Terminal.app fails to consume the 2026 DECRQM query, which makes a probe
  inconclusive. Kitty keyboard unverified. notcurses identifies Terminal.app
  by `TERM_PROGRAM=Apple_Terminal`, not by `TERM` (often `xterm-256color` in
  its table, historically `vt100`).

## Queries and identity

| Terminal | DA1 answer | DA2 / XTVERSION useful | XTGETTCAP | Notes |
| --- | --- | --- | --- | --- |
| xterm | yes | yes | yes | XTVERSION is `CSI > 0 q`. XTGETTCAP answers keys plus `colors`, `name`, and `RGB` only. |
| kitty | yes | partial | yes | notcurses identifies kitty by XTGETTCAP `TN` = `xterm-kitty`, not by DA1. Terminfo also stores an XTVERSION regular expression. |
| Alacritty | yes | partial | unverified | notcurses uses DA2 for Alacritty’s version and says DA2 is not unique. Terminfo `rv` matches `CSI > 0 ; 25nn ; 1 c`. XTVERSION is not in the alacritty description. Warp’s notes say Alacritty lacks XTVERSION; that sentence is about Warp’s comparison, in `terminfo.src` under Warp. |
| WezTerm | yes | yes | unverified | Terminfo matches XTVERSION `WezTerm <number>`. DA2 is recorded as VT220 version 277 in one test, which collides with “xterm patch 277” if a program only checks the number. |
| iTerm2 | yes | yes | unverified | `xr` matches `iTerm2 <version>`. The 3.5.0 esctest note says most DECRPM and DECRQSS reports fail. XTGETTCAP is not named. Do not wait on it. |
| VTE | yes | yes | unverified | Terminfo `xr` matches `VTE(<digit>)`. notcurses uses DA3 (`CSI = c`) to identify VTE. |
| Konsole | yes | yes | unverified | `xr` matches `Konsole <version>`. DA1 was historically bogus; a 2022 change claims VT220 with 132 columns and sixel, which the terminfo comment says is partly false. |
| foot | yes | yes | unverified | `xr` matches `foot<version>`. notcurses uses DA3 to identify foot. |
| Windows Terminal | partial | partial | no | 1.21 notes: does not support XTVERSION. 1.9 notes: no DECRPM/DECRQM, and `tcapquery.pl` failed. DA1 in older tests was “vanilla VT100.” ConPTY answers DA1 itself (notcurses `windows.c`). |
| tmux | partial | partial | unverified | The description includes `report+version`. What tmux answers, versus what it forwards, depends on the query. Assume the answer describes tmux. |
| GNU screen | partial | yes | unverified | DA2 is matched as `CSI > 83 ; 4nnn ; 0 c` for screen 4 and `5nnn` for screen 5. DA1 is not documented as identifying. Screen forwards OSC 10/11 in notcurses’ comment and answers other queries itself. |
| Linux console | partial | partial | no | notcurses does not use DA queries; it uses console ioctls. `console_codes(4)` does not describe XTVERSION or XTGETTCAP. |
| Apple Terminal | yes | no | no | El Capitan tack/xterm-script notes: no tcap-query, no dynamic colors. Identify with `TERM_PROGRAM=Apple_Terminal` and `TERM_PROGRAM_VERSION`, as the terminfo header and notcurses both say. |

The iTerm2 XTGETTCAP cell is the one place this table almost overclaims.
Implementation guidance: do not send XTGETTCAP to a terminal whose row is
`no` or `unverified` and then wait. A timed query that returns `DCS 1 + r`
is positive evidence; silence is not negative evidence.

## Unicode and cursor-width hazards

These are not yes/no features. They are places the matrix would lie if it
said “UTF-8: yes.”

| Topic | What is known | What is unverified |
| --- | --- | --- |
| VT100 ACS in UTF-8 | ncurses treats the Linux console as always broken (`TERM` contains `linux`, and `U8#1`). Screen breaks ACS when its `TERMCAP` contains `hhII00` and the ACS capabilities use SI/SO. | Whether current kitty, foot, WezTerm, and VTE still need ACS at all. Their descriptions still include `smacs=\E(0` / `rmacs=\E(B` or `acsc`. |
| `wcwidth` versus the emulator | Kitty’s text-sizing spec says its width algorithm deliberately differs from glibc `wcwidth`, and that Unicode changes widths between versions. notcurses lists U+00AD as width 0 in some terminals and width 1 in others. | A measured width for any specific code point on the thirteen terminals. |
| Emoji / VS16 / ZWJ | notcurses recommends iTerm2’s “Unicode 9+ widths” and “variation selector 16 makes emoji fullwidth” settings. xterm exposes `emojiWidth` as a read-only mode (1022). daifuku does not assume one width: WezTerm, foot, and tmux cluster a ZWJ family to 2 columns; screen, xterm, kitty, alacritty, and conhost sum code points (the same family is 6) unless DECRQM for mode 2027 says the mode is set. | Default emoji width on Konsole, VTE, Windows Terminal, and Apple Terminal in 2026. |
| Ambiguous East Asian width | xterm’s `cjkWidth` resource is reflected by read-only mode 1021. Applications cannot turn it on with DECSET. | Defaults for the other emulators. |
| Wide-character overwrite | tcell writes two spaces and two backspaces before a wide rune because some terminals leave the previous second cell on screen. The comment does not name the terminals. | Which of the thirteen still show that ghost. |

## Graphics

Pixel protocols are separate from the text cell grid. “Kitty” is the Kitty
graphics protocol (APC `G`, including transmit, place, delete, z-index, and
chunked base64). “Placeholders” is that protocol’s U+10EEEE virtual
placement. “Sixel” is DEC Sixel. “iTerm2” is OSC 1337 inline images, which
WezTerm also accepts. “daifuku” is what this library uses when a query is
silent. A positive query can upgrade a `none` row. It does not downgrade a
row that already names a protocol. GNU screen is not probed.

| Terminal | Kitty graphics | Placeholders | Sixel | iTerm2 OSC 1337 | daifuku when silent |
| --- | --- | --- | --- | --- | --- |
| kitty | yes | yes (0.28+) | no | no | kitty |
| WezTerm | yes | yes | yes | yes | kitty |
| iTerm2 | partial (3.5+) | partial | yes | yes | iterm2 |
| foot | no | no | yes | no | sixel |
| xterm | no | no | partial | no | none |
| Konsole | partial | unverified | yes | no | sixel |
| mintty | no | no | yes | no | sixel |
| Windows Terminal | no | no | partial | no | none |
| Alacritty | no | no | no | no | none |
| VTE / GNOME Terminal | no | no | partial | no | none |
| tmux | partial | partial | partial | partial | none |
| GNU screen | no | no | no | no | none |
| Linux console | no | no | no | no | none |
| Apple Terminal | no | no | no | no | none |

Notes for this table:

- **kitty** publishes the graphics protocol, including Unicode placeholders
  since 0.28.0 and the `U=1` feature query. It does not implement Sixel.
  daifuku’s kitty row uses direct placement (cursor, `C=1`, z-index). Inside
  tmux the same protocol uses placeholders plus a passthrough wrapper.
- **WezTerm** documents Kitty graphics, Sixel, and iTerm2 inline images.
  The profile fallback is Kitty. A Kitty OK from the query selects Kitty
  even when Sixel is also advertised.
- **iTerm2** documents OSC 1337 (`File=inline=1`). Release 3.5 added the
  Kitty graphics protocol. The silent profile stays on OSC 1337 so an older
  iTerm2 still gets a picture. A Kitty OK upgrades the row. Sixel alone
  does not, because the profile already named a protocol.
- **foot** documents Sixel and XTSMGRAPHICS and does not implement Kitty
  graphics. The foot row is Sixel.
- **xterm** Sixel is compile-time (`--enable-sixel`) and the vt340 terminal
  id (`-ti vt340`) is what puts feature 4 in DA1. ctlseqs patch 413
  documents XTSMGRAPHICS (`CSI ? Pi ; Pa ; Pv S`) and CSI 16 t for the
  cell size. The silent row is none. DA1 feature 4 or an XTSMGRAPHICS
  report upgrades it. `?64` in the service class is not feature 4.
- **Konsole** has Sixel. Kitty graphics landed in later releases and is
  marked partial because a version that only has Sixel is still current
  in some distributions. The silent row is Sixel; a Kitty OK upgrades it.
- **mintty** documents Sixel. The row is Sixel.
- **Windows Terminal** added Sixel in a recent release. The silent row is
  none so an older terminal is not sent a Sixel DCS. A query can upgrade.
  ConPTY answers DA1 itself; that reply is not used as an identity, but a
  feature-4 bit in it is treated as a Sixel upgrade, which may be wrong
  when ConPTY’s DA1 does not describe the outer terminal.
- **Alacritty** has no Kitty, Sixel, or iTerm2 image protocol.
- **VTE** has experimented with Sixel. Kitty graphics are not implemented.
  The silent row is none.
- **tmux** does not draw images. Kitty sequences need
  `set -g allow-passthrough on` (tmux 3.3a and later) and are wrapped in
  the `DCS tmux;` passthrough. Placeholders are used so a pane redraw keeps
  the picture attached to cells. Sixel is not wrapped: tmux 3.3 forwards a
  Sixel DCS on its own, and wrapping it hides the sequence from that path.
  OSC 1337 is wrapped. The silent row is none. A passthrough query that
  gets no answer leaves graphics off, which is what happens when
  passthrough is disabled. tmux also has to pass truecolor through
  (`RGB` / terminal-overrides) or the placeholder’s 24-bit image id is
  meaningless to the outer terminal. daifuku emits that color even on the
  8-color tmux row.
- **GNU screen** is not given a passthrough wrapper. Graphics stay off
  unless `WithGraphics` names a protocol, and that override is sent raw.
  Screen does not reliably deliver Kitty, Sixel, or OSC 1337.
- **Linux console** and **Apple Terminal** have none of these protocols.
- **Cell size** is `TIOCGWINSZ` pixel fields divided by the cell grid when
  those fields are non-zero, otherwise CSI 16 t (`CSI 6 ; height ; width t`).
  Zero means unknown. Scaling then uses 8×16 and says so.
- **U+10EEEE** is one cell in Kitty and two columns in the Unicode width
  tables daifuku uses for ordinary text. Placeholder cells are stored as
  width 1. A tmux that measures that scalar as two columns will drift.

## Live check, 2026-12-09

The tables above are still a reading of published descriptions. This section
is a run of `tools/terminal-matrix` on one Linux VM, with Xvfb on display
`:99` and weston 13 (X11 backend, pixman) for foot. The graphics probe draws
a solid red 64×32 image at cell (2, 2) when a protocol is selected, and a
red-on-blue `▀` block when it is not. A picture counts only when a screenshot
of the X or Wayland window contains a red rectangle (at least 800 red pixels
and fewer than 400 blue). A fallback counts when the same grab is both red
and blue (at least 150 of each).

Installed terminals, matching the earlier matrix run:

| Program | Version |
| --- | --- |
| tmux | 3.4 (`/usr/bin/tmux`) |
| GNU screen | 4.09.01 (GNU) 20-Aug-23 |
| xterm | XTerm(390), graphics pass with `-ti vt340` |
| kitty | 0.32.2 |
| Alacritty | 0.13.2 |
| WezTerm | 20240203-110809-5046fc22 (upstream AppImage) |
| foot | 1.16.2 |

`python3 tools/terminal-matrix/run_matrix.py graphics` passed on every row:

| Terminal | Protocol reported | What the screenshot showed | Result |
| --- | --- | --- | --- |
| kitty | kitty, direct place | 11200 red pixels, 0 blue | pass |
| WezTerm | kitty, direct place | 11400 red, 0 blue | pass |
| foot | sixel | 2048 red, 0 blue (the 64×32 bitmap) | pass |
| xterm `-ti vt340` | sixel | 2073 red, 30 blue (edge pixels) | pass |
| Alacritty | none | half-block fallback, 8408 red and 7560 blue | pass |
| GNU screen | none | half-block fallback, 7609 red and 8430 blue | pass |
| kitty inside tmux, `allow-passthrough on` | kitty, passthrough, placeholders | 4996 red, 0 blue | pass |
| kitty inside tmux, `allow-passthrough off` | none | half-block fallback, 8400 red and 7560 blue | pass |

Screen ran inside xterm without `-ti vt340`, so the fallback cells were
ordinary half blocks. tmux used `default-terminal tmux-256color` and
`terminal-overrides ,*:RGB`. With passthrough off, the Kitty query got no
answer and the probe drew the text fallback. iTerm2, Windows Terminal,
Konsole, mintty, VTE, the Linux console, and Apple Terminal were not in
this run.

The same VM then ran the existing matrix (hello, keys, unicode, showcase,
paint, split, demo, mouse, color, and alternate screen) on tmux, screen,
xterm, kitty, Alacritty, WezTerm, and foot. Every check passed.

Two encoder and probe fixes came out of the failed rows of the first
graphics pass. tmux 3.4 drops a passthrough DCS that arrives in the same
read as the enter sequences, so the Kitty query is written after a short
pause. Foot 1.16.2 draws a Sixel a few pixels wide when the cursor address
and the DCS share one read, and it keeps only the last band when `$` sits
immediately before `-`. The cursor address and the DCS are now separate
writes, and a band ends with `-` alone.

## Source dates that bound the table

| Source | Date used |
| --- | --- |
| ncurses `terminfo.src` `v6_6_20261205` | File header `$Date: 2026/12/05`. Individual comments inside the file are older and are quoted with the version they name. |
| xterm ctlseqs patch 413 | 2026-12-01. |
| notcurses `TERMINALS.md` and `src/lib/termdesc.c` | Commit 2026-12-05. The table inside `TERMINALS.md` says it was established on a Debian Unstable workstation and still contains `?` cells. Those `?` cells are recorded here as unverified. |
| tcell `tscreen.go` | Commit 2026-12-06. Used for the wide-character overwrite and for `COLORTERM` / `NO_COLOR`, not as a per-emulator matrix. |
| termstandard colors README | Fetched 2026-12-06 from `master`. It is a community list. Where it conflicts with ncurses comments, the cell is `disputed`. |
| Synchronized-output adoption table | `contour-terminal/vt-extensions` `synchronized-output.md`, fetched 2026-12-06. |
| Kitty keyboard protocol and text-sizing protocol | Fetched 2026-12-06. |
| Kitty graphics protocol | <https://sw.kovidgoyal.net/kitty/graphics-protocol/>, including the Unicode placeholder section (0.28.0) and `rowcolumn-diacritics.txt`. |
| iTerm2 images | <https://iterm2.com/documentation-images.html> (OSC 1337). Kitty graphics is the 3.5 release note. |
| WezTerm image protocols | WezTerm documents Kitty graphics, Sixel, and iTerm2 inline images. |
| foot Sixel | foot’s control-sequence documentation (XTSMGRAPHICS and Sixel). |
| xterm Sixel | ctlseqs patch 413: Sixel, XTSMGRAPHICS, CSI 16 t. Feature 4 of DA1 is the vt340 bit. |
| WezTerm `docs/escape-sequences.md` | Fetched 2026-12-06 from `main`. |
| tmux.1 | Fetched 2026-12-06 from `master`. |
| GNU screen.texinfo | Fetched 2026-12-06 from `screen.git`. |
| Linux `console_codes(4)` | man-pages copy whose `.TH` date is 2021-03-22. Kernel behavior may have moved since. The Linux rows say so where it matters. |

## Sources

- ncurses snapshot: <https://github.com/ThomasDickey/ncurses-snapshots/tree/6041783de0187d84801ada80dbfc6a8d44dbe886>
- notcurses: <https://github.com/dankamongmen/notcurses/blob/365ad53bd92aa3960269f358f59b87d1b0b1ad49/TERMINALS.md>
- xterm ctlseqs: <https://invisible-island.net/xterm/ctlseqs/ctlseqs.html>
- termstandard: <https://github.com/termstandard/colors>
- Synchronized output: <https://github.com/contour-terminal/vt-extensions/blob/master/synchronized-output.md>
- Kitty keyboard protocol: <https://sw.kovidgoyal.net/kitty/keyboard-protocol/>
- Kitty text sizing: <https://github.com/kovidgoyal/kitty/blob/master/docs/text-sizing-protocol.rst>
- WezTerm sequences: <https://github.com/wez/wezterm/blob/main/docs/escape-sequences.md>
- tmux manual (source): <https://github.com/tmux/tmux/blob/master/tmux.1>
- Linux console codes: <https://man7.org/linux/man-pages/man4/console_codes.4.html>
