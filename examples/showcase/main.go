// Command showcase exercises color, Unicode width, mouse, paste, and focus.
//
//	go run ./examples/showcase
//
// Quit with q, Q, or Ctrl-C. DAIFUKU_PROFILE selects a row from the
// compatibility table. NO_COLOR forces monochrome.
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
)

func main() {
	// Mouse tracking is opt-in. The showcase asks for button events so
	// presses, releases, and drags show up; hover stays off.
	scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	var mouse, paste, focus string
	focus = "focused"
	draw := func() error {
		w, h := scr.Size()
		name, colors := scr.Terminal()
		scr.Clear()
		title := daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Cyan))
		scr.SetString(0, 0, "daifuku showcase", title)
		if h > 1 {
			depth := fmt.Sprintf("%d colors", colors)
			if colors >= 1<<24 {
				depth = "truecolor"
			}
			scr.SetString(0, 1, fmt.Sprintf("%s  %s  %dx%d", name, depth, w, h), daifuku.Style{})
		}
		if h > 3 {
			for i := 0; i < 16 && i < w; i++ {
				scr.SetCell(i, 3, '#', daifuku.Style{}.WithFG(daifuku.Indexed(uint8(i))))
			}
		}
		if h > 4 && w > 8 {
			scr.SetString(18, 3, "rgb", daifuku.Style{}.WithFG(daifuku.RGB(80, 200, 120)))
		}
		if h > 6 {
			scr.SetString(0, 5, "single", daifuku.Style{}.WithUnderline(daifuku.UnderlineSingle))
			scr.SetString(8, 5, "double", daifuku.Style{}.WithUnderline(daifuku.UnderlineDouble))
			scr.SetString(16, 5, "curly", daifuku.Style{}.WithUnderline(daifuku.UnderlineCurly))
		}
		if h > 7 {
			scr.SetString(0, 7, "日本語  😀  café  👨‍👩‍👧", daifuku.Style{})
		}
		if h > 9 {
			scr.SetString(0, 9, "mouse "+mouse, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow)))
		}
		if h > 10 {
			scr.SetString(0, 10, "paste "+paste, daifuku.Style{})
		}
		if h > 11 {
			scr.SetString(0, 11, focus+"   q or ctrl-c quits", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
		return scr.Flush()
	}
	if err := draw(); err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		return
	}
	for {
		ev, ok := <-scr.Events()
		if !ok {
			return
		}
		switch ev := ev.(type) {
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				return
			}
		case daifuku.SignalEvent:
			return
		case daifuku.MouseEvent:
			mouse = fmt.Sprintf("%s %d,%d", mouseName(ev), ev.X, ev.Y)
			if err := draw(); err != nil {
				return
			}
		case daifuku.PasteEvent:
			paste = ev.Text
			if err := draw(); err != nil {
				return
			}
		case daifuku.FocusEvent:
			if ev.Focused {
				focus = "focused"
			} else {
				focus = "blurred"
			}
			if err := draw(); err != nil {
				return
			}
		case daifuku.KeyEvent:
			if quitKey(ev.Key) {
				return
			}
		}
	}
}

func mouseName(ev daifuku.MouseEvent) string {
	switch ev.Action {
	case daifuku.MousePress:
		return "press"
	case daifuku.MouseRelease:
		return "release"
	case daifuku.MouseDrag:
		return "drag"
	case daifuku.MouseMove:
		return "move"
	case daifuku.MouseWheel:
		return "wheel"
	default:
		return "mouse"
	}
}

func quitKey(k daifuku.Key) bool {
	if k.Code == daifuku.KeyRune && k.Mod == 0 && (k.Rune == 'q' || k.Rune == 'Q') {
		return true
	}
	return k.Code == daifuku.KeyRune && k.Mod == daifuku.ModCtrl && (k.Rune == 'c' || k.Rune == 'C')
}
