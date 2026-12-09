package widgets

import "github.com/IMetZach/daifuku"

func (s *series) clearImage() {
	if s == nil || s.image == 0 || s.plane == nil {
		return
	}
	s.plane.DeleteImage(s.image)
	s.image = 0
}

// drawPixel uploads the plot as one picture. It reports false when the
// screen has no pixel protocol, and the caller draws sextants instead.
func (s *series) drawPixel(gx, gy, gw, gh int) bool {
	scr := s.plane.Screen()
	if scr == nil || scr.Info().Graphics == daifuku.GraphicsNone {
		return false
	}
	cw, ch, _ := scr.CellPixels()
	if cw < 1 {
		cw = 8
	}
	if ch < 1 {
		ch = 16
	}
	pixW, pixH := gw*cw, gh*ch
	if pixW < 1 || pixH < 1 || pixW > 4096 || pixH > 4096*4096/pixW {
		return false
	}
	slots := s.opts.Slots
	if slots < 1 {
		slots = pixW
	}
	if slots < 1 {
		slots = 1
	}
	s.lastSlots = slots
	vis := s.window(slots)
	on := make([]bool, pixW*pixH)
	if len(vis) > 0 {
		min, max := s.valueRange(vis)
		line := s.opts.Kind == PlotLine
		if line {
			stroke(on, pixW, pixH, vis, min, max)
		} else {
			bars(on, pixW, pixH, vis, min, max)
		}
	}
	rgba := make([]byte, pixW*pixH*4)
	r, g, b, a := colorBytes(s.opts.Style.FG)
	for i, lit := range on {
		if !lit {
			continue
		}
		o := i * 4
		rgba[o], rgba[o+1], rgba[o+2], rgba[o+3] = r, g, b, a
	}
	id, err := s.plane.PutImage(daifuku.Image{
		ID:      s.image,
		X:       gx,
		Y:       gy,
		Columns: gw,
		Rows:    gh,
		PixW:    pixW,
		PixH:    pixH,
		Z:       1,
		Pixels:  rgba,
	})
	if err != nil {
		return false
	}
	s.image = id
	fillRect(s.plane, gx, gy, gw, gh, daifuku.Style{})
	return true
}
