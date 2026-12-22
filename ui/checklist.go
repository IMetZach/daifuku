package ui

import "github.com/IMetZach/daifuku"

// CheckItem is one row of a CheckList. Checked is the box state.
type CheckItem struct {
	Label   string
	Checked bool
}

// CheckListOptions configures a CheckList. A zero Style selects the
// widget default. Focused draws the highlight; an unfocused list still
// shows the cursor row in a quieter style.
type CheckListOptions struct {
	Items     []CheckItem
	Cursor    int
	Focused   bool
	Style     daifuku.Style
	Focus     daifuku.Style
	CheckedSt daifuku.Style
}

// CheckList is a scrollable list of [x] / [ ] items.
//
// Up, Down, j, and k move. Page Up, Page Down, Home, and End jump.
// Space and Enter toggle the highlighted item. a toggles every item;
// n clears every item. A click toggles a row and the wheel scrolls
// when mouse tracking is on.
type CheckList struct {
	plane    *daifuku.Plane
	opts     CheckListOptions
	items    []CheckItem
	index    int
	top      int
	focused  bool
	rows     []Rect
	rowIndex []int
}

// NewCheckList builds a list on plane. The plane is not closed.
func NewCheckList(plane *daifuku.Plane, opts CheckListOptions) (*CheckList, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	c := &CheckList{
		plane:   plane,
		opts:    opts,
		items:   append([]CheckItem(nil), opts.Items...),
		focused: opts.Focused,
	}
	c.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	c.opts.Focus = defaultStyle(opts.Focus, daifuku.Style{}.WithAttr(daifuku.Reverse))
	c.opts.CheckedSt = defaultStyle(opts.CheckedSt, daifuku.Style{}.WithAttr(daifuku.Bold))
	if len(c.items) > 0 {
		c.index = clamp(opts.Cursor, 0, len(c.items)-1)
	}
	return c, nil
}

// Plane is the plane the list draws on.
func (c *CheckList) Plane() *daifuku.Plane {
	if c == nil {
		return nil
	}
	return c.plane
}

// SetItems replaces the rows. The cursor is clamped.
func (c *CheckList) SetItems(items []CheckItem) {
	if c == nil {
		return
	}
	c.items = append([]CheckItem(nil), items...)
	if len(c.items) == 0 {
		c.index = 0
		c.top = 0
		return
	}
	c.index = clamp(c.index, 0, len(c.items)-1)
	c.top = reveal(c.index, c.top, c.window(), len(c.items))
}

// SetFocused selects whether the cursor row uses the focus style.
func (c *CheckList) SetFocused(focused bool) {
	if c != nil {
		c.focused = focused
	}
}

// Focused reports whether the list is drawing a focused cursor.
func (c *CheckList) Focused() bool {
	return c != nil && c.focused
}

// Cursor is the highlighted index.
func (c *CheckList) Cursor() int {
	if c == nil {
		return 0
	}
	return c.index
}

// Items returns a copy of the current rows.
func (c *CheckList) Items() []CheckItem {
	if c == nil {
		return nil
	}
	return append([]CheckItem(nil), c.items...)
}

// Checked returns the labels that are checked, in list order.
func (c *CheckList) Checked() []string {
	if c == nil {
		return nil
	}
	var out []string
	for _, it := range c.items {
		if it.Checked {
			out = append(out, it.Label)
		}
	}
	return out
}

// Toggle flips the highlighted item.
func (c *CheckList) Toggle() {
	if c == nil || c.index < 0 || c.index >= len(c.items) {
		return
	}
	c.items[c.index].Checked = !c.items[c.index].Checked
}

// ToggleAll checks every item when any is clear, otherwise clears all.
func (c *CheckList) ToggleAll() {
	if c == nil || len(c.items) == 0 {
		return
	}
	all := true
	for _, it := range c.items {
		if !it.Checked {
			all = false
			break
		}
	}
	for i := range c.items {
		c.items[i].Checked = !all
	}
}

// SelectAll checks every item.
func (c *CheckList) SelectAll() {
	if c == nil {
		return
	}
	for i := range c.items {
		c.items[i].Checked = true
	}
}

// SelectNone clears every item.
func (c *CheckList) SelectNone() {
	if c == nil {
		return
	}
	for i := range c.items {
		c.items[i].Checked = false
	}
}

// Offer handles navigation, toggles, and mouse input.
func (c *CheckList) Offer(ev daifuku.Event) bool {
	if c == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return c.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(c.plane) {
		return false
	}
	return c.offerMouse(me)
}

func (c *CheckList) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyUp:
		c.move(-1)
		return true
	case daifuku.KeyDown:
		c.move(1)
		return true
	case daifuku.KeyPgUp:
		c.move(-c.window())
		return true
	case daifuku.KeyPgDown:
		c.move(c.window())
		return true
	case daifuku.KeyHome:
		c.move(-len(c.items))
		return true
	case daifuku.KeyEnd:
		c.move(len(c.items))
		return true
	case daifuku.KeyEnter:
		c.Toggle()
		return true
	case daifuku.KeyRune:
		if k.Mod != 0 {
			return false
		}
		switch k.Rune {
		case ' ':
			c.Toggle()
			return true
		case 'j':
			c.move(1)
			return true
		case 'k':
			c.move(-1)
			return true
		case 'a':
			c.ToggleAll()
			return true
		case 'n':
			c.SelectNone()
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (c *CheckList) move(delta int) {
	if len(c.items) == 0 {
		return
	}
	c.index = clamp(c.index+delta, 0, len(c.items)-1)
	c.top = reveal(c.index, c.top, c.window(), len(c.items))
}

func (c *CheckList) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(c.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			c.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			c.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	for i, r := range c.rows {
		if inRect(r, x, y) {
			if i < len(c.rowIndex) {
				c.index = c.rowIndex[i]
				c.Toggle()
			}
			return true
		}
	}
	return true
}

func (c *CheckList) window() int {
	if c == nil || c.plane == nil {
		return 1
	}
	_, h := c.plane.Size()
	if h < 1 {
		return 1
	}
	return h
}

// Draw paints visible rows and records hit targets.
func (c *CheckList) Draw() {
	if c == nil || c.plane == nil {
		return
	}
	w, h := c.plane.Size()
	c.plane.Clear()
	fillPlane(c.plane, c.opts.Style)
	c.rows = c.rows[:0]
	c.rowIndex = c.rowIndex[:0]
	if w < 1 || h < 1 {
		return
	}
	if len(c.items) > 0 {
		c.index = clamp(c.index, 0, len(c.items)-1)
		c.top = reveal(c.index, c.top, h, len(c.items))
	}
	for i := 0; i < h && c.top+i < len(c.items); i++ {
		it := c.items[c.top+i]
		mark := "[ ] "
		st := c.opts.Style
		if it.Checked {
			mark = "[x] "
			st = c.opts.CheckedSt
		}
		if c.top+i == c.index {
			if c.focused {
				st = c.opts.Focus
			} else {
				st = st.WithAttr(st.Attr | daifuku.Underline)
			}
		}
		put(c.plane, 0, i, pad(mark+it.Label, w), st)
		c.rows = append(c.rows, Rect{X: 0, Y: i, W: w, H: 1})
		c.rowIndex = append(c.rowIndex, c.top+i)
	}
}
