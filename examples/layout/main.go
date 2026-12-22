// Command layout splits a screen with ui.Split and ui.Grid and shows a
// scrolling ui.Viewport log.
//
// Run it in a real terminal:
//
//	go run ./examples/layout
//
// j/k, arrows, and the wheel scroll the log. a appends a line. q quits.
// Mouse tracking is on. Resize reflows the existing planes in place.
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/ui"
)

func main() {
	scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	app, err := newApp(scr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer app.close()
	app.draw()
	if err := scr.Flush(); err != nil {
		return
	}
	for ev := range scr.Events() {
		if app.handle(ev) {
			return
		}
		app.draw()
		if err := scr.Flush(); err != nil {
			return
		}
	}
}

type app struct {
	scr    *daifuku.Screen
	layout *ui.Layout
	header *ui.Bar
	status *ui.Bar
	side   *ui.Panel
	log    *ui.Viewport
	n      int
}

func newApp(scr *daifuku.Screen) (*app, error) {
	root := scr.Root()
	lay, err := ui.NewLayout(root, 4)
	if err != nil {
		return nil, err
	}
	a := &app{scr: scr, layout: lay, n: 1}
	if err := a.bind(); err != nil {
		lay.Close()
		return nil, err
	}
	a.reflow()
	a.log.AppendLine("layout ready")
	return a, nil
}

func (a *app) bind() error {
	planes := a.layout.Planes()
	header, err := ui.NewBar(planes[0], ui.BarOptions{Left: "layout", Right: "q quit"})
	if err != nil {
		return err
	}
	status, err := ui.NewBar(planes[3], ui.BarOptions{Left: "a append", Middle: "j/k scroll"})
	if err != nil {
		return err
	}
	side, err := ui.NewPanel(planes[1], ui.PanelOptions{Title: "Grid", Focused: true})
	if err != nil {
		return err
	}
	log, err := ui.NewViewport(planes[2], ui.ViewportOptions{
		Scrollbars: true,
		Wrap:       true,
		Follow:     true,
		MaxLines:   200,
	})
	if err != nil {
		return err
	}
	a.header, a.status, a.side, a.log = header, status, side, log
	return nil
}

func (a *app) reflow() {
	w, h := a.scr.Size()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	rows := ui.Split(ui.Rect{W: w, H: h}, ui.Vertical, []ui.Constraint{
		ui.Fixed(1),
		ui.Flex(1),
		ui.Fixed(1),
	}, 0)
	body := rows[1]
	cols := ui.Split(body, ui.Horizontal, []ui.Constraint{
		ui.Fixed(18).Min(8).Max(24),
		ui.Flex(1),
	}, 1)
	a.layout.Sync([]ui.Rect{rows[0], cols[0], cols[1], rows[2]})
	a.log.Resize()
}

func (a *app) close() {
	if a.layout != nil {
		a.layout.Close()
	}
}

func (a *app) handle(ev daifuku.Event) bool {
	switch e := ev.(type) {
	case daifuku.SignalEvent:
		return true
	case daifuku.ResizeEvent:
		a.reflow()
		return false
	case daifuku.KeyEvent:
		if e.Key.Rune == 'q' || e.Key.Rune == 'Q' || e.Key.IsCtrl('c') {
			return true
		}
		if e.Key.Code == daifuku.KeyRune && e.Key.Rune == 'a' && e.Key.Mod == 0 {
			a.n++
			a.log.AppendLine(fmt.Sprintf("event %d", a.n))
			return false
		}
	}
	a.log.Offer(ev)
	return false
}

func (a *app) draw() {
	a.header.Draw()
	a.side.Draw()
	in := a.side.InnerRect()
	grid := ui.Grid{
		Rows: []ui.Constraint{ui.Flex(1), ui.Flex(1)},
		Cols: []ui.Constraint{ui.Flex(1), ui.Flex(1)},
		Gap:  1,
	}
	cells := grid.Cells(in)
	plane := a.side.Plane()
	labels := []string{"A", "B", "C", "D"}
	i := 0
	for _, row := range cells {
		for _, cell := range row {
			if i < len(labels) && cell.W > 0 && cell.H > 0 {
				plane.SetString(cell.X, cell.Y, labels[i], daifuku.Style{}.WithAttr(daifuku.Bold))
			}
			i++
		}
	}
	a.log.Draw()
	x, y := a.log.Offset()
	a.status.SetRight(fmt.Sprintf("%d,%d", x, y))
	a.status.Draw()
}
