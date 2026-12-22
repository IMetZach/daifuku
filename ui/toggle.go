package ui

import "github.com/IMetZach/daifuku"

// ToggleOptions configures a Toggle. A zero Style selects the widget
// default. Checked is the initial state.
type ToggleOptions struct {
	Label        string
	Checked      bool
	Focused      bool
	Style        daifuku.Style
	FocusStyle   daifuku.Style
	CheckedStyle daifuku.Style
}

// Toggle is a compact checkbox drawn with the CheckList glyphs [x] / [ ].
//
// Space, Enter, and a click flip the state. A click is ignored unless
// the screen was opened with WithMouse.
type Toggle struct {
	plane    *daifuku.Plane
	opts     ToggleOptions
	checked  bool
	def      bool
	focused  bool
	err      string
	validate Validator
}

// NewToggle builds a toggle on plane. The plane is not closed.
func NewToggle(plane *daifuku.Plane, opts ToggleOptions) (*Toggle, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	t := newToggle(opts)
	t.plane = plane
	return t, nil
}

func newToggle(opts ToggleOptions) *Toggle {
	t := &Toggle{
		opts:    opts,
		checked: opts.Checked,
		def:     opts.Checked,
		focused: opts.Focused,
	}
	t.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	t.opts.FocusStyle = defaultStyle(opts.FocusStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	t.opts.CheckedStyle = defaultStyle(opts.CheckedStyle, daifuku.Style{}.WithAttr(daifuku.Bold))
	return t
}

// Bind attaches the toggle to plane. Form uses this for a child plane.
func (t *Toggle) Bind(plane *daifuku.Plane) error {
	if t == nil || plane == nil {
		return ErrNilPlane
	}
	t.plane = plane
	return nil
}

// Plane is the plane the toggle draws on.
func (t *Toggle) Plane() *daifuku.Plane {
	if t == nil {
		return nil
	}
	return t.plane
}

// Checked reports whether the box is on.
func (t *Toggle) Checked() bool {
	return t != nil && t.checked
}

// SetChecked sets the box state.
func (t *Toggle) SetChecked(checked bool) {
	if t == nil {
		return
	}
	t.checked = checked
	t.err = ""
}

// Value is "true" when checked and "false" otherwise.
func (t *Toggle) Value() string {
	if t != nil && t.checked {
		return "true"
	}
	return "false"
}

// SetValue checks the box when s is "true", "1", "yes", or "on".
// Any other value clears it.
func (t *Toggle) SetValue(s string) {
	if t == nil {
		return
	}
	switch s {
	case "true", "1", "yes", "on", "True", "TRUE":
		t.checked = true
	default:
		t.checked = false
	}
	t.err = ""
}

// SetValidate sets a validator used by Validate and Form submit.
func (t *Toggle) SetValidate(v Validator) {
	if t != nil {
		t.validate = v
	}
}

// Validate runs the configured validator and stores the error text.
func (t *Toggle) Validate() error {
	if t == nil {
		return nil
	}
	err := runValidate(t.validate, t.Value())
	if err != nil {
		t.err = err.Error()
		return err
	}
	t.err = ""
	return nil
}

// Error is the last validation message, or empty.
func (t *Toggle) Error() string {
	if t == nil {
		return ""
	}
	return t.err
}

// Reset restores the state from construction and clears the error.
func (t *Toggle) Reset() {
	if t == nil {
		return
	}
	t.checked = t.def
	t.err = ""
}

// Toggle flips the box.
func (t *Toggle) Toggle() {
	if t == nil {
		return
	}
	t.checked = !t.checked
	t.err = ""
}

// SetFocused selects whether the toggle uses the focus style.
func (t *Toggle) SetFocused(focused bool) {
	if t != nil {
		t.focused = focused
	}
}

// Focused reports whether the toggle is drawing focused.
func (t *Toggle) Focused() bool {
	return t != nil && t.focused
}

// Offer handles Space, Enter, and clicks when mouse tracking is on.
func (t *Toggle) Offer(ev daifuku.Event) bool {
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

func (t *Toggle) offerKey(k daifuku.Key) bool {
	if activateKey(k) {
		t.Toggle()
		return true
	}
	return false
}

func (t *Toggle) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	_, _, inside := local(t.plane, me.X, me.Y)
	if !inside {
		return false
	}
	t.focused = true
	t.Toggle()
	return true
}

func (t *Toggle) caption() string {
	mark := "[ ]"
	if t.checked {
		mark = "[x]"
	}
	if t.opts.Label == "" {
		return mark
	}
	return mark + " " + t.opts.Label
}

// Draw paints the checkbox on the first row of the plane.
func (t *Toggle) Draw() {
	if t == nil || t.plane == nil {
		return
	}
	w, h := t.plane.Size()
	t.plane.Clear()
	st := t.opts.Style
	if t.checked {
		st = t.opts.CheckedStyle
	}
	if t.focused {
		st = t.opts.FocusStyle
	}
	fillPlane(t.plane, t.opts.Style)
	if w < 1 || h < 1 {
		return
	}
	put(t.plane, 0, 0, pad(t.caption(), w), st)
}
