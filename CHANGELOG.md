# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Rebuilt this file as a running log: every tagged release from v0.1.0 through v0.8.0 has an entry, newest first, with compare links.

## [v0.8.0] - 2026-12-30

Additive APIs since v0.7.0: Bar Chosen persistence and a frameless Selector scroll gutter. ([#31](https://github.com/IMetZach/daifuku/pull/31))

### Added

- `ui.BarOptions.Chosen` and `ui.BarOptions.HasChosen`. `Options()` records the last activated item, and `NewBar` restores that choice when `HasChosen` is true and the index is in range. The zero values leave nothing chosen, matching a freshly constructed bar.

### Fixed

- Unframed `widgets.Selector` lists reserve a one-column gutter for scroll arrows while the list can scroll, so the arrows no longer cover the end of an item description. The boxed look is unchanged. There is no new exported API.

## [v0.7.0] - 2026-12-30

Additive APIs since v0.6.0: Bar state getters and a Selector HideBox option. ([#30](https://github.com/IMetZach/daifuku/pull/30))

### Added

- `ui.Bar` getters `Left`, `Middle`, `Right`, `Items`, `Style`, `ActiveSt`, `Disabled`, and `Options`. `Active` was already public. `Items` and `Options` return copies. `Style`, `ActiveSt`, and `Disabled` return the resolved styles, including widget defaults. `Options` is a `BarOptions` snapshot a caller can pass to `NewBar` after a theme change. In this release, `Chosen` stayed runtime state and was not part of `BarOptions`.
- `widgets.SelectorOptions.HideBox` skips the selector frame. The zero value keeps the boxed look on a plane that is at least 4×4. When `HideBox` is set, rows use the full plane width so the list can sit inside an already-framed modal. Mouse handling is unchanged and still requires `WithMouse`.

## [v0.6.0] - 2026-12-30

Additive modal, selector, file browser, and editing-key APIs since v0.5.0. Existing callers keep the previous defaults. ([#29](https://github.com/IMetZach/daifuku/pull/29))

### Added

- `ui.ModalOptions.Panel` takes `PanelOptions` frame and fill styles. A zero `Panel` still paints the default focused box. `SetPanel` updates a live overlay. Overlay `SetBase` uses `Panel.Fill` when that style is set.
- `ui.Modal.Content()` is a passthrough child clipped to `InnerRect`, so content cannot paint over the frame. Drawing on `Plane` inside `InnerRect` still works. `Show` mounts overlay and content. `Hide` closes both. `Resize`, `ResizeTo`, `Place`, and `Center` remount a visible overlay and replace both handles, so callers re-read `Content()`. A same-geometry `Show` reuses both handles.
- `widgets.Selector.SetItems` replaces the item slice and clamps the selection. If the previously selected option is still present, that option stays selected and the scroll position is kept when it still shows the selection.
- `widgets.FileBrowser.Focus(name) bool` highlights a named row in the current listing, including directories and `..`. It returns false when the name is not in the current view.
- `ui.TextInputOptions.PassKeys` and `widgets.ReaderOptions.PassKeys` leave listed keys unconsumed so a host can handle them. The default still treats Ctrl-K as kill-to-end.

## [v0.5.0] - 2026-12-22

Layout, form controls, tables, and notcurses-style core features since v0.4.0. Video is not included. ([#25](https://github.com/IMetZach/daifuku/pull/25), [#26](https://github.com/IMetZach/daifuku/pull/26), [#27](https://github.com/IMetZach/daifuku/pull/27), [#28](https://github.com/IMetZach/daifuku/pull/28))

### Added

- `ui.Split` divides a `Rect` with `Fixed`, `Percent`, and `Flex` tracks, optional `Min`/`Max`, and a gap. `Grid` places children, including spans and nested grids. `NewLayout` creates child planes once; `Sync` moves and resizes them in place.
- `ui.Viewport` draws scrolling text on a caller-owned plane, with wrap, follow, max lines, scrollbars, keyboard scroll and pan, and wheel only with `WithMouse`.
- `ui.TextInput` is a one-line field with placeholder, optional mask, `MaxLen`, paste, and the same editing keys as `widgets.Reader`.
- `ui.Select` is an inline cycle picker drawn as `‹ Label: Value ›`.
- `ui.Toggle` is a compact checkbox using the CheckList glyphs `[x]` and `[ ]`.
- `ui.Form` holds labeled `TextInput`, `Select`, `Toggle`, or custom fields. Tab moves. Enter submits from any field. Validators include `Required`, `Int`, `Float`, `Regexp`, `OneOf`, `All`, and `Any`.
- `ui.Table` has a sticky header, column sort (ascending, descending, then off), and row selection (`SelectNone`, `SelectRow`, `SelectMulti`).
- `widgets.Subprocess` gains `Wait`, `Done`, `ExitCode`, `ExitState`, `Pid`, `Signal`, `Terminate`, and `Kill`. Optional stdin and separate stderr. `Close` still kills. `CloseGraceful(timeout)` asks first.
- `Screen.NewPile` starts an independent stack. Existing `Screen.NewPlane` stays in the default pile. The compositor paints piles in pile order.
- `Palette`, `DefaultPalette`, `Blend`, and `Plane.Fade` / `FadeIn` / `FadeOut` with `Snapshot` / `Restore`.
- Opt-in `WithTick(d)` delivers `TickEvent`. Idle programs do not wake unless they asked.
- Examples: `go run ./examples/layout`, `./examples/form`, `./examples/table`, `./examples/subprocess`, `./examples/piles`, and `./examples/fades`.

## [v0.4.0] - 2026-12-22

Shared UI primitives in the companion package `github.com/IMetZach/daifuku/ui`. The core module does not import it. Styles default to terminal attributes and the ANSI palette. Mouse stays opt-in via `WithMouse`. ([#24](https://github.com/IMetZach/daifuku/pull/24))

### Added

- `ui.Panel`: single-line box or `BorderNone`, optional title, focused vs unfocused styles, and `InnerRect` so children stay inside the frame.
- `ui.Bar`: full-row background, left/middle/right segments, and interactive items with keyboard and opt-in mouse.
- `ui.ProgressBar`: determinate 0..1 or current/total, optional percent and status, and an indeterminate tick.
- `ui.CheckList`: `[x]`/`[ ]` rows, arrows/`j`/`k`/page/home/end, Space/Enter, toggle-all/select-none, and opt-in click and wheel.
- `ui.ButtonBar`: Tab/Shift-Tab/Left/Right, Enter/Space, and opt-in click.
- `ui.Modal`: one centered or placed child plane. Hide closes it. Resize remounts and closes the previous plane first.
- `go run ./examples/ui` tours the set. Docs: `docs/ui.md`.

## [v0.3.0] - 2026-12-22

FileBrowser for directory listing and path picking. ([#23](https://github.com/IMetZach/daifuku/pull/23))

### Added

- `widgets.FileBrowser` lists a directory and picks a path. It draws into a plane the caller owns. The caller offers one event, draws, then flushes. Styles are configurable.
- Confirm a file, a directory, or either (`FileSelectFiles`, `FileSelectDirs`, `FileSelectBoth`). Enter a subdirectory, open the parent, toggle hidden names, and filter by name. Optional extension list and caller predicate. Size and time columns drop as the plane narrows. Keyboard, and mouse when the screen was opened with `WithMouse`.
- API: `NewFileBrowser`, `FileBrowserOptions`, `FileEntry`, `Path`, `Selected`, `SetPath`, `Reload`, `Query`, `Filtering`, `ShowHidden` / `SetShowHidden`, `Err`, `Result`, and `Reset`.
- `go run ./examples/files` is a standalone picker. The widgets tour gains a file page.

## [v0.2.1] - 2026-12-21

Patch release. There is no GitHub Release page for this tag; the notes below come from the annotated tag, merged PR #22, and the commits between v0.2.0 and v0.2.1. ([#22](https://github.com/IMetZach/daifuku/pull/22))

### Fixed

- `SIGINT`/`SIGTERM` shutdown and terminal restore no longer panic with a send on a closed `Events` channel. The input loop now stops the other producers, waits for the signal watcher, and only then closes `Events`. `Close` uses a shared stop path so EOF and `Close` can both finish shutdown. The same window existed for `SIGWINCH` resize delivery during shutdown.

## [v0.2.0] - 2026-12-10

Widgets and pixel graphics. ([#19](https://github.com/IMetZach/daifuku/pull/19), [#20](https://github.com/IMetZach/daifuku/pull/20), [#21](https://github.com/IMetZach/daifuku/pull/21))

### Added

- Companion package `github.com/IMetZach/daifuku/widgets`. The core module does not import it. Each widget draws into a caller-owned plane, takes one event through `Offer`, and leaves `Flush` to the application. Keyboard handling is on every widget. Mouse events are ignored unless the screen was opened with `WithMouse`.
- Widgets: Menu, Selector, MultiSelector, Reel, Tree, Tabs, progress bar, Plots (`Plot` and `IntPlot`), Reader, file and subprocess planes (`FDPlane`, `Subprocess`), and Pictures (`Visual`), including animated GIF frames the application steps.
- `WithGraphics` selects Kitty, Sixel, or iTerm2, or leaves detection on. A query upgrades a silent profile. Kitty inside tmux uses Unicode placeholders and a passthrough wrapper (`allow-passthrough on`). Without a protocol, pictures use half-block, quadrant, and sextant text blitters.
- Core API: `Plane.Cell`, `Plane.PutImage`, `Plane.DeleteImage`, and `Screen.CellPixels`. Also `WithGraphics`, `GraphicsNone`, `GraphicsKitty`, `GraphicsSixel`, `GraphicsITerm2`, `GraphicsAuto`, `Info.Graphics`, `Screen.DeleteImages`, `Image`, `ImageID`, `ErrNoGraphics`, and `ErrBadImage`.
- `go run ./examples/widgets` tours the widget set. `go run ./examples/graphics` draws a picture with the detected protocol, or a text blitter when the terminal has none.
- Live terminal matrix results, including graphics, are recorded in `docs/compat/matrix.md`.
- `golang.org/x/image` v0.25.0 (BSD-3-Clause) is a new dependency. Only the widgets package imports it, for WebP, BMP, and TIFF.

### Fixed

- tmux 3.4 drops a passthrough DCS that arrives in the same read as the enter sequences. The Kitty query is written after a short pause, so `allow-passthrough on` is detected and placeholders are used.
- A Sixel band ends with `-` and no `$` in front of it. Foot 1.16.2 kept only the last band when those two bytes were adjacent.
- The cursor address and the Sixel (or iTerm2) DCS are separate writes. Foot drew the 64×32 picture as a 4×32 sliver when they shared one read.

## [v0.1.0] - 2026-12-08

First release of daifuku, a pure Go, cgo-free terminal UI library (MIT). The GitHub release notes highlight mouse, grapheme clustering, and paste; the rest of this entry is the library that landed in PRs #1 through #18.

### Added

- Phase 1 screen: `Open` returns a `Screen`. `defer scr.Close()` restores the terminal, including on panic and on `SIGINT`/`SIGTERM`. `SetCell`, `SetString`, and `Clear` edit a front buffer. `Flush` writes only the cells that changed. `Events` delivers `KeyEvent`, `ResizeEvent`, and `SignalEvent`. `Style` / `Color` / `Attr` cover default, indexed, and 24-bit color plus bold, dim, italic, underline, blink, reverse, and strike. `WithoutTTY`, `WithInput`, `WithOutput`, and `WithSize` drive a screen without termios. `examples/hello` is the small demo.
- Unicode 15.0.0 grapheme-cluster width via `github.com/rivo/uniseg`. Combining marks, variation selectors, emoji, and ZWJ sequences occupy one cell. A wide cluster fills following cells with continuations.
- A curated terminal profile table. Identity prefers `WithProfile` or `DAIFUKU_PROFILE`, then `NO_COLOR`, then a multiplexer, then `TERM_PROGRAM` / `WT_SESSION`, then `TERM`. Optional time-bounded queries can upgrade an unknown row; silence never downgrades. Compiled terminfo overlays key strings only.
- Color and attribute downgrade to the selected profile, including RGB syntax, quantization, `NO_COLOR`, and `bce` vs space fill. SGR reset is `CSI 0 m`. SGR 21 is double underline when the profile implements that meaning.
- SGR mouse, bracketed paste, and focus. Tracking stays off until the application asks. `WithMouse(MouseButtons)` enables 1002 and 1006. `WithMouse(MouseAny)` enables 1003 and 1006. The Linux console and GNU screen ignore that request. Bracketed paste is a `PasteEvent`. Focus is a `FocusEvent`.
- Stackable planes. `Screen.Root` is the opaque plane existing draw calls still use. `NewPlane` adds a clipped child whose undrawn cells pass through. `SetBase`, `Erase`, `Move`, `Resize`, `SetZ`, `Raise`, and `Lower` change geometry and stacking. `Flush` flattens the tree into the same cell diff.
- Windows 10 or newer console backend. `Open` enables virtual-terminal processing. A console that cannot do that returns `ErrNoVirtualTerminal`. Modes and code pages restore on `Close`, panic, and console control events.
- Grapheme clustering detected from the terminal profile and a mode-2027 reply. `WithGraphemeClustering` overrides that choice. `Screen.StringWidth` is what `SetString` uses. Package `StringWidth` stays the clustered count. Clustering defaults on for wezterm, foot, and tmux. Other profiles measure each code point unless the mode-2027 query says clustering is set, so `👨‍👩‍👧` is 6 columns on those terminals.
- GNU screen 4.09.01 accepts `CSI ? 2004 h` and still pastes raw text, so the screen profile leaves bracketed paste off and does not report a `PasteEvent`.
- Examples and docs: `examples/showcase`, `examples/demo`, `examples/keys`, `examples/paint`, `examples/split`, `examples/unicode`, `docs/getting-started.md`, `docs/api.md`, `docs/compatibility.md`, and `docs/architecture.md`. Terminal research notes live in `docs/compat/`.
- Go 1.27. The `go` directive is major.minor only, with no `toolchain` line. CI builds and tests with `GOTOOLCHAIN=local`. Dependency licenses must stay permissive and compatible with MIT.

### Fixed

- Underline style is stored on the cell. `SetCell` previously kept the underline attribute and dropped the variant, so double and curly underlines rendered as a single underline.

[Unreleased]: https://github.com/IMetZach/daifuku/compare/v0.8.0...HEAD
[v0.8.0]: https://github.com/IMetZach/daifuku/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/IMetZach/daifuku/compare/v0.6.0...v0.7.0
[v0.6.0]: https://github.com/IMetZach/daifuku/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/IMetZach/daifuku/compare/v0.4.0...v0.5.0
[v0.4.0]: https://github.com/IMetZach/daifuku/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/IMetZach/daifuku/compare/v0.2.1...v0.3.0
[v0.2.1]: https://github.com/IMetZach/daifuku/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/IMetZach/daifuku/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/IMetZach/daifuku/releases/tag/v0.1.0
