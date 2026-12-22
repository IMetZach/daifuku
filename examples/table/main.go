// Command table shows a scrolling ui.Table with a sticky header, sort,
// selection, and optional scrollbars.
//
// Run it in a real terminal:
//
//	go run ./examples/table
//
// j/k and arrows move. [ ] focus a column. s cycles sort. Space selects.
// q quits. Mouse tracking is on. Resize re-clamps the table.
package main

import (
	"fmt"
	"os"
	"strconv"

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
	table  *ui.Table
}

func newApp(scr *daifuku.Screen) (*app, error) {
	root := scr.Root()
	lay, err := ui.NewLayout(root, 3)
	if err != nil {
		return nil, err
	}
	a := &app{scr: scr, layout: lay}
	if err := a.bind(); err != nil {
		lay.Close()
		return nil, err
	}
	a.reflow()
	return a, nil
}

func (a *app) bind() error {
	planes := a.layout.Planes()
	header, err := ui.NewBar(planes[0], ui.BarOptions{Left: "table", Right: "q quit"})
	if err != nil {
		return err
	}
	status, err := ui.NewBar(planes[2], ui.BarOptions{Left: "s sort", Middle: "space select"})
	if err != nil {
		return err
	}
	qtyLess := func(a, b ui.Cell) bool {
		ai, _ := strconv.Atoi(a.Text)
		bi, _ := strconv.Atoi(b.Text)
		return ai < bi
	}
	rows := make([][]ui.Cell, 0, 24)
	names := []string{"apple", "pear", "plum", "fig", "date", "lime"}
	for i := 0; i < 24; i++ {
		name := names[i%len(names)]
		rows = append(rows, []ui.Cell{
			{Text: fmt.Sprintf("%s-%02d", name, i)},
			{Text: strconv.Itoa((i * 7) % 20)},
			{Text: fmt.Sprintf("note %d", i)},
		})
	}
	table, err := ui.NewTable(planes[1], ui.TableOptions{
		Header:     true,
		Zebra:      true,
		Sortable:   true,
		Scrollbars: true,
		Selection:  ui.SelectMulti,
		Columns: []ui.Column{
			{Title: "Name", Width: ui.Flex(2).Min(8)},
			{Title: "Qty", Width: ui.Fixed(5), Align: ui.AlignRight, Less: qtyLess},
			{Title: "Note", Width: ui.Flex(1).Min(6)},
		},
		Rows: rows,
	})
	if err != nil {
		return err
	}
	a.header, a.status, a.table = header, status, table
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
	a.layout.Sync(rows)
	if a.table != nil {
		a.table.Resize()
	}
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
	}
	a.table.Offer(ev)
	return false
}

func (a *app) draw() {
	a.header.Draw()
	a.table.Draw()
	sel := a.table.SelectedRows()
	ord := "off"
	switch a.table.SortOrder() {
	case ui.SortAsc:
		ord = "asc"
	case ui.SortDesc:
		ord = "desc"
	}
	a.status.SetRight(fmt.Sprintf("%d sel %s", len(sel), ord))
	a.status.Draw()
}
