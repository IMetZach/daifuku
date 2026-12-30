package ui

import "github.com/IMetZach/daifuku"

// ModalOptions configures a Modal overlay. Width and Height of 0 pick a
// default size that fits the screen. The overlay is centered until Place
// pins it. Title is drawn by Draw on the overlay plane.
//
// Panel holds optional frame and fill styles. A zero Panel keeps the
// default focused panel: a single-line box, a bold reverse title, and a
// zero fill. Title on ModalOptions is the overlay title; Panel.Title is
// used only when ModalOptions.Title is empty. Draw always paints the
// focused styles, matching the previous default.
type ModalOptions struct {
	Title  string
	Width  int
	Height int
	Z      int
	Panel  PanelOptions
}

// Modal is one overlay plane on a Screen, centered or positioned, plus an
// inner content plane clipped to the panel's InnerRect.
//
// Show mounts the overlay if it is not already mounted and creates the
// content plane as a child of that overlay. Hide closes both planes. A
// later Show mounts new planes. Resize and ResizeTo remount at the new
// geometry and close the previous planes first, so Plane and Content
// return new handles after a remount. While the overlay stays mounted at
// the same size and origin, Show reuses both handles. Draw never calls
// NewPlane. Close is Hide.
//
// The content plane is passthrough and matches InnerRect, so a child
// cannot paint over the frame. Callers that still draw on Plane inside
// InnerRect keep working: undrawn content cells show the overlay.
type Modal struct {
	scr     *daifuku.Screen
	opts    ModalOptions
	plane   *daifuku.Plane
	content *daifuku.Plane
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

// Plane is the mounted overlay, or nil while hidden.
func (m *Modal) Plane() *daifuku.Plane {
	if m == nil || !m.visible {
		return nil
	}
	return m.plane
}

// Content is the inner plane clipped to InnerRect, or nil while hidden.
//
// The handle is stable while the overlay stays mounted at the same
// geometry. Hide closes it. Resize, ResizeTo, Place, and Center remount
// a visible overlay and replace the handle. Re-read Content after those
// calls. Draw does not create or replace the plane.
func (m *Modal) Content() *daifuku.Plane {
	if m == nil || !m.visible {
		return nil
	}
	return m.content
}

// Title is the overlay title.
func (m *Modal) Title() string {
	if m == nil {
		return ""
	}
	return m.overlayTitle()
}

// SetTitle replaces the overlay title.
func (m *Modal) SetTitle(title string) {
	if m != nil {
		m.opts.Title = title
	}
}

// SetPanel replaces the frame and fill styles. A visible overlay uses
// them on the next Draw. InnerRect and the content plane follow Border.
func (m *Modal) SetPanel(opts PanelOptions) {
	if m == nil {
		return
	}
	m.opts.Panel = opts
	if m.visible {
		m.syncContent()
		if m.plane != nil {
			m.plane.SetBase(m.baseStyle())
		}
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

// Hide closes the overlay plane and its content plane. A later Show
// mounts new ones.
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
// The previous overlay and content planes are closed before new ones
// are created.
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
			m.syncContent()
			return
		}
		m.unmount()
	}
	p := m.scr.NewPlane(x, y, w, h)
	if p == nil {
		m.visible = false
		m.plane = nil
		m.content = nil
		return
	}
	p.SetBase(m.baseStyle())
	if m.opts.Z != 0 {
		p.SetZ(m.opts.Z)
	} else {
		p.Raise()
	}
	m.plane = p
	m.visible = true
	m.syncContent()
}

func (m *Modal) unmount() {
	if m.plane != nil {
		m.plane.Close()
		m.plane = nil
	}
	m.content = nil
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

func (m *Modal) overlayTitle() string {
	if m.opts.Title != "" {
		return m.opts.Title
	}
	return m.opts.Panel.Title
}

func (m *Modal) panelOptions() PanelOptions {
	opts := m.opts.Panel
	opts.Title = m.overlayTitle()
	opts.Focused = true
	return opts
}

func (m *Modal) baseStyle() daifuku.Style {
	if m.opts.Panel.Fill != (daifuku.Style{}) {
		return m.opts.Panel.Fill
	}
	return daifuku.Style{}
}

func (m *Modal) panel() *Panel {
	if m == nil || m.plane == nil {
		return nil
	}
	p, err := NewPanel(m.plane, m.panelOptions())
	if err != nil {
		return nil
	}
	return p
}

// InnerRect is the content rectangle of a Panel drawn on the overlay.
// A hidden modal returns an empty rectangle.
func (m *Modal) InnerRect() Rect {
	p := m.panel()
	if p == nil {
		return Rect{}
	}
	return p.InnerRect()
}

func (m *Modal) syncContent() {
	if m == nil || m.plane == nil {
		m.content = nil
		return
	}
	in := m.InnerRect()
	w, h := in.W, in.H
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if m.content != nil {
		if _, ok := m.content.Cell(0, 0); ok {
			m.content.Move(in.X, in.Y)
			m.content.Resize(w, h)
			m.content.Raise()
			return
		}
		m.content = nil
	}
	ch := m.plane.NewPlane(in.X, in.Y, w, h)
	if ch == nil {
		return
	}
	ch.Raise()
	m.content = ch
}

// Draw paints a focused titled panel on the overlay plane. A hidden
// modal draws nothing and does not create a plane. Frame and fill
// styles come from ModalOptions.Panel.
func (m *Modal) Draw() {
	if m == nil || !m.visible || m.plane == nil {
		return
	}
	panel := m.panel()
	if panel == nil {
		return
	}
	panel.Draw()
}
