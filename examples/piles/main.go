// Command piles stacks two independent piles over the default plane.
//
// Run it in a real terminal:
//
//	go run ./examples/piles
//
// r raises the red pile. l lowers it. arrows move it. q quits.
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

	app := newPiles(scr)
	defer app.close()
	if err := app.draw(); err != nil {
		return
	}
	for ev := range scr.Events() {
		if app.handle(ev) {
			return
		}
		if err := app.draw(); err != nil {
			return
		}
	}
}

type pilesApp struct {
	scr        *daifuku.Screen
	red, blue  *daifuku.Pile
	redP, bluP *daifuku.Plane
}

func newPiles(scr *daifuku.Screen) *pilesApp {
	scr.SetString(0, 0, "default pile", daifuku.Style{})
	red := scr.NewPile(2, 2, 16, 5)
	blue := scr.NewPile(10, 4, 16, 5)
	rp := red.NewPlane(0, 0, 16, 5)
	bp := blue.NewPlane(0, 0, 16, 5)
	rp.SetBase(daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Red)).WithFG(daifuku.Indexed(daifuku.White)))
	bp.SetBase(daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue)).WithFG(daifuku.Indexed(daifuku.White)))
	rp.SetString(1, 1, "red pile", daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)))
	bp.SetString(1, 1, "blue pile", daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)))
	return &pilesApp{scr: scr, red: red, blue: blue, redP: rp, bluP: bp}
}

func (a *pilesApp) close() {
	if a.red != nil {
		a.red.Close()
	}
	if a.blue != nil {
		a.blue.Close()
	}
}

func (a *pilesApp) handle(ev daifuku.Event) bool {
	switch ev := ev.(type) {
	case daifuku.SignalEvent:
		return true
	case daifuku.ResizeEvent:
		return false
	case daifuku.KeyEvent:
		switch ev.Key.Rune {
		case 'q', 'Q':
			return true
		case 'r':
			a.red.Raise()
		case 'l':
			a.red.Lower()
		}
		x, y := a.red.Origin()
		switch ev.Key.Code {
		case daifuku.KeyLeft:
			a.red.Move(x-1, y)
		case daifuku.KeyRight:
			a.red.Move(x+1, y)
		case daifuku.KeyUp:
			a.red.Move(x, y-1)
		case daifuku.KeyDown:
			a.red.Move(x, y+1)
		}
	}
	return false
}

func (a *pilesApp) draw() error {
	w, h := a.scr.Size()
	a.scr.Clear()
	a.scr.SetString(0, 0, "piles  r raise  l lower  arrows move  q quits", daifuku.Style{}.WithAttr(daifuku.Bold))
	if h > 1 {
		a.scr.SetString(0, 1, fmt.Sprintf("size %dx%d", w, h), daifuku.Style{})
	}
	return a.scr.Flush()
}
