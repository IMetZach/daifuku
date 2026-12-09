package widgets

import (
	"image"
	"image/color"

	"github.com/IMetZach/daifuku"
)

// ansi16 is the usual VGA-ish RGB for indexes 0-15. Higher indexes use
// the 256-color cube and the grayscale ramp.
var ansi16 = [16][3]byte{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
	{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
	{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

func colorBytes(c daifuku.Color) (r, g, b, a byte) {
	switch c.Kind {
	case daifuku.ColorRGB:
		return c.R, c.G, c.B, 255
	case daifuku.ColorIndexed:
		rgb := indexRGB(c.Index)
		return rgb[0], rgb[1], rgb[2], 255
	default:
		return 200, 200, 200, 255
	}
}

func indexRGB(n uint8) [3]byte {
	if n < 16 {
		return ansi16[n]
	}
	if n >= 232 {
		v := uint8(8 + (int(n)-232)*10)
		return [3]byte{v, v, v}
	}
	n -= 16
	levels := [6]byte{0, 95, 135, 175, 215, 255}
	return [3]byte{levels[n/36], levels[(n/6)%6], levels[n%6]}
}

type px struct {
	r, g, b byte
	on      bool
}

func sampleCell(img image.Image, x, y, w, h, cw, ch int) []px {
	out := make([]px, cw*ch)
	b := img.Bounds()
	for dy := 0; dy < ch; dy++ {
		for dx := 0; dx < cw; dx++ {
			sx := x
			sy := y
			if w > 0 {
				sx += dx * w / cw
			}
			if h > 0 {
				sy += dy * h / ch
			}
			c := color.NRGBAModel.Convert(img.At(b.Min.X+sx, b.Min.Y+sy)).(color.NRGBA)
			on := c.A >= 128
			out[dy*cw+dx] = px{r: c.R, g: c.G, b: c.B, on: on}
		}
	}
	return out
}

func avg(ps []px) (byte, byte, byte, bool) {
	var r, g, b, n int
	for _, p := range ps {
		if !p.on {
			continue
		}
		r += int(p.r)
		g += int(p.g)
		b += int(p.b)
		n++
	}
	if n == 0 {
		return 0, 0, 0, false
	}
	return byte(r / n), byte(g / n), byte(b / n), true
}

func luma(p px) int { return int(p.r)*3 + int(p.g)*6 + int(p.b) }

// paintFallback draws img with a text blitter. img's pixel size is the
// cell rectangle times the cell pixel size. x, y are the plane origin of
// that rectangle.
func paintFallback(p *daifuku.Plane, img image.Image, x, y, cols, rows int, b Blitter, st daifuku.Style) {
	if p == nil || img == nil || cols < 1 || rows < 1 {
		return
	}
	if b == BlitterPixel || b == 0 {
		b = BlitterHalf
	}
	if b == BlitterEighth {
		// Eighths encode a bar, not a picture. Half blocks keep both colors.
		b = BlitterHalf
	}
	cw, ch := blitterCell(b)
	bounds := img.Bounds()
	cellW := bounds.Dx() / cols
	cellH := bounds.Dy() / rows
	if cellW < 1 {
		cellW = 1
	}
	if cellH < 1 {
		cellH = 1
	}
	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			samples := sampleCell(img, cx*cellW, cy*cellH, cellW, cellH, cw, ch)
			r, fg, bg, ok := glyphFor(b, samples, cw, ch)
			if !ok {
				p.SetCell(x+cx, y+cy, ' ', st)
				continue
			}
			style := st.WithFG(daifuku.RGB(fg[0], fg[1], fg[2]))
			if bg != nil {
				style = style.WithBG(daifuku.RGB((*bg)[0], (*bg)[1], (*bg)[2]))
			}
			p.SetCell(x+cx, y+cy, r, style)
		}
	}
}

func glyphFor(b Blitter, samples []px, cw, ch int) (rune, [3]byte, *[3]byte, bool) {
	switch b {
	case BlitterHalf:
		return halfPicture(samples)
	case BlitterQuad, BlitterSextant, BlitterBraille:
		return maskPicture(b, samples, cw, ch)
	default:
		return halfPicture(samples)
	}
}

func halfPicture(samples []px) (rune, [3]byte, *[3]byte, bool) {
	if len(samples) < 2 {
		r, g, b, ok := avg(samples)
		if !ok {
			return ' ', [3]byte{}, nil, false
		}
		return '█', [3]byte{r, g, b}, nil, true
	}
	top := samples[:len(samples)/2]
	bot := samples[len(samples)/2:]
	tr, tg, tb, tok := avg(top)
	br, bgc, bb, bok := avg(bot)
	switch {
	case tok && bok:
		bg := [3]byte{br, bgc, bb}
		return '▀', [3]byte{tr, tg, tb}, &bg, true
	case tok:
		return '▀', [3]byte{tr, tg, tb}, nil, true
	case bok:
		return '▄', [3]byte{br, bgc, bb}, nil, true
	default:
		return ' ', [3]byte{}, nil, false
	}
}

func maskPicture(b Blitter, samples []px, cw, ch int) (rune, [3]byte, *[3]byte, bool) {
	var opaque []px
	for _, p := range samples {
		if p.on {
			opaque = append(opaque, p)
		}
	}
	if len(opaque) == 0 {
		return ' ', [3]byte{}, nil, false
	}
	fr, fg, fb, _ := avg(opaque)
	// Split on luminance around the mean so the glyph carries two colors.
	mean := 0
	for _, p := range opaque {
		mean += luma(p)
	}
	mean /= len(opaque)
	var hi, lo []px
	for _, p := range opaque {
		if luma(p) >= mean {
			hi = append(hi, p)
		} else {
			lo = append(lo, p)
		}
	}
	if len(lo) == 0 {
		hi, lo = opaque, nil
	}
	hr, hg, hb, _ := avg(hi)
	var bg *[3]byte
	if len(lo) > 0 {
		lr, lg, lb, _ := avg(lo)
		bg = &[3]byte{lr, lg, lb}
	}
	bits := make([]bool, cw*ch)
	for i, p := range samples {
		if !p.on {
			continue
		}
		if bg == nil || closer(p, hr, hg, hb, bg) {
			bits[i] = true
		}
	}
	glyph := maskRune(b, bits, cw, ch)
	if glyph == ' ' {
		return '█', [3]byte{fr, fg, fb}, nil, true
	}
	return glyph, [3]byte{hr, hg, hb}, bg, true
}

func closer(p px, r, g, b byte, bg *[3]byte) bool {
	df := dist(p, r, g, b)
	db := dist(p, bg[0], bg[1], bg[2])
	return df <= db
}

func dist(p px, r, g, b byte) int {
	dr := int(p.r) - int(r)
	dg := int(p.g) - int(g)
	db := int(p.b) - int(b)
	return dr*dr + dg*dg + db*db
}

func maskRune(b Blitter, bits []bool, cw, ch int) rune {
	pix := bits
	switch b {
	case BlitterQuad:
		return quadGlyph(pix, cw, ch, 0, 0)
	case BlitterSextant:
		return sextantGlyph(pix, cw, ch, 0, 0)
	case BlitterBraille:
		return brailleGlyph(pix, cw, ch, 0, 0)
	default:
		return halfGlyph(pix, cw, ch, 0, 0)
	}
}
