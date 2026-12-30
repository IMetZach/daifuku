package ui

import (
	"strings"
	"unicode"

	"github.com/IMetZach/daifuku"
)

// Rect is a rectangle in plane-local cells. W or H of 0 means empty.
type Rect struct {
	X, Y, W, H int
}

func clip(s string, cols int) string {
	if cols <= 0 || s == "" {
		return ""
	}
	if daifuku.StringWidth(s) <= cols {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		w := daifuku.StringWidth(string(r))
		if w < 1 {
			if n > 0 {
				b.WriteRune(r)
			}
			continue
		}
		if n+w > cols {
			break
		}
		b.WriteRune(r)
		n += w
	}
	return b.String()
}

func pad(s string, cols int) string {
	s = clip(s, cols)
	w := daifuku.StringWidth(s)
	if w < cols {
		s += strings.Repeat(" ", cols-w)
	}
	return s
}

func put(p *daifuku.Plane, x, y int, s string, st daifuku.Style) {
	if p == nil || s == "" {
		return
	}
	p.SetString(x, y, s, st)
}

func fillRect(p *daifuku.Plane, x, y, w, h int, st daifuku.Style) {
	if p == nil || w < 1 || h < 1 {
		return
	}
	row := strings.Repeat(" ", w)
	for i := 0; i < h; i++ {
		p.SetString(x, y+i, row, st)
	}
}

func fillPlane(p *daifuku.Plane, st daifuku.Style) {
	if p == nil {
		return
	}
	w, h := p.Size()
	fillRect(p, 0, 0, w, h, st)
}

func drawBox(p *daifuku.Plane, x, y, w, h int, st daifuku.Style, title string, titleSt daifuku.Style) {
	if p == nil || w < 2 || h < 2 {
		return
	}
	p.SetCell(x, y, '┌', st)
	p.SetCell(x+w-1, y, '┐', st)
	p.SetCell(x, y+h-1, '└', st)
	p.SetCell(x+w-1, y+h-1, '┘', st)
	for i := 1; i < w-1; i++ {
		p.SetCell(x+i, y, '─', st)
		p.SetCell(x+i, y+h-1, '─', st)
	}
	for i := 1; i < h-1; i++ {
		p.SetCell(x, y+i, '│', st)
		p.SetCell(x+w-1, y+i, '│', st)
	}
	if title != "" && w > 4 {
		put(p, x+2, y, clip(" "+title+" ", w-4), titleSt)
	}
}

func origin(p *daifuku.Plane) (int, int) {
	x, y := 0, 0
	for n := 0; p != nil && n < 64; n++ {
		ox, oy := p.Origin()
		x += ox
		y += oy
		p = p.Parent()
	}
	return x, y
}

func local(p *daifuku.Plane, mx, my int) (x, y int, inside bool) {
	if p == nil {
		return 0, 0, false
	}
	ox, oy := origin(p)
	x, y = mx-ox, my-oy
	w, h := p.Size()
	inside = x >= 0 && y >= 0 && x < w && y < h
	return x, y, inside
}

func mouseEnabled(p *daifuku.Plane) bool {
	if p == nil || p.Screen() == nil {
		return false
	}
	return p.Screen().Info().MouseEnabled
}

func keyOf(ev daifuku.Event) (daifuku.Key, bool) {
	k, ok := ev.(daifuku.KeyEvent)
	if !ok {
		return daifuku.Key{}, false
	}
	return k.Key, true
}

func reveal(index, top, window, n int) int {
	if n < 1 {
		return 0
	}
	if window < 1 {
		window = 1
	}
	if index < 0 {
		index = 0
	}
	if index >= n {
		index = n - 1
	}
	if index < top {
		top = index
	}
	if index >= top+window {
		top = index - window + 1
	}
	maxTop := n - window
	if maxTop < 0 {
		maxTop = 0
	}
	if top > maxTop {
		top = maxTop
	}
	if top < 0 {
		top = 0
	}
	return top
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func passKey(keys []daifuku.Key, k daifuku.Key) bool {
	for _, want := range keys {
		if samePassKey(want, k) {
			return true
		}
	}
	return false
}

func samePassKey(want, got daifuku.Key) bool {
	if want.Code != got.Code || want.Mod != got.Mod {
		return false
	}
	if want.Code != daifuku.KeyRune {
		return true
	}
	if want.Rune == got.Rune {
		return true
	}
	if want.Mod&daifuku.ModCtrl != 0 {
		return unicode.ToLower(want.Rune) == unicode.ToLower(got.Rune)
	}
	return false
}

func defaultStyle(st, fallback daifuku.Style) daifuku.Style {
	if st == (daifuku.Style{}) {
		return fallback
	}
	return st
}

func inRect(r Rect, x, y int) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func runeWidth(r rune) int {
	w := daifuku.StringWidth(string(r))
	if w < 1 {
		return 0
	}
	return w
}

func runesWidth(rs []rune) int {
	if len(rs) == 0 {
		return 0
	}
	return daifuku.StringWidth(string(rs))
}

func hitRune(line []rune, x int) int {
	if x < 0 {
		return 0
	}
	cols := 0
	for i, ch := range line {
		w := runeWidth(ch)
		if w < 1 {
			w = 1
		}
		if x < cols+w {
			return i
		}
		cols += w
	}
	return len(line)
}

func activateKey(k daifuku.Key) bool {
	if k.Code == daifuku.KeyEnter {
		return true
	}
	return k.Code == daifuku.KeyRune && k.Rune == ' ' && k.Mod == 0
}
