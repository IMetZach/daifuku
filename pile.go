package daifuku

import "github.com/IMetZach/daifuku/internal/plane"

// Pile is an independent stack of planes on a Screen.
//
// Screen.NewPlane adds to the default pile, which is the screen root and
// every plane created before any extra pile. Screen.NewPile starts another
// pile. Planes in one pile clip, move, and stack together. The compositor
// paints piles in pile order: a higher pile covers a lower one wherever
// the higher pile has an opaque cell. Raise and Lower change that order.
//
// A new pile's base is passthrough, so an empty pile does not hide the
// planes underneath. Children created with Pile.NewPlane clip to the pile
// rectangle. Move and Resize change that rectangle. Close removes the pile
// and every plane in it. The default pile is not a Pile value; close the
// Screen instead.
//
// Methods on a nil Pile do nothing.
type Pile struct {
	s      *Screen
	root   *plane.Plane
	closed bool
}

// NewPile creates a passthrough pile at x, y with size w, h. x and y are
// screen coordinates. A non-positive size is raised to 1. The new pile
// starts above every existing pile. After Close, NewPile returns nil.
func (s *Screen) NewPile(x, y, w, h int) *Pile {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.root == nil {
		return nil
	}
	root := plane.NewPileRoot(x, y, w, h)
	if root == nil {
		return nil
	}
	root.SetGraphemeClustering(s.prof.GraphemeClustering)
	s.pileSeq++
	root.SetPileOrder(s.pileSeq)
	p := &Pile{s: s, root: root}
	s.piles = append(s.piles, p)
	return p
}

// NewPlane creates a passthrough child of the pile, clipped to the pile.
// x and y are relative to the pile origin. A non-positive size is raised
// to 1. After the pile or the screen is closed, NewPlane returns nil.
func (p *Pile) NewPlane(x, y, w, h int) *Plane {
	if p == nil || p.s == nil {
		return nil
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.s.closed || p.closed || p.root == nil || p.root.Closed() {
		return nil
	}
	ch := p.root.NewChild(x, y, w, h)
	if ch == nil {
		return nil
	}
	return &Plane{s: p.s, p: ch}
}

// Screen returns the screen this pile belongs to.
func (p *Pile) Screen() *Screen {
	if p == nil {
		return nil
	}
	return p.s
}

// Origin is the pile position in screen cells.
func (p *Pile) Origin() (x, y int) {
	if p == nil || p.s == nil {
		return 0, 0
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.root == nil || p.closed {
		return 0, 0
	}
	return p.root.Origin()
}

// Size returns the pile width and height in cells.
func (p *Pile) Size() (width, height int) {
	if p == nil || p.s == nil {
		return 0, 0
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.root == nil || p.closed {
		return 0, 0
	}
	return p.root.Size()
}

// Move sets the pile origin in screen cells. Children move with it.
func (p *Pile) Move(x, y int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.root != nil && !p.closed {
		p.root.Move(x, y)
	}
}

// Resize changes the pile rectangle and keeps the overlapping top-left
// content of the pile base. Children keep their own size and clip to the
// new rectangle. A non-positive size is raised to 1.
func (p *Pile) Resize(width, height int) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.root != nil && !p.closed {
		p.root.Resize(width, height)
	}
}

// Raise paints this pile above every other pile, including the default pile.
func (p *Pile) Raise() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.closed || p.root == nil {
		return
	}
	p.s.pileSeq++
	p.root.SetPileOrder(p.s.pileSeq)
}

// Lower paints this pile below every other pile, including the default pile.
func (p *Pile) Lower() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.closed || p.root == nil {
		return
	}
	min := 0
	if p.s.root != nil {
		min = p.s.root.PileOrder()
	}
	for _, q := range p.s.piles {
		if q == nil || q.closed || q.root == nil {
			continue
		}
		if o := q.root.PileOrder(); o < min {
			min = o
		}
	}
	p.root.SetPileOrder(min - 1)
}

// Planes returns the open planes in this pile, pile base first, then
// children in creation order. A closed pile returns nil.
func (p *Pile) Planes() []*Plane {
	if p == nil || p.s == nil {
		return nil
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.closed || p.root == nil || p.root.Closed() {
		return nil
	}
	var out []*Plane
	p.collect(p.root, &out)
	return out
}

func (p *Pile) collect(pl *plane.Plane, out *[]*Plane) {
	if pl == nil || pl.Closed() {
		return
	}
	*out = append(*out, &Plane{s: p.s, p: pl})
	for _, ch := range pl.Children() {
		p.collect(ch, out)
	}
}

// Close removes the pile and every plane in it. Close is safe to call
// more than once. The default pile is not closed this way.
func (p *Pile) Close() {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	if p.root != nil {
		p.root.Close()
	}
	dst := p.s.piles[:0]
	for _, q := range p.s.piles {
		if q != p {
			dst = append(dst, q)
		}
	}
	p.s.piles = dst
}
