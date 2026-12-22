// Command widgets tours the companion widget set.
//
// Run it in a real terminal:
//
//	go run ./examples/widgets
//
// [ and ] change the visible widget. Digit keys do the same, except while
// the reader or file browser is focused, where they insert text or stay
// with the widget. q quits. Mouse tracking is on, so clicks and the wheel
// reach the widget that is showing.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func main() {
	scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	app := newApp(scr)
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

type page struct {
	name  string
	help  string
	plane *daifuku.Plane
	draw  func()
	offer func(daifuku.Event) bool
	close func()
}

type app struct {
	scr    *daifuku.Screen
	pages  []page
	which  int
	status string
}

func newApp(scr *daifuku.Screen) *app {
	a := &app{scr: scr}
	w, h := scr.Size()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	newPlane := func() *daifuku.Plane {
		return scr.NewPlane(0, h, w, 1)
	}
	a.pages = []page{
		a.menuPage(newPlane()),
		a.selectorPage(newPlane()),
		a.multiPage(newPlane()),
		a.reelPage(newPlane()),
		a.treePage(newPlane()),
		a.tabPage(newPlane()),
		a.barPage(newPlane()),
		a.plotPage(newPlane()),
		a.readerPage(newPlane()),
		a.fdPage(newPlane()),
		a.filesPage(newPlane()),
	}
	return a
}

func (a *app) close() {
	for _, p := range a.pages {
		if p.close != nil {
			p.close()
		}
	}
}

func (a *app) handle(ev daifuku.Event) bool {
	switch e := ev.(type) {
	case daifuku.SignalEvent:
		return true
	case daifuku.KeyEvent:
		if e.Key.Rune == 'q' || e.Key.IsCtrl('c') {
			return true
		}
		if e.Key.Rune == ']' {
			a.which = (a.which + 1) % len(a.pages)
			a.status = ""
			return false
		}
		if e.Key.Rune == '[' {
			a.which = (a.which - 1 + len(a.pages)) % len(a.pages)
			a.status = ""
			return false
		}
		if a.pages[a.which].name != "read" && a.pages[a.which].name != "file" && e.Key.Rune >= '0' && e.Key.Rune <= '9' && e.Key.Mod == 0 {
			a.which = digitPage(e.Key.Rune, len(a.pages))
			a.status = ""
			return false
		}
	}
	if offer := a.pages[a.which].offer; offer != nil {
		offer(ev)
	}
	return false
}

func digitPage(r rune, n int) int {
	idx := int(r - '1')
	if r == '0' {
		idx = 9
	}
	if idx < 0 || idx >= n {
		return 0
	}
	return idx
}

func (a *app) draw() {
	a.layout()
	if a.pages[a.which].name != "read" && a.pages[a.which].name != "file" {
		a.scr.HideCursor()
	}
	w, h := a.scr.Size()
	a.scr.Clear()
	bar := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Blue))
	cur := daifuku.Style{}.WithAttr(daifuku.Reverse)
	header := ""
	marks := make([]int, len(a.pages))
	for i, p := range a.pages {
		if i > 0 {
			header += "  "
		}
		marks[i] = daifuku.StringWidth(header)
		header += p.name
	}
	a.scr.SetString(0, 0, fit(header, w), bar)
	if a.which < len(marks) {
		name := a.pages[a.which].name
		a.scr.SetString(marks[a.which], 0, fit(name, w-marks[a.which]), cur)
	}
	if h > 1 {
		help := a.pages[a.which].help
		if a.status != "" {
			help = a.status + "  " + help
		}
		a.scr.SetString(0, h-1, fit(help, w), daifuku.Style{}.WithAttr(daifuku.Dim))
	}
	if a.pages[a.which].draw != nil {
		a.pages[a.which].draw()
	}
}

func (a *app) layout() {
	w, h := a.scr.Size()
	if w < 1 {
		w = 1
	}
	bodyH := h - 2
	if bodyH < 1 {
		bodyH = 1
	}
	for i := range a.pages {
		p := a.pages[i].plane
		if p == nil {
			continue
		}
		if i == a.which {
			p.Move(0, 1)
			p.Resize(w, bodyH)
		} else {
			p.Move(0, h)
			p.Resize(w, 1)
		}
	}
}

func fit(s string, cols int) string {
	if cols < 1 {
		return ""
	}
	if daifuku.StringWidth(s) <= cols {
		return s
	}
	out := ""
	n := 0
	for _, r := range s {
		w := daifuku.StringWidth(string(r))
		if w < 1 {
			continue
		}
		if n+w > cols {
			break
		}
		out += string(r)
		n += w
	}
	return out
}

func (a *app) menuPage(p *daifuku.Plane) page {
	save := daifuku.Key{Code: daifuku.KeyRune, Rune: 's'}
	m, err := widgets.NewMenu(p, widgets.MenuOptions{
		Sections: []widgets.MenuSection{
			{Label: "File", Items: []widgets.MenuItem{
				{Label: "Open"},
				{Label: "Save", Shortcut: save},
				{Separator: true},
				{Label: "Quit", Disabled: true},
			}},
			{Label: "Edit", Items: []widgets.MenuItem{
				{Label: "Copy"},
				{Label: "Paste"},
			}},
		},
	})
	if err != nil {
		return broken(p, "menu", err)
	}
	return page{
		name:  "menu",
		help:  "[ ] switch   down opens   enter reads the selection   q quits",
		plane: p,
		draw:  m.Draw,
		offer: func(ev daifuku.Event) bool {
			_, chosen := m.Offer(ev)
			if chosen {
				if sec, item, ok := m.Selected(); ok {
					a.status = sec + ": " + item
				}
			}
			if key, ok := ev.(daifuku.KeyEvent); ok && key.Key.Code == daifuku.KeyEnter {
				if sec, item, ok := m.Selected(); ok {
					a.status = "chose " + sec + ": " + item
				}
			}
			return true
		},
		close: m.Close,
	}
}

func (a *app) selectorPage(p *daifuku.Plane) page {
	s, err := widgets.NewSelector(p, widgets.SelectorOptions{
		Title:      "Fruit",
		Secondary:  "one choice",
		Footer:     "arrows and page keys",
		MaxDisplay: 6,
		Items: []widgets.SelectorItem{
			{Option: "Apple", Desc: "red"},
			{Option: "Berry", Desc: "blue"},
			{Option: "Cherry", Desc: "tart"},
			{Option: "Date", Desc: "sweet"},
			{Option: "Elder", Desc: "dark"},
			{Option: "Fig", Desc: "soft"},
		},
	})
	if err != nil {
		return broken(p, "sel", err)
	}
	return page{
		name: "sel", help: "[ ] switch   arrows move   q quits", plane: p,
		draw: s.Draw, offer: func(ev daifuku.Event) bool { return s.Offer(ev) }, close: s.Close,
	}
}

func (a *app) multiPage(p *daifuku.Plane) page {
	m, err := widgets.NewMultiSelector(p, widgets.MultiSelectorOptions{
		Title: "Toppings", Secondary: "space toggles", Footer: "two at most",
		MaxSelected: 2,
		Items: []widgets.MultiItem{
			{Option: "Onion", Desc: "sharp"},
			{Option: "Olive", Desc: "salt", Selected: true},
			{Option: "Pepper", Desc: "hot"},
		},
	})
	if err != nil {
		return broken(p, "multi", err)
	}
	return page{
		name: "multi", help: "[ ] switch   space toggles   q quits", plane: p,
		draw: m.Draw, offer: func(ev daifuku.Event) bool { return m.Offer(ev) }, close: m.Close,
	}
}

func (a *app) reelPage(p *daifuku.Plane) page {
	r, err := widgets.NewReel(p, widgets.ReelOptions{Border: true, TabletBorder: true, Circular: true})
	if err != nil {
		return broken(p, "reel", err)
	}
	draw := func(data any, plane *daifuku.Plane, focused bool) {
		st := daifuku.Style{}
		if focused {
			st = st.WithAttr(daifuku.Bold)
		}
		name, _ := data.(string)
		plane.SetString(0, 0, name, st)
		_, h := plane.Size()
		if h > 1 {
			plane.SetString(0, 1, "tablet on the reel", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
	}
	r.Add(2, "Mochi", draw)
	r.Add(2, "Anko", draw)
	r.Add(2, "Kinako", draw)
	return page{
		name: "reel", help: "[ ] switch   up and down spin   q quits", plane: p,
		draw: r.Draw, offer: func(ev daifuku.Event) bool { return r.Offer(ev) }, close: r.Close,
	}
}

func (a *app) treePage(p *daifuku.Plane) page {
	roots := []*widgets.TreeNode{{
		Text: "Fruits",
		Children: []*widgets.TreeNode{
			{Text: "Apple"},
			{Text: "Apricot"},
			{Text: "Banana"},
		},
	}, {
		Text: "Greens",
		Children: []*widgets.TreeNode{
			{Text: "Kale"},
			{Text: "Spinach"},
		},
	}}
	tr, err := widgets.NewTree(p, widgets.TreeOptions{Roots: roots})
	if err != nil {
		return broken(p, "tree", err)
	}
	return page{
		name: "tree", help: "[ ] switch   left and right fold   / searches   q quits", plane: p,
		draw: tr.Draw, offer: func(ev daifuku.Event) bool { return tr.Offer(ev) }, close: tr.Close,
	}
}

func (a *app) tabPage(p *daifuku.Plane) page {
	tb, err := widgets.NewTabbed(p, widgets.TabbedOptions{})
	if err != nil {
		return broken(p, "tabs", err)
	}
	body := func(tab *widgets.Tab, plane *daifuku.Plane) {
		plane.SetString(0, 0, tab.Name(), daifuku.Style{}.WithAttr(daifuku.Bold))
		_, h := plane.Size()
		if h > 1 {
			note, _ := tab.Data().(string)
			plane.SetString(0, 1, note, daifuku.Style{})
		}
	}
	tb.Add("Notes", "A tab paints this plane when it is selected.", body)
	tb.Add("About", "Daifuku widgets sit beside the core, not inside it.", body)
	return page{
		name: "tabs", help: "[ ] switch   left and right change tabs   q quits", plane: p,
		draw: tb.Draw, offer: func(ev daifuku.Event) bool { return tb.Offer(ev) }, close: tb.Close,
	}
}

func (a *app) barPage(p *daifuku.Plane) page {
	bar, err := widgets.NewProgbar(p, widgets.ProgbarOptions{Step: 0.05})
	if err != nil {
		return broken(p, "bar", err)
	}
	bar.Set(0.35)
	return page{
		name: "bar", help: "[ ] switch   left and right nudge   q quits", plane: p,
		draw: bar.Draw, offer: func(ev daifuku.Event) bool { return bar.Offer(ev) }, close: bar.Close,
	}
}

func (a *app) plotPage(p *daifuku.Plane) page {
	plot, err := widgets.NewPlot(p, widgets.PlotOptions{
		Title:      "samples",
		Blitter:    widgets.BlitterBraille,
		Kind:       widgets.PlotLine,
		Min:        0,
		Max:        12,
		FixedRange: true,
	})
	if err != nil {
		return broken(p, "plot", err)
	}
	for _, v := range []float64{1, 3, 2, 6, 4, 9, 7, 8, 5, 11} {
		plot.Add(v)
	}
	return page{
		name: "plot", help: "[ ] switch   left and right pan   up and down zoom   q quits", plane: p,
		draw: plot.Draw, offer: func(ev daifuku.Event) bool { return plot.Offer(ev) }, close: plot.Close,
	}
}

func (a *app) readerPage(p *daifuku.Plane) page {
	rd, err := widgets.NewReader(p, widgets.ReaderOptions{})
	if err != nil {
		return broken(p, "read", err)
	}
	rd.Write("edit me\n")
	return page{
		name: "read", help: "[ ] leave   arrows edit   q quits", plane: p,
		draw: rd.Draw, offer: func(ev daifuku.Event) bool { return rd.Offer(ev) }, close: rd.Close,
	}
}

func (a *app) fdPage(p *daifuku.Plane) page {
	name, args := demoCommand()
	sub, err := widgets.NewSubprocess(p, name, args, widgets.SubprocessOptions{})
	if err != nil {
		return broken(p, "fd", err)
	}
	return page{
		name: "fd", help: "[ ] switch   up and down scroll   end follows   q quits", plane: p,
		draw: sub.Draw, offer: func(ev daifuku.Event) bool { return sub.Offer(ev) }, close: func() { sub.Close() },
	}
}

func (a *app) filesPage(p *daifuku.Plane) page {
	b, err := widgets.NewFileBrowser(p, widgets.FileBrowserOptions{Mode: widgets.FileSelectBoth})
	if err != nil {
		return broken(p, "file", err)
	}
	return page{
		name: "file", help: "[ ] switch   enter confirms   / filters   . hidden   q quits", plane: p,
		draw: b.Draw,
		offer: func(ev daifuku.Event) bool {
			b.Offer(ev)
			if path, confirmed, done := b.Result(); done {
				if confirmed {
					a.status = path
				} else {
					a.status = "cancelled"
				}
				b.Reset()
			}
			return true
		},
		close: b.Close,
	}
}

func demoCommand() (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", "echo daifuku fd plane"}
	}
	return "/bin/sh", []string{"-c", "printf '%s\\n' 'daifuku fd plane'"}
}

func broken(p *daifuku.Plane, name string, err error) page {
	msg := err.Error()
	return page{
		name: name, help: "[ ] switch   q quits", plane: p,
		draw: func() {
			if p != nil {
				p.SetString(0, 0, msg, daifuku.Style{})
			}
		},
	}
}
