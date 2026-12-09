package cell

import (
	"strconv"
	"strings"
)

// DirectSyntax matches profile.DirectSyntax without importing that package.
type DirectSyntax int

const (
	DirectSemicolon DirectSyntax = iota
	DirectColonEmpty
	DirectColon
)

// Render is the slice of a terminal profile the diff needs.
type Render struct {
	Colors           int
	Direct           DirectSyntax
	BCE              bool
	Italics          bool
	DoubleUnderline  bool
	UnderlineStyles  bool
	BrightBackground bool
	SimulateAttrs    bool
}

func defaultRender() Render {
	return Render{
		Colors:           1 << 24,
		Direct:           DirectSemicolon,
		BCE:              true,
		Italics:          true,
		DoubleUnderline:  true,
		UnderlineStyles:  true,
		BrightBackground: true,
	}
}

// sgrStyle encodes st for a direct-color terminal. It always starts with
// SGR 0. Bold is cleared by that reset (SGR 22 is the individual exit; SGR
// 21 is never used to clear bold). The zero Style is "\x1b[0m".
func sgrStyle(st Style) string {
	return sgrFor(st, defaultRender())
}

func sgrFor(st Style, r Render) string {
	// An exact foreground is a 24-bit image id. Quantizing it would
	// point the placeholder at a different picture. Attributes still
	// follow the profile.
	if st.exact && (st.FG.Kind == ColorRGB || st.BG.Kind == ColorRGB) {
		r.Colors = 1 << 24
	}
	st = downgrade(st, r)
	parts := make([]string, 0, 8)
	parts = append(parts, "0")
	if st.Attr&Bold != 0 {
		parts = append(parts, "1")
	}
	if st.Attr&Dim != 0 {
		parts = append(parts, "2")
	}
	if st.Attr&Italic != 0 {
		parts = append(parts, "3")
	}
	if st.Attr&Underline != 0 {
		parts = append(parts, underlineParam(st.Underline, r))
	}
	if st.Attr&Blink != 0 {
		parts = append(parts, "5")
	}
	if st.Attr&Reverse != 0 {
		parts = append(parts, "7")
	}
	if st.Attr&Strike != 0 {
		parts = append(parts, "9")
	}
	parts = appendColor(parts, st.FG, false, r)
	parts = appendColor(parts, st.BG, true, r)
	return "\x1b[" + strings.Join(parts, ";") + "m"
}

func underlineParam(u UnderlineStyle, r Render) string {
	switch u {
	case UnderlineDouble:
		if r.DoubleUnderline {
			return "21"
		}
	case UnderlineCurly:
		if r.UnderlineStyles {
			return "4:3"
		}
	case UnderlineDotted:
		if r.UnderlineStyles {
			return "4:4"
		}
	case UnderlineDashed:
		if r.UnderlineStyles {
			return "4:5"
		}
	}
	return "4"
}

func downgrade(st Style, r Render) Style {
	if !r.Italics {
		st.Attr &^= Italic
	}
	if r.Colors <= 0 {
		st.FG = Color{}
		st.BG = Color{}
	} else {
		st.FG = downgradeColor(st.FG, r, false)
		st.BG = downgradeColor(st.BG, r, true)
	}
	if r.SimulateAttrs && (st.FG.Kind != ColorDefault || st.BG.Kind != ColorDefault) {
		st.Attr &^= Dim | Underline
	}
	return st
}

func downgradeColor(c Color, r Render, bg bool) Color {
	if c.Kind == ColorDefault || r.Colors <= 0 {
		return Color{}
	}
	if c.Kind == ColorRGB {
		if r.Colors >= 1<<24 {
			return c
		}
		c = Indexed(rgbTo256(c.R, c.G, c.B))
	}
	if c.Kind != ColorIndexed {
		return Color{}
	}
	idx := c.Index
	switch {
	case r.Colors >= 256:
		return Indexed(idx)
	case r.Colors >= 16:
		return Indexed(indexTo16(idx))
	default:
		n := indexTo16(idx)
		if n >= 8 {
			n -= 8
		}
		return Indexed(n)
	}
}

func indexTo16(n uint8) uint8 {
	if n < 16 {
		return n
	}
	if n >= 232 {
		switch {
		case n < 244:
			return 0
		case n < 250:
			return 8
		default:
			return 15
		}
	}
	n -= 16
	ri, gi, bi := int(n/36), int((n/6)%6), int(n%6)
	bright := ri >= 3 || gi >= 3 || bi >= 3
	var base uint8
	if ri >= 3 {
		base |= 1
	}
	if gi >= 3 {
		base |= 2
	}
	if bi >= 3 {
		base |= 4
	}
	if bright && base == 0 {
		return 8
	}
	if bright {
		return base + 8
	}
	return base
}

func rgbTo256(r, g, b uint8) uint8 {
	if absDiff(r, g) < 8 && absDiff(g, b) < 8 {
		gray := (int(r) + int(g) + int(b)) / 3
		return uint8(232 + gray*23/255)
	}
	ri := int(r) * 5 / 255
	gi := int(g) * 5 / 255
	bi := int(b) * 5 / 255
	return uint8(16 + 36*ri + 6*gi + bi)
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func appendColor(parts []string, c Color, bg bool, r Render) []string {
	switch c.Kind {
	case ColorDefault:
		return parts
	case ColorIndexed:
		if c.Index < 8 {
			base := 30
			if bg {
				base = 40
			}
			return append(parts, strconv.Itoa(base+int(c.Index)))
		}
		if c.Index < 16 {
			if bg && !r.BrightBackground {
				return append(parts, strconv.Itoa(40+int(c.Index-8)))
			}
			base := 90
			if bg {
				base = 100
			}
			return append(parts, strconv.Itoa(base+int(c.Index-8)))
		}
		cmd := "38"
		if bg {
			cmd = "48"
		}
		return append(parts, cmd+";5;"+strconv.Itoa(int(c.Index)))
	case ColorRGB:
		cmd := "38"
		if bg {
			cmd = "48"
		}
		rs, gs, bs := strconv.Itoa(int(c.R)), strconv.Itoa(int(c.G)), strconv.Itoa(int(c.B))
		switch r.Direct {
		case DirectColonEmpty:
			return append(parts, cmd+":2::"+rs+":"+gs+":"+bs)
		case DirectColon:
			return append(parts, cmd+":2:"+rs+":"+gs+":"+bs)
		default:
			return append(parts, cmd+";2;"+rs+";"+gs+";"+bs)
		}
	default:
		return parts
	}
}
