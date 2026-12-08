# Terminal quirks for daifuku

This catalog records terminal behavior that a pure-Go screen library has to
handle on purpose. Each entry names the affected terminals, the symptom, a
workaround, and a source. Nothing here was checked by running an emulator in
this research pass. Where two sources disagree, the entry says so.

Line numbers for ncurses refer to `misc/terminfo.src` in snapshot
`v6_6_20261205` (commit `6041783de0187d84801ada80dbfc6a8d44dbe886`, dated
2026-12-05), unless a different file is named. notcurses citations are commit
`365ad53bd92aa3960269f358f59b87d1b0b1ad49` (2026-12-05). tcell citations are
commit `5decb34426ad3892a7e382440d6567cdfe3e021e` (2026-12-06). The xterm
control-sequence text is the HTML for patch 413 (2026-12-01) at
<https://invisible-island.net/xterm/ctlseqs/ctlseqs.html>.

## Padding and delays

### Q-PAD-1. Terminfo delays are usually cost hints, except `$<…/>`

**Terminals.** Any device whose description contains `$<n>`, `$<n*>`, or
`$<n/>`. The Linux console `flash` capability is a concrete modern case.

**Symptom.** A capability string may contain a delay in milliseconds. ncurses
`tputs` turns that into padding characters or a sleep. On a terminal that
already does XON/XOFF, ordinary delays are used for cursor-motion cost and are
not transmitted. A trailing `/` forces the delay even when `xon` is set.
`$*` scales the delay by the number of lines affected.

**Workaround.** For the emulators in the compatibility matrix, treat padding
as zero. Honor a mandatory `$<n/>` only for an unknown description on a
low-speed serial line. The Linux console flash string is
`flash=\E[?5h$<200/>\E[?5l` (200 ms, mandatory). Skip that flash on known
emulators; if you emit it on the Linux console, the 200 ms is part of the
capability, not an accident.

**Sources.**

- ncurses `man/terminfo.tail`, “Delays and Padding”: `$<…>` is applied by
  `tputs`; `*` is per affected line; `/` forces the delay when `xon` is
  present; `xon` otherwise suppresses emission of padding; `pb` suppresses
  padding below a baud rate; `npc` means the terminal has no pad character.
- `terminfo.src:564-567` (full ANSI X3.64 entry): padding is omitted because
  “most terminals using the standard are fast enough not to require any —
  even at 9600 bps.”
- `terminfo.src:1004` (`linux-basic` flash) and `terminfo.src:5569`
  (`xterm-basic` flash, `$<100/>`).
- `xterm-xf86-v40` sets `npc` (`terminfo.src:5211`). kitty, alacritty, foot,
  WezTerm, and the Windows Terminal building block also set `npc`.

### Q-PAD-2. VT100 `xenl` (eat-newline) is still declared for xterm

**Terminals.** VT100 and any description that sets `xenl`, including
`xterm-basic` (`terminfo.src:5565`). The WezTerm notes from the 20230712 build
say tack “fails xenl (should be false)” while the shipped `wezterm` entry
still sets `xenl` (`terminfo.src:8617` and `:8649`). That disagreement is
unresolved here.

**Symptom.** With auto-margins and the eat-newline glitch, writing the last
column does not wrap until the next character. The cursor sits on the last
column in a “weird state.” The Concept terminal left the cursor at the
beginning of the next line instead; vi before 3.7 mishandled the VT100 form.

**Workaround.** When `xenl` is set and a character is written in the last
column, follow it immediately with CR LF and treat the cursor as column 1 of
the next line. The terminfo comment says `am` should be set whenever `xenl`
is. The 20240203 WezTerm wraptest note says erasures (EL, ED, DCH, ICH, ESC)
do not cancel a pending wrap (`terminfo.src:8599`). A library that assumes
“erase cancels pending wrap,” which is xterm’s behavior in that test, will
desync on that WezTerm build.

**Sources.** `terminfo.src:2448-2455`; `man/terminfo.tail` “Glitches and Brain
Damage” (`xenl`); `terminfo.src:5565`, `:8596-8599`, `:8617`, `:8649`.

## Attribute reset (`sgr0` and SGR)

### Q-SGR-1. Published `sgr0` strings reset more than attributes

**Terminals.** Linux console, xterm and the descriptions copied from it,
VT100-style entries that append SI (`^O`).

**Symptom.**

- `klone+sgr`, which the Linux console building block uses, sets
  `sgr0=\E[0;10m` (`terminfo.src:439`). Parameter 10 is “primary font” in
  ECMA-48. On the Linux console it resets the selected mapping, the display
  control flag, and the toggle meta flag (`console_codes(4)`). Sending it
  while the console is in UTF-8 mode changes how subsequent bytes are mapped.
- The current `linux2.6` override is `sgr0=\E[m\017` and an `sgr` that still
  begins `\E[0;10` and ends with SO/SI (`terminfo.src:1115-1117`). SI (`^O`)
  selects G0. The terminfo comment for VT102 clones says PC emulators that
  ignore `^N`/`^O` paint SI as the CP437 snowflake (byte 0x0F) after every
  highlight change (`terminfo.src:2698-2707`, entry `vt102-nsgr`).
- `xterm-basic` uses `sgr0=\E(B\E[m` (`terminfo.src:5580`). `ESC ( B`
  designates US-ASCII into G0, which is what leaves the VT100 alternate
  character set. The same bytes are in kitty, foot, WezTerm, and many other
  entries copied from xterm.

**Workaround.** Emit `CSI 0 m` for “all attributes off.” Emit `ESC ( B` only
when leaving a VT100 alternate character set that this process turned on with
`ESC ( 0`. Emit SI/SO only when using the Linux console’s ACS, and do not
emit SGR 10 as part of a general reset. ncurses already rewrites `sgr0` for
termcap clients when the string’s only extra effect is leaving ACS
(`ncurses/tinfo/trim_sgr0.c` around the comment that begins “While 'sgr0' is
the same as termcap 'me'”).

**Sources.** `terminfo.src:431-439`, `:1111-1117`, `:2698-2707`, `:5549-5551`,
`:5580`; Linux `console_codes(4)` SGR list (man-pages copy dated 2021-03-22);
`trim_sgr0.c` in the same ncurses snapshot.

### Q-SGR-2. SGR 21 is not “bold off”

**Terminals.** xterm versus the Linux console, and any emulator that picked
one of those meanings.

**Symptom.** xterm documents SGR 21 as doubly underlined (ECMA-48 3rd edition)
and SGR 22 as “normal (neither bold nor faint).” The Linux console man page
says SGR 21 sets underline, and that before Linux 4.17 the same parameter set
normal intensity, “as is done in many other terminals.” SGR 22 is normal
intensity there too. An application that sends 21 to clear bold gets a double
underline on xterm and, on older Linux consoles, a reset that does not match
xterm.

**Workaround.** Clear bold and faint with SGR 22. Clear underline with SGR 24.
Use SGR 21 only when double underline is intended and the terminal is known to
implement the ECMA-48 3rd meaning.

**Sources.** xterm ctlseqs, patch 413, CSI `Pm m`: Ps 21 and Ps 22.
`console_codes(4)` SGR table, parameters 21 and 22.

### Q-SGR-3. Linux console color collides with underline and dim

**Terminals.** Linux console.

**Symptom.** `linux-basic` sets `ncv#18` (`terminfo.src:999`). In the terminfo
bitmask, bit 1 (value 2) is underline and bit 4 (value 16) is dim, so 18 means
those two attributes cannot be combined with color. The console man page says
half-bright and underscore are simulated with color. Setting a real color
replaces that simulation.

**Workaround.** On the Linux console, draw underline and dim as themselves
only when the cell has no explicit indexed color, or accept that they collapse
into the color simulation. Do not promise independent underline-plus-color the
way xterm provides it.

**Sources.** `terminfo.src:999`; `man/terminfo.tail` `no_color_video` table;
`console_codes(4)` SGR 2 and 4.

### Q-SGR-4. GNU screen used SGR 3 as standout for decades

**Terminals.** GNU screen 4.x. screen 5 changes this.

**Symptom.** screen’s internal table maps SGR 3 to standout and SGR 23 to
reset standout. ECMA-48 uses 3 and 23 for italics. screen parses those codes
itself; it does not honor the strings stored in terminfo. The ncurses
`screen+italics` fragment exists specifically to cancel `sitm`/`ritm` so
applications will not assume italics work. screen 5 (August 2024) reinterprets
SGR 3 as italics. The terminfo comment says that change will take several
years to be reliable because it overturns behavior more than thirty years old.
The default `screen` entry in this snapshot is still `use=screen4`.

**Workaround.** Inside `TERM=screen` or screen 4, do not send SGR 3 and expect
italics. Standout is the capability screen will apply. Treat italics as
available only when the description is `screen5` or the outer terminal is
reached without screen’s translation. tmux is a different program: its entry
uses `ecma+italics` and an `sgr` that emits SGR 3 for italics
(`terminfo.src:9391-9396`).

**Sources.** `terminfo.src:9031-9069`, `:9191-9195`, `:9363-9378`, `:9383-9396`.

### Q-SGR-5. “Original pair” is not white-on-black

**Terminals.** ECMA-48 color terminals versus ANSI.SYS-style consoles.

**Symptom.** `klone+color` resets with `op=\E[37;40m`, which forces white on
black (`terminfo.src:477`). `ecma+color` uses `op=\E[39;49m` and sets `AX`
(default foreground and background). The terminfo comment says many “ANSI”
terminals do not understand `op` of the 39/49 form. xterm, kitty, foot, and
WezTerm entries use 39/49.

**Workaround.** On any terminal with `AX` or a known modern emulator, reset
colors with `CSI 39;49 m`. Use `CSI 37;40 m` only for a description that is
actually an ANSI.SYS clone without default-color support.

**Sources.** `terminfo.src:468-483`, `:5571`, `:8210`.

## Color, palette, and background-color erase

### Q-COLOR-1. `TERM` and terminfo `RGB` under-report truecolor

**Terminals.** Widespread. Documented examples: Kitty, Alacritty, Contour,
WezTerm, iTerm2, and foot are described by notcurses as always having 24-bit
color, while many installs still advertise `TERM=xterm-256color`, which has
no `RGB` capability. Konsole hardcodes `TERM` to `xterm` and later
`xterm-256color` (`terminfo.src:6713-6718`). WezTerm’s tested builds set
`TERM=xterm-256color` (`terminfo.src:8614`). tmux’s own man page says it
initializes `TERM` to `screen`.

**Symptom.** A library that trusts `TERM` alone picks 256-color indexed
sequences, or 8-color, on a terminal that would accept `38;2;…`. The reverse
also happens: `COLORTERM` can be set in a shell rc for a terminal that does
not implement the sequences. `COLORTERM` is not forwarded by sudo or ssh
unless the administrator adds it to `SendEnv`, `AcceptEnv`, and `env_keep`.

**Workaround.** See `recommendations.md`. Short version: a built-in identity
table outranks `TERM`; `COLORTERM=truecolor`, `24bit`, or `direct` is a hint
for the semicolon form of direct color; `NO_COLOR` forces monochrome (tcell
does this). Confirm with a timed query only when the process can read the
terminal without blocking startup.

**Sources.** notcurses `TERMINALS.md` “The COLORTERM environment variable”
and the “24-bit RGB” section; termstandard colors README, “Checking for
COLORTERM” (<https://github.com/termstandard/colors>); tcell `tscreen.go`
environment override (the `COLORTERM` / `NO_COLOR` / `TCELL_TRUECOLOR` block);
tmux.1 “GLOBAL AND SESSION ENVIRONMENT” (`TERM` set to `screen`) and the `Tc`
/ `RGB` terminal-override text; `terminfo.src:6713-6718`, `:8614`.

### Q-COLOR-2. Semicolon and colon direct-color syntax are both in the wild

**Terminals.** xterm, Konsole, VTE, iTerm2, Alacritty, foot, WezTerm, and the
descriptions derived from them.

**Symptom.** ECMA-48 / ITU T.416 use colon subparameters and a color-space id:
`CSI 38:2::R:G:B m` (empty color-space field). xterm’s original implementation
used semicolons: `CSI 38;2;R;G;B m`. ncurses records that the 2006 Konsole
patch noticed the colon requirement and shipped semicolons anyway, and that
Konsole accepted only semicolons until mid-2022 (`terminfo.src:5703-5731`).
Current ncurses building blocks:

| Building block | Syntax | Used by (this snapshot) |
| --- | --- | --- |
| `xterm+direct` | `38:2::R:G:B` | `xterm-direct`, `iterm2-direct`, `konsole-direct`, `foot-direct`, `wezterm-direct`, `tmux-direct`, `ms-terminal-direct` |
| `xterm+direct2` | `38:2:R:G:B` (no empty color-space field) | `kitty-direct` |
| `xterm+indirect` | `38;2;R;G;B` | `vte-direct`, `alacritty-direct`, `nsterm-direct`, `st-direct` |

`xterm+direct2` also special-cases color numbers 0 through 7 as ANSI SGR
30–37 / 40–47 (`terminfo.src:5695-5696`). notcurses warns that sending those
low “RGB” values through `xterm-direct`’s `setaf` yields a bright ANSI color
instead of a near-black direct color.

WezTerm’s escape-sequence document accepts both `CSI 48:2::R:G:B m` and
`CSI 48:2:R:G:B m`, and adds a nonstandard `48:6` RGBA form.

**Workaround.** Keep the wire format in the per-terminal table. For an unknown
terminal that only has `COLORTERM` as evidence, send the semicolon form; that
is the form Konsole required until mid-2022 and the form tmux’s man page
shows (`\e[38;2;255;255;255m`). Send the colon form with an empty color-space
field when the identified terminal’s description uses `xterm+direct`. Do not
route colors 0–7 through the indexed branch of `xterm+direct2` if the
application asked for an RGB triple.

**Sources.** `terminfo.src:5624-5749`, `:8198-8201`, `:8388-8392`; notcurses
`TERMINALS.md` “24-bit RGB”; WezTerm `docs/escape-sequences.md` (CSI 48:2 and
48:6); tmux.1 `Tc` paragraph; termstandard colors README support list
(delimiters per emulator). The termstandard list is a community inventory, not
a test log from this research.

### Q-COLOR-3. Background-color erase (`bce`) is per terminal and per multiplexer

**Terminals.** xterm (capability set), kitty (capability absent), Linux
console (regressed in 2.6.26), Apple Terminal (historical bug, later fixed in
the description), GNU screen (off unless configured), tmux (absent from the
ncurses `tmux` description).

**Symptom.** When `bce` is set, EL, ED, and similar erasures paint the current
background. When it is absent, they paint the default background and leave a
rectangle that does not match the colored cells around it. ncurses describes
this in `terminfo.5` under `back_color_erase`.

Specific records:

- `xterm-basic` sets `bce` (`terminfo.src:5565`).
- kitty’s common entry does not set `bce`. notcurses says kitty is the only
  terminal it knows that lacks `bce`, and that notcurses never relies on
  `bce`.
- `linux-basic` sets `bce` (`terminfo.src:998`). A separate entry
  `linux2.6.26` cancels it, citing a kernel change that broke the model
  (`terminfo.src:1154-1161`, Novell bug 418613 and the linked LKML threads).
  The default `linux` name in this snapshot does not use `linux2.6.26`. Which
  current kernels still honor `bce` was not retested here.
- Apple Terminal on Mac OS X 10.4 had a `bce` bug described as fixed by 10.5
  (`terminfo.src:3313-3317`). The current `nsterm` chain includes
  `nsterm-bce`. El Capitan testing said ED/EL/ECH indexing passed and the
  repeat test failed (`terminfo.src:3644-3645`).
- The default `screen` description does not set `bce`. screen has supported
  the feature since 3.9.13 when `.screenrc` contains `bce on` and `defbce on`,
  and the description is `screen-bce` (`terminfo.src:9115-9118`, `:9294-9306`).
- The ncurses `tmux` entry is built on `screen-base`, which does not set
  `bce`. notcurses mentions a `tmux-256color-bce` name; that name is not in
  this ncurses snapshot. Live tmux behavior is unverified here.

**Workaround.** If the identified terminal’s table says `bce` is absent or
unknown, clear a region by writing spaces that carry the desired background.
Use EL/ED for a known-`bce` terminal when the current background is the one
you want to paint. Inside screen or tmux, assume `bce` is off unless the
inner description is one that explicitly sets it.

**Sources.** `man/terminfo.tail` `back_color_erase`; the terminfo lines above;
notcurses `TERMINALS.md` Kitty section.

### Q-COLOR-4. Palette programming is not one sequence

**Terminals.** xterm versus the Linux console, and terminals whose `initc` is
cancelled in terminfo.

**Symptom.** xterm reprograms a palette slot with OSC 4
(`initc=\E]4;%p1%d;rgb:…`) and resets the palette with OSC 104
(`terminfo.src:5612-5617`, `:5640-5641`). The Linux console uses a different
OSC, `\E]P` plus a hex nibble and RRGGBB, and resets with `\E]R`
(`terminfo.src:1054-1058`). The 2007 terminfo note says that, aside from rxvt
2.7.x, the other terminals which accepted 256-color `setaf` did not implement
`initc`, so those entries cancel it (`terminfo.src:5662-5665`). Windows
Terminal test notes from the 1.9 / 1903 era say OSC 104 did not reset the
palette (`terminfo.src:4932`, `:4994`). The current `ms+terminal` block still
cancels `oc` (`terminfo.src:5003`). Kitty’s default background is a special
case: an RGB background equal to the configured default is drawn as the
default, including its transparency. notcurses detects that color and, on
kitty only, changes one channel by 1 before emitting it.

**Workaround.** Do not send OSC 4 to a terminal whose table has no `initc`.
On the Linux console, use the `\E]P` / `\E]R` pair if palette edits are
required. Treat “reset to the user’s theme” as OSC 104 only where `oc` is
that sequence. On kitty, avoid emitting the exact default background RGB when
transparency matters.

**Sources.** `terminfo.src:1049-1058`, `:5610-5669`, `:4994`, `:5003`;
notcurses `TERMINALS.md` Kitty section, citing
<https://github.com/kovidgoyal/kitty/issues/3185> and notcurses issue 1117.

### Q-COLOR-5. Linux console “truecolor” is quantized

**Terminals.** Linux virtual console.

**Symptom.** `console_codes(4)` says SGR 38 and 48 are followed by 256-color
or 24-bit parameters “shoehorned into 16 basic colors” for foreground and
into 8 background colors (before Linux 3.16, SGR 38 was underscore plus
default foreground). notcurses says exporting `COLORTERM=24bit` and sending
RGB does produce output, downsampled to a 256-slot palette, with less
flexibility for backgrounds, and that a 256-glyph font allows 16 colors while
a larger font allows 8. The termstandard inventory calls the framebuffer
console partial since Linux 3.16 and “downgraded to 16 foregrounds and 8
backgrounds.” These three descriptions do not match each other exactly. This
research did not retest a kernel.

**Workaround.** On the Linux console, draw with the 8- or 16-color set. If
RGB sequences are sent, expect quantization and do not use the result as a
truecolor probe.

**Sources.** `console_codes(4)` SGR 38/48; notcurses `TERMINALS.md` “The Linux
console”; termstandard colors README, “Partial Support.”

### Q-COLOR-6. Apple Terminal truecolor is disputed in the sources

**Terminals.** Apple Terminal.app.

**Symptom.** ncurses comments after the 6.1 release, and a review after 6.2,
say Terminal.app recognizes neither direct-color form. The named builds are
Catalina 10.15.5 (Terminal.app 2.10 build 433) and Mojave 10.14.6 (2.9.5
build 421.2). An earlier line says direct color was “reportedly” present in
Mojave and was untested. notcurses’ table says `TERM=xterm-256color` with
“No RGB.” The termstandard inventory, as fetched for this research, lists
Terminal.app under full truecolor support “since MacOS 26.” The current
`nsterm` alias follows `nsterm-build472` (“Terminal.app in MacOS 26.6.2”) and
does not use `xterm+direct`. `nsterm-direct` exists and uses the semicolon
form. This research did not run Terminal.app.

**Workaround.** Do not enable direct color for Apple Terminal from `TERM`
alone. Until a probe on macOS 26 is recorded, keep the built-in table at
256 colors for `TERM_PROGRAM=Apple_Terminal`.

**Sources.** `terminfo.src:5747-5766`, `:3692-3698`; notcurses `TERMINALS.md`
table row for Terminal.app; termstandard colors README, “Fully Supporting.”

## Mouse protocols

xterm’s ctlseqs (patch 413) splits mouse tracking into a protocol (which
events) and an encoding (how the bytes look). The constants it lists are 9,
1000, 1001, 1002, 1003, 1005, 1006, 1015, and 1016. Focus reporting is 1004
and is allowed in combination with the others.

### Q-MOUSE-1. Legacy encodings share a prefix and a 223-column ceiling

**Terminals.** Anything implementing the X10/X11 mouse report, including the
Linux console’s xterm-compatible reports (generated only when a userspace
daemon such as gpm injects them).

**Symptom.**

- Mode 9 (X10) reports a button press only: `CSI M Cb Cx Cy`, six bytes.
  There is no release report.
- Mode 1000 adds release and modifiers. Any button release is encoded with
  the low two bits equal to 3, so the report does not say which button came
  up. Modifiers are added into the button byte: shift 4, meta 8, control 16.
  ncurses’ decoder comments that xterm itself usually does not emit those
  modifiers because its translations bind shift and control to other actions;
  other emulators do emit them.
- Coordinates are `value+32` in one byte. The largest encodable position is
  223 (255−32). The origin is 1,1.
- Mode 1002 (button-event) adds 32 to the button code for motion into a
  different cell while a button is held. Mode 1003 reports motion with no
  button down. Both can flood the input stream.
- Mode 1001 (highlight tracking) is a different report shape and is the wrong
  protocol for a widget library. Kitty 0.13.3 test notes say highlight
  tracking “does not work; terminal hangs” (`terminfo.src:8131`).

**Workaround.** Leave modes 9 and 1001 off. Use 1000 only as a fallback when
1006 is known to be missing. Prefer 1002 over 1003 unless the application
asked for hover. notcurses sends xterm’s shift-escape override before enabling
mouse (`CSI > 1 s` in `mice.c`) so that shift can still perform the
terminal’s selection action.

**Sources.** xterm ctlseqs, “Mouse Tracking,” “X10 compatibility mode,”
“Button-event tracking,” “Any-event tracking”; `terminfo.src:6095-6164`,
`:6194-6201`, `:8131`; `console_codes(4)` “Mouse tracking”; ncurses
`ncurses/base/lib_mouse.c` `decode_xterm_opcode` comment that release is not
per-button in the X10 encoding.

### Q-MOUSE-2. UTF-8 mouse (1005) and urxvt mouse (1015) alias other sequences

**Terminals.** xterm (both modes exist; 1015 is documented as not
recommended). urxvt originated 1015.

**Symptom.** Mode 1005 encodes coordinates as UTF-8 so the maximum position
rises from 223 to 2015. Bytes above 95 are extra UTF-8 bytes. Applications
that are not reading UTF-8, and applications that are, both get confused;
positions outside (160,94) can look like one UTF-8 character. The bytes also
do not survive `luit` unchanged. Mode 1015 prints the same X10 button code and
coordinates as decimal parameters ending in `M` (`CSI Cb ; Cx ; Cy M`). xterm
says `CSI M` can be mistaken for DL (delete lines), the highlight form `CSI T`
can be mistaken for SD, and 1015 “is not an improvement over 1006.”

**Workaround.** Do not enable 1005 or 1015. Parse 1006 only.

**Sources.** xterm ctlseqs, “Extended coordinates,” subsections UTF-8 (1005),
SGR (1006), and URXVT (1015). ncurses `terminfo.src:6203-6228` records the
same 1005 criticism and introduces 1006 (patch 277, 2012-01-07) as the fix
for button-release ambiguity.

### Q-MOUSE-3. SGR 1006 is the encoding to implement; 1016 changes the unit

**Terminals.** xterm and the descriptions that `use=xterm+sm+1006` (Alacritty,
kitty, foot, WezTerm, iTerm2 from the 3.1.6 era, VTE from the 2014 entry,
Konsole from the 2.10 note, Windows Terminal’s current building block). Apple
Terminal’s `nsterm-build400` adds `xterm+sm+1006`. The El Capitan notes, one
step earlier, say normal, any-event, and button-event mouse work and do not
mention SGR (`terminfo.src:3648-3650`, `:3684-3687`).

**Symptom.** 1006 reports `CSI < Cb ; Cx ; Cy M` for press and the same with a
final `m` for release. Coordinates are decimal and are not limited to 223.
The button value does not add 32. Motion still adds 32 to the button value in
the usual way (implementations follow xterm; this research did not re-read
every emulator). Mode 1016 uses that same grammar with pixel coordinates
instead of cells. notcurses queries 1016 with `CSI ? 1016 $ p` and only then
emits 1016 (`termdesc.c`, `mice.c`).

**Workaround.** Enable one tracking mode (1002 by default) and encoding 1006:
`CSI ? 1002 h` and `CSI ? 1006 h`. Enable 1016 only after a positive DECRQM
response and only if the application wants pixels. Disable with the matching
`l` sequences on shutdown, 1006 included, so a later process does not have to
parse SGR reports it did not ask for.

**Sources.** xterm ctlseqs SGR (1006) and SGR-Pixels (1016);
`terminfo.src:6224-6226`; notcurses `src/lib/termdesc.c` (`PIXELMOUSEQUERY`)
and `src/lib/mice.c`; notcurses `src/lib/internal.h` mouse-mode macros.

### Q-MOUSE-4. Focus events use `CSI I` and `CSI O`

**Terminals.** xterm (mode 1004). ncurses records that some emulators
implement focus in/out incorrectly and interfere with applications, pointing
at a bug-ncurses report from October 2023 (`terminfo.src:6187-6192`). Kitty
0.19.1 test notes say mouse focus in/out did not work (`terminfo.src:8129`).
Foot 1.8.2 notes say any-event and button-event modes did not report focus
(`terminfo.src:8384-8385`). Windows Terminal 1.21 notes say focus events
appear, but not inside the vttest screen, “like VTE” (`terminfo.src:4885`).

**Symptom.** When mode 1004 is set, xterm sends `CSI I` on focus in and
`CSI O` on focus out. Those two-byte sequences are easy to confuse with other
CSI sequences if the parser is sloppy, and a terminal that sends them without
the application enabling 1004 will inject them into ordinary input.

**Workaround.** Enable 1004 only when focus events are wanted. Require the
full `CSI I` / `CSI O` with no further parameters, and ignore the events when
the mode was not enabled. The ncurses extended capability is `fe` / `fd` with
`kxIN=\E[I` and `kxOUT=\E[O`.

**Sources.** xterm ctlseqs “FocusIn/FocusOut”; `terminfo.src:6187-6192`,
`:4885`, `:8129`, `:8384-8385`.

## Alternate screen and DEC private modes

### Q-MODE-1. Mode 1049 is the alternate-screen pair to send

**Terminals.** xterm, and every description that `use=xterm+alt1049`. Known
exceptions and historical failures are below.

**Symptom.** xterm defines three related modes:

- 47 switches to the alternate screen buffer. It may be disabled by the
  `titeInhibit` resource. It does not, by itself, save the cursor and clear.
- 1047 uses the alternate screen. On reset, xterm returns to the normal
  buffer and clears the screen first if it was on the alternate buffer.
- 1048 saves or restores the cursor the way DECSC/DECRC do.
- 1049 saves the cursor, switches to the alternate screen, and clears it.
  Reset restores the cursor and the normal screen. xterm says to use 1049
  with terminfo applications rather than mode 47. `titeInhibit` disables
  these.

The ncurses building blocks match that split: `xterm+alt47` is
`smcup=\E7\E[?47h` and `rmcup=\E[2J\E[?47l\E8` (save cursor, switch, and on
exit clear then switch then restore). `xterm+alt1049` is
`smcup=\E[?1049h`, `rmcup=\E[?1049l` (`terminfo.src:5481-5485`).

Recorded failures:

- Apple Terminal on El Capitan (build 361): modes 47/48 worked; 1047 did not
  restore the cursor; 1049 did not restore screen contents. The notes say
  “do not use” (`terminfo.src:3651-3654`). `nsterm-build440` (macOS 11.6.8)
  adds `xterm+alt1049` on top of that chain (`terminfo.src:3689-3690`). Whether
  the El Capitan failure is gone was not retested here. The current `nsterm`
  alias follows build 472, which follows 440, so the description now claims
  1049.
- Konsole’s early notes say mode 1049 was recognized and implemented as a
  duplicate of mode 47; a later update says 1049 works
  (`terminfo.src:6731-6747`). The current `konsole-base` description is based
  on `xterm-r6` plus other blocks; this research did not expand every `use=`
  line to prove `smcup`. Treat current Konsole 1049 as supported by the later
  note, with the early bug as history.
- Windows Terminal 1.9 (2021 test): modes 47/48 and 1047/1048 failed; 1049
  worked (`terminfo.src:4947-4948`). The 1.21 notes say the cursor position
  after the alternate screen is correct for 1049 and not otherwise
  (`terminfo.src:4886`).
- The default `linux` description does not include `xterm+alt1049`. A separate
  `linux-alt1049` entry exists because “Linux 7.0 (expected in April 2026)
  supports alternate-screen switching,” and the maintainer wrote on 2026-11-28
  that the Linux 7.1 features “largely are ignored” (`terminfo.src:1043-1045`,
  `:1146-1152`).

**Workaround.** Send `CSI ? 1049 h` to enter and `CSI ? 1049 l` to leave.
Do not send 47 or 1047 in addition. On the Linux console’s default `linux`
description, skip the alternate screen. If `titeInhibit` is set in xterm, the
mode is a no-op; the library cannot detect that from `TERM`.

**Sources.** xterm ctlseqs CSI `? Pm h` / `? Pm l` for Ps 47, 1047, 1048,
1049; `terminfo.src:5476-5485` and the terminal notes cited above.

### Q-MODE-2. Bracketed paste

**Terminals.** xterm since patch 203 (May 2005). The `bracketed+paste`
fragment is pulled in by the current descriptions for xterm, kitty,
Alacritty, foot, WezTerm, iTerm2, VTE (via `vte-2014`), Konsole, Windows
Terminal, tmux, and screen’s base entry. Apple Terminal’s `nsterm-build309`
adds it (`terminfo.src:3623-3625`).

**Symptom.** With mode 2004 set, pasted text is wrapped in `CSI 200 ~` …
`CSI 201 ~`. If the application does not turn the mode on, paste arrives as
keystrokes. If it turns the mode on and does not recognize the brackets, the
brackets themselves appear as input. The terminfo names `BD`, `BE`, `PS`, and
`PE` come from vim (`terminfo.src:6056-6065`).

**Workaround.** Enable `CSI ? 2004 h` on terminals whose table includes the
feature, except GNU screen. Screen 4.09.01 accepts the mode and still
delivers the paste as raw text, so the screen profile leaves it off.
Treat bytes between `CSI 200 ~` and `CSI 201 ~` as a paste event, not as
typed keys. Disable with `CSI ? 2004 l` on shutdown.

**Sources.** `terminfo.src:6056-6065`; xterm ctlseqs Ps 2004.

### Q-MODE-3. Application cursor keys (DECCKM) change arrow encoding

**Terminals.** VT100 and every description whose `smkx` contains `CSI ? 1 h`.
That includes `xterm-basic` (`smkx=\E[?1h\E=`, `terminfo.src:5580`).

**Symptom.** After DECCKM is set, arrow keys send SS3 (`ESC O A` and
siblings) instead of CSI (`ESC [ A`). The VT100 terminfo commentary says
applications are expected to send `smkx` on entry and `rmkx` on exit, and
that the terminfo key capabilities match the application-mode encoding
(`terminfo.src:2470-2484`). A parser that accepts only `CSI A` misses arrows
as soon as the library enables the keypad.

**Workaround.** Parse both `ESC O A/B/C/D` and `ESC [ A/B/C/D` for arrows
whenever `smkx` might have been sent, including by a previous process that
exited without `rmkx`. Send `rmkx` (`CSI ? 1 l` plus `ESC >` on xterm) on
shutdown.

**Sources.** `terminfo.src:2470-2484`, `:5580`.

### Q-MODE-4. Synchronized output is mode 2026, and support is uneven

**Terminals.** The contour-terminal adoption table (fetched 2026-12-06) marks
support in Alacritty, foot, iTerm2, kitty, WezTerm, and Windows Terminal. It
marks Konsole and urxvt “unknown,” and VTE / GNOME Terminal “not yet.” xterm
ctlseqs patch 413 does not document Ps 2026. tmux documents a
`terminal-features` flag `sync` and a terminfo extension `Sync` that starts
or ends a synchronized update, meaning tmux can drive the feature on an outer
terminal that has it. Whether a program inside tmux can set mode 2026 itself
was not verified here.

**Symptom.** `CSI ? 2026 h` tells the emulator to keep showing the previous
frame until `CSI ? 2026 l`. The adoption document says there is no consensus
timeout; a crash that never sends the reset depends on the emulator to unlock.
notcurses probes with `CSI ? 2026 $ p` and comments that Konsole and
Terminal.app fail to consume that query (`termdesc.c`, `SUMQUERY`). A missing
reply is therefore not proof that the mode is absent, and a query that the
terminal does not consume can echo onto the screen or sit in the input buffer.

**Workaround.** Emit 2026 only for terminals in the “supported” column of that
table, or after a DECRQM reply of 1 or 2. Always pair the enable with a
disable at the end of the frame. Do not wait indefinitely for the probe.
Leave the mode off for VTE until the adoption table or a recorded probe says
otherwise.

**Sources.** <https://github.com/contour-terminal/vt-extensions/blob/master/synchronized-output.md>;
WezTerm `docs/escape-sequences.md` (“DECSET 2026”); notcurses `termdesc.c`
`SUMQUERY`; tmux.1 `terminal-features` entry `sync` and the `Sync` extension;
xterm ctlseqs patch 413 (no Ps 2026 in the private-mode list that was
searched).

### Q-MODE-5. Kitty keyboard protocol versus `modifyOtherKeys`

**Terminals.** Kitty implements the protocol and documents it. notcurses sends
`CSI ? u` as a support query and `CSI = 27 u` to request flags 1, 2, 8, and
16 after a push (`termdesc.c`). Which other emulators answer that query was
not established in this research. Foot, WezTerm, and others are widely
reported to implement it; that is not a citation, so the matrix marks them
unverified.

**Symptom.** Legacy function keys overlap printable sequences: the Esc key is
the byte 0x1B, and Alt+[ looks like CSI. Kitty’s progressive-enhancement
request is `CSI = flags ; mode u`. Flag 1 (disambiguate) moves Esc, Alt+key,
and Ctrl combinations onto `CSI u` forms. The protocol explicitly keeps
Enter, Tab, and Backspace on their legacy bytes under that flag so a crashed
full-screen program can still be recovered from the shell. Flag 2 adds
repeat and release. Stacks are per screen (main versus alternate) and are
pushed with `CSI > flags u` and popped with `CSI < u`. Kitty’s document lists
reasons to avoid xterm `modifyOtherKeys`, including no release events, no
way to distinguish Esc from the start of a sequence, no robust query, and an
unspecified assignment of function-key numbers.

**Workaround.** Enable the protocol only after `CSI ? u` returns flags, or
for an identity that the built-in table marks as implementing it. Push on
the alternate screen and pop on exit so the main screen’s mode is restored.
Do not send xterm’s `CSI > 4 ; 2 m` (`modifyOtherKeys` mode 2) in the same
session. notcurses does send `XTMODKEYS` (`CSI > 2 ; 1 m` and `CSI > 4 ; 2 m`)
before the kitty request; daifuku should not copy that combination until a
probe shows a terminal that needs both.

**Sources.** Kitty keyboard protocol,
<https://sw.kovidgoyal.net/kitty/keyboard-protocol/>, sections “Progressive
enhancement,” “Disambiguate escape codes,” and “Why xterm’s modifyOtherKeys
should not be used” (page fetched 2026-12-06). notcurses `termdesc.c` macros
`KKBDSUPPORT`, `KKBDQUERY`, `XTMODKEYS`.

## UTF-8 line drawing and width

### Q-UTF-8-1. ncurses refuses VT100 ACS on the Linux console and some screen setups

**Terminals.** Linux console; GNU screen when `TERMCAP` contains `screen` and
`hhII00` and the ACS strings use SI/SO.

**Symptom.** In a UTF-8 locale, the VT100 alternate character set
(`ESC ( 0`, or SI/SO) does not produce reliable line drawing. ncurses
`_nc_locale_breaks_acs` returns true when `NCURSES_NO_UTF8_ACS` is set, when
the terminfo numeric extension `U8` is positive (`linux-basic` sets `U8#1`),
when `TERM` contains `linux`, or for the screen `TERMCAP` case above
(`ncurses/tinfo/lib_setup.c`). The Linux 2.6 notes describe an optional
kernel feature, `CONFIG_CONSOLE_TRANSLATIONS`, that controls both SI/SO line
drawing and part of the Unicode mapping (`terminfo.src:1084-1110`).

**Workaround.** In a UTF-8 locale, draw box characters as Unicode (U+2500 and
the rest) on xterm-class emulators. On the Linux console, use the console’s
ACS (`U8` says the locale breaks ACS, which is why ncurses switches to UTF-8
line drawing when the locale is UTF-8 — read the flag as “ACS is unreliable
here,” and test both fonts). Provide `NCURSES_NO_UTF8_ACS`-style override so
a user can force one or the other. The exact ncurses polarity is “breaks
ACS, so use UTF-8 line drawing”; daifuku should document its own flag in
those words after the behavior is implemented.

**Sources.** `lib_setup.c` `_nc_locale_breaks_acs`; `terminfo.src:999`,
`:1082-1117`.

### Q-UTF-8-2. Width tables disagree, including with `wcwidth`

**Terminals.** All of them. Concrete records: notcurses lists U+00AD SOFT
HYPHEN as a character some terminals give a cell and some do not, plus a
short list of other problematic code points (U+070F, U+06DD, U+08E2, U+FDFD,
U+2044). notcurses tells iTerm2 users to enable “Use Unicode version 9+
widths” and “Support variation selector 16 making emoji fullwidth.” xterm has
read-only private modes 1021 (`cjkWidth`), 1022 (`emojiWidth`), and 1023
(`privateWidth`) reflecting resources that change width; an application cannot
set them. Kitty’s text-sizing protocol exists because Unicode assigns new
widths over time and because glibc `wcwidth` gives precomposed Indic vowels
a different width from the decomposed sequence.

**Symptom.** The application and the emulator advance the cursor by different
amounts. The next line’s cells land in the wrong columns. Overwriting a
double-width character with two narrow ones, or the reverse, leaves a ghost
of the previous cell. tcell works around the ghost by writing two spaces and
two backspaces before a wide rune (`tscreen.go`, the comment that begins
“Clobber over any content in the next cell”).

**Workaround.** Pick one width algorithm, name the Unicode version it
implements, and use it for the library’s own cursor accounting. Offer the
kitty text-sizing protocol (`w` parameter) when a query says the terminal
supports it, so the terminal is required to use the application’s widths.
Where that protocol is absent, accept visible desync on ambiguous-width
characters, emoji presentation (VS16), and ZWJ sequences, and cover them with
the probe in `recommendations.md` rather than with a silent heuristic. The
tcell two-space overwrite is a reasonable local mitigation for the ghost-cell
symptom; it was not retested here.

**Sources.** notcurses `TERMINALS.md` “Problematic characters” and the iTerm2
section; xterm ctlseqs Ps 1021, 1022, 1023; Kitty
`docs/text-sizing-protocol.rst`, “Fixing the character width issue” and the
paragraph that begins “this algorithm deliberately differs from the
`wcwidth()` of the C library”; tcell `tscreen.go` wide-rune overwrite.

### Q-UTF-8-3. rxvt’s query replies are not ST-terminated

**Terminals.** rxvt and urxvt, as identified by notcurses when `TERM` starts
with `rxvt`.

**Symptom.** notcurses comments that rxvt’s palette replies end with a bare
ESC rather than BEL or ST, that `oc` does not reset the palette, and that
rxvt cannot be identified by a device-attributes query, so notcurses keys off
`TERM` and skips the usual identification requests.

**Workaround.** If `TERM` starts with `rxvt`, do not run the generic query
state machine. Either special-case the bare-ESC terminator or skip palette
queries.

**Sources.** notcurses `src/lib/termdesc.c`, `unix_early_matches`.

## Queries that hang, echo, or get answered by the wrong layer

### Q-QUERY-1. A blocking read for DA1 hangs the process

**Terminals.** Any terminal that does not answer Primary Device Attributes.
notcurses names ETerm as one that does not reply. The Linux console is
identified with ioctls instead, because it is not driven through the same
query path.

**Symptom.** notcurses sends DA3 (`CSI = c`), XTVERSION (`CSI > 0 q`),
XTGETTCAP, DA2 (`CSI > c`), and finally DA1 (`CSI c`). It states that no
terminal it special-cases is identified by DA1, and that DA1 is sent because
every known terminal answers with something. The same paragraph says
`notcurses_init` hangs if the terminal does not reply recognizably. XTGETTCAP
is `DCS + q` plus hex capability names plus ST. xterm answers `DCS 1 + r … ST`
for a known name and `DCS 0 + r ST` for an unknown one, and it deliberately
does not answer every terminfo capability: the interface is for special keys,
plus `Co` / `colors`, `TN` / `name`, and `RGB`.

**Workaround.** Give every query a deadline measured in tens of milliseconds,
and continue with the built-in table when it expires. Read the reply from the
same raw input stream as keys, so a late reply becomes an event instead of a
stuck read. Do not use DA1 as a lock. On Windows, notcurses notes that ConPTY
answers DA1 itself and that XTVERSION may arrive later, so the first DA1 is
not the outer terminal (`src/lib/windows.c`).

**Sources.** notcurses `TERMINALS.md` “Queries”; `termdesc.c` comments on
DA1, XTVERSION, XTGETTCAP, and DA2; xterm ctlseqs “DCS + q Pt ST”
(XTGETTCAP); `windows.c` ConPTY comment.

### Q-QUERY-2. Multiplexers answer as themselves

**Terminals.** tmux, GNU screen.

**Symptom.** tmux sets `TERM` to `screen` unless `default-terminal` changes
it, and sets `TMUX` so inner commands can address the server (tmux.1). screen
sets `STY` when attaching to an existing session (screen.texinfo). Queries
sent by the inner application are parsed by the multiplexer. Some are
answered by the multiplexer, some are dropped, and some are forwarded.
notcurses notes that screen forwards OSC 11 (background query) to the outer
terminal and answers most other queries itself. The inner program then learns
the multiplexer’s DA2, not xterm’s. ncurses encodes screen 4’s DA2 as a
regular expression matching `CSI > 83 ; 4nnn ; 0 c` (`terminfo.src:9099-9100`).

**Workaround.** If `TMUX` is set, or `TERM` is `tmux` or `tmux-*`, load the
tmux profile. If `STY` is set, or `TERM` is `screen` or `screen.*`, load the
screen profile. Do not upgrade that profile to the outer emulator’s
capabilities because an environment variable from outside happens to mention
kitty or xterm. Truecolor inside tmux additionally requires the tmux
`RGB` / `Tc` feature for the outer terminal (tmux.1; notcurses `TERMINALS.md`
tmux section). Truecolor inside screen 4 does not work; screen 5 has limited
direct color and a `truecolor` option (notcurses; `terminfo.src:9373-9374`).

**Sources.** tmux.1 “GLOBAL AND SESSION ENVIRONMENT,” `Tc`, and `RGB`;
GNU screen.texinfo references to `$STY` (the copy fetched from
`screen.git` `src/doc/screen.texinfo`); notcurses `TERMINALS.md` screen and
tmux sections and the `DEFBGQ` comment in `termdesc.c`; `terminfo.src:9099-9100`,
`:9363-9374`.

### Q-QUERY-3. Windows console needs virtual-terminal processing

**Terminals.** Windows console host and Windows Terminal, via ConPTY.

**Symptom.** Escape sequences are ignored until the output handle is in
`ENABLE_VIRTUAL_TERMINAL_PROCESSING`. notcurses also sets
`DISABLE_NEWLINE_AUTO_RETURN` and `ENABLE_VIRTUAL_TERMINAL_INPUT`. Historical
Windows Terminal 1.9 testing found CR/LF mapping bugs severe enough that the
terminfo description sets `cud1` to `CSI B` instead of a newline
(`terminfo.src:4912-4920`, `:5003`). The current description still has that
`cud1`. Those notes are from 2021 builds; a current Windows Terminal was not
retested here.

**Workaround.** On Windows, enable virtual-terminal input and output before
emitting any sequence, and keep a console-API fallback only when
`SetConsoleMode` fails. Use `CSI B` for cursor-down if the active profile is
the one derived from that terminfo block, and revisit it when a current
probe says bare LF is safe.

**Sources.** notcurses `src/lib/windows.c`; `terminfo.src:4912-4920`,
`:4997-5009`.

## Historical glitches that the current descriptions still carry

These are easy to “fix” by deleting them and then rediscover on an old
description or a multiplexer.

| Glitch | Where it still appears | Practical effect |
| --- | --- | --- |
| Magic cookie (`xmc#1`) | `vt100-nav`, a VT100 without the advanced video option (`terminfo.src:2662-2665`) | Attributes consume a column. Ignore `xmc` on every emulator in the matrix. ncurses still has the capability for hardware entries. |
| `titeInhibit` | xterm resource, wired to modes 47 and 1047–1049 | Alternate screen silently does nothing. The library cannot see the resource through `TERM`. |
| Screen hard-coded SGR table | GNU screen (`terminfo.src:9031-9069`) | Changing a terminfo string does not change what screen draws. |
| `screen` as tmux’s default `TERM` | tmux.1 | The inner application loads a description without `RGB` and with screen’s key set. |
| Bold rendered as a bright color | Documented for old iTerm (“displays bold text as red,” `terminfo.src:3723`) and implied by tmux’s `Nobr` override (“terminal does not use bright colors for bold”) | SGR 1 changes the color instead of the font weight. Clear it with SGR 22 anyway. |
| Pending wrap not cleared by erase | WezTerm wraptest note, 20240203 build (`terminfo.src:8599`) | A cell the library believes was erased is still the wrap-pending last column. |

## What this catalog does not establish

- Live behavior of any emulator on 2026-12-06. The newest primary notes are
  the ncurses snapshot of 2026-12-05, the xterm ctlseqs of 2026-12-01, and the
  upstream documents fetched the same day as this file.
- Kitty-keyboard support outside kitty itself.
- Whether Linux 7.x actually implements alternate screen. The description that
  would advertise it is not the default `linux` entry, and the maintainer
  marked the 7.1 work as largely ignored.
- A single true story for Linux console RGB quantization. See Q-COLOR-5.
- Apple Terminal truecolor on macOS 26. See Q-COLOR-6.
