package ui

import "github.com/IMetZach/daifuku"

// ModalOptions configures a Modal overlay. Width and Height of 0 pick a
// default size that fits the screen. The overlay is centered until Place
// pins it. Title is drawn by Draw on the overlay plane.
type ModalOptions struct {
	Title  string
	Width  int
	Height int
	Z      int
}

// Modal is one child plane on a Screen, centered or positioned.
//
// Show mounts the plane if it is not already mounted. Hide closes it.
// Resize and ResizeTo remount at the new geometry and close the previous
// plane first. Draw never calls NewPlane. Close is Hide.
type Modal struct {
	scr     *daifuku.Screen
	opts    ModalOptions
	plane   *daifuku.Plane
	visible bool
	sw, sh  int
	placed  bool
	px, py  int
}

// NewModal builds a hidden overlay on scr. The screen is not closed.
func NewModal(scr *daifuku.Screen, opts ModalOptions) (*Modal, error) {
	if scr == nil {
		return nil, ErrNilScreen
	}
	return &Modal{scr: scr, opts: opts}, nil
}

// Screen is the screen the overlay mounts on.
func (m *Modal) Screen() *daifuku.Screen {
	if m == nil {
		return nil
	}
	return m.scr
}

// Plane is the mounted child, or nil while hidden.
func (m *Modal) Plane() *daifuku.Plane {
	if m == nil || !m.visible {
		return nil
	}
	return m.plane
}

// Title is the overlay title.
func (m *Modal) Title() string {
	if m == nil {
		return ""
	}
	return m.opts.Title
}

// SetTitle replaces the overlay title.
func (m *Modal) SetTitle(title string) {
	if m != nil {
		m.opts.Title = title
	}
}

// Visible reports whether the overlay plane is mounted.
func (m *Modal) Visible() bool {
	return m != nil && m.visible && m.plane != nil
}

// Place pins the overlay at x, y on the next Show or Resize.
// A visible overlay remounts at the new origin.
func (m *Modal) Place(x, y int) {
	if m == nil {
		return
	}
	m.placed = true
	m.px, m.py = x, y
	if m.visible {
		m.Resize()
	}
}

// Center puts the overlay back in the middle of the screen.
func (m *Modal) Center() {
	if m == nil {
		return
	}
	m.placed = false
	if m.visible {
		m.Resize()
	}
}

// Show mounts the overlay. A plane that is already mounted is reused.
func (m *Modal) Show() {
	if m == nil || m.scr == nil {
		return
	}
	w, h := m.scr.Size()
	m.mount(w, h)
}

// Hide closes the overlay plane. A later Show mounts a new one.
func (m *Modal) Hide() {
	if m == nil {
		return
	}
	m.unmount()
}

// Close is Hide.
func (m *Modal) Close() {
	m.Hide()
}

// Resize remounts a visible overlay for the current screen size.
// A hidden overlay stays hidden. Call this after a ResizeEvent.
func (m *Modal) Resize() {
	if m == nil || m.scr == nil {
		return
	}
	w, h := m.scr.Size()
	m.ResizeTo(w, h)
}

// ResizeTo remounts a visible overlay as if the screen were w by h.
// The previous plane is closed before a new one is created.
func (m *Modal) ResizeTo(w, h int) {
	if m == nil {
		return
	}
	if !m.visible {
		m.sw, m.sh = w, h
		return
	}
	m.unmount()
	m.mount(w, h)
}

func (m *Modal) mount(sw, sh int) {
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	m.sw, m.sh = sw, sh
	x, y, w, h := m.geometry(sw, sh)
	if m.plane != nil && m.visible {
		pw, ph := m.plane.Size()
		ox, oy := m.plane.Origin()
		if pw == w && ph == h && ox == x && oy == y {
			m.plane.Raise()
			return
		}
		m.unmount()
	}
	p := m.scr.NewPlane(x, y, w, h)
	if p == nil {
		m.visible = false
		m.plane = nil
		return
	}
	p.SetBase(daifuku.Style{})
	if m.opts.Z != 0 {
		p.SetZ(m.opts.Z)
	} else {
		p.Raise()
	}
	m.plane = p
	m.visible = true
}

func (m *Modal) unmount() {
	if m.plane != nil {
		m.plane.Close()
		m.plane = nil
	}
	m.visible = false
}

func (m *Modal) geometry(sw, sh int) (x, y, w, h int) {
	w = m.opts.Width
	h = m.opts.Height
	if w <= 0 {
		w = sw * 2 / 3
		if w < 10 {
			w = sw
		}
	}
	if h <= 0 {
		h = sh * 2 / 3
		if h < 5 {
			h = sh
		}
	}
	if w > sw {
		w = sw
	}
	if h > sh {
		h = sh
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if m.placed {
		x = m.px
		y = m.py
	} else {
		x = (sw - w) / 2
		y = (sh - h) / 2
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+w > sw {
		x = sw - w
		if x < 0 {
			x = 0
		}
	}
	if y+h > sh {
		y = sh - h
		if y < 0 {
			y = 0
		}
	}
	return x, y, w, h
}

// InnerRect is the content rectangle of a Panel drawn on the overlay.
// A hidden modal returns an empty rectangle.
func (m *Modal) InnerRect() Rect {
	if m == nil || m.plane == nil {
		return Rect{}
	}
	p, err := NewPanel(m.plane, PanelOptions{Title: m.opts.Title, Focused: true})
	if err != nil {
		return Rect{}
	}
	return p.InnerRect()
}

// Draw paints a focused titled panel on the overlay plane. A hidden
// modal draws nothing and does not create a plane.
func (m *Modal) Draw() {
	if m == nil || !m.visible || m.plane == nil {
		return
	}
	panel, err := NewPanel(m.plane, PanelOptions{Title: m.opts.Title, Focused: true})
	if err != nil {
		return
	}
	panel.Draw()
}
