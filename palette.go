package daifuku

// Palette is a 256-color table. Indexes 0-15 are the ANSI colors, 16-231
// are the 6×6×6 cube, and 232-255 are the grayscale ramp. Each entry is
// an RGB color. Blend and plane fades resolve indexed colors through a
// palette; DefaultPalette is the xterm table.
type Palette [256]Color

// DefaultPalette returns the xterm 256-color table as RGB values.
func DefaultPalette() Palette {
	var p Palette
	ansi := [16][3]uint8{
		{0, 0, 0},
		{205, 0, 0},
		{0, 205, 0},
		{205, 205, 0},
		{0, 0, 238},
		{205, 0, 205},
		{0, 205, 205},
		{229, 229, 229},
		{127, 127, 127},
		{255, 0, 0},
		{0, 255, 0},
		{255, 255, 0},
		{92, 92, 255},
		{255, 0, 255},
		{0, 255, 255},
		{255, 255, 255},
	}
	for i, c := range ansi {
		p[i] = RGB(c[0], c[1], c[2])
	}
	cube := [6]uint8{0, 95, 135, 175, 215, 255}
	i := 16
	for r := 0; r < 6; r++ {
		for g := 0; g < 6; g++ {
			for b := 0; b < 6; b++ {
				p[i] = RGB(cube[r], cube[g], cube[b])
				i++
			}
		}
	}
	for n := 0; n < 24; n++ {
		v := uint8(8 + n*10)
		p[232+n] = RGB(v, v, v)
	}
	return p
}

// Blend mixes a toward b. t is clamped to [0, 1]: 0 returns a, 1 returns b.
// Indexed colors resolve through DefaultPalette. A default foreground
// resolves as palette 7. A default background resolves as black.
func Blend(a, b Color, t float64) Color {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ar, ag, ab := rgbOf(a, DefaultPalette(), false)
	br, bg, bb := rgbOf(b, DefaultPalette(), false)
	return RGB(lerp(ar, br, t), lerp(ag, bg, t), lerp(ab, bb, t))
}

func rgbOf(c Color, pal Palette, bg bool) (uint8, uint8, uint8) {
	switch c.Kind {
	case ColorRGB:
		return c.R, c.G, c.B
	case ColorIndexed:
		e := pal[c.Index]
		if e.Kind == ColorRGB {
			return e.R, e.G, e.B
		}
		return e.R, e.G, e.B
	default:
		if bg {
			return 0, 0, 0
		}
		e := pal[7]
		return e.R, e.G, e.B
	}
}

func lerp(a, b uint8, t float64) uint8 {
	v := float64(a) + (float64(b)-float64(a))*t
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}
