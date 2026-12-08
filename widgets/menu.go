package widgets

import (
	"strings"

	"github.com/IMetZach/daifuku"
)

// MenuItem is one row in a menu section.
//
// A separator draws a rule and cannot be selected. Shortcut is matched
// against a key; the zero Key means the item has none. Disabled items are
// skipped by the keyboard and ignored by a click.
type MenuItem struct {
	Label     string
	Shortcut  daifuku.Key
	Disabled  bool
	Separator bool
}

// MenuSection is a header on the bar and the items unrolled beneath it.
type MenuSection struct {
	Label string
	Items []MenuItem
}

// MenuOptions configures a Menu. A zero Style selects the widget default.
// Bottom anchors the bar on the last row of the plane. HideWhenRolled
// draws nothing until a section is unrolled.
type MenuOptions struct {
	Sections       []MenuSection
	Bottom         bool
	HideWhenRolled bool
	Bar            daifuku.Style
	Item           daifuku.Style
	Disabled       daifuku.Style
	Highlight      daifuku.Style
	Shortcut       daifuku.Style
}

// Menu is a bar of sections. At most one section is unrolled.
//
// Give it a plane tall enough for the bar and the open section. Draw clears
// that plane back to its base, so a passthrough plane leaves the rest of
// the screen alone. Offer moves the highlight and reports a choice. Enter
// is not consumed: the application reads Selected after Enter. A matching
// shortcut, or a click on an enabled item, sets chosen as well as consumed.
type Menu struct {
	plane    *daifuku.Plane
	opts     MenuOptions
	sections []menuSection
	unrolled int
	item     int
	cursor   int
	top      int
	headers  []cellRect
	rows     []cellRect
}

type menuSection struct {
	label string
	items []menuItem
}

type menuItem struct {
	label     string
	shortcut  daifuku.Key
	disabled  bool
	separator bool
}

func (it menuItem) selectable() bool {
	return !it.separator && !it.disabled && it.label != ""
}

// NewMenu builds a menu on plane. The plane is not closed by the menu.
// An empty section list returns ErrEmpty.
func NewMenu(plane *daifuku.Plane, opts MenuOptions) (*Menu, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if len(opts.Sections) == 0 {
		return nil, ErrEmpty
	}
	m := &Menu{
		plane:    plane,
		unrolled: -1,
		opts:     opts,
	}
	bar := daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Blue))
	item := daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue))
	m.opts.Bar = defaultStyle(opts.Bar, bar)
	m.opts.Item = defaultStyle(opts.Item, item)
	m.opts.Disabled = defaultStyle(opts.Disabled, daifuku.Style{}.WithAttr(daifuku.Dim).WithBG(daifuku.Indexed(daifuku.Blue)))
	m.opts.Highlight = defaultStyle(opts.Highlight, daifuku.Style{}.WithAttr(daifuku.Reverse).WithBG(daifuku.Indexed(daifuku.Blue)))
	m.opts.Shortcut = defaultStyle(opts.Shortcut, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow)).WithBG(daifuku.Indexed(daifuku.Blue)))
	for _, sec := range opts.Sections {
		s := menuSection{label: sec.Label}
		for _, it := range sec.Items {
			s.items = append(s.items, menuItem{
				label: it.Label, shortcut: it.Shortcut, disabled: it.Disabled, separator: it.Separator,
			})
		}
		m.sections = append(m.sections, s)
	}
	return m, nil
}

// Plane is the plane the menu draws on.
func (m *Menu) Plane() *daifuku.Plane {
	if m == nil {
		return nil
	}
	return m.plane
}

// Close drops hit-test geometry. The caller's plane stays open.
func (m *Menu) Close() {
	if m == nil {
		return
	}
	m.headers = nil
	m.rows = nil
	m.unrolled = -1
}

// Rollup closes the open section.
func (m *Menu) Rollup() {
	if m == nil {
		return
	}
	m.unrolled = -1
	m.rows = nil
}

// Unroll opens section and closes any other. An out-of-range index rolls
// the menu up.
func (m *Menu) Unroll(section int) {
	if m == nil {
		return
	}
	if section < 0 || section >= len(m.sections) {
		m.Rollup()
		return
	}
	m.unrolled = section
	m.cursor = section
	m.item = m.firstSelectable(section)
	m.top = 0
	if m.plane != nil {
		_, h := m.plane.Size()
		m.top = reveal(m.item, 0, h-1, len(m.sections[section].items))
	}
}

// Section is the unrolled section, or -1 when the menu is rolled up.
func (m *Menu) Section() int {
	if m == nil {
		return -1
	}
	return m.unrolled
}

// Selected reports the highlighted item. ok is false when the menu is
// rolled up or the highlight is not a selectable item.
func (m *Menu) Selected() (section, item string, ok bool) {
	if m == nil || m.unrolled < 0 || m.unrolled >= len(m.sections) {
		return "", "", false
	}
	sec := m.sections[m.unrolled]
	if m.item < 0 || m.item >= len(sec.items) || !sec.items[m.item].selectable() {
		return sec.label, "", false
	}
	return sec.label, sec.items[m.item].label, true
}

// SetEnabled enables or disables an item. Separators are left alone.
// Disabling the highlighted item moves the highlight.
func (m *Menu) SetEnabled(section, item int, enabled bool) bool {
	if m == nil || section < 0 || section >= len(m.sections) {
		return false
	}
	items := m.sections[section].items
	if item < 0 || item >= len(items) || items[item].separator {
		return false
	}
	m.sections[section].items[item].disabled = !enabled
	if !enabled && m.unrolled == section && m.item == item {
		m.moveItem(1)
	}
	return true
}

// Offer handles one event. consumed is true when the menu used it.
// chosen is true when a shortcut or a click should activate Selected.
// Enter is left for the application and is never consumed.
func (m *Menu) Offer(ev daifuku.Event) (consumed, chosen bool) {
	if m == nil {
		return false, false
	}
	if key, ok := keyOf(ev); ok {
		return m.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(m.plane) {
		return false, false
	}
	return m.offerMouse(me)
}

func (m *Menu) offerKey(k daifuku.Key) (bool, bool) {
	switch k.Code {
	case daifuku.KeyLeft:
		m.shiftSection(-1)
		return true, false
	case daifuku.KeyRight:
		m.shiftSection(1)
		return true, false
	case daifuku.KeyDown:
		if m.unrolled < 0 {
			m.Unroll(m.cursor)
			return true, false
		}
		m.moveItem(1)
		return true, false
	case daifuku.KeyUp:
		if m.unrolled < 0 {
			return false, false
		}
		m.moveItem(-1)
		return true, false
	case daifuku.KeyEscape:
		if m.unrolled < 0 {
			return false, false
		}
		m.Rollup()
		return true, false
	case daifuku.KeyEnter:
		return false, false
	}
	if sec, idx, ok := m.shortcut(k); ok {
		m.Unroll(sec)
		m.item = idx
		if m.plane != nil {
			_, h := m.plane.Size()
			m.top = reveal(m.item, m.top, h-1, len(m.sections[sec].items))
		}
		return true, true
	}
	return false, false
}

func (m *Menu) shiftSection(delta int) {
	n := len(m.sections)
	if n == 0 {
		return
	}
	m.cursor = (m.cursor + delta + n) % n
	if m.unrolled >= 0 {
		m.Unroll(m.cursor)
	}
}

func (m *Menu) moveItem(delta int) {
	if m.unrolled < 0 {
		return
	}
	items := m.sections[m.unrolled].items
	n := len(items)
	if n == 0 {
		return
	}
	i := m.item
	for k := 0; k < n; k++ {
		i = (i + delta + n) % n
		if items[i].selectable() {
			m.item = i
			if m.plane != nil {
				_, h := m.plane.Size()
				m.top = reveal(m.item, m.top, h-1, n)
			}
			return
		}
	}
}

func (m *Menu) firstSelectable(sec int) int {
	for i, it := range m.sections[sec].items {
		if it.selectable() {
			return i
		}
	}
	return 0
}

func (m *Menu) shortcut(k daifuku.Key) (sec, item int, ok bool) {
	if !keySet(k) {
		return 0, 0, false
	}
	if m.unrolled >= 0 {
		if i, ok := matchShortcut(m.sections[m.unrolled].items, k); ok {
			return m.unrolled, i, true
		}
	}
	for s := range m.sections {
		if s == m.unrolled {
			continue
		}
		if i, ok := matchShortcut(m.sections[s].items, k); ok {
			return s, i, true
		}
	}
	return 0, 0, false
}

func matchShortcut(items []menuItem, k daifuku.Key) (int, bool) {
	for i, it := range items {
		if !it.selectable() || !keySet(it.shortcut) {
			continue
		}
		if sameKey(it.shortcut, k) {
			return i, true
		}
	}
	return 0, false
}

func keySet(k daifuku.Key) bool {
	return k.Code != daifuku.KeyRune || k.Rune != 0
}

func sameKey(a, b daifuku.Key) bool {
	if a.Code != b.Code || a.Mod != b.Mod {
		return false
	}
	if a.Code == daifuku.KeyRune {
		return a.Rune == b.Rune
	}
	return true
}

func (m *Menu) offerMouse(me daifuku.MouseEvent) (bool, bool) {
	if me.Action != daifuku.MousePress && me.Action != daifuku.MouseWheel {
		return false, false
	}
	x, y, inside := local(m.plane, me.X, me.Y)
	if me.Action == daifuku.MouseWheel {
		if !inside || m.unrolled < 0 {
			return false, false
		}
		switch me.Button {
		case daifuku.ButtonWheelUp:
			m.moveItem(-1)
			return true, false
		case daifuku.ButtonWheelDown:
			m.moveItem(1)
			return true, false
		default:
			return false, false
		}
	}
	if !inside {
		if m.unrolled >= 0 {
			m.Rollup()
			return true, false
		}
		return false, false
	}
	for _, h := range m.headers {
		if inRect(h, x, y) {
			if m.unrolled == h.index {
				m.Rollup()
			} else {
				m.Unroll(h.index)
			}
			return true, false
		}
	}
	if m.unrolled >= 0 {
		for _, r := range m.rows {
			if !inRect(r, x, y) {
				continue
			}
			it := m.sections[m.unrolled].items[r.index]
			if !it.selectable() {
				return true, false
			}
			m.item = r.index
			return true, true
		}
		m.Rollup()
		return true, false
	}
	return false, false
}

// Draw paints the bar and, when a section is open, its items.
func (m *Menu) Draw() {
	if m == nil || m.plane == nil {
		return
	}
	m.plane.Clear()
	m.headers = m.headers[:0]
	m.rows = m.rows[:0]
	if m.opts.HideWhenRolled && m.unrolled < 0 {
		return
	}
	w, h := m.plane.Size()
	if w < 1 || h < 1 {
		return
	}
	barY := 0
	if m.opts.Bottom {
		barY = h - 1
	}
	put(m.plane, 0, barY, strings.Repeat(" ", w), m.opts.Bar)
	x := 0
	for i, sec := range m.sections {
		label := " " + sec.label + " "
		lw := daifuku.StringWidth(label)
		if x >= w {
			break
		}
		if x+lw > w {
			lw = w - x
			label = pad(label, lw)
		}
		st := m.opts.Bar
		if i == m.cursor || i == m.unrolled {
			st = m.opts.Highlight
		}
		put(m.plane, x, barY, label, st)
		m.headers = append(m.headers, cellRect{x: x, y: barY, w: lw, h: 1, index: i})
		x += lw
	}
	if m.unrolled < 0 || m.unrolled >= len(m.sections) {
		return
	}
	m.drawDrop(w, h, barY)
}

func (m *Menu) drawDrop(pw, ph, barY int) {
	sec := m.sections[m.unrolled]
	if len(sec.items) == 0 {
		return
	}
	dw := 4
	if m.unrolled < len(m.headers) {
		if hw := m.headers[m.unrolled].w; hw > dw {
			dw = hw
		}
	}
	for _, it := range sec.items {
		need := daifuku.StringWidth(it.label) + 2
		if keySet(it.shortcut) {
			need += daifuku.StringWidth(it.shortcut.String()) + 1
		}
		if need > dw {
			dw = need
		}
	}
	if dw > pw {
		dw = pw
	}
	dx := 0
	if m.unrolled < len(m.headers) {
		dx = m.headers[m.unrolled].x
	}
	if dx+dw > pw {
		dx = pw - dw
	}
	if dx < 0 {
		dx = 0
	}
	var ys []int
	if m.opts.Bottom {
		for y := barY - 1; y >= 0; y-- {
			ys = append(ys, y)
		}
	} else {
		for y := barY + 1; y < ph; y++ {
			ys = append(ys, y)
		}
	}
	if len(ys) == 0 {
		return
	}
	m.top = reveal(m.item, m.top, len(ys), len(sec.items))
	for i, y := range ys {
		idx := m.top + i
		if idx >= len(sec.items) {
			break
		}
		it := sec.items[idx]
		if it.separator {
			put(m.plane, dx, y, strings.Repeat("─", dw), m.opts.Disabled)
			m.rows = append(m.rows, cellRect{x: dx, y: y, w: dw, h: 1, index: idx})
			continue
		}
		st := m.opts.Item
		scSt := m.opts.Shortcut
		if it.disabled {
			st = m.opts.Disabled
			scSt = m.opts.Disabled
		} else if idx == m.item {
			st = m.opts.Highlight
			scSt = m.opts.Highlight
		}
		sc := ""
		if keySet(it.shortcut) {
			sc = it.shortcut.String()
		}
		if sc == "" {
			put(m.plane, dx, y, pad(it.label, dw), st)
		} else {
			sw := daifuku.StringWidth(sc)
			if sw >= dw {
				put(m.plane, dx, y, pad(sc, dw), scSt)
			} else {
				put(m.plane, dx, y, pad(it.label, dw-sw), st)
				put(m.plane, dx+dw-sw, y, sc, scSt)
			}
		}
		m.rows = append(m.rows, cellRect{x: dx, y: y, w: dw, h: 1, index: idx})
	}
}
