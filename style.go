package daifuku

import "github.com/IMetZach/daifuku/internal/cell"

// Style is the presentation of one cell. The zero value is the terminal
// default: no attributes and the default foreground and background.
type Style = cell.Style

// Color is a foreground or background color. The zero value is the
// terminal default.
type Color = cell.Color

// Attr is a bitmask of character attributes.
type Attr = cell.Attr

// ColorKind selects how a Color is encoded.
type ColorKind = cell.ColorKind

const (
	// ColorDefault is the terminal default color.
	ColorDefault = cell.ColorDefault
	// ColorIndexed is a 0-255 palette index.
	ColorIndexed = cell.ColorIndexed
	// ColorRGB is a 24-bit color.
	ColorRGB = cell.ColorRGB

	Bold      = cell.Bold
	Dim       = cell.Dim
	Italic    = cell.Italic
	Underline = cell.Underline
	Blink     = cell.Blink
	Reverse   = cell.Reverse
	Strike    = cell.Strike
)

// UnderlineStyle selects a single, double, curly, dotted, or dashed underline.
type UnderlineStyle = cell.UnderlineStyle

const (
	UnderlineSingle = cell.UnderlineSingle
	UnderlineDouble = cell.UnderlineDouble
	UnderlineCurly  = cell.UnderlineCurly
	UnderlineDotted = cell.UnderlineDotted
	UnderlineDashed = cell.UnderlineDashed
)

// ANSI palette indexes. Pass them to Indexed. Bright colors are 8-15.
const (
	Black uint8 = iota
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White
	BrightBlack
	BrightRed
	BrightGreen
	BrightYellow
	BrightBlue
	BrightMagenta
	BrightCyan
	BrightWhite
)

// Indexed returns a palette color. Indexes 0-15 use the classic ANSI SGR
// numbers; 16-255 use the 256-color form.
func Indexed(n uint8) Color { return cell.Indexed(n) }

// RGB returns a 24-bit color. Open downgrades it to the terminal profile's
// depth: 256-color cube, then 16, then 8, then default when NO_COLOR is set.
func RGB(r, g, b uint8) Color { return cell.RGB(r, g, b) }
