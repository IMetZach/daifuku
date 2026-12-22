package daifuku

import "github.com/IMetZach/daifuku/internal/plane"

// Snapshot is a copy of one plane's cells, base, and passthrough flag.
// Restore writes it back. The zero Snapshot is empty.
type Snapshot struct {
	inner plane.Snapshot
}

// Snapshot copies the plane. A nil or closed plane returns an empty snapshot.
func (p *Plane) Snapshot() Snapshot {
	if p == nil || p.s == nil {
		return Snapshot{}
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil || p.p.Closed() {
		return Snapshot{}
	}
	return Snapshot{inner: p.p.TakeSnapshot()}
}

// Restore replaces the plane with a snapshot. The plane is resized to the
// snapshot. A nil plane, a closed plane, or an empty snapshot does nothing.
func (p *Plane) Restore(s Snapshot) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil || p.p.Closed() || s.inner.W < 1 || s.inner.H < 1 {
		return
	}
	p.p.ApplySnapshot(s.inner)
	p.fadeOrig = nil
}

// Fade blends the plane toward black. t is clamped to [0, 1]: 0 restores
// the colors captured at the first fade, 1 is black. Glyphs stay. Indexed
// and default colors resolve through DefaultPalette and become RGB.
// Call Snapshot first if later drawing should become the new fade source.
func (p *Plane) Fade(t float64) {
	p.fadeTo(t, false)
}

// FadeOut is Fade: t 0 is the captured colors, t 1 is black.
func (p *Plane) FadeOut(t float64) {
	p.Fade(t)
}

// FadeIn blends from black toward the captured colors. t 0 is black, t 1
// is the captured plane.
func (p *Plane) FadeIn(t float64) {
	p.fadeTo(t, true)
}

func (p *Plane) fadeTo(t float64, in bool) {
	if p == nil || p.s == nil {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.p == nil || p.p.Closed() {
		return
	}
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	if p.fadeOrig == nil {
		snap := Snapshot{inner: p.p.TakeSnapshot()}
		p.fadeOrig = &snap
	}
	p.p.ApplySnapshot(p.fadeOrig.inner)
	amount := t
	if in {
		amount = 1 - t
	}
	if amount == 0 {
		return
	}
	fadePlane(p.p, amount)
}

func fadePlane(pl *plane.Plane, amount float64) {
	pal := DefaultPalette()
	black := RGB(0, 0, 0)
	if !pl.Passthrough() {
		pl.SetBaseStyle(fadeStyle(pl.BaseStyle(), amount, pal, black))
	}
	w, h := pl.Size()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c, kind, ok := pl.At(x, y)
			if !ok || kind != plane.CellDrawn || c.Width == 0 {
				continue
			}
			st := Style{Attr: c.Attr, Underline: c.Underline, FG: c.FG, BG: c.BG}
			pl.SetCellStyle(x, y, fadeStyle(st, amount, pal, black))
			for i := 1; i < c.Width; i++ {
				pl.SetCellStyle(x+i, y, fadeStyle(st, amount, pal, black))
			}
		}
	}
}

func fadeStyle(st Style, amount float64, pal Palette, black Color) Style {
	st.FG = blendResolved(st.FG, black, amount, pal, false)
	st.BG = blendResolved(st.BG, black, amount, pal, true)
	return st
}

func blendResolved(c, toward Color, t float64, pal Palette, bg bool) Color {
	r, g, b := rgbOf(c, pal, bg)
	tr, tg, tb := rgbOf(toward, pal, bg)
	return RGB(lerp(r, tr, t), lerp(g, tg, t), lerp(b, tb, t))
}
