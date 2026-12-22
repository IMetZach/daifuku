// Command ui tours the shared widget primitives: panel, bar, progress,
// checklist, button bar, and a resize-safe modal.
//
// Run it in a real terminal:
//
//	go run ./examples/ui
//
// Tab cycles focus. m opens the modal. q quits. Mouse tracking is on.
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
	scr      *daifuku.Screen
	menuPl   *daifuku.Plane
	statusPl *daifuku.Plane
	bodyPl   *daifuku.Plane
	listPl   *daifuku.Plane
	progPl   *daifuku.Plane
	btnPl    *daifuku.Plane
	menu     *ui.Bar
	status   *ui.Bar
	panel    *ui.Panel
	list     *ui.CheckList
	prog     *ui.ProgressBar
	buttons  *ui.ButtonBar
	modal    *ui.Modal
	focus    int
	tick     int
}

func newApp(scr *daifuku.Screen) (*app, error) {
	a := &app{scr: scr}
	if err := a.layout(); err != nil {
		return nil, err
	}
	modal, err := ui.NewModal(scr, ui.ModalOptions{Title: "About", Width: 36, Height: 8})
	if err != nil {
		return nil, err
	}
	a.modal = modal
	return a, nil
}

func (a *app) layout() error {
	w, h := a.scr.Size()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	a.closePlanes()
	a.menuPl = a.scr.NewPlane(0, 0, w, 1)
	statusY := h - 1
	if statusY < 0 {
		statusY = 0
	}
	a.statusPl = a.scr.NewPlane(0, statusY, w, 1)
	bodyH := h - 2
	if bodyH < 1 {
		bodyH = 1
	}
	a.bodyPl = a.scr.NewPlane(0, 1, w, bodyH)

	menu, err := ui.NewBar(a.menuPl, ui.BarOptions{
		Items: []ui.BarItem{{Label: "File"}, {Label: "Edit"}, {Label: "Help"}},
		Right: "ui primitives",
	})
	if err != nil {
		return err
	}
	status, err := ui.NewBar(a.statusPl, ui.BarOptions{
		Left:   "tab focus",
		Middle: "m modal",
		Right:  "q quit",
	})
	if err != nil {
		return err
	}
	panel, err := ui.NewPanel(a.bodyPl, ui.PanelOptions{Title: "Workspace", Focused: true})
	if err != nil {
		return err
	}
	a.menu, a.status, a.panel = menu, status, panel
	return a.mountInner()
}

func (a *app) mountInner() error {
	if a.listPl != nil {
		a.listPl.Close()
	}
	if a.progPl != nil {
		a.progPl.Close()
	}
	if a.btnPl != nil {
		a.btnPl.Close()
	}
	in := a.panel.InnerRect()
	listH := in.H - 2
	if listH < 1 {
		listH = 1
	}
	a.listPl = a.bodyPl.NewPlane(in.X, in.Y, in.W, listH)
	progY := in.Y + listH
	a.progPl = a.bodyPl.NewPlane(in.X, progY, in.W, 1)
	btnY := progY + 1
	if btnY >= in.Y+in.H {
		btnY = in.Y + in.H - 1
	}
	a.btnPl = a.bodyPl.NewPlane(in.X, btnY, in.W, 1)

	items := []ui.CheckItem{
		{Label: "Panel", Checked: true},
		{Label: "Bar"},
		{Label: "ProgressBar"},
		{Label: "CheckList", Checked: true},
		{Label: "ButtonBar"},
		{Label: "Modal"},
	}
	if a.list != nil {
		items = a.list.Items()
	}
	list, err := ui.NewCheckList(a.listPl, ui.CheckListOptions{Items: items, Focused: a.focus == 1})
	if err != nil {
		return err
	}
	prog, err := ui.NewProgressBar(a.progPl, ui.ProgressBarOptions{ShowPercent: true, Status: "ready"})
	if err != nil {
		return err
	}
	if a.prog != nil {
		prog.Set(a.prog.Progress())
		prog.SetIndeterminate(a.prog.Indeterminate())
		prog.SetTick(a.prog.Tick())
	} else {
		prog.Set(0.35)
	}
	buttons, err := ui.NewButtonBar(a.btnPl, ui.ButtonBarOptions{
		Focused: a.focus == 2,
		Buttons: []ui.Button{{Label: "Apply"}, {Label: "Reset"}, {Label: "Busy"}},
	})
	if err != nil {
		return err
	}
	a.list, a.prog, a.buttons = list, prog, buttons
	return nil
}

func (a *app) closePlanes() {
	for _, p := range []*daifuku.Plane{a.menuPl, a.statusPl, a.bodyPl, a.listPl, a.progPl, a.btnPl} {
		if p != nil {
			p.Close()
		}
	}
	a.menuPl, a.statusPl, a.bodyPl = nil, nil, nil
	a.listPl, a.progPl, a.btnPl = nil, nil, nil
}

func (a *app) close() {
	if a.modal != nil {
		a.modal.Close()
	}
	a.closePlanes()
}

func (a *app) handle(ev daifuku.Event) bool {
	switch e := ev.(type) {
	case daifuku.SignalEvent:
		return true
	case daifuku.ResizeEvent:
		_ = a.layout()
		if a.modal.Visible() {
			a.modal.Resize()
		}
		return false
	case daifuku.KeyEvent:
		if e.Key.Rune == 'q' || e.Key.Rune == 'Q' || e.Key.IsCtrl('c') {
			return true
		}
		if e.Key.Code == daifuku.KeyEscape && a.modal.Visible() {
			a.modal.Hide()
			return false
		}
		if e.Key.Code == daifuku.KeyRune && (e.Key.Rune == 'm' || e.Key.Rune == 'M') && e.Key.Mod == 0 {
			if a.modal.Visible() {
				a.modal.Hide()
			} else {
				a.modal.Show()
			}
			return false
		}
		if e.Key.Code == daifuku.KeyTab {
			a.focus = (a.focus + 1) % 3
			return false
		}
		if e.Key.Code == daifuku.KeyRune && e.Key.Rune == 'i' && e.Key.Mod == 0 {
			a.prog.SetIndeterminate(!a.prog.Indeterminate())
			return false
		}
	}
	if a.modal.Visible() {
		return false
	}
	switch a.focus {
	case 0:
		a.menu.Offer(ev)
	case 1:
		a.list.Offer(ev)
	case 2:
		a.buttons.Offer(ev)
		if idx, ok := a.buttons.Chosen(); ok {
			switch idx {
			case 0:
				n := len(a.list.Checked())
				total := len(a.list.Items())
				a.prog.SetIndeterminate(false)
				a.prog.SetCount(n, total)
				a.prog.SetStatus("checked")
			case 1:
				a.list.SelectNone()
				a.prog.Set(0)
				a.prog.SetStatus("reset")
			case 2:
				a.prog.SetIndeterminate(true)
				a.prog.SetStatus("busy")
			}
		}
	}
	return false
}

func (a *app) draw() {
	a.tick++
	a.panel.SetFocused(a.focus != 0)
	a.list.SetFocused(a.focus == 1)
	a.buttons.SetFocused(a.focus == 2)
	if a.prog.Indeterminate() {
		a.prog.SetTick(a.tick)
	}
	a.menu.Draw()
	a.panel.Draw()
	a.list.Draw()
	a.prog.Draw()
	a.buttons.Draw()
	a.status.SetLeft(fmt.Sprintf("focus %d", a.focus))
	a.status.Draw()
	if a.modal.Visible() {
		a.modal.Draw()
		p := a.modal.Plane()
		in := a.modal.InnerRect()
		if p != nil && in.H > 0 {
			p.SetString(in.X, in.Y, "Shared daifuku primitives.", daifuku.Style{})
			if in.H > 2 {
				p.SetString(in.X, in.Y+2, "Esc or m closes.", daifuku.Style{}.WithAttr(daifuku.Dim))
			}
		}
	}
}
