// Package cell is the screen engine: a grid of cells and a diff that emits
// the smallest practical sequence of cursor moves, SGR, and erase commands.
//
// Planes live in internal/plane. Their compositor flattens into this grid
// and Flush stays the only writer of cursor moves and SGR.
package cell

// Attr is a bitmask of character attributes. Values match the SGR numbers
// emitted by the diff, not a terminfo bit layout.
type Attr uint16

const (
	Bold Attr = 1 << iota
	Dim
	Italic
	Underline
	Blink
	Reverse
	Strike
)

// UnderlineStyle selects an underline variant. The zero value is a single
// underline, used when Attr has Underline set and no variant was chosen.
// Double is SGR 21 only on profiles that implement the ECMA-48 meaning.
// Curly, dotted, and dashed are SGR 4:3, 4:4, and 4:5 when the profile
// lists underline styles; otherwise they degrade to a single underline.
type UnderlineStyle uint8

const (
	UnderlineSingle UnderlineStyle = iota
	UnderlineDouble
	UnderlineCurly
	UnderlineDotted
	UnderlineDashed
)

// ColorKind selects how a Color is encoded.
type ColorKind uint8

const (
	// ColorDefault is the terminal's default foreground or background.
	ColorDefault ColorKind = iota
	// ColorIndexed is a palette index. 0-15 use the classic ANSI SGR
	// numbers; 16-255 use 256-color form 38;5 / 48;5.
	ColorIndexed
	// ColorRGB is a 24-bit color, emitted as 38;2 / 48;2. Terminals that
	// cannot show it are a capability-layer concern; this phase does not
	// probe COLORTERM.
	ColorRGB
)

// Color is a foreground or background. The zero value is the default color.
type Color struct {
	Kind    ColorKind
	Index   uint8
	R, G, B uint8
}

// Indexed returns a palette color. n is the 0-255 index.
func Indexed(n uint8) Color {
	return Color{Kind: ColorIndexed, Index: n}
}

// RGB returns a 24-bit color.
func RGB(r, g, b uint8) Color {
	return Color{Kind: ColorRGB, R: r, G: g, B: b}
}

// Style is the presentation of one cell. The zero Style is the terminal
// default: no attributes, default colors.
type Style struct {
	Attr      Attr
	Underline UnderlineStyle
	FG        Color
	BG        Color
	// exact keeps a 24-bit foreground across a profile that would
	// otherwise quantize it. Kitty unicode placeholders store the image
	// id in that color, so a downgrade would attach the cell to the
	// wrong picture. The screen sets it; programs cannot, because the
	// field is unexported outside this package.
	exact bool
}

// WithAttr returns a copy with a OR-ed into the attribute mask.
func (s Style) WithAttr(a Attr) Style {
	s.Attr |= a
	return s
}

// WithFG returns a copy with the foreground replaced.
func (s Style) WithFG(c Color) Style {
	s.FG = c
	return s
}

// WithBG returns a copy with the background replaced.
func (s Style) WithBG(c Color) Style {
	s.BG = c
	return s
}

// WithUnderline sets the underline attribute and variant.
func (s Style) WithUnderline(u UnderlineStyle) Style {
	s.Attr |= Underline
	s.Underline = u
	return s
}

// Cell is one grid position.
//
// Cluster is the grapheme drawn by a primary cell. Width is the number of
// columns that grapheme occupies: 1 for a normal cell, 2 or more for a wide
// one. The following Width-1 cells are continuations (Width 0, empty
// Cluster). The plane compositor flattens into this same grid.
type Cell struct {
	Cluster   string
	Rune      rune
	Attr      Attr
	Underline UnderlineStyle
	FG        Color
	BG        Color
	Width     int
	exact     bool
}

func (c Cell) style() Style {
	return Style{Attr: c.Attr, Underline: c.Underline, FG: c.FG, BG: c.BG, exact: c.exact}
}

func blankCell() Cell {
	return Cell{Cluster: " ", Rune: ' ', Width: 1}
}

func isBlank(c Cell) bool {
	if c.Attr != 0 || c.FG.Kind != ColorDefault || c.BG.Kind != ColorDefault {
		return false
	}
	if c.Width == 0 {
		return true
	}
	return (c.Rune == ' ' || c.Rune == 0) && (c.Cluster == "" || c.Cluster == " ")
}
