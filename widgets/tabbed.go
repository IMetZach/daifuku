package widgets

import (
	"strings"

	"github.com/IMetZach/daifuku"
)

// TabDraw paints the selected tab into the content plane. The plane is
// cleared before the call. Implementations should not resize the tabbed
// widget or the content plane.
type TabDraw func(tab *Tab, p *daifuku.Plane)

// Tab is one header in a Tabbed widget.
type Tab struct {
	name  string
	data  any
	draw  TabDraw
	owner *Tabbed
	dead  bool
}

// Name is the header text.
func (t *Tab) Name() string {
	if t == nil {
		return ""
	}
	return t.name
}

// SetName changes the header text drawn on the next Draw.
func (t *Tab) SetName(name string) {
	if t != nil {
		t.name = name
	}
}

// Data is the value passed to Add.
func (t *Tab) Data() any {
	if t == nil {
		return nil
	}
	return t.data
}

// TabbedOptions configures a Tabbed widget. Bottom places the header row
// on the last line. An empty Separator means " │ ". A zero Style selects
// the widget default.
type TabbedOptions struct {
	Bottom         bool
	Separator      string
	Selected       daifuku.Style
	Header         daifuku.Style
	SeparatorStyle daifuku.Style
}

// Tabbed is a header row plus one content plane for the selected tab.
//
// Left, Right, Tab, and Shift-Tab cycle the selection. Home and End jump
// to the ends. Digit keys 1 through 9 select that tab when it exists.
// A click on a header selects it, and the wheel cycles, when mouse
// tracking is on. Draw keeps the selected header on screen.
type Tabbed struct {
	plane    *daifuku.Plane
	opts     TabbedOptions
	tabs     []*Tab
	selected int
	leftmost int
	content  *daifuku.Plane
	headers  []cellRect
}

// NewTabbed builds a tab strip on plane. Close removes the content plane
// the widget creates. The caller's plane stays open.
func NewTabbed(plane *daifuku.Plane, opts TabbedOptions) (*Tabbed, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	tb := &Tabbed{plane: plane, opts: opts}
	tb.opts.Selected = defaultStyle(opts.Selected, daifuku.Style{}.WithAttr(daifuku.Reverse))
	tb.opts.Header = defaultStyle(opts.Header, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Blue)))
	tb.opts.SeparatorStyle = defaultStyle(opts.SeparatorStyle, tb.opts.Header)
	if opts.Separator == "" {
		tb.opts.Separator = " │ "
	}
	return tb, nil
}

// Plane is the plane the headers are drawn on.
func (t *Tabbed) Plane() *daifuku.Plane {
	if t == nil {
		return nil
	}
	return t.plane
}

// Close removes the content plane. The caller's plane stays open.
func (t *Tabbed) Close() {
	if t == nil {
		return
	}
	if t.content != nil {
		t.content.Close()
		t.content = nil
	}
	t.headers = nil
}

// Add appends a tab. The first tab becomes selected.
func (t *Tabbed) Add(name string, data any, draw TabDraw) *Tab {
	if t == nil {
		return nil
	}
	tab := &Tab{name: name, data: data, draw: draw, owner: t}
	was := len(t.alive())
	t.tabs = append(t.tabs, tab)
	if was == 0 {
		t.selected = 0
	}
	return tab
}

// Delete removes a tab. The selection stays on the same index, which is
// the following tab, or the new last tab when the end was removed.
func (t *Tabbed) Delete(tab *Tab) {
	if t == nil || tab == nil || tab.owner != t || tab.dead {
		return
	}
	idx := -1
	for i, c := range t.alive() {
		if c == tab {
			idx = i
			break
		}
	}
	tab.dead = true
	rest := t.alive()
	if len(rest) == 0 {
		t.selected = 0
		t.leftmost = 0
		return
	}
	if idx >= 0 && idx < t.selected {
		t.selected--
	}
	if t.selected >= len(rest) {
		t.selected = len(rest) - 1
	}
	if t.leftmost > t.selected {
		t.leftmost = t.selected
	}
}

// Select highlights tab. It returns false when tab is not in this widget.
func (t *Tabbed) Select(tab *Tab) bool {
	if t == nil || tab == nil || tab.dead {
		return false
	}
	for i, c := range t.alive() {
		if c == tab {
			t.selected = i
			return true
		}
	}
	return false
}

// Selected is the highlighted tab, or nil when there are none.
func (t *Tabbed) Selected() *Tab {
	if t == nil {
		return nil
	}
	tabs := t.alive()
	if t.selected < 0 || t.selected >= len(tabs) {
		return nil
	}
	return tabs[t.selected]
}

// Next selects the following tab, wrapping.
func (t *Tabbed) Next() *Tab {
	if t == nil {
		return nil
	}
	tabs := t.alive()
	if len(tabs) == 0 {
		return nil
	}
	t.selected = (t.selected + 1) % len(tabs)
	return tabs[t.selected]
}

// Prev selects the previous tab, wrapping.
func (t *Tabbed) Prev() *Tab {
	if t == nil {
		return nil
	}
	tabs := t.alive()
	if len(tabs) == 0 {
		return nil
	}
	t.selected = (t.selected - 1 + len(tabs)) % len(tabs)
	return tabs[t.selected]
}

// Rotate shifts which header is leftmost by n tabs. The next Draw still
// pulls the selected header back onto the screen if the shift hid it.
func (t *Tabbed) Rotate(n int) {
	if t == nil {
		return
	}
	tabs := t.alive()
	if len(tabs) == 0 {
		return
	}
	t.leftmost = (t.leftmost + n) % len(tabs)
	if t.leftmost < 0 {
		t.leftmost += len(tabs)
	}
}

// Content is the plane under (or above) the header. Draw clears it and
// then calls the selected tab's draw function. The pointer is stable
// until Close.
func (t *Tabbed) Content() *daifuku.Plane {
	if t == nil || t.plane == nil {
		return nil
	}
	x, y, w, h := t.contentGeom()
	if t.content == nil {
		t.content = t.plane.NewPlane(x, y, w, h)
		return t.content
	}
	t.content.Move(x, y)
	t.content.Resize(w, h)
	return t.content
}

// Offer handles tab keys and, when mouse tracking is on, header clicks and the wheel.
func (t *Tabbed) Offer(ev daifuku.Event) bool {
	if t == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return t.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(t.plane) {
		return false
	}
	return t.offerMouse(me)
}

func (t *Tabbed) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyRight:
		t.Next()
		return true
	case daifuku.KeyLeft:
		t.Prev()
		return true
	case daifuku.KeyTab:
		if k.Mod&daifuku.ModShift != 0 {
			t.Prev()
		} else {
			t.Next()
		}
		return true
	case daifuku.KeyHome:
		if len(t.alive()) > 0 {
			t.selected = 0
		}
		return true
	case daifuku.KeyEnd:
		if n := len(t.alive()); n > 0 {
			t.selected = n - 1
		}
		return true
	case daifuku.KeyRune:
		if k.Rune >= '1' && k.Rune <= '9' && k.Mod == 0 {
			idx := int(k.Rune - '1')
			if idx < len(t.alive()) {
				t.selected = idx
				return true
			}
		}
		return false
	default:
		return false
	}
}

func (t *Tabbed) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(t.plane, me.X, me.Y)
	if !inside || t.plane == nil {
		return false
	}
	_, h := t.plane.Size()
	hy := 0
	if t.opts.Bottom && h > 0 {
		hy = h - 1
	}
	if me.Action == daifuku.MouseWheel && y == hy {
		switch me.Button {
		case daifuku.ButtonWheelUp, daifuku.ButtonWheelLeft:
			t.Prev()
			return true
		case daifuku.ButtonWheelDown, daifuku.ButtonWheelRight:
			t.Next()
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	for _, hdr := range t.headers {
		if inRect(hdr, x, y) {
			t.selected = hdr.index
			return true
		}
	}
	return false
}

// Draw paints the headers and the selected tab's body.
func (t *Tabbed) Draw() {
	if t == nil || t.plane == nil {
		return
	}
	w, h := t.plane.Size()
	hy := 0
	if t.opts.Bottom && h > 0 {
		hy = h - 1
	}
	put(t.plane, 0, hy, strings.Repeat(" ", w), t.opts.Header)
	t.ensure(w)
	t.headers = t.headers[:0]
	names, xs, idxs := t.layout(w)
	sep := t.opts.Separator
	for i, name := range names {
		if i > 0 {
			prev := xs[i-1] + daifuku.StringWidth(names[i-1])
			put(t.plane, prev, hy, sep, t.opts.SeparatorStyle)
		}
		st := t.opts.Header
		if idxs[i] == t.selected {
			st = t.opts.Selected
		}
		room := w - xs[i]
		shown := clip(name, room)
		put(t.plane, xs[i], hy, shown, st)
		nw := daifuku.StringWidth(shown)
		if nw < 1 {
			nw = 1
		}
		t.headers = append(t.headers, cellRect{x: xs[i], y: hy, w: nw, h: 1, index: idxs[i]})
	}
	body := t.Content()
	if body == nil {
		return
	}
	body.Clear()
	tabs := t.alive()
	if t.selected >= 0 && t.selected < len(tabs) && tabs[t.selected].draw != nil {
		tabs[t.selected].draw(tabs[t.selected], body)
	}
}

func (t *Tabbed) contentGeom() (x, y, w, h int) {
	pw, ph := t.plane.Size()
	if ph < 2 {
		return 0, 0, pw, 1
	}
	if t.opts.Bottom {
		return 0, 0, pw, ph - 1
	}
	return 0, 1, pw, ph - 1
}

func (t *Tabbed) ensure(width int) {
	tabs := t.alive()
	n := len(tabs)
	if n == 0 {
		t.selected = 0
		t.leftmost = 0
		return
	}
	if t.selected < 0 {
		t.selected = 0
	}
	if t.selected >= n {
		t.selected = n - 1
	}
	if t.leftmost < 0 || t.leftmost >= n {
		t.leftmost = 0
	}
	if t.leftmost > t.selected {
		t.leftmost = t.selected
	}
	for t.leftmost < t.selected && !t.headerVisible(width, t.selected) {
		t.leftmost++
	}
}

func (t *Tabbed) headerVisible(width, idx int) bool {
	tabs := t.alive()
	sepW := daifuku.StringWidth(t.opts.Separator)
	x := 0
	for i := t.leftmost; i < len(tabs) && i <= idx; i++ {
		nw := daifuku.StringWidth(tabs[i].name)
		if nw < 1 {
			nw = 1
		}
		if i > t.leftmost {
			x += sepW
		}
		if i == idx {
			if nw >= width {
				return x < width
			}
			return x+nw <= width
		}
		x += nw
	}
	return false
}

func (t *Tabbed) layout(width int) (names []string, xs []int, idxs []int) {
	tabs := t.alive()
	sepW := daifuku.StringWidth(t.opts.Separator)
	x := 0
	for i := t.leftmost; i < len(tabs); i++ {
		nw := daifuku.StringWidth(tabs[i].name)
		if nw < 1 {
			nw = 1
		}
		if i > t.leftmost {
			if x+sepW >= width {
				break
			}
			x += sepW
		}
		if x >= width {
			break
		}
		names = append(names, tabs[i].name)
		xs = append(xs, x)
		idxs = append(idxs, i)
		x += nw
	}
	return names, xs, idxs
}

func (t *Tabbed) alive() []*Tab {
	var out []*Tab
	for _, tab := range t.tabs {
		if tab != nil && !tab.dead {
			out = append(out, tab)
		}
	}
	return out
}
