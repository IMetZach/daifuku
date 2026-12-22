package ui

import "github.com/IMetZach/daifuku"

// Border selects the Panel frame. The zero value is a single-line box.
type Border int

const (
	// BorderSingle draws ┌─┐│└┘ around the plane.
	BorderSingle Border = iota
	// BorderNone draws no frame. InnerRect is then the whole plane.
	BorderNone
)

// PanelOptions configures a Panel. A zero Style selects the widget default:
// a plain border, a bold title, and reverse attributes while focused.
type PanelOptions struct {
	Title       string
	Border      Border
	Focused     bool
	Fill        daifuku.Style
	BorderStyle daifuku.Style
	TitleStyle  daifuku.Style
	FocusBorder daifuku.Style
	FocusTitle  daifuku.Style
}

// Panel is a titled frame on a plane the caller owns.
//
// Draw paints the fill, the optional single-line box, and the title.
// InnerRect is the content area inside the border so a child does not
// overwrite the frame. Focused and unfocused borders use different styles.
type Panel struct {
	plane   *daifuku.Plane
	opts    PanelOptions
	focused bool
}

// NewPanel builds a panel on plane. The plane is not closed by the panel.
func NewPanel(plane *daifuku.Plane, opts PanelOptions) (*Panel, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	p := &Panel{plane: plane, opts: opts, focused: opts.Focused}
	p.opts.BorderStyle = defaultStyle(opts.BorderStyle, daifuku.Style{})
	p.opts.TitleStyle = defaultStyle(opts.TitleStyle, daifuku.Style{}.WithAttr(daifuku.Bold))
	p.opts.FocusBorder = defaultStyle(opts.FocusBorder, daifuku.Style{}.WithAttr(daifuku.Bold))
	p.opts.FocusTitle = defaultStyle(opts.FocusTitle, daifuku.Style{}.WithAttr(daifuku.Bold|daifuku.Reverse))
	return p, nil
}

// Plane is the plane the panel draws on.
func (p *Panel) Plane() *daifuku.Plane {
	if p == nil {
		return nil
	}
	return p.plane
}

// SetTitle replaces the header title. An empty title draws none.
func (p *Panel) SetTitle(title string) {
	if p == nil {
		return
	}
	p.opts.Title = title
}

// Title is the current header title.
func (p *Panel) Title() string {
	if p == nil {
		return ""
	}
	return p.opts.Title
}

// SetFocused selects the focused or unfocused border and title styles.
func (p *Panel) SetFocused(focused bool) {
	if p == nil {
		return
	}
	p.focused = focused
}

// Focused reports whether the panel is using the focused styles.
func (p *Panel) Focused() bool {
	return p != nil && p.focused
}

// InnerRect is the content rectangle in plane-local cells.
//
// With BorderSingle and a plane at least 2×2, the rectangle is inset by
// one cell on every side. A smaller plane, or BorderNone, returns the
// whole plane. Children should draw only inside this rectangle.
func (p *Panel) InnerRect() Rect {
	if p == nil || p.plane == nil {
		return Rect{}
	}
	w, h := p.plane.Size()
	if p.opts.Border == BorderNone || w < 2 || h < 2 {
		return Rect{X: 0, Y: 0, W: w, H: h}
	}
	return Rect{X: 1, Y: 1, W: w - 2, H: h - 2}
}

// Draw paints the fill, frame, and title for the current plane size.
func (p *Panel) Draw() {
	if p == nil || p.plane == nil {
		return
	}
	w, h := p.plane.Size()
	p.plane.Clear()
	fillPlane(p.plane, p.opts.Fill)
	if p.opts.Border == BorderNone || w < 2 || h < 2 {
		if p.opts.Title != "" && h > 0 {
			st := p.titleStyle()
			put(p.plane, 0, 0, pad(p.opts.Title, w), st)
		}
		return
	}
	drawBox(p.plane, 0, 0, w, h, p.borderStyle(), p.opts.Title, p.titleStyle())
}

func (p *Panel) borderStyle() daifuku.Style {
	if p.focused {
		return p.opts.FocusBorder
	}
	return p.opts.BorderStyle
}

func (p *Panel) titleStyle() daifuku.Style {
	if p.focused {
		return p.opts.FocusTitle
	}
	return p.opts.TitleStyle
}
