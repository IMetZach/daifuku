// Package plane stacks rectangular layers and flattens them into one cell
// grid. The public API is daifuku.Plane. This package is the compositor.
package plane

import (
	"unicode/utf8"

	"github.com/IMetZach/daifuku/internal/cell"
	"github.com/IMetZach/daifuku/internal/width"
)

const (
	kindBase uint8 = iota
	kindDrawn
	kindHole
)

// CellKind is the provenance of one column: the base, a drawn glyph, or a hole.
type CellKind uint8

const (
	// CellBase is an undrawn column. Its style is the plane base.
	CellBase CellKind = iota
	// CellDrawn was written by SetCell or SetString, including a wide glyph's continuation.
	CellDrawn
	// CellHole was punched out by Erase and stays transparent.
	CellHole
)

type pcell struct {
	c    cell.Cell
	kind uint8
}

// Plane is one layer. The root covers the screen, is always painted at the
// bottom, and starts with an opaque blank base. A child is clipped to its
// parent and starts as passthrough: cells that have not been drawn show
// whatever is underneath. A pile root is a second base: it is not the
// screen root, it clips its children, and pile order decides which pile
// paints later.
type Plane struct {
	root     *Plane
	parent   *Plane
	children []*Plane
	x, y     int
	w, h     int
	z        int
	seq      int
	pile     int
	nextSeq  *int
	cells    []pcell
	base     cell.Style
	pass     bool
	closed   bool
	isRoot   bool
	pileRoot bool
	// graphemes lives on the root. Children read it from there so the
	// stack uses one width mode.
	graphemes bool
}

// NewRoot returns an opaque blank plane of the given size. Non-positive
// dimensions are raised to 1.
func NewRoot(w, h int) *Plane {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	n := 0
	p := &Plane{
		w:         w,
		h:         h,
		isRoot:    true,
		pass:      false,
		nextSeq:   &n,
		cells:     make([]pcell, w*h),
		graphemes: true,
	}
	p.root = p
	return p
}

// NewPileRoot returns a passthrough pile base at x, y with the given size.
// Non-positive dimensions are raised to 1. The pile starts above the
// default pile (order 1). Children clip to this plane.
func NewPileRoot(x, y, w, h int) *Plane {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	n := 0
	p := &Plane{
		x:         x,
		y:         y,
		w:         w,
		h:         h,
		pile:      1,
		pileRoot:  true,
		pass:      true,
		nextSeq:   &n,
		cells:     make([]pcell, w*h),
		graphemes: true,
	}
	p.root = p
	return p
}

// NewChild creates a passthrough plane clipped to p. x and y are relative
// to p and may be negative or past p's edges. The new plane is above its
// siblings. A closed parent returns nil.
func (p *Plane) NewChild(x, y, w, h int) *Plane {
	if p == nil || p.closed {
		return nil
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	*p.root.nextSeq++
	c := &Plane{
		root:    p.root,
		parent:  p,
		x:       x,
		y:       y,
		w:       w,
		h:       h,
		z:       p.topZ() + 1,
		seq:     *p.root.nextSeq,
		pass:    true,
		cells:   make([]pcell, w*h),
		nextSeq: p.root.nextSeq,
	}
	p.children = append(p.children, c)
	return c
}

func (p *Plane) topZ() int {
	max := 0
	p.root.each(func(q *Plane) {
		if !q.isBase() && q.z > max {
			max = q.z
		}
	})
	return max
}

func (p *Plane) isBase() bool {
	return p != nil && (p.isRoot || p.pileRoot)
}

// Parent is nil for the screen root and for a pile root.
func (p *Plane) Parent() *Plane {
	if p == nil {
		return nil
	}
	return p.parent
}

// Children returns the open children of p, in creation order.
func (p *Plane) Children() []*Plane {
	if p == nil || p.closed {
		return nil
	}
	out := make([]*Plane, 0, len(p.children))
	for _, c := range p.children {
		if c != nil && !c.closed {
			out = append(out, c)
		}
	}
	return out
}

// IsRoot reports whether p is the screen plane.
func (p *Plane) IsRoot() bool {
	return p != nil && p.isRoot
}

// PileRoot reports whether p is the base of an extra pile.
func (p *Plane) PileRoot() bool {
	return p != nil && p.pileRoot
}

// PileOrder is the stacking order of this plane's pile. Higher paints later.
func (p *Plane) PileOrder() int {
	if p == nil || p.root == nil {
		return 0
	}
	return p.root.pile
}

// SetPileOrder sets the stacking order of this plane's pile.
func (p *Plane) SetPileOrder(n int) {
	if p == nil || p.root == nil {
		return
	}
	p.root.pile = n
}

// Closed reports whether Close has removed p.
func (p *Plane) Closed() bool {
	return p == nil || p.closed
}

// Origin is p's position relative to its parent. The root is always 0, 0.
func (p *Plane) Origin() (x, y int) {
	if p == nil {
		return 0, 0
	}
	return p.x, p.y
}

// Size is p's grid in cells.
func (p *Plane) Size() (w, h int) {
	if p == nil {
		return 0, 0
	}
	return p.w, p.h
}

// Z is the stacking order among non-root planes. Higher paints above.
// The root is always underneath, regardless of this value.
func (p *Plane) Z() int {
	if p == nil {
		return 0
	}
	return p.z
}

// Passthrough reports whether undrawn cells show the planes below.
func (p *Plane) Passthrough() bool {
	return p != nil && p.pass
}

// Move sets the origin relative to the parent. The screen root ignores it.
// A pile root moves in screen coordinates.
func (p *Plane) Move(x, y int) {
	if p == nil || p.closed || p.isRoot {
		return
	}
	p.x, p.y = x, y
}

// Resize changes the grid and keeps the overlapping top-left content.
// A wide grapheme that no longer fits is replaced by a single-column space.
func (p *Plane) Resize(w, h int) {
	if p == nil || p.closed {
		return
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if p.w == w && p.h == h {
		return
	}
	next := make([]pcell, w*h)
	cw, ch := p.w, p.h
	if cw > w {
		cw = w
	}
	if ch > h {
		ch = h
	}
	for y := 0; y < ch; y++ {
		copy(next[y*w:y*w+cw], p.cells[y*p.w:y*p.w+cw])
	}
	p.cells = next
	p.w, p.h = w, h
	p.repairEdges()
}

// SetZ sets the stacking order. The screen root and a pile root ignore it.
func (p *Plane) SetZ(z int) {
	if p == nil || p.closed || p.isBase() {
		return
	}
	p.z = z
}

// Raise places p above every other plane in its pile.
func (p *Plane) Raise() {
	if p == nil || p.closed || p.isBase() {
		return
	}
	p.z = p.topZ() + 1
}

// Lower places p below every other plane in its pile. It still paints
// above that pile's base.
func (p *Plane) Lower() {
	if p == nil || p.closed || p.isBase() {
		return
	}
	min := p.z
	p.root.each(func(q *Plane) {
		if !q.isBase() && q.z < min {
			min = q.z
		}
	})
	p.z = min - 1
}

// SetBase makes undrawn cells an opaque space in st. Cells already drawn
// are kept. Holes punched with Erase stay transparent.
func (p *Plane) SetBase(st cell.Style) {
	if p == nil || p.closed {
		return
	}
	p.base = st
	p.pass = false
}

// SetPassthrough makes undrawn cells show the planes below.
func (p *Plane) SetPassthrough() {
	if p == nil || p.closed {
		return
	}
	p.pass = true
}

// Clear drops drawn cells and holes back to the base.
func (p *Plane) Clear() {
	if p == nil || p.closed {
		return
	}
	for i := range p.cells {
		p.cells[i] = pcell{}
	}
}

// Fill covers the plane with opaque spaces in st.
func (p *Plane) Fill(st cell.Style) {
	if p == nil || p.closed {
		return
	}
	sp := space(st)
	for i := range p.cells {
		p.cells[i] = pcell{kind: kindDrawn, c: sp}
	}
}

// SetCell draws r at a local cell. A wide rune that does not fit on the
// rest of the row is ignored. Zero-width scalars are ignored.
func (p *Plane) SetCell(x, y int, r rune, st cell.Style) {
	if p == nil || p.closed || r == utf8.RuneError {
		return
	}
	w := width.Rune(r)
	if w < 1 {
		return
	}
	p.place(x, y, string(r), w, st)
}

// SetGraphemeClustering selects how SetString measures text for this
// stack. True keeps each grapheme cluster on one cell. False measures
// each code point. The flag is stored on the pile or screen root.
func (p *Plane) SetGraphemeClustering(on bool) {
	if p == nil || p.root == nil {
		return
	}
	p.root.graphemes = on
}

// SetString draws text on one row. It does not wrap. Runs that would pass
// the right edge are clipped, and a wide run is kept whole.
func (p *Plane) SetString(x, y int, text string, st cell.Style) {
	if p == nil || p.closed || y < 0 || y >= p.h {
		return
	}
	on := true
	if p.root != nil {
		on = p.root.graphemes
	}
	for _, g := range width.Segments(text, on) {
		if g.Width < 1 {
			continue
		}
		if x >= p.w || x+g.Width > p.w {
			return
		}
		p.place(x, y, g.Text, g.Width, st)
		x += g.Width
	}
}

// Erase punches a transparent hole. A wide grapheme is erased as a whole
// so a continuation is not left behind.
func (p *Plane) Erase(x, y int) {
	if p == nil || p.closed || x < 0 || y < 0 || x >= p.w || y >= p.h {
		return
	}
	start, end := x, x+1
	c := p.cells[y*p.w+x]
	if c.kind == kindDrawn && c.c.Width == 0 {
		for i := x - 1; i >= 0; i-- {
			q := p.cells[y*p.w+i]
			if q.kind == kindDrawn && q.c.Width > 1 && i+q.c.Width > x {
				start = i
				end = i + q.c.Width
				break
			}
			if q.kind != kindDrawn || q.c.Width != 0 {
				break
			}
		}
	} else if c.kind == kindDrawn && c.c.Width > 1 {
		end = x + c.c.Width
	}
	if end > p.w {
		end = p.w
	}
	for i := start; i < end; i++ {
		p.cells[y*p.w+i] = pcell{kind: kindHole}
	}
}

// Close removes p and its children. The screen root ignores Close.
// A pile root can be closed; that drops the pile.
func (p *Plane) Close() {
	if p == nil || p.isRoot || p.closed {
		return
	}
	kids := append([]*Plane(nil), p.children...)
	p.closed = true
	for _, c := range kids {
		c.Close()
	}
	if p.parent == nil {
		return
	}
	dst := p.parent.children[:0]
	for _, c := range p.parent.children {
		if c != p {
			dst = append(dst, c)
		}
	}
	p.parent.children = dst
}

func (p *Plane) place(x, y int, cluster string, w int, st cell.Style) {
	if x < 0 || y < 0 || y >= p.h || x >= p.w || w < 1 || x+w > p.w {
		return
	}
	for i := 0; i < w; i++ {
		p.clearWide(x+i, y)
	}
	r, _ := utf8.DecodeRuneInString(cluster)
	p.cells[y*p.w+x] = pcell{
		kind: kindDrawn,
		c: cell.Cell{
			Cluster:   cluster,
			Rune:      r,
			Attr:      st.Attr,
			Underline: st.Underline,
			FG:        st.FG,
			BG:        st.BG,
			Width:     w,
		},
	}
	for i := 1; i < w; i++ {
		p.cells[y*p.w+x+i] = pcell{kind: kindDrawn, c: cell.Cell{Width: 0}}
	}
}

func (p *Plane) clearWide(x, y int) {
	if x < 0 || y < 0 || x >= p.w || y >= p.h {
		return
	}
	start := x
	c := p.cells[y*p.w+x]
	if c.kind == kindDrawn && c.c.Width == 0 {
		for i := x - 1; i >= 0; i-- {
			q := p.cells[y*p.w+i]
			if q.kind == kindDrawn && q.c.Width > 1 && i+q.c.Width > x {
				start = i
				c = q
				break
			}
			if q.kind != kindDrawn || q.c.Width != 0 {
				return
			}
		}
	}
	if c.kind != kindDrawn || c.c.Width <= 1 {
		return
	}
	end := start + c.c.Width
	if end > p.w {
		end = p.w
	}
	for i := start; i < end; i++ {
		p.cells[y*p.w+i] = pcell{}
	}
}

func (p *Plane) repairEdges() {
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; {
			c := p.cells[y*p.w+x]
			if c.kind != kindDrawn || c.c.Width <= 0 {
				if c.kind == kindDrawn && c.c.Width == 0 {
					p.cells[y*p.w+x] = pcell{}
				}
				x++
				continue
			}
			w := c.c.Width
			if x+w > p.w {
				p.degrade(x, y, c.c)
				x++
				continue
			}
			ok := true
			for i := 1; i < w; i++ {
				n := p.cells[y*p.w+x+i]
				if n.kind != kindDrawn || n.c.Width != 0 {
					ok = false
					break
				}
			}
			if !ok {
				p.degrade(x, y, c.c)
				x++
				continue
			}
			x += w
		}
	}
}

func (p *Plane) degrade(x, y int, c cell.Cell) {
	p.cells[y*p.w+x] = pcell{kind: kindDrawn, c: degraded(c)}
	for i := x + 1; i < p.w; i++ {
		n := p.cells[y*p.w+i]
		if n.kind == kindDrawn && n.c.Width == 0 {
			p.cells[y*p.w+i] = pcell{}
			continue
		}
		break
	}
}

// At reports the cell at local x, y. ok is false when p is nil, closed,
// or the coordinate is outside the plane. A base column carries the base
// style and width 1. A hole is width 1 with an empty cluster. A continuation
// has width 0.
func (p *Plane) At(x, y int) (cell.Cell, CellKind, bool) {
	if p == nil || p.closed || x < 0 || y < 0 || x >= p.w || y >= p.h {
		return cell.Cell{}, CellBase, false
	}
	pc := p.cells[y*p.w+x]
	switch pc.kind {
	case kindDrawn:
		return pc.c, CellDrawn, true
	case kindHole:
		return cell.Cell{Width: 1}, CellHole, true
	default:
		return cell.Cell{
			Width:     1,
			Attr:      p.base.Attr,
			Underline: p.base.Underline,
			FG:        p.base.FG,
			BG:        p.base.BG,
		}, CellBase, true
	}
}

// Snapshot is a copy of one plane's grid, base, and passthrough flag.
type Snapshot struct {
	W, H  int
	Cells []pcell
	Base  cell.Style
	Pass  bool
}

// TakeSnapshot copies the plane. A closed or nil plane returns a zero snapshot.
func (p *Plane) TakeSnapshot() Snapshot {
	if p == nil || p.closed {
		return Snapshot{}
	}
	cells := make([]pcell, len(p.cells))
	copy(cells, p.cells)
	return Snapshot{W: p.w, H: p.h, Cells: cells, Base: p.base, Pass: p.pass}
}

// ApplySnapshot replaces the grid, base, and passthrough flag. The plane
// is resized to the snapshot. A size mismatch still restores what was saved.
func (p *Plane) ApplySnapshot(s Snapshot) {
	if p == nil || p.closed || s.W < 1 || s.H < 1 {
		return
	}
	p.w, p.h = s.W, s.H
	p.cells = make([]pcell, len(s.Cells))
	copy(p.cells, s.Cells)
	p.base = s.Base
	p.pass = s.Pass
}

// SetCellStyle replaces the style of a drawn primary cell, a continuation,
// or the opaque base. Continuations keep width 0. Holes stay holes.
func (p *Plane) SetCellStyle(x, y int, st cell.Style) {
	if p == nil || p.closed || x < 0 || y < 0 || x >= p.w || y >= p.h {
		return
	}
	pc := &p.cells[y*p.w+x]
	if pc.kind == kindHole {
		return
	}
	if pc.kind == kindDrawn {
		pc.c.Attr = st.Attr
		pc.c.Underline = st.Underline
		pc.c.FG = st.FG
		pc.c.BG = st.BG
		return
	}
	if !p.pass {
		p.base = st
	}
}

// SetBaseStyle replaces the opaque base style without changing drawn cells.
func (p *Plane) SetBaseStyle(st cell.Style) {
	if p == nil || p.closed {
		return
	}
	p.base = st
}

// BaseStyle is the opaque base. Passthrough planes still report it.
func (p *Plane) BaseStyle() cell.Style {
	if p == nil {
		return cell.Style{}
	}
	return p.base
}

func (p *Plane) each(fn func(*Plane)) {
	if p == nil || p.closed {
		return
	}
	fn(p)
	kids := append([]*Plane(nil), p.children...)
	for _, c := range kids {
		c.each(fn)
	}
}

func space(st cell.Style) cell.Cell {
	return cell.Cell{
		Cluster:   " ",
		Rune:      ' ',
		Attr:      st.Attr,
		Underline: st.Underline,
		FG:        st.FG,
		BG:        st.BG,
		Width:     1,
	}
}

func degraded(c cell.Cell) cell.Cell {
	c.Cluster = " "
	c.Rune = ' '
	c.Width = 1
	return c
}
