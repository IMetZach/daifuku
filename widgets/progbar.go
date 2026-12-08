package widgets

import "github.com/IMetZach/daifuku"

// ProgbarOptions configures a Progbar. Vertical draws bottom to top.
// Retrograde anchors the fill at the far end. Step is the keyboard
// increment; zero means 0.05. A zero Style selects the widget default.
type ProgbarOptions struct {
	Vertical   bool
	Retrograde bool
	Step       float64
	Filled     daifuku.Style
	Empty      daifuku.Style
}

// Progbar draws a fraction in the range 0 to 1.
//
// Left and Down, or '-', decrease it. Right and Up, or '+' and '=', increase
// it. Home and End jump to the ends. A click or drag sets the fraction from
// the pointer when mouse tracking is on.
type Progbar struct {
	plane *daifuku.Plane
	opts  ProgbarOptions
	value float64
}

// NewProgbar builds a progress bar on plane. The initial fraction is 0.
func NewProgbar(plane *daifuku.Plane, opts ProgbarOptions) (*Progbar, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	p := &Progbar{plane: plane, opts: opts}
	p.opts.Filled = defaultStyle(opts.Filled, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Green)))
	p.opts.Empty = defaultStyle(opts.Empty, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.BrightBlack)))
	return p, nil
}

// Plane is the plane the bar draws on.
func (p *Progbar) Plane() *daifuku.Plane {
	if p == nil {
		return nil
	}
	return p.plane
}

// Close is a no-op. The caller's plane stays open.
func (p *Progbar) Close() {}

// Set clamps progress to the range 0 to 1.
func (p *Progbar) Set(progress float64) {
	if p == nil {
		return
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	p.value = progress
}

// Progress is the current fraction, from 0 to 1.
func (p *Progbar) Progress() float64 {
	if p == nil {
		return 0
	}
	return p.value
}

// Offer handles bar keys and, when mouse tracking is on, clicks and drags.
func (p *Progbar) Offer(ev daifuku.Event) bool {
	if p == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return p.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(p.plane) {
		return false
	}
	return p.offerMouse(me)
}

func (p *Progbar) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyLeft, daifuku.KeyDown:
		p.Set(p.value - p.step())
		return true
	case daifuku.KeyRight, daifuku.KeyUp:
		p.Set(p.value + p.step())
		return true
	case daifuku.KeyHome:
		p.Set(0)
		return true
	case daifuku.KeyEnd:
		p.Set(1)
		return true
	case daifuku.KeyRune:
		switch k.Rune {
		case '-', '_':
			p.Set(p.value - p.step())
			return true
		case '+', '=':
			p.Set(p.value + p.step())
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (p *Progbar) step() float64 {
	if p.opts.Step <= 0 {
		return 0.05
	}
	return p.opts.Step
}

func (p *Progbar) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress && me.Action != daifuku.MouseDrag {
		return false
	}
	x, y, inside := local(p.plane, me.X, me.Y)
	if !inside {
		return false
	}
	w, h := p.plane.Size()
	var pos float64
	if p.opts.Vertical {
		if h <= 1 {
			pos = 1
		} else {
			pos = float64(h-1-y) / float64(h-1)
		}
	} else if w <= 1 {
		pos = 1
	} else {
		pos = float64(x) / float64(w-1)
	}
	p.Set(pos)
	return true
}

// Draw paints the filled and empty cells. A partial cell uses block characters.
func (p *Progbar) Draw() {
	if p == nil || p.plane == nil {
		return
	}
	w, h := p.plane.Size()
	if p.opts.Vertical {
		p.drawVertical(w, h)
		return
	}
	p.drawHorizontal(w, h)
}

func (p *Progbar) drawHorizontal(w, h int) {
	cells := make([]rune, w)
	styles := make([]daifuku.Style, w)
	for i := range cells {
		cells[i] = ' '
		styles[i] = p.opts.Empty
	}
	full, frac := splitFill(p.value, w)
	if p.opts.Retrograde {
		for i := 0; i < full; i++ {
			cells[w-1-i] = '█'
			styles[w-1-i] = p.opts.Filled
		}
		if frac > 0 && full < w {
			cells[w-1-full] = rightEighth(frac)
			styles[w-1-full] = p.opts.Filled
		}
	} else {
		for i := 0; i < full; i++ {
			cells[i] = '█'
			styles[i] = p.opts.Filled
		}
		if frac > 0 && full < w {
			cells[full] = leftEighth(frac)
			styles[full] = p.opts.Filled
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p.plane.SetCell(x, y, cells[x], styles[x])
		}
	}
}

func (p *Progbar) drawVertical(w, h int) {
	full, frac := splitFill(p.value, h)
	for y := 0; y < h; y++ {
		r := ' '
		st := p.opts.Empty
		if p.opts.Retrograde {
			if y < full {
				r = '█'
				st = p.opts.Filled
			} else if y == full && frac > 0 {
				r = upperEighth(frac)
				st = p.opts.Filled
			}
		} else {
			fromBottom := h - 1 - y
			if fromBottom < full {
				r = '█'
				st = p.opts.Filled
			} else if fromBottom == full && frac > 0 {
				r = lowerEighth(frac)
				st = p.opts.Filled
			}
		}
		for x := 0; x < w; x++ {
			p.plane.SetCell(x, y, r, st)
		}
	}
}

func splitFill(value float64, n int) (full int, frac float64) {
	if n < 1 {
		return 0, 0
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	exact := value * float64(n)
	full = int(exact)
	frac = exact - float64(full)
	if full >= n {
		return n, 0
	}
	if frac < 1e-9 {
		frac = 0
	}
	return full, frac
}

func leftEighth(frac float64) rune {
	return pickEighth(frac, []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉'})
}

func rightEighth(frac float64) rune {
	return pickEighth(frac, []rune{' ', '▕', '▕', '▐', '▐', '▐', '█', '█'})
}

func lowerEighth(frac float64) rune {
	return pickEighth(frac, []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇'})
}

func upperEighth(frac float64) rune {
	return pickEighth(frac, []rune{' ', '▔', '▔', '▀', '▀', '▀', '█', '█'})
}

func pickEighth(frac float64, steps []rune) rune {
	i := int(frac * 8)
	if i < 0 {
		i = 0
	}
	if i >= len(steps) {
		i = len(steps) - 1
	}
	return steps[i]
}
