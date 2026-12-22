package ui

import (
	"fmt"

	"github.com/IMetZach/daifuku"
)

// SelectOptions configures a Select. Values is the cycle list. Selected
// is the initial index. A zero Style selects the widget default.
type SelectOptions struct {
	Label      string
	Values     []string
	Selected   int
	Focused    bool
	Style      daifuku.Style
	FocusStyle daifuku.Style
}

// Select is an inline cycle picker drawn as ‹ Label: Value ›.
//
// Left moves to the previous value. Right, Space, Enter, and a click
// move to the next value. A click is ignored unless the screen was
// opened with WithMouse. An empty list draws ‹ Label: › and ignores
// cycle keys.
type Select struct {
	plane    *daifuku.Plane
	opts     SelectOptions
	values   []string
	index    int
	def      int
	focused  bool
	err      string
	validate Validator
}

// NewSelect builds a picker on plane. The plane is not closed.
func NewSelect(plane *daifuku.Plane, opts SelectOptions) (*Select, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	s := newSelect(opts)
	s.plane = plane
	return s, nil
}

func newSelect(opts SelectOptions) *Select {
	s := &Select{
		opts:    opts,
		values:  append([]string(nil), opts.Values...),
		focused: opts.Focused,
	}
	s.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	s.opts.FocusStyle = defaultStyle(opts.FocusStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	if len(s.values) > 0 {
		s.index = clamp(opts.Selected, 0, len(s.values)-1)
	}
	s.def = s.index
	return s
}

// Bind attaches the picker to plane. Form uses this for a child plane.
func (s *Select) Bind(plane *daifuku.Plane) error {
	if s == nil || plane == nil {
		return ErrNilPlane
	}
	s.plane = plane
	return nil
}

// Plane is the plane the picker draws on.
func (s *Select) Plane() *daifuku.Plane {
	if s == nil {
		return nil
	}
	return s.plane
}

// Selected is the current index, or 0 when the list is empty.
func (s *Select) Selected() int {
	if s == nil {
		return 0
	}
	return s.index
}

// SetSelected moves to i when that index is in range.
func (s *Select) SetSelected(i int) {
	if s == nil || len(s.values) == 0 {
		return
	}
	s.index = clamp(i, 0, len(s.values)-1)
	s.err = ""
}

// Value is the current choice, or empty when the list is empty.
func (s *Select) Value() string {
	if s == nil || len(s.values) == 0 {
		return ""
	}
	return s.values[s.index]
}

// SetValue selects the first matching choice. An unknown value is ignored.
func (s *Select) SetValue(v string) {
	if s == nil {
		return
	}
	for i, item := range s.values {
		if item == v {
			s.index = i
			s.err = ""
			return
		}
	}
}

// SetValidate sets a validator used by Validate and Form submit.
func (s *Select) SetValidate(v Validator) {
	if s != nil {
		s.validate = v
	}
}

// Validate runs the configured validator and stores the error text.
func (s *Select) Validate() error {
	if s == nil {
		return nil
	}
	err := runValidate(s.validate, s.Value())
	if err != nil {
		s.err = err.Error()
		return err
	}
	s.err = ""
	return nil
}

// Error is the last validation message, or empty.
func (s *Select) Error() string {
	if s == nil {
		return ""
	}
	return s.err
}

// Reset restores the index from construction and clears the error.
func (s *Select) Reset() {
	if s == nil {
		return
	}
	s.index = s.def
	s.err = ""
}

// SetFocused selects whether the picker uses the focus style.
func (s *Select) SetFocused(focused bool) {
	if s != nil {
		s.focused = focused
	}
}

// Focused reports whether the picker is drawing focused.
func (s *Select) Focused() bool {
	return s != nil && s.focused
}

// Offer handles cycle keys and clicks when mouse tracking is on.
func (s *Select) Offer(ev daifuku.Event) bool {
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

func (s *Select) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyLeft:
		s.cycle(-1)
		return true
	case daifuku.KeyRight, daifuku.KeyEnter:
		s.cycle(1)
		return true
	case daifuku.KeyRune:
		if k.Mod == 0 && k.Rune == ' ' {
			s.cycle(1)
			return true
		}
		return false
	default:
		return false
	}
}

func (s *Select) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	_, _, inside := local(s.plane, me.X, me.Y)
	if !inside {
		return false
	}
	s.focused = true
	s.cycle(1)
	return true
}

func (s *Select) cycle(delta int) {
	if len(s.values) == 0 {
		return
	}
	n := len(s.values)
	s.index = (s.index + delta%n + n) % n
	s.err = ""
}

func (s *Select) caption() string {
	val := s.Value()
	if s.opts.Label == "" {
		return fmt.Sprintf("‹ %s ›", val)
	}
	return fmt.Sprintf("‹ %s: %s ›", s.opts.Label, val)
}

// Draw paints the inline picker on the first row of the plane.
func (s *Select) Draw() {
	if s == nil || s.plane == nil {
		return
	}
	w, h := s.plane.Size()
	s.plane.Clear()
	st := s.opts.Style
	if s.focused {
		st = s.opts.FocusStyle
	}
	fillPlane(s.plane, s.opts.Style)
	if w < 1 || h < 1 {
		return
	}
	put(s.plane, 0, 0, pad(s.caption(), w), st)
}
