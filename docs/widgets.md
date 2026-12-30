# Widgets

Widgets live in `github.com/IMetZach/daifuku/widgets`. The core module does not import that package. A test parses the core and fails the build if it ever does.

This is the same split ncurses uses. libcurses is the screen, and libpanel, libmenu, and libform are companion libraries a program links only when it wants them. notcurses does the same thing: the widgets in notcurses(3) are built on ncplane, and notcurses-core can be linked without them. Daifuku's planes are that core. The widget set is the companion.

Each widget draws into a plane the caller owns and takes one event at a time through `Offer`. The caller calls `Flush`. Nothing here reaches into `internal/`.

## The set

notcurses(3) lists these widgets. All of them are implemented. The behavior (keys, one open menu section, a reel that spins the focused tablet into view, a tree you can fold and search) follows that documentation. The code is original Go. notcurses is Apache-2.0 and was not copied.

| Widget | notcurses | What it does |
| --- | --- | --- |
| `Menu` | ncmenu | Bar of sections. Down or a click unrolls one. Arrows move. Shortcuts and a click choose an item. Enter is left for the application. |
| `Selector` | ncselector | One choice from a list, with a title, a secondary line, a footer, and scroll arrows. `SetItems` replaces the list and keeps the current option when it is still present. `HideBox` skips the frame so the list can fill a plane that is already inside a modal or panel. When the list can scroll without a frame, the last column is reserved for the arrows so they do not cover item text. |
| `MultiSelector` | ncmultiselector | The same list with checkboxes. Space toggles. `MaxSelected` caps how many can be checked. |
| `Reel` | ncreel | Tablets stacked on the plane. Up and Down spin. `Circular` wraps. |
| `Tree` | nctree | Outline. Right expands or steps in. Left collapses or steps out. `/` searches. `n` and `N` walk matches. |
| `Tabbed` | nctabbed | Header row and one content plane. Draw keeps the selected header on screen. |
| `Progbar` | ncprogbar | A fraction from 0 to 1, horizontal or vertical, from either end. Partial cells use block glyphs. |
| `Plot`, `IntPlot` | ncdplot, ncuplot | Float and int64 samples. Eighths, halves, quadrants, sextants, braille, and a pixel blitter. Bars, or a line where the blitter can place a mark that is not stuck to the bottom of the cell. |
| `Visual` | ncvisual | A picture on a plane. PNG, JPEG, GIF, WebP, BMP, and TIFF. Pixel protocol when the screen has one, otherwise half, quadrant, sextant, or braille. GIF and video advance only when the application calls `Step`. |
| `Reader` | ncreader | Multi-line editing. Arrows, Home, End, word motion, Ctrl-A/E/K/U/W, paste, and a click to place the cursor. `PassKeys` leaves listed chords for the host; Ctrl-K stays kill-to-end by default. |
| `FDPlane`, `Subprocess` | ncfdplane, ncsubproc | A goroutine copies an `*os.File`, or a child process, into the plane. Combined stdout and stderr is the default. `Wait`, `Done`, `ExitCode`, `ExitState`, `Pid`, `Signal`, `Terminate`, and `Kill` report and control the child. `Close` still kills. `CloseGraceful(timeout)` asks first. Optional `Stdin` and `SeparateStderr`. On Windows, signals other than Kill may act as Kill. `os/exec` covers Unix and Windows, so there is no build tag. |
| `FileBrowser` | — | Directory listing and path picker. Enter a subdirectory, open the parent, filter by name, toggle hidden files, and confirm or cancel a file, a directory, or either. `Focus(name)` highlights a listed row, including directories and `..`. Size and time columns drop on a narrow plane. |

`go run ./examples/widgets` shows the set. `[` and `]` change pages. The tour opens the screen with `WithMouse(MouseButtons)`. `go run ./examples/files` is a standalone picker. `go run ./examples/subprocess` runs a child and shows its pid and exit status.

## Keyboard and mouse

Every widget handles keyboard input in `Offer`.

Mouse handling is opt-in, because tracking is opt-in on `Open`. `Offer` ignores `MouseEvent` unless `Screen.Info().MouseEnabled` is true. A program that did not call `WithMouse` never produces those events; a test that synthesizes one without enabling tracking does not change the widget.

`Offer` does not draw. Call `Draw`, then `Flush`.

## What was left out

These are documented next to the widgets and are not widgets:

- **notcurses_fade(3)**. A transition between frames, not a widget. Plane fades live on the core `Plane`: `Fade`, `FadeIn`, `FadeOut`, `Snapshot`, and `Restore`.
- **ncdirect** (`notcurses_direct(3)`). Direct-mode output for programs that are not full-screen. Daifuku's `Screen` is the rendered mode.
- **nctablet**. A row of an ncreel. `Tablet` is part of `Reel`, not a second package.

`Visual` is the ncvisual role. It is not a video player. `FrameSource` is the seam for an external decoder. The library does not link ffmpeg. The wire protocols, tmux, and the scale modes are in [Graphics](graphics.md).

Eighths cannot draw a dot with empty space under them, so a line plot on that blitter is drawn as bars. Sextants and the pixel blitter can. `BlitterPixel` uses the screen protocol and falls back to sextants.

## A menu on a plane

```go
plane := scr.NewPlane(0, 0, w, h)
menu, err := widgets.NewMenu(plane, widgets.MenuOptions{
    Sections: []widgets.MenuSection{{
        Label: "File",
        Items: []widgets.MenuItem{{Label: "Quit"}},
    }},
})
if err != nil {
    return err
}
menu.Draw()
scr.Flush()
```

The menu plane should be tall enough for the open section. `Draw` clears it back to its base, so a passthrough plane leaves the rest of the screen alone.
