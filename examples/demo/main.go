// Command demo is the phase-3 tour: color, a hardware cursor, stacked
// planes, keyboard and mouse input, resize, and Unicode text.
//
// Mouse tracking is opt-in. This program passes WithMouse(MouseButtons)
// so the input page can show presses and drags. Open alone would leave
// selection to the terminal.
//
//	go run ./examples/demo
//
// Quit with q, Q, or Ctrl-C. Keys 1–4 switch pages. On the planes page,
// arrows move the selected card, n cycles cards, and + or - resizes it.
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

	app := newApp(scr)
	if err := app.draw(); err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		return
	}
	for {
		ev, ok := <-scr.Events()
		if !ok {
			return
		}
		quit, err := app.handle(ev)
		if err != nil || quit {
			return
		}
	}
}

type card struct {
	p      *daifuku.Plane
	title  string
	bg     daifuku.Color
	hole   bool
	ox, oy int
	dw, dh int
}

type app struct {
	scr    *daifuku.Screen
	page   int
	cx, cy int
	sel    int
	cards  [3]card
	canvas *daifuku.Plane
	log    []string
	focus  string
}

func newApp(scr *daifuku.Screen) *app {
	a := &app{scr: scr, cx: 2, cy: 5, focus: "focused"}
	titles := []string{"strawberry", "matcha", "sesame"}
	colors := []daifuku.Color{
		daifuku.Indexed(daifuku.Magenta),
		daifuku.Indexed(daifuku.Green),
		daifuku.Indexed(daifuku.Yellow),
	}
	for i := range a.cards {
		a.cards[i] = card{
			p:     scr.NewPlane(0, 0, 1, 1),
			title: titles[i],
			bg:    colors[i],
			hole:  i == 1,
		}
	}
	a.canvas = scr.NewPlane(0, 0, 1, 1)
	a.note("welcome")
	return a
}

func (a *app) handle(ev daifuku.Event) (bool, error) {
	switch ev := ev.(type) {
	case daifuku.SignalEvent:
		return true, nil
	case daifuku.ResizeEvent:
		a.note(fmt.Sprintf("resize %dx%d", ev.Width, ev.Height))
	case daifuku.KeyEvent:
		if quitKey(ev.Key) {
			return true, nil
		}
		a.note("key " + ev.Key.String())
		a.onKey(ev.Key)
	case daifuku.MouseEvent:
		a.note(fmt.Sprintf("mouse %s %d,%d", mouseName(ev), ev.X, ev.Y))
		a.onMouse(ev)
	case daifuku.PasteEvent:
		text := ev.Text
		if daifuku.StringWidth(text) > 24 {
			text = text[:24]
		}
		a.note("paste " + text)
	case daifuku.FocusEvent:
		if ev.Focused {
			a.focus = "focused"
		} else {
			a.focus = "blurred"
		}
		a.note(a.focus)
	}
	return false, a.draw()
}

func (a *app) onKey(k daifuku.Key) {
	if k.Code == daifuku.KeyRune && k.Mod == 0 {
		switch k.Rune {
		case '1':
			a.page = 0
		case '2':
			a.page = 1
		case '3':
			a.page = 2
		case '4':
			a.page = 3
		case 'n', 'N':
			if a.page == 1 {
				a.sel = (a.sel + 1) % len(a.cards)
			}
		case '+', '=':
			a.bumpCard(1)
		case '-', '_':
			a.bumpCard(-1)
		}
	}
	dx, dy := 0, 0
	switch k.Code {
	case daifuku.KeyLeft:
		dx = -1
	case daifuku.KeyRight:
		dx = 1
	case daifuku.KeyUp:
		dy = -1
	case daifuku.KeyDown:
		dy = 1
	}
	if dx == 0 && dy == 0 {
		return
	}
	switch a.page {
	case 1:
		a.cards[a.sel].ox += dx
		a.cards[a.sel].oy += dy
	default:
		a.cx += dx
		a.cy += dy
	}
}

func (a *app) bumpCard(d int) {
	if a.page != 1 {
		return
	}
	c := &a.cards[a.sel]
	c.dw += d
	c.dh += d
	if c.dw < -8 {
		c.dw = -8
	}
	if c.dh < -4 {
		c.dh = -4
	}
	if c.dw > 20 {
		c.dw = 20
	}
	if c.dh > 12 {
		c.dh = 12
	}
}

func (a *app) onMouse(ev daifuku.MouseEvent) {
	if a.page != 2 {
		return
	}
	if ev.Action != daifuku.MousePress && ev.Action != daifuku.MouseDrag {
		return
	}
	ox, oy := a.canvas.Origin()
	x, y := ev.X-ox, ev.Y-oy
	w, h := a.canvas.Size()
	if x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	if ev.Button == daifuku.ButtonRight {
		a.canvas.Erase(x, y)
		return
	}
	if ev.Button == daifuku.ButtonLeft {
		a.canvas.SetCell(x, y, '●', daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan)))
	}
}

func (a *app) note(s string) {
	a.log = append(a.log, s)
	if len(a.log) > 8 {
		a.log = a.log[len(a.log)-8:]
	}
}

func (a *app) draw() error {
	w, h := a.scr.Size()
	a.scr.Clear()
	a.drawChrome(w, h)
	sx, sy, sw, sh := stage(w, h)
	a.parkOffscreen(h)
	switch a.page {
	case 1:
		a.drawPlanes(sx, sy, sw, sh)
	case 2:
		a.drawInput(sx, sy, sw, sh)
	case 3:
		a.drawUnicode(sx, sy)
	default:
		a.drawMochi(sx, sy, sw, sh)
	}
	if a.page == 0 && sh > 0 && sw > 0 {
		if a.cx < sx {
			a.cx = sx
		}
		if a.cy < sy {
			a.cy = sy
		}
		if a.cx >= sx+sw {
			a.cx = sx + sw - 1
		}
		if a.cy >= sy+sh {
			a.cy = sy + sh - 1
		}
		a.scr.SetCursor(a.cx, a.cy)
	} else {
		a.scr.HideCursor()
	}
	return a.scr.Flush()
}

func stage(w, h int) (x, y, sw, sh int) {
	x, y = 1, 3
	sw, sh = w-2, h-5
	if w >= 56 {
		sw = w - 28
	}
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	if y >= h {
		y = 0
		sh = h
	}
	if x >= w {
		x = 0
		sw = w
	}
	return x, y, sw, sh
}

func (a *app) parkOffscreen(h int) {
	for i := range a.cards {
		a.cards[i].p.Move(0, h+1)
	}
	a.canvas.Move(0, h+1)
}

func (a *app) drawChrome(w, h int) {
	title := daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Magenta))
	a.scr.SetString(0, 0, "daifuku", title)
	if w > 12 {
		a.scr.SetString(9, 0, "a little mochi", daifuku.Style{}.WithAttr(daifuku.Dim))
	}
	if h > 1 {
		names := []string{"1 mochi", "2 planes", "3 input", "4 unicode"}
		x := 0
		for i, name := range names {
			st := daifuku.Style{}
			if i == a.page {
				st = st.WithAttr(daifuku.Reverse)
			}
			a.scr.SetString(x, 1, name, st)
			x += daifuku.StringWidth(name) + 2
			if x >= w {
				break
			}
		}
	}
	if h > 2 {
		a.scr.SetString(0, h-1, "q quit   1-4 page   arrows move", daifuku.Style{}.WithAttr(daifuku.Dim))
	}
	if w >= 56 && h > 6 {
		a.drawPanel(w-26, 3, h-5)
	}
}

func (a *app) drawPanel(x, y, rows int) {
	info := a.scr.Info()
	depth := fmt.Sprintf("%d colors", info.Colors)
	if info.Colors >= daifuku.ColorDirect {
		depth = "truecolor"
	}
	if info.Monochrome {
		depth = "no color"
	}
	mouse := "off"
	if info.MouseEnabled {
		mouse = "buttons"
	} else if info.SGRMouse {
		mouse = "available"
	}
	lines := []string{
		"profile",
		info.Name,
		depth,
		"mouse " + mouse,
		fmt.Sprintf("paste %s", onOff(info.BracketedPaste)),
		fmt.Sprintf("focus %s  %s", onOff(info.Focus), a.focus),
		fmt.Sprintf("bce %s  sync %s", onOff(info.BCE), onOff(info.SyncOutput)),
		"events",
	}
	st := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan))
	for i, line := range lines {
		if i >= rows {
			return
		}
		a.scr.SetString(x, y+i, line, st)
	}
	for i := len(a.log) - 1; i >= 0; i-- {
		row := y + len(lines) + (len(a.log) - 1 - i)
		if row >= y+rows {
			break
		}
		a.scr.SetString(x, row, a.log[i], daifuku.Style{})
	}
}

func (a *app) drawMochi(x, y, w, h int) {
	lines := []string{
		"   .---.",
		" .(     ).",
		"(  ·   ·  )",
		" (   ω   )",
		"  `-----'",
		"  daifuku",
	}
	pink := daifuku.Style{}.WithFG(daifuku.RGB(255, 170, 190))
	for i, line := range lines {
		if i >= h {
			return
		}
		a.scr.SetString(x, y+i, line, pink)
	}
	row := y + len(lines) + 1
	if row < y+h {
		for i := 0; i < 16 && i < w; i++ {
			a.scr.SetCell(x+i, row, '█', daifuku.Style{}.WithFG(daifuku.Indexed(uint8(i))))
		}
	}
	row += 2
	if row < y+h {
		a.scr.SetString(x, row, "single", daifuku.Style{}.WithUnderline(daifuku.UnderlineSingle))
	}
	if row < y+h && w > 10 {
		a.scr.SetString(x+8, row, "double", daifuku.Style{}.WithUnderline(daifuku.UnderlineDouble))
	}
	if row < y+h && w > 18 {
		a.scr.SetString(x+16, row, "curly", daifuku.Style{}.WithUnderline(daifuku.UnderlineCurly))
	}
}

func (a *app) drawPlanes(x, y, w, h int) {
	a.scr.SetString(x, y, "n next   arrows move   +/- size", daifuku.Style{}.WithAttr(daifuku.Dim))
	if h < 4 || w < 8 {
		return
	}
	// Staggered so each title stays outside the other cards, even when
	// the selected card is raised to the top.
	specs := []struct{ dx, dy, cw, ch int }{
		{0, 1, min(14, w), min(5, h-1)},
		{min(14, max(0, w/3)), 2, min(14, max(4, w/2)), min(5, max(3, h-2))},
		{min(7, max(0, w/5)), min(6, max(3, h-4)), min(14, max(4, w/2)), min(4, max(3, h-6))},
	}
	for i, sp := range specs {
		c := &a.cards[i]
		cw, ch := sp.cw+c.dw, sp.ch+c.dh
		if cw < 4 {
			cw = 4
		}
		if ch < 3 {
			ch = 3
		}
		c.p.Resize(cw, ch)
		c.p.Move(x+sp.dx+c.ox, y+sp.dy+c.oy)
		c.p.SetBase(daifuku.Style{}.WithBG(c.bg))
		c.p.Clear()
		label := c.title
		if i == a.sel {
			label = "* " + label
		}
		c.p.SetString(1, 0, label, daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Black)).WithBG(c.bg))
		if c.hole && sp.ch > 2 && sp.cw > 4 {
			c.p.Erase(2, 1)
			c.p.Erase(3, 1)
		}
	}
	a.cards[a.sel].p.Raise()
}

func (a *app) drawInput(x, y, w, h int) {
	a.scr.SetString(x, y, "left paints   right erases", daifuku.Style{}.WithAttr(daifuku.Dim))
	if h < 2 || w < 2 {
		return
	}
	a.canvas.Resize(w, h-1)
	a.canvas.Move(x, y+1)
	a.canvas.SetPassthrough()
}

func (a *app) drawUnicode(x, y int) {
	samples := []string{
		"日本語",
		"😀",
		"café",
		"👨‍👩‍👧",
		"e\u0301",
	}
	for i, s := range samples {
		line := fmt.Sprintf("%s  width %d", s, daifuku.StringWidth(s))
		a.scr.SetString(x, y+i, line, daifuku.Style{})
	}
}

func onOff(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func quitKey(k daifuku.Key) bool {
	if k.Code == daifuku.KeyRune && k.Mod == 0 && (k.Rune == 'q' || k.Rune == 'Q') {
		return true
	}
	return k.Code == daifuku.KeyRune && k.Mod == daifuku.ModCtrl && (k.Rune == 'c' || k.Rune == 'C')
}

func mouseName(ev daifuku.MouseEvent) string {
	var b string
	switch ev.Button {
	case daifuku.ButtonLeft:
		b = "left"
	case daifuku.ButtonMiddle:
		b = "middle"
	case daifuku.ButtonRight:
		b = "right"
	case daifuku.ButtonWheelUp:
		b = "wheel-up"
	case daifuku.ButtonWheelDown:
		b = "wheel-down"
	case daifuku.ButtonWheelLeft:
		b = "wheel-left"
	case daifuku.ButtonWheelRight:
		b = "wheel-right"
	default:
		b = "none"
	}
	var act string
	switch ev.Action {
	case daifuku.MousePress:
		act = "press"
	case daifuku.MouseRelease:
		act = "release"
	case daifuku.MouseDrag:
		act = "drag"
	case daifuku.MouseMove:
		act = "move"
	case daifuku.MouseWheel:
		act = "wheel"
	}
	return act + " " + b
}
