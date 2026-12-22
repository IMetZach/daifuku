package plane

import "github.com/IMetZach/daifuku/internal/cell"

type rect struct {
	x, y, w, h int
}

// Composite flattens root and every open descendant into one row-major grid
// the size of root. Higher z paints above. Equal z paints the later plane
// above. The root is always the bottom layer.
//
// A wide grapheme is copied only when every column it needs is still free
// and inside the clip. Otherwise the primary column, if it is free, becomes
// a single-column space in that glyph's style. Continuation cells are never
// left without their primary.
func Composite(root *Plane) []cell.Cell {
	return CompositeRoots([]*Plane{root})
}

// CompositeRoots flattens several pile roots into one grid the size of the
// first root, which must be the screen plane. Higher pile order paints
// later. Inside a pile, higher z paints above. The screen root stays at
// the bottom.
func CompositeRoots(roots []*Plane) []cell.Cell {
	var screen *Plane
	for _, r := range roots {
		if r != nil && !r.closed && r.isRoot {
			screen = r
			break
		}
	}
	if screen == nil {
		return nil
	}
	w, h := screen.w, screen.h
	out := make([]cell.Cell, w*h)
	claimed := make([]bool, w*h)
	planes := collectRoots(roots)
	for _, p := range planes {
		blit(p, out, claimed, w, h)
	}
	blank := cell.Cell{Cluster: " ", Rune: ' ', Width: 1}
	for i := range out {
		if !claimed[i] {
			out[i] = blank
		}
	}
	return out
}

func collectRoots(roots []*Plane) []*Plane {
	var list []*Plane
	for _, root := range roots {
		if root == nil || root.closed {
			continue
		}
		root.each(func(p *Plane) {
			list = append(list, p)
		})
	}
	// Higher planes first so they claim cells. The screen root is last.
	for i := 1; i < len(list); i++ {
		j := i
		for j > 0 && above(list[j], list[j-1]) {
			list[j], list[j-1] = list[j-1], list[j]
			j--
		}
	}
	return list
}

// above reports whether a should be painted before b (a is on top, or b is the screen root).
func above(a, b *Plane) bool {
	if a.isRoot {
		return false
	}
	if b.isRoot {
		return true
	}
	if ap, bp := a.PileOrder(), b.PileOrder(); ap != bp {
		return ap > bp
	}
	if a.pileRoot != b.pileRoot {
		return b.pileRoot
	}
	if a.z != b.z {
		return a.z > b.z
	}
	return a.seq > b.seq
}

func blit(p *Plane, out []cell.Cell, claimed []bool, sw, sh int) {
	clip := p.clip(sw, sh)
	if clip.w <= 0 || clip.h <= 0 {
		return
	}
	ox, oy := p.screenOrigin()
	for ly := 0; ly < p.h; ly++ {
		sy := oy + ly
		for lx := 0; lx < p.w; {
			glyph, ok, adv := p.glyph(lx, ly)
			if !ok {
				lx += adv
				continue
			}
			sx := ox + lx
			if !spanFree(sx, sy, glyph.Width, claimed, clip, sw, sh) {
				if glyph.Width > 1 && inRect(sx, sy, clip) && sx >= 0 && sx < sw && sy >= 0 && sy < sh && !claimed[sy*sw+sx] {
					out[sy*sw+sx] = degraded(glyph)
					claimed[sy*sw+sx] = true
				}
				lx += adv
				continue
			}
			out[sy*sw+sx] = glyph
			claimed[sy*sw+sx] = true
			for i := 1; i < glyph.Width; i++ {
				out[sy*sw+sx+i] = cell.Cell{Width: 0}
				claimed[sy*sw+sx+i] = true
			}
			lx += adv
		}
	}
}

// glyph returns the opaque cell at a local coordinate. adv is how far the
// caller should step. Continuations and transparent cells return ok=false.
func (p *Plane) glyph(x, y int) (cell.Cell, bool, int) {
	c := p.cells[y*p.w+x]
	switch c.kind {
	case kindHole:
		return cell.Cell{}, false, 1
	case kindBase:
		if p.pass {
			return cell.Cell{}, false, 1
		}
		return space(p.base), true, 1
	default:
		if c.c.Width == 0 {
			return cell.Cell{}, false, 1
		}
		w := c.c.Width
		if w < 1 {
			w = 1
		}
		return c.c, true, w
	}
}

func spanFree(sx, sy, w int, claimed []bool, clip rect, sw, sh int) bool {
	if w < 1 || sy < 0 || sy >= sh {
		return false
	}
	for i := 0; i < w; i++ {
		x := sx + i
		if x < 0 || x >= sw || claimed[sy*sw+x] || !inRect(x, sy, clip) {
			return false
		}
	}
	return true
}

func inRect(x, y int, r rect) bool {
	return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h
}

func (p *Plane) screenOrigin() (int, int) {
	x, y := p.x, p.y
	for a := p.parent; a != nil; a = a.parent {
		x += a.x
		y += a.y
	}
	return x, y
}

func (p *Plane) clip(sw, sh int) rect {
	ox, oy := p.screenOrigin()
	r := rect{x: ox, y: oy, w: p.w, h: p.h}
	for a := p.parent; a != nil; a = a.parent {
		ax, ay := a.screenOrigin()
		r = intersection(r, rect{x: ax, y: ay, w: a.w, h: a.h})
	}
	return intersection(r, rect{x: 0, y: 0, w: sw, h: sh})
}

func intersection(a, b rect) rect {
	x0 := a.x
	if b.x > x0 {
		x0 = b.x
	}
	y0 := a.y
	if b.y > y0 {
		y0 = b.y
	}
	x1 := a.x + a.w
	if b.x+b.w < x1 {
		x1 = b.x + b.w
	}
	y1 := a.y + a.h
	if b.y+b.h < y1 {
		y1 = b.y + b.h
	}
	if x1 < x0 || y1 < y0 {
		return rect{x: x0, y: y0}
	}
	return rect{x: x0, y: y0, w: x1 - x0, h: y1 - y0}
}
