// Command paint draws with the mouse. Tracking is opt-in, so this program
// passes WithMouse. The Linux console and GNU screen ignore that request.
//
//	go run ./examples/paint
//
// Left button or drag paints. Right button erases. q quits.
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
)

func main() {
	scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	ink := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Green))
	drawHint := func() error {
		_, h := scr.Size()
		if h > 0 {
			scr.SetString(0, 0, "paint   left draw  right erase  q quit", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
		return scr.Flush()
	}
	if err := drawHint(); err != nil {
		return
	}
	for ev := range scr.Events() {
		switch ev := ev.(type) {
		case daifuku.SignalEvent:
			return
		case daifuku.ResizeEvent:
			scr.Clear()
			if err := drawHint(); err != nil {
				return
			}
		case daifuku.KeyEvent:
			if ev.Key.Code == daifuku.KeyRune && (ev.Key.Rune == 'q' || ev.Key.Rune == 'Q') && ev.Key.Mod == 0 {
				return
			}
			if ev.Key.IsCtrl('c') {
				return
			}
		case daifuku.MouseEvent:
			if ev.Action != daifuku.MousePress && ev.Action != daifuku.MouseDrag {
				continue
			}
			if ev.Y == 0 {
				continue
			}
			switch ev.Button {
			case daifuku.ButtonLeft:
				scr.SetCell(ev.X, ev.Y, '●', ink)
			case daifuku.ButtonRight:
				scr.SetCell(ev.X, ev.Y, ' ', daifuku.Style{})
			default:
				continue
			}
			if err := scr.Flush(); err != nil {
				return
			}
		}
	}
}
