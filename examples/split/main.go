// Command split keeps two planes side by side and reflows them on resize.
//
//	go run ./examples/split
//
// q quits. The planes are clipped to the screen; the right one starts
// where the left one ends.
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
)

func main() {
	scr, err := daifuku.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	left := scr.NewPlane(0, 0, 1, 1)
	right := scr.NewPlane(0, 0, 1, 1)
	draw := func() error {
		if err := layout(scr, left, right); err != nil {
			return err
		}
		return scr.Flush()
	}
	if err := draw(); err != nil {
		return
	}
	for ev := range scr.Events() {
		switch ev := ev.(type) {
		case daifuku.SignalEvent:
			return
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				return
			}
		case daifuku.KeyEvent:
			if ev.Key.Code == daifuku.KeyRune && (ev.Key.Rune == 'q' || ev.Key.Rune == 'Q') && ev.Key.Mod == 0 {
				return
			}
			if ev.Key.IsCtrl('c') {
				return
			}
		}
	}
}

func layout(scr *daifuku.Screen, left, right *daifuku.Plane) error {
	w, h := scr.Size()
	if h < 1 {
		h = 1
	}
	lw := w / 2
	if lw < 1 {
		lw = 1
	}
	rw := w - lw
	if rw < 1 {
		rw = 1
		if lw > 1 {
			lw--
		}
	}
	scr.Clear()
	left.Resize(lw, h)
	left.Move(0, 0)
	left.SetBase(daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue)))
	left.Clear()
	left.SetString(1, 0, "left", daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Blue)))

	right.Resize(rw, h)
	right.Move(lw, 0)
	right.SetBase(daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Magenta)))
	right.Clear()
	right.SetString(1, 0, "right", daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Magenta)))
	return nil
}
