package ui

import "github.com/IMetZach/daifuku"

// BarItem is one interactive label on a Bar.
type BarItem struct {
	Label    string
	Disabled bool
}

// BarOptions configures a Bar. Left, Middle, and Right are status
// segments. Items, when set, are drawn after Left and take keyboard
// focus. A zero Style selects the widget default. Chosen is restored
// only when HasChosen is true; the zero values leave nothing chosen.
type BarOptions struct {
	Left      string
	Middle    string
	Right     string
	Items     []BarItem
	Active    int
	Chosen    int
	HasChosen bool
	Style     daifuku.Style
	ActiveSt  daifuku.Style
	Disabled  daifuku.Style
}

// Bar is a full-width row for a top menu or a bottom status line.
//
// Draw fills the plane with the bar style, then writes the left, middle,
// and right segments and any menu items. Left and Right move the active
// item. Enter or Space chooses it. A click does the same when mouse
// tracking is on. Left, Middle, Right, Items, Active, Chosen, and
// Options read the live state so a caller can rebuild the bar after a
// theme change.
type Bar struct {
	plane  *daifuku.Plane
	opts   BarOptions
	items  []BarItem
	active int
	chosen int
	hits   []Rect
}

// NewBar builds a bar on plane. The plane is not closed by the bar.
func NewBar(plane *daifuku.Plane, opts BarOptions) (*Bar, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	b := &Bar{
		plane:  plane,
		opts:   opts,
		items:  append([]BarItem(nil), opts.Items...),
		chosen: -1,
	}
	b.opts.Style = defaultStyle(opts.Style, daifuku.Style{}.WithAttr(daifuku.Reverse))
	b.opts.ActiveSt = defaultStyle(opts.ActiveSt, daifuku.Style{}.WithAttr(daifuku.Bold|daifuku.Underline))
	b.opts.Disabled = defaultStyle(opts.Disabled, daifuku.Style{}.WithAttr(daifuku.Reverse|daifuku.Dim))
	if len(b.items) > 0 {
		b.active = clamp(opts.Active, 0, len(b.items)-1)
		b.skipDisabled(1)
	}
	if opts.HasChosen && opts.Chosen >= 0 && opts.Chosen < len(b.items) {
		b.chosen = opts.Chosen
	}
	return b, nil
}

// Plane is the plane the bar draws on.
func (b *Bar) Plane() *daifuku.Plane {
	if b == nil {
		return nil
	}
	return b.plane
}

// Left is the current left status segment.
func (b *Bar) Left() string {
	if b == nil {
		return ""
	}
	return b.opts.Left
}

// SetLeft replaces the left status segment.
func (b *Bar) SetLeft(s string) {
	if b != nil {
		b.opts.Left = s
	}
}

// Middle is the current middle status segment.
func (b *Bar) Middle() string {
	if b == nil {
		return ""
	}
	return b.opts.Middle
}

// SetMiddle replaces the middle status segment.
func (b *Bar) SetMiddle(s string) {
	if b != nil {
		b.opts.Middle = s
	}
}

// Right is the current right status segment.
func (b *Bar) Right() string {
	if b == nil {
		return ""
	}
	return b.opts.Right
}

// SetRight replaces the right status segment.
func (b *Bar) SetRight(s string) {
	if b != nil {
		b.opts.Right = s
	}
}

// Items returns a copy of the current interactive labels.
func (b *Bar) Items() []BarItem {
	if b == nil {
		return nil
	}
	return append([]BarItem(nil), b.items...)
}

// SetItems replaces the interactive labels. Active is clamped.
func (b *Bar) SetItems(items []BarItem) {
	if b == nil {
		return
	}
	b.items = append([]BarItem(nil), items...)
	if len(b.items) == 0 {
		b.active = 0
		return
	}
	b.active = clamp(b.active, 0, len(b.items)-1)
	b.skipDisabled(1)
}

// Style is the bar fill and segment style, including the widget default
// when construction received a zero Style.
func (b *Bar) Style() daifuku.Style {
	if b == nil {
		return daifuku.Style{}
	}
	return b.opts.Style
}

// ActiveSt is the highlighted item style, including the widget default
// when construction received a zero ActiveSt.
func (b *Bar) ActiveSt() daifuku.Style {
	if b == nil {
		return daifuku.Style{}
	}
	return b.opts.ActiveSt
}

// Disabled is the disabled item style, including the widget default
// when construction received a zero Disabled style.
func (b *Bar) Disabled() daifuku.Style {
	if b == nil {
		return daifuku.Style{}
	}
	return b.opts.Disabled
}

// Options returns a snapshot that rebuilds this bar on a plane.
// Left, Middle, Right, Items, Active, Chosen, HasChosen, and the
// resolved styles are the live values.
func (b *Bar) Options() BarOptions {
	if b == nil {
		return BarOptions{}
	}
	opts := b.opts
	opts.Items = append([]BarItem(nil), b.items...)
	opts.Active = b.active
	opts.Chosen = 0
	opts.HasChosen = false
	if b.chosen >= 0 {
		opts.Chosen = b.chosen
		opts.HasChosen = true
	}
	return opts
}

// Active is the highlighted item index, or 0 when there are no items.
func (b *Bar) Active() int {
	if b == nil {
		return 0
	}
	return b.active
}

// SetActive moves the highlight to i when that item can take focus.
func (b *Bar) SetActive(i int) {
	if b == nil || len(b.items) == 0 {
		return
	}
	b.active = clamp(i, 0, len(b.items)-1)
	if b.items[b.active].Disabled {
		b.skipDisabled(1)
	}
}

// Chosen is the last item activated by Enter, Space, or a click.
// ok is false when nothing has been chosen.
func (b *Bar) Chosen() (index int, ok bool) {
	if b == nil || b.chosen < 0 {
		return 0, false
	}
	return b.chosen, true
}

// Offer handles menu keys and, when mouse tracking is on, clicks.
func (b *Bar) Offer(ev daifuku.Event) bool {
	if b == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return b.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(b.plane) {
		return false
	}
	return b.offerMouse(me)
}

func (b *Bar) offerKey(k daifuku.Key) bool {
	if len(b.items) == 0 {
		return false
	}
	switch k.Code {
	case daifuku.KeyLeft:
		b.move(-1)
		return true
	case daifuku.KeyRight:
		b.move(1)
		return true
	case daifuku.KeyHome:
		b.active = 0
		b.skipDisabled(1)
		return true
	case daifuku.KeyEnd:
		b.active = len(b.items) - 1
		b.skipDisabled(-1)
		return true
	default:
		if activateKey(k) {
			b.choose(b.active)
			return true
		}
		return false
	}
}

func (b *Bar) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	x, y, inside := local(b.plane, me.X, me.Y)
	if !inside {
		return false
	}
	for i, r := range b.hits {
		if inRect(r, x, y) {
			if i < len(b.items) && !b.items[i].Disabled {
				b.active = i
				b.choose(i)
			}
			return true
		}
	}
	return true
}

func (b *Bar) move(delta int) {
	if len(b.items) == 0 {
		return
	}
	n := len(b.items)
	for i := 0; i < n; i++ {
		b.active = (b.active + delta + n) % n
		if !b.items[b.active].Disabled {
			return
		}
	}
}

func (b *Bar) skipDisabled(dir int) {
	if len(b.items) == 0 {
		return
	}
	if dir == 0 {
		dir = 1
	}
	n := len(b.items)
	for i := 0; i < n; i++ {
		if !b.items[b.active].Disabled {
			return
		}
		b.active = (b.active + dir + n) % n
	}
}

func (b *Bar) choose(i int) {
	if i < 0 || i >= len(b.items) || b.items[i].Disabled {
		return
	}
	b.chosen = i
}

// Draw paints the full-row background, segments, and menu items.
func (b *Bar) Draw() {
	if b == nil || b.plane == nil {
		return
	}
	w, h := b.plane.Size()
	b.plane.Clear()
	fillPlane(b.plane, b.opts.Style)
	b.hits = b.hits[:0]
	if w < 1 || h < 1 {
		return
	}
	y := 0
	left := b.opts.Left
	x := 0
	if left != "" {
		put(b.plane, 0, y, clip(left, w), b.opts.Style)
		x = daifuku.StringWidth(clip(left, w))
		if x < w {
			x++
		}
	}
	if len(b.items) > 0 {
		b.drawItems(x, y, w)
	}
	if b.opts.Middle != "" {
		mw := daifuku.StringWidth(b.opts.Middle)
		mx := (w - mw) / 2
		if mx < 0 {
			mx = 0
		}
		put(b.plane, mx, y, clip(b.opts.Middle, w-mx), b.opts.Style)
	}
	if b.opts.Right != "" {
		rw := daifuku.StringWidth(b.opts.Right)
		rx := w - rw
		if rx < 0 {
			rx = 0
		}
		put(b.plane, rx, y, clip(b.opts.Right, w), b.opts.Style)
	}
}

func (b *Bar) drawItems(x, y, w int) {
	b.hits = make([]Rect, len(b.items))
	for i, it := range b.items {
		label := " " + it.Label + " "
		lw := daifuku.StringWidth(label)
		if x >= w {
			b.hits[i] = Rect{}
			continue
		}
		if x+lw > w {
			label = clip(label, w-x)
			lw = daifuku.StringWidth(label)
		}
		st := b.opts.Style
		if it.Disabled {
			st = b.opts.Disabled
		} else if i == b.active {
			st = b.opts.ActiveSt
		}
		put(b.plane, x, y, label, st)
		b.hits[i] = Rect{X: x, Y: y, W: lw, H: 1}
		x += lw
		if x < w {
			put(b.plane, x, y, " ", b.opts.Style)
			x++
		}
	}
}
