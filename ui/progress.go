package ui

import (
	"fmt"

	"github.com/IMetZach/daifuku"
)

// ProgressBarOptions configures a ProgressBar. A zero Style selects the
// widget default. ShowPercent writes a trailing percentage on a
// determinate bar.
type ProgressBarOptions struct {
	ShowPercent bool
	Status      string
	Filled      daifuku.Style
	Empty       daifuku.Style
	Text        daifuku.Style
}

// ProgressBar draws a determinate fraction or an indeterminate tick.
//
// Set takes a value from 0 to 1. SetCount takes current and total.
// SetIndeterminate switches to a moving block whose position comes from
// Tick. Draw uses the current plane size, so a resize is a redraw.
type ProgressBar struct {
	plane         *daifuku.Plane
	opts          ProgressBarOptions
	value         float64
	indeterminate bool
	tick          int
}

// NewProgressBar builds a bar on plane. The initial value is 0.
func NewProgressBar(plane *daifuku.Plane, opts ProgressBarOptions) (*ProgressBar, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	p := &ProgressBar{plane: plane, opts: opts}
	p.opts.Filled = defaultStyle(opts.Filled, daifuku.Style{}.WithAttr(daifuku.Reverse))
	p.opts.Empty = defaultStyle(opts.Empty, daifuku.Style{}.WithAttr(daifuku.Dim))
	p.opts.Text = defaultStyle(opts.Text, daifuku.Style{}.WithAttr(daifuku.Bold))
	p.opts.Status = opts.Status
	return p, nil
}

// Plane is the plane the bar draws on.
func (p *ProgressBar) Plane() *daifuku.Plane {
	if p == nil {
		return nil
	}
	return p.plane
}

// Set clamps progress to the range 0 to 1 and leaves indeterminate mode.
func (p *ProgressBar) Set(progress float64) {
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
	p.indeterminate = false
}

// SetCount sets progress to current/total. A total of 0 or less is 0.
func (p *ProgressBar) SetCount(current, total int) {
	if p == nil {
		return
	}
	if total <= 0 {
		p.Set(0)
		return
	}
	p.Set(float64(current) / float64(total))
}

// Progress is the current fraction, from 0 to 1. Indeterminate bars
// still report the last determinate value.
func (p *ProgressBar) Progress() float64 {
	if p == nil {
		return 0
	}
	return p.value
}

// SetStatus replaces the optional status text drawn on the bar.
func (p *ProgressBar) SetStatus(status string) {
	if p != nil {
		p.opts.Status = status
	}
}

// Status is the current status text.
func (p *ProgressBar) Status() string {
	if p == nil {
		return ""
	}
	return p.opts.Status
}

// SetIndeterminate turns the moving-block mode on or off.
func (p *ProgressBar) SetIndeterminate(on bool) {
	if p != nil {
		p.indeterminate = on
	}
}

// Indeterminate reports whether Draw uses the tick instead of Progress.
func (p *ProgressBar) Indeterminate() bool {
	return p != nil && p.indeterminate
}

// SetTick sets the indeterminate frame index. Negative values become 0.
func (p *ProgressBar) SetTick(tick int) {
	if p == nil {
		return
	}
	if tick < 0 {
		tick = 0
	}
	p.tick = tick
}

// Tick is the current indeterminate frame index.
func (p *ProgressBar) Tick() int {
	if p == nil {
		return 0
	}
	return p.tick
}

// Draw paints filled and unfilled cells, then optional percent and status.
func (p *ProgressBar) Draw() {
	if p == nil || p.plane == nil {
		return
	}
	w, h := p.plane.Size()
	p.plane.Clear()
	if w < 1 || h < 1 {
		return
	}
	if p.indeterminate {
		p.drawIndeterminate(w, h)
	} else {
		p.drawDeterminate(w, h)
	}
	p.drawLabel(w, h)
}

func (p *ProgressBar) drawDeterminate(w, h int) {
	fill := int(p.value*float64(w) + 1e-9)
	if fill > w {
		fill = w
	}
	if fill < 0 {
		fill = 0
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < fill {
				p.plane.SetCell(x, y, '█', p.opts.Filled)
			} else {
				p.plane.SetCell(x, y, '░', p.opts.Empty)
			}
		}
	}
}

func (p *ProgressBar) drawIndeterminate(w, h int) {
	block := w / 4
	if block < 1 {
		block = 1
	}
	if block > w {
		block = w
	}
	span := w + block
	pos := 0
	if span > 0 {
		pos = p.tick % span
	}
	start := pos - block
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x >= start && x < start+block && x >= 0 {
				p.plane.SetCell(x, y, '█', p.opts.Filled)
			} else {
				p.plane.SetCell(x, y, '░', p.opts.Empty)
			}
		}
	}
}

func (p *ProgressBar) drawLabel(w, h int) {
	label := p.opts.Status
	if !p.indeterminate && p.opts.ShowPercent {
		pct := fmt.Sprintf("%d%%", int(p.value*100+0.5))
		if label != "" {
			label = pct + " " + label
		} else {
			label = pct
		}
	}
	if label == "" {
		return
	}
	label = clip(label, w)
	lw := daifuku.StringWidth(label)
	x := (w - lw) / 2
	if x < 0 {
		x = 0
	}
	y := h / 2
	put(p.plane, x, y, label, p.opts.Text)
}
