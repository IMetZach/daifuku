package ui

import "github.com/IMetZach/daifuku"

// Button is one label on a ButtonBar.
type Button struct {
	Label    string
	Disabled bool
}

// ButtonBarOptions configures a ButtonBar. A zero Style selects the
// widget default. Focused draws the highlight on the current button.
type ButtonBarOptions struct {
	Buttons  []Button
	Active   int
	Focused  bool
	Style    daifuku.Style
	Focus    daifuku.Style
	Disabled daifuku.Style
}

// ButtonBar is a horizontal row of buttons.
//
// Tab and Right move forward. Shift-Tab and Left move back. Enter and
// Space activate the focused button. A click does the same when mouse
// tracking is on.
type ButtonBar struct {
	plane   *daifuku.Plane
	opts    ButtonBarOptions
	buttons []Button
	active  int
	focused bool
	chosen  int
	hits    []Rect
}

// NewButtonBar builds a button row on plane. The plane is not closed.
func NewButtonBar(plane *daifuku.Plane, opts ButtonBarOptions) (*ButtonBar, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	b := &ButtonBar{
		plane:   plane,
		opts:    opts,
		buttons: append([]Button(nil), opts.Buttons...),
		focused: opts.Focused,
		chosen:  -1,
	}
	b.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	b.opts.Focus = defaultStyle(opts.Focus, daifuku.Style{}.WithAttr(daifuku.Reverse))
	b.opts.Disabled = defaultStyle(opts.Disabled, daifuku.Style{}.WithAttr(daifuku.Dim))
	if len(b.buttons) > 0 {
		b.active = clamp(opts.Active, 0, len(b.buttons)-1)
		b.skipDisabled(1)
	}
	return b, nil
}

// Plane is the plane the buttons draw on.
func (b *ButtonBar) Plane() *daifuku.Plane {
	if b == nil {
		return nil
	}
	return b.plane
}

// SetButtons replaces the labels. Active is clamped.
func (b *ButtonBar) SetButtons(buttons []Button) {
	if b == nil {
		return
	}
	b.buttons = append([]Button(nil), buttons...)
	if len(b.buttons) == 0 {
		b.active = 0
		return
	}
	b.active = clamp(b.active, 0, len(b.buttons)-1)
	b.skipDisabled(1)
}

// SetFocused selects whether the active button uses the focus style.
func (b *ButtonBar) SetFocused(focused bool) {
	if b != nil {
		b.focused = focused
	}
}

// Focused reports whether the bar is drawing a focused button.
func (b *ButtonBar) Focused() bool {
	return b != nil && b.focused
}

// Active is the focused button index.
func (b *ButtonBar) Active() int {
	if b == nil {
		return 0
	}
	return b.active
}

// SetActive moves focus to i when that button can take it.
func (b *ButtonBar) SetActive(i int) {
	if b == nil || len(b.buttons) == 0 {
		return
	}
	b.active = clamp(i, 0, len(b.buttons)-1)
	if b.buttons[b.active].Disabled {
		b.skipDisabled(1)
	}
}

// Chosen is the last button activated by Enter, Space, or a click.
// ok is false when nothing has been chosen.
func (b *ButtonBar) Chosen() (index int, ok bool) {
	if b == nil || b.chosen < 0 {
		return 0, false
	}
	return b.chosen, true
}

// Offer handles Tab, arrows, activation keys, and mouse clicks.
func (b *ButtonBar) Offer(ev daifuku.Event) bool {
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

func (b *ButtonBar) offerKey(k daifuku.Key) bool {
	if len(b.buttons) == 0 {
		return false
	}
	switch k.Code {
	case daifuku.KeyTab:
		if k.Mod&daifuku.ModShift != 0 {
			b.move(-1)
		} else {
			b.move(1)
		}
		return true
	case daifuku.KeyLeft:
		b.move(-1)
		return true
	case daifuku.KeyRight:
		b.move(1)
		return true
	default:
		if activateKey(k) {
			b.activate(b.active)
			return true
		}
		return false
	}
}

func (b *ButtonBar) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	x, y, inside := local(b.plane, me.X, me.Y)
	if !inside {
		return false
	}
	for i, r := range b.hits {
		if inRect(r, x, y) {
			if i < len(b.buttons) && !b.buttons[i].Disabled {
				b.active = i
				b.focused = true
				b.activate(i)
			}
			return true
		}
	}
	return true
}

func (b *ButtonBar) move(delta int) {
	if len(b.buttons) == 0 {
		return
	}
	n := len(b.buttons)
	for i := 0; i < n; i++ {
		b.active = (b.active + delta + n) % n
		if !b.buttons[b.active].Disabled {
			return
		}
	}
}

func (b *ButtonBar) skipDisabled(dir int) {
	if len(b.buttons) == 0 {
		return
	}
	if dir == 0 {
		dir = 1
	}
	n := len(b.buttons)
	for i := 0; i < n; i++ {
		if !b.buttons[b.active].Disabled {
			return
		}
		b.active = (b.active + dir + n) % n
	}
}

func (b *ButtonBar) activate(i int) {
	if i < 0 || i >= len(b.buttons) || b.buttons[i].Disabled {
		return
	}
	b.chosen = i
}

// Draw paints the buttons and records hit targets.
func (b *ButtonBar) Draw() {
	if b == nil || b.plane == nil {
		return
	}
	w, h := b.plane.Size()
	b.plane.Clear()
	fillPlane(b.plane, b.opts.Style)
	b.hits = make([]Rect, len(b.buttons))
	if w < 1 || h < 1 {
		return
	}
	x := 0
	y := 0
	for i, btn := range b.buttons {
		label := "[ " + btn.Label + " ]"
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
		if btn.Disabled {
			st = b.opts.Disabled
		} else if i == b.active && b.focused {
			st = b.opts.Focus
		} else if i == b.active {
			st = st.WithAttr(st.Attr | daifuku.Underline)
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
