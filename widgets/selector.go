package widgets

import "github.com/IMetZach/daifuku"

// SelectorItem is one choice. Option is the value Selected returns.
// Desc is an optional second column.
type SelectorItem struct {
	Option string
	Desc   string
}

// SelectorOptions configures a Selector. A zero Style selects the widget
// default. MaxDisplay limits how many items are shown at once; zero means
// as many as fit. Selected is the initial index. HideBox skips the frame
// so the list can sit inside an already-framed overlay; the zero value
// keeps the current boxed look on a plane that is at least 4×4.
type SelectorOptions struct {
	Title         string
	Secondary     string
	Footer        string
	Items         []SelectorItem
	Selected      int
	MaxDisplay    int
	HideBox       bool
	TitleStyle    daifuku.Style
	Body          daifuku.Style
	SelectedStyle daifuku.Style
	Box           daifuku.Style
}

// Selector is a single-choice list with a title, an optional secondary
// line, and an optional footer. HideBox draws the list without a frame.
//
// Offer handles the arrows, Page Up, Page Down, Home, End, the scroll
// wheel, and clicks on an item or a scroll arrow. The current item is the
// selection; Enter is not consumed. SetItems replaces the list and keeps
// the current option when it is still present.
type Selector struct {
	plane *daifuku.Plane
	opts  SelectorOptions
	items []SelectorItem
	index int
	top   int
	rows  []cellRect
	up    cellRect
	down  cellRect
}

// NewSelector builds a selector on plane. The plane is not resized or closed.
func NewSelector(plane *daifuku.Plane, opts SelectorOptions) (*Selector, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	s := &Selector{plane: plane, opts: opts, items: append([]SelectorItem(nil), opts.Items...)}
	s.opts.TitleStyle = defaultStyle(opts.TitleStyle, daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Cyan)))
	s.opts.Body = defaultStyle(opts.Body, daifuku.Style{})
	s.opts.SelectedStyle = defaultStyle(opts.SelectedStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	s.opts.Box = defaultStyle(opts.Box, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Blue)))
	if len(s.items) == 0 {
		s.index = 0
	} else {
		s.index = clamp(opts.Selected, 0, len(s.items)-1)
	}
	return s, nil
}

// Plane is the plane the selector draws on.
func (s *Selector) Plane() *daifuku.Plane {
	if s == nil {
		return nil
	}
	return s.plane
}

// Close drops hit-test geometry. The caller's plane stays open.
func (s *Selector) Close() {
	if s == nil {
		return
	}
	s.rows = nil
}

// SetItems replaces the item slice and clamps the selection.
// When the previously selected option is still present, that option
// stays selected. The scroll position is kept when it still shows the
// selection; otherwise the view moves just enough to reveal it.
// An empty slice clears the selection.
func (s *Selector) SetItems(items []SelectorItem) {
	if s == nil {
		return
	}
	prev, had := s.Selected()
	prevTop := s.top
	s.items = append([]SelectorItem(nil), items...)
	if len(s.items) == 0 {
		s.index = 0
		s.top = 0
		return
	}
	if had {
		for i, it := range s.items {
			if it.Option != prev.Option {
				continue
			}
			s.index = i
			s.top = reveal(s.index, prevTop, s.window(), len(s.items))
			return
		}
	}
	s.index = clamp(s.index, 0, len(s.items)-1)
	s.top = reveal(s.index, prevTop, s.window(), len(s.items))
}

// Add appends an item.
func (s *Selector) Add(item SelectorItem) {
	if s == nil {
		return
	}
	s.items = append(s.items, item)
}

// Delete removes the first item whose option equals option.
func (s *Selector) Delete(option string) bool {
	if s == nil {
		return false
	}
	for i, it := range s.items {
		if it.Option != option {
			continue
		}
		s.items = append(s.items[:i], s.items[i+1:]...)
		if len(s.items) == 0 {
			s.index = 0
			s.top = 0
			return true
		}
		if s.index >= len(s.items) {
			s.index = len(s.items) - 1
		}
		s.top = reveal(s.index, s.top, s.window(), len(s.items))
		return true
	}
	return false
}

// Selected is the highlighted item.
func (s *Selector) Selected() (SelectorItem, bool) {
	if s == nil || s.index < 0 || s.index >= len(s.items) {
		return SelectorItem{}, false
	}
	return s.items[s.index], true
}

// Next moves the highlight down and returns the new item.
func (s *Selector) Next() (SelectorItem, bool) {
	if s == nil {
		return SelectorItem{}, false
	}
	s.move(1)
	return s.Selected()
}

// Prev moves the highlight up and returns the new item.
func (s *Selector) Prev() (SelectorItem, bool) {
	if s == nil {
		return SelectorItem{}, false
	}
	s.move(-1)
	return s.Selected()
}

// Offer handles navigation keys and, when mouse tracking is on, clicks
// and the wheel. It returns true when the event was used.
func (s *Selector) Offer(ev daifuku.Event) bool {
	if s == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return s.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(s.plane) {
		return false
	}
	return s.offerMouse(me)
}

func (s *Selector) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyUp:
		s.move(-1)
		return true
	case daifuku.KeyDown:
		s.move(1)
		return true
	case daifuku.KeyPgUp:
		s.move(-s.window())
		return true
	case daifuku.KeyPgDown:
		s.move(s.window())
		return true
	case daifuku.KeyHome:
		s.move(-len(s.items))
		return true
	case daifuku.KeyEnd:
		s.move(len(s.items))
		return true
	default:
		return false
	}
}

func (s *Selector) move(delta int) {
	if len(s.items) == 0 {
		return
	}
	s.index = clamp(s.index+delta, 0, len(s.items)-1)
	s.top = reveal(s.index, s.top, s.window(), len(s.items))
}

func (s *Selector) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(s.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			s.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			s.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	if inRect(s.up, x, y) {
		s.move(-1)
		return true
	}
	if inRect(s.down, x, y) {
		s.move(1)
		return true
	}
	for _, r := range s.rows {
		if inRect(r, x, y) {
			s.index = r.index
			s.top = reveal(s.index, s.top, s.window(), len(s.items))
			return true
		}
	}
	return false
}

// Draw paints the frame, the visible items, and scroll arrows.
// HideBox skips the frame and uses the full plane width for rows.
// When the list can scroll and there is no frame, the last column is
// reserved for the arrows so they do not cover item text.
func (s *Selector) Draw() {
	if s == nil || s.plane == nil {
		return
	}
	w, h := s.plane.Size()
	fillRect(s.plane, 0, 0, w, h, s.opts.Body)
	s.rows = s.rows[:0]
	s.up = cellRect{}
	s.down = cellRect{}
	itemY, rows, x, iw := s.metrics()
	boxed := s.boxed()
	if boxed {
		drawBox(s.plane, 0, 0, w, h, s.opts.Box, s.opts.Title)
	} else if s.opts.Title != "" && h > 0 {
		put(s.plane, 0, 0, pad(s.opts.Title, w), s.opts.TitleStyle)
	}
	if s.opts.Secondary != "" && h > itemY-1 && itemY > 0 {
		secY := itemY - 1
		put(s.plane, x, secY, pad(s.opts.Secondary, iw), s.opts.TitleStyle)
	}
	if len(s.items) > 0 {
		s.index = clamp(s.index, 0, len(s.items)-1)
		s.top = reveal(s.index, s.top, rows, len(s.items))
	}
	itemW := iw
	// Unboxed rows share the last plane column with the scroll arrows.
	// Reserve that column only while the list can scroll so descriptions
	// are not overwritten. A boxed selector already draws arrows on the
	// frame, so its inner width stays the same.
	if !boxed && len(s.items) > rows && rows > 0 {
		if iw > 1 {
			itemW = iw - 1
		} else {
			itemW = 0
		}
	}
	for i := 0; i < rows && s.top+i < len(s.items); i++ {
		it := s.items[s.top+i]
		st := s.opts.Body
		if s.top+i == s.index {
			st = s.opts.SelectedStyle
		}
		put(s.plane, x, itemY+i, itemLine(it.Option, it.Desc, itemW), st)
		if itemW < iw {
			put(s.plane, x+itemW, itemY+i, " ", st)
		}
		s.rows = append(s.rows, cellRect{x: x, y: itemY + i, w: itemW, h: 1, index: s.top + i})
	}
	if s.opts.Footer != "" {
		fy := h - 1
		if boxed {
			fy = h - 2
		}
		if fy >= 0 {
			put(s.plane, x, fy, pad(s.opts.Footer, iw), s.opts.TitleStyle)
		}
	}
	if len(s.items) > rows && rows > 0 {
		ax := w - 1
		if s.top > 0 {
			s.plane.SetCell(ax, itemY, '▲', s.opts.Box)
			s.up = cellRect{x: ax, y: itemY, w: 1, h: 1, index: -1}
		}
		if s.top+rows < len(s.items) {
			s.plane.SetCell(ax, itemY+rows-1, '▼', s.opts.Box)
			s.down = cellRect{x: ax, y: itemY + rows - 1, w: 1, h: 1, index: -1}
		}
	}
}

func (s *Selector) window() int {
	if s == nil || s.plane == nil {
		return 1
	}
	_, rows, _, _ := s.metrics()
	return rows
}

// boxed reports whether Draw paints a frame. HideBox keeps the list
// unframed even when the plane is large enough for a box.
func (s *Selector) boxed() bool {
	if s == nil || s.opts.HideBox {
		return false
	}
	w, h := 1, 1
	if s.plane != nil {
		w, h = s.plane.Size()
	}
	return w >= 4 && h >= 4
}

func (s *Selector) metrics() (itemY, rows, x, iw int) {
	w, h := 1, 1
	if s.plane != nil {
		w, h = s.plane.Size()
	}
	boxed := s.boxed()
	itemY = 0
	rows = h
	x = 0
	iw = w
	if boxed {
		itemY = 1
		rows = h - 2
		x = 1
		iw = w - 2
	} else if s.opts.Title != "" && h > 1 {
		itemY = 1
		rows = h - 1
	}
	if s.opts.Secondary != "" && rows > 0 {
		itemY++
		rows--
	}
	if s.opts.Footer != "" && rows > 0 {
		rows--
	}
	if s.opts.MaxDisplay > 0 && rows > s.opts.MaxDisplay {
		rows = s.opts.MaxDisplay
	}
	if rows < 1 {
		rows = 1
	}
	if iw < 1 {
		iw = 1
	}
	return itemY, rows, x, iw
}

func itemLine(option, desc string, width int) string {
	if width < 1 {
		return ""
	}
	if desc == "" {
		return pad(option, width)
	}
	dw := daifuku.StringWidth(desc)
	if dw >= width {
		return pad(option, width)
	}
	return pad(option, width-dw) + desc
}
