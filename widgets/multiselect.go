package widgets

import "github.com/IMetZach/daifuku"

// MultiItem is one row of a MultiSelector. Selected is the checkbox.
type MultiItem struct {
	Option   string
	Desc     string
	Selected bool
}

// MultiSelectorOptions configures a MultiSelector. MaxSelected limits how
// many boxes can be checked at once; zero means no limit. MaxDisplay limits
// how many rows are shown; zero means as many as fit. Cursor is the initial
// highlight. A zero Style selects the widget default.
type MultiSelectorOptions struct {
	Title         string
	Secondary     string
	Footer        string
	Items         []MultiItem
	Cursor        int
	MaxDisplay    int
	MaxSelected   int
	TitleStyle    daifuku.Style
	Body          daifuku.Style
	SelectedStyle daifuku.Style
	Box           daifuku.Style
}

// MultiSelector is a list where any number of items can be checked.
//
// Space toggles the highlighted item. Arrows, page keys, Home, End, the
// wheel, and clicks move the highlight. A click also toggles the item
// under the pointer. Mouse input is ignored unless tracking is enabled.
type MultiSelector struct {
	plane *daifuku.Plane
	opts  MultiSelectorOptions
	items []MultiItem
	index int
	top   int
	rows  []cellRect
	up    cellRect
	down  cellRect
}

// NewMultiSelector builds a multiselector on plane. The plane is not closed.
func NewMultiSelector(plane *daifuku.Plane, opts MultiSelectorOptions) (*MultiSelector, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	m := &MultiSelector{
		plane: plane,
		opts:  opts,
		items: append([]MultiItem(nil), opts.Items...),
	}
	m.opts.TitleStyle = defaultStyle(opts.TitleStyle, daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Cyan)))
	m.opts.Body = defaultStyle(opts.Body, daifuku.Style{})
	m.opts.SelectedStyle = defaultStyle(opts.SelectedStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	m.opts.Box = defaultStyle(opts.Box, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Blue)))
	if len(m.items) > 0 {
		m.index = clamp(opts.Cursor, 0, len(m.items)-1)
	}
	m.enforceMax()
	return m, nil
}

// Plane is the plane the multiselector draws on.
func (m *MultiSelector) Plane() *daifuku.Plane {
	if m == nil {
		return nil
	}
	return m.plane
}

// Close drops hit-test geometry. The caller's plane stays open.
func (m *MultiSelector) Close() {
	if m == nil {
		return
	}
	m.rows = nil
}

// Add appends an item. A checked item is cleared when MaxSelected is already full.
func (m *MultiSelector) Add(item MultiItem) {
	if m == nil {
		return
	}
	if item.Selected && m.opts.MaxSelected > 0 && m.selectedCount() >= m.opts.MaxSelected {
		item.Selected = false
	}
	m.items = append(m.items, item)
}

// Delete removes the first item whose option equals option.
func (m *MultiSelector) Delete(option string) bool {
	if m == nil {
		return false
	}
	for i, it := range m.items {
		if it.Option != option {
			continue
		}
		m.items = append(m.items[:i], m.items[i+1:]...)
		if len(m.items) == 0 {
			m.index = 0
			m.top = 0
			return true
		}
		if m.index >= len(m.items) {
			m.index = len(m.items) - 1
		}
		m.top = reveal(m.index, m.top, m.window(), len(m.items))
		return true
	}
	return false
}

// Current is the highlighted item, checked or not.
func (m *MultiSelector) Current() (MultiItem, bool) {
	if m == nil || m.index < 0 || m.index >= len(m.items) {
		return MultiItem{}, false
	}
	return m.items[m.index], true
}

// Selected returns the checked items in list order.
func (m *MultiSelector) Selected() []MultiItem {
	if m == nil {
		return nil
	}
	var out []MultiItem
	for _, it := range m.items {
		if it.Selected {
			out = append(out, it)
		}
	}
	return out
}

// Toggle flips the highlighted item. It returns false when the item is
// absent or MaxSelected would be exceeded.
func (m *MultiSelector) Toggle() bool {
	if m == nil || m.index < 0 || m.index >= len(m.items) {
		return false
	}
	if m.items[m.index].Selected {
		m.items[m.index].Selected = false
		return true
	}
	if m.opts.MaxSelected > 0 && m.selectedCount() >= m.opts.MaxSelected {
		return false
	}
	m.items[m.index].Selected = true
	return true
}

// Offer handles navigation, Space, and mouse input. Space is consumed
// even when MaxSelected refuses another check.
func (m *MultiSelector) Offer(ev daifuku.Event) bool {
	if m == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return m.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(m.plane) {
		return false
	}
	return m.offerMouse(me)
}

func (m *MultiSelector) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyUp:
		m.move(-1)
		return true
	case daifuku.KeyDown:
		m.move(1)
		return true
	case daifuku.KeyPgUp:
		m.move(-m.window())
		return true
	case daifuku.KeyPgDown:
		m.move(m.window())
		return true
	case daifuku.KeyHome:
		m.move(-len(m.items))
		return true
	case daifuku.KeyEnd:
		m.move(len(m.items))
		return true
	case daifuku.KeyRune:
		if k.Rune == ' ' && k.Mod == 0 {
			m.Toggle()
			return true
		}
		return false
	default:
		return false
	}
}

func (m *MultiSelector) move(delta int) {
	if len(m.items) == 0 {
		return
	}
	m.index = clamp(m.index+delta, 0, len(m.items)-1)
	m.top = reveal(m.index, m.top, m.window(), len(m.items))
}

func (m *MultiSelector) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(m.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			m.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			m.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	if inRect(m.up, x, y) {
		m.move(-1)
		return true
	}
	if inRect(m.down, x, y) {
		m.move(1)
		return true
	}
	for _, r := range m.rows {
		if inRect(r, x, y) {
			m.index = r.index
			m.top = reveal(m.index, m.top, m.window(), len(m.items))
			m.Toggle()
			return true
		}
	}
	return false
}

// Draw paints the frame, checkboxes, and scroll arrows.
func (m *MultiSelector) Draw() {
	if m == nil || m.plane == nil {
		return
	}
	w, h := m.plane.Size()
	fillRect(m.plane, 0, 0, w, h, m.opts.Body)
	m.rows = m.rows[:0]
	m.up = cellRect{}
	m.down = cellRect{}
	itemY, rows, x, iw := m.metrics()
	boxed := w >= 4 && h >= 4
	if boxed {
		drawBox(m.plane, 0, 0, w, h, m.opts.Box, m.opts.Title)
	} else if m.opts.Title != "" && h > 0 {
		put(m.plane, 0, 0, pad(m.opts.Title, w), m.opts.TitleStyle)
	}
	if m.opts.Secondary != "" && itemY > 0 {
		put(m.plane, x, itemY-1, pad(m.opts.Secondary, iw), m.opts.TitleStyle)
	}
	if len(m.items) > 0 {
		m.index = clamp(m.index, 0, len(m.items)-1)
		m.top = reveal(m.index, m.top, rows, len(m.items))
	}
	for i := 0; i < rows && m.top+i < len(m.items); i++ {
		it := m.items[m.top+i]
		st := m.opts.Body
		if m.top+i == m.index {
			st = m.opts.SelectedStyle
		}
		put(m.plane, x, itemY+i, multiLine(it.Selected, it.Option, it.Desc, iw), st)
		m.rows = append(m.rows, cellRect{x: x, y: itemY + i, w: iw, h: 1, index: m.top + i})
	}
	if m.opts.Footer != "" {
		fy := h - 1
		if boxed {
			fy = h - 2
		}
		if fy >= 0 {
			put(m.plane, x, fy, pad(m.opts.Footer, iw), m.opts.TitleStyle)
		}
	}
	if len(m.items) > rows && rows > 0 {
		ax := w - 1
		if m.top > 0 {
			m.plane.SetCell(ax, itemY, '▲', m.opts.Box)
			m.up = cellRect{x: ax, y: itemY, w: 1, h: 1}
		}
		if m.top+rows < len(m.items) {
			m.plane.SetCell(ax, itemY+rows-1, '▼', m.opts.Box)
			m.down = cellRect{x: ax, y: itemY + rows - 1, w: 1, h: 1}
		}
	}
}

func (m *MultiSelector) selectedCount() int {
	n := 0
	for _, it := range m.items {
		if it.Selected {
			n++
		}
	}
	return n
}

// enforceMax clears checks from the bottom until the cap holds.
func (m *MultiSelector) enforceMax() {
	if m.opts.MaxSelected <= 0 {
		return
	}
	left := m.opts.MaxSelected
	for i := range m.items {
		if !m.items[i].Selected {
			continue
		}
		if left == 0 {
			m.items[i].Selected = false
			continue
		}
		left--
	}
}

func (m *MultiSelector) window() int {
	if m == nil || m.plane == nil {
		return 1
	}
	_, rows, _, _ := m.metrics()
	return rows
}

func (m *MultiSelector) metrics() (itemY, rows, x, iw int) {
	w, h := 1, 1
	if m.plane != nil {
		w, h = m.plane.Size()
	}
	boxed := w >= 4 && h >= 4
	itemY = 0
	rows = h
	x = 0
	iw = w
	if boxed {
		itemY = 1
		rows = h - 2
		x = 1
		iw = w - 2
	} else if m.opts.Title != "" && h > 1 {
		itemY = 1
		rows = h - 1
	}
	if m.opts.Secondary != "" && rows > 0 {
		itemY++
		rows--
	}
	if m.opts.Footer != "" && rows > 0 {
		rows--
	}
	if m.opts.MaxDisplay > 0 && rows > m.opts.MaxDisplay {
		rows = m.opts.MaxDisplay
	}
	if rows < 1 {
		rows = 1
	}
	if iw < 1 {
		iw = 1
	}
	return itemY, rows, x, iw
}

func multiLine(on bool, option, desc string, width int) string {
	mark := "[ ] "
	if on {
		mark = "[x] "
	}
	if width <= 4 {
		return pad(mark, width)
	}
	return mark + itemLine(option, desc, width-4)
}
