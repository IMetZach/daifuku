// Command fades blends a plane toward black and back, using palette fade
// and Snapshot/Restore. There is no video and no ffmpeg.
//
// Run it in a real terminal:
//
//	go run ./examples/fades
//
// The screen asks for ticks. q quits.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/IMetZach/daifuku"
)

func main() {
	scr, err := daifuku.Open(daifuku.WithTick(50 * time.Millisecond))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	app := newFade(scr)
	defer app.plane.Close()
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

type fadeApp struct {
	scr   *daifuku.Screen
	plane *daifuku.Plane
	snap  daifuku.Snapshot
	t     float64
	dir   float64
}

func newFade(scr *daifuku.Screen) *fadeApp {
	w, h := scr.Size()
	p := scr.NewPlane(2, 2, max(1, w-4), max(1, h-4))
	p.SetBase(daifuku.Style{}.WithBG(daifuku.RGB(20, 40, 80)).WithFG(daifuku.RGB(240, 220, 180)))
	p.Fill(daifuku.Style{}.WithBG(daifuku.RGB(20, 40, 80)))
	p.SetString(1, 1, "fade", daifuku.Style{}.WithFG(daifuku.RGB(255, 180, 80)).WithBG(daifuku.RGB(20, 40, 80)))
	return &fadeApp{scr: scr, plane: p, snap: p.Snapshot(), dir: 0.08}
}

func (a *fadeApp) handle(ev daifuku.Event) bool {
	switch ev := ev.(type) {
	case daifuku.SignalEvent:
		return true
	case daifuku.KeyEvent:
		return ev.Key.Rune == 'q' || ev.Key.Rune == 'Q'
	case daifuku.TickEvent:
		a.t += a.dir
		if a.t >= 1 {
			a.t = 1
			a.dir = -0.08
		}
		if a.t <= 0 {
			a.t = 0
			a.dir = 0.08
		}
		a.plane.Restore(a.snap)
		a.plane.Fade(a.t)
	case daifuku.ResizeEvent:
		w, h := a.scr.Size()
		a.plane.Resize(max(1, w-4), max(1, h-4))
		a.snap = a.plane.Snapshot()
	}
	return false
}

func (a *fadeApp) draw() error {
	a.scr.Clear()
	a.scr.SetString(0, 0, fmt.Sprintf("fades  t=%.2f  q quits", a.t), daifuku.Style{}.WithAttr(daifuku.Bold))
	return a.scr.Flush()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
