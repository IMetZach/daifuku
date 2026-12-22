package daifuku

import (
	"github.com/IMetZach/daifuku/internal/cell"
	"github.com/IMetZach/daifuku/internal/plane"
)

// Plane is a rectangular layer on a Screen.
//
// The root plane, from Screen.Root, covers the screen. Screen.SetCell,
// SetString, and Clear draw on that root. It is opaque: undrawn cells are
// blank, which is what a program with no extra planes already saw.
//
// Screen.NewPlane and Plane.NewPlane create a child clipped to its parent.
// The origin is the parent's top left and may sit partly outside it; only
// the intersection is visible. Children move with the parent. A new plane's
// base is passthrough, so undrawn cells show whatever is below. SetBase
// makes that base an opaque style. Erase punches a transparent hole even
// when the base is opaque. Drawn cells are opaque.
//
// Z-order is among non-root planes. A higher Z paints later. The root is
// always the bottom layer. Raise and Lower move a plane within that order.
//
// A wide grapheme is kept whole. It is not drawn if it does not fit in the
// plane's row. If a higher plane or a clip edge covers part of it, the
// visible primary column becomes a single-column space in the glyph's style
// so a continuation cell is never shown without its primary.
//
// Planes are not safe to draw from two goroutines. Use the same goroutine
// that calls the Screen drawing methods. Methods on a nil Plane do nothing.
type Plane struct {
	s        *Screen
	p        *plane.Plane
	fadeOrig *Snapshot
}

// Root returns the screen-sized plane that SetCell, SetString, and Clear
// draw on. The pointer is stable for the life of the screen.
func (s *Screen) Root() *Plane {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.std
}

// NewPlane creates a passthrough child of the root, clipped to the screen.
// x and y are the root's top left. A non-positive size is raised to 1.
// After Close, NewPlane returns nil.
func (s *Screen) NewPlane(x, y, w, h int) *Plane {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.root == nil {
		return nil
	}
	ch := s.root.NewChild(x, y, w, h)
	if ch == nil {
		return nil
	}
	return &Plane{s: s, p: ch}
}

// NewPlane creates a passthrough child of p, clipped to p. x and y are
// relative to p. A non-positive size is raised to 1.
func (p *Plane) NewPlane(x, y, w, h int) *Plane {
	if p == nil || p.s == nil {
		return nil
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.s.closed || p.p == nil {
		return nil
	}
	ch := p.p.NewChild(x, y, w, h)
	if ch == nil {
		return nil
	}
	return &Plane{s: p.s, p: ch}
}

// Screen returns the screen this plane draws on.
func (p *Plane) Screen() *Screen {
	if p == nil {
		return nil
	}
	return p.s
}

// Parent returns the plane this one is clipped to. The root's parent is nil.
// The returned pointer is a handle for that layer; it is not the same
// pointer as an earlier NewPlane result, except for the root.
func (p *Plane) Parent() *Plane {
	if p == nil || p.s == nil {
		return nil
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return nil
	}
	parent := p.p.Parent()
	if parent == nil {
		return nil
	}
	if parent == p.s.root {
		return p.s.std
	}
	return &Plane{s: p.s, p: parent}
}

// Pile is the pile this plane belongs to. The screen root and planes
// created with Screen.NewPlane are in the default pile, which is nil.
func (p *Plane) Pile() *Pile {
	if p == nil || p.s == nil {
		return nil
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return nil
	}
	return p.s.pileOf(p.p)
}

// Origin is the position relative to the parent, in cells. The root is 0, 0.
func (p *Plane) Origin() (x, y int) {
	if p == nil || p.s == nil {
		return 0, 0
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return 0, 0
	}
	return p.p.Origin()
}

// Size returns the plane's width and height in cells.
func (p *Plane) Size() (width, height int) {
	if p == nil || p.s == nil {
		return 0, 0
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return 0, 0
	}
	return p.p.Size()
}

// Z returns the stacking order. Higher values paint above. The root's Z
// does not change the order; the root stays underneath.
func (p *Plane) Z() int {
	if p == nil || p.s == nil {
		return 0
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return 0
	}
	return p.p.Z()
}

// Passthrough reports whether undrawn cells show the layers below.
func (p *Plane) Passthrough() bool {
	if p == nil || p.s == nil {
		return false
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	return p.p != nil && p.p.Passthrough()
}

// Move sets the origin relative to the parent. The root ignores Move.
func (p *Plane) Move(x, y int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Move(x, y)
	}
}

// Resize changes the grid and keeps the overlapping top-left content.
// A wide grapheme that no longer fits becomes a single-column space.
// A non-positive size is raised to 1.
func (p *Plane) Resize(width, height int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Resize(width, height)
	}
}

// SetZ sets the stacking order among non-root planes. The root ignores it.
func (p *Plane) SetZ(z int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.SetZ(z)
	}
}

// Raise paints p above every other non-root plane.
func (p *Plane) Raise() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Raise()
	}
}

// Lower paints p below every other non-root plane. It still paints above
// the root.
func (p *Plane) Lower() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Lower()
	}
}

// SetBase makes undrawn cells an opaque space in st. Cells already drawn
// stay. Holes from Erase stay transparent.
func (p *Plane) SetBase(st Style) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.SetBase(st)
	}
}

// SetPassthrough makes undrawn cells show the planes below.
func (p *Plane) SetPassthrough() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.SetPassthrough()
	}
}

// Clear drops drawn cells and holes back to the base.
func (p *Plane) Clear() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Clear()
	}
}

// Fill covers the plane with opaque spaces in st.
func (p *Plane) Fill(st Style) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Fill(st)
	}
}

// SetCell draws r at a local cell. Out-of-range cells, zero-width scalars,
// and wide runes that do not fit on the rest of the row are ignored.
func (p *Plane) SetCell(x, y int, r rune, st Style) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.SetCell(x, y, r, cell.Style(st))
	}
}

// SetString draws text on one row starting at x, y. It does not wrap.
// Text is measured in grapheme clusters. Clusters past the right edge are
// clipped, and a wide cluster is kept whole or not drawn.
func (p *Plane) SetString(x, y int, text string, st Style) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.SetString(x, y, text, cell.Style(st))
	}
}

// Erase punches a transparent hole at x, y. A wide grapheme is removed as
// a whole.
func (p *Plane) Erase(x, y int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p != nil {
		p.p.Erase(x, y)
	}
}

// CellView is one column of a plane, in that plane's local coordinates.
//
// Text is empty for a wide-glyph continuation, an undrawn base column, and
// a hole. Width is 0 only for a continuation; every other column reports a
// positive width so a walker can step. Drawn is true for columns written by
// SetCell or SetString. Hole is true for Erase. An undrawn column reports
// the base style.
type CellView struct {
	Text  string
	Rune  rune
	Style Style
	Width int
	Drawn bool
	Hole  bool
}

// Cell reports the column at local x, y. ok is false when p is nil or the
// coordinate is outside the plane. The root and every child can be read
// this way, including a screen opened with WithoutTTY, so tests can check
// a widget without parsing a Flush diff.
func (p *Plane) Cell(x, y int) (CellView, bool) {
	if p == nil || p.s == nil {
		return CellView{}, false
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return CellView{}, false
	}
	c, kind, ok := p.p.At(x, y)
	if !ok {
		return CellView{}, false
	}
	return CellView{
		Text:  c.Cluster,
		Rune:  c.Rune,
		Style: Style{Attr: c.Attr, Underline: c.Underline, FG: c.FG, BG: c.BG},
		Width: c.Width,
		Drawn: kind == plane.CellDrawn,
		Hole:  kind == plane.CellHole,
	}, true
}

// Close removes the plane and its children from the stack. The root ignores
// Close; close the Screen instead. Close is safe to call more than once.
func (p *Plane) Close() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil {
		return
	}
	if p.p.PileRoot() {
		if pile := p.s.pileOf(p.p); pile != nil {
			pile.closed = true
			if pile.root != nil {
				pile.root.Close()
			}
			dst := p.s.piles[:0]
			for _, q := range p.s.piles {
				if q != pile {
					dst = append(dst, q)
				}
			}
			p.s.piles = dst
			return
		}
	}
	p.p.Close()
}
