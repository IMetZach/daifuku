// Command form shows ui.TextInput, Select, Toggle, and Form.
//
// Run it in a real terminal:
//
//	go run ./examples/form
//
// Tab, Shift-Tab, Up, and Down move. Enter submits. Ctrl-R resets.
// Esc or Ctrl-C quits. Mouse tracking is on. Resize reflows the field planes.
package main

import (
	"fmt"
	"os"
	"strings"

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
	form   *ui.Form
	msg    string
}

func newApp(scr *daifuku.Screen) (*app, error) {
	root := scr.Root()
	lay, err := ui.NewLayout(root, 3)
	if err != nil {
		return nil, err
	}
	a := &app{scr: scr, layout: lay, msg: "enter submit"}
	if err := a.bind(); err != nil {
		lay.Close()
		return nil, err
	}
	a.reflow()
	return a, nil
}

func (a *app) bind() error {
	planes := a.layout.Planes()
	header, err := ui.NewBar(planes[0], ui.BarOptions{Left: "form", Right: "esc quit"})
	if err != nil {
		return err
	}
	status, err := ui.NewBar(planes[2], ui.BarOptions{Left: "tab move", Middle: "ctrl-r reset"})
	if err != nil {
		return err
	}
	form, err := ui.NewForm(planes[1], ui.FormOptions{
		LabelWidth: 10,
		Fields: []ui.FormField{
			{Name: "name", Label: "Name", Text: ui.TextInputOptions{Placeholder: "Ada", Validate: ui.Required()}},
			{Name: "age", Label: "Age", Text: ui.TextInputOptions{Placeholder: "36", Validate: ui.All(ui.Required(), ui.Int(1, 120))}},
			{Name: "email", Label: "Email", Text: ui.TextInputOptions{Placeholder: "ada@example.com", Validate: ui.Regexp(`^[^@]+@[^@]+$`)}},
			{Name: "color", Label: "Color", Kind: ui.FieldSelect, Select: ui.SelectOptions{Values: []string{"red", "green", "blue"}}, Validate: ui.OneOf("red", "green", "blue")},
			{Name: "notify", Label: "Notify", Kind: ui.FieldToggle, Toggle: ui.ToggleOptions{Checked: true}},
			{Name: "secret", Label: "Secret", Text: ui.TextInputOptions{Mask: '*', MaxLen: 16, Placeholder: "password"}},
		},
	})
	if err != nil {
		return err
	}
	a.header, a.status, a.form = header, status, form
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
	if a.form != nil {
		a.form.Resize()
	}
}

func (a *app) close() {
	if a.form != nil {
		a.form.Close()
	}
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
		if e.Key.Code == daifuku.KeyEscape || e.Key.IsCtrl('c') {
			return true
		}
		if e.Key.IsCtrl('r') {
			a.form.Reset()
			a.msg = "reset"
			return false
		}
	}
	if a.form.Offer(ev) {
		if key, ok := ev.(daifuku.KeyEvent); ok && key.Key.Code == daifuku.KeyEnter {
			vals, err := a.form.Submit()
			if err != nil {
				a.msg = err.Error()
			} else {
				a.msg = fmt.Sprintf("%s %s %s", vals["name"], vals["age"], vals["color"])
			}
		}
		return false
	}
	return false
}

func (a *app) draw() {
	a.header.Draw()
	a.form.Draw()
	a.status.SetRight(clipMsg(a.msg, 24))
	a.status.Draw()
}

func clipMsg(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n]
}
