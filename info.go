package daifuku

import "github.com/IMetZach/daifuku/internal/profile"

// Info is the capability row Open selected, plus whether mouse tracking
// is actually on. SGRMouse is support. MouseEnabled is the opt-in state:
// it is true only after WithMouse asked for tracking and the profile can
// do SGR 1006.
type Info struct {
	// Name is the profile row, such as "kitty", "xterm", or "tmux".
	Name string
	// Colors is 0, 8, 16, 256, or ColorDirect (1<<24) for 24-bit.
	Colors int
	// BCE is background-color erase. When it is false the diff writes
	// spaces instead of EL for a blank run.
	BCE bool
	// AltScreen is DECSET 1049. The Linux console reports false.
	AltScreen bool
	// BracketedPaste is mode 2004.
	BracketedPaste bool
	// Focus is mode 1004.
	Focus bool
	// SyncOutput is mode 2026 around a frame.
	SyncOutput bool
	// SGRMouse is whether this terminal can speak SGR 1006.
	SGRMouse bool
	// MouseEnabled is true when Open turned tracking on.
	MouseEnabled bool
	// Italics is SGR 3. GNU screen reports false.
	Italics bool
	// UnderlineStyles is curly, dotted, and dashed underlines (SGR 4:3 and up).
	UnderlineStyles bool
	// DoubleUnderline is ECMA-48 SGR 21. Otherwise 21 is not sent.
	DoubleUnderline bool
	// BrightBackground is aixterm 100-107 for indexes 8-15. The Linux
	// console reports false.
	BrightBackground bool
	// QueriesOK is whether Open may send identity queries.
	QueriesOK bool
	// Monochrome is true when NO_COLOR was set. Other fields stay.
	Monochrome bool
	// GraphemeClustering is whether SetString keeps a ZWJ sequence on one
	// cell. False means each code point is measured on its own.
	GraphemeClustering bool
	// Graphics is the pixel protocol Flush will use. GraphicsNone means
	// text blitters. It is never GraphicsAuto; that value is only an
	// argument to WithGraphics.
	Graphics GraphicsProto
	// GraphicsPassthrough is true when sequences are wrapped for tmux.
	// The multiplexer needs allow-passthrough on.
	GraphicsPassthrough bool
	// GraphicsPlaceholders is true when Kitty images are shown with
	// U+10EEEE cells instead of a cursor placement. That is the tmux path.
	GraphicsPlaceholders bool
	// CellWidthPx and CellHeightPx are one cell in pixels. Both are zero
	// when the terminal did not report a size. CellPixels then returns
	// 8 by 16 for scaling.
	CellWidthPx  int
	CellHeightPx int
}

// ColorDirect is the Colors value that means 24-bit color.
const ColorDirect = profile.ColorDirect

// Info returns the profile Open selected. A nil Screen returns the zero Info.
func (s *Screen) Info() Info {
	if s == nil {
		return Info{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.prof
	return Info{
		Name:                 p.Name,
		Colors:               p.Colors,
		BCE:                  p.BCE,
		AltScreen:            p.AltScreen,
		BracketedPaste:       p.BracketedPaste,
		Focus:                p.Focus,
		SyncOutput:           p.SyncOutput,
		SGRMouse:             p.SGRMouse,
		MouseEnabled:         p.Mouse == profile.MouseSGR,
		Italics:              p.Italics,
		UnderlineStyles:      p.UnderlineStyles,
		DoubleUnderline:      p.DoubleUnderline,
		BrightBackground:     p.BrightBackground,
		QueriesOK:            p.QueriesOK,
		Monochrome:           p.Monochrome,
		GraphemeClustering:   p.GraphemeClustering,
		Graphics:             GraphicsProto(p.Graphics),
		GraphicsPassthrough:  p.Passthrough,
		GraphicsPlaceholders: p.Placeholders,
		CellWidthPx:          p.CellPxW,
		CellHeightPx:         p.CellPxH,
	}
}

// CellPixels is the size of one cell in pixels. known is false when the
// terminal did not report one; w and h are then 8 and 16, which scaling
// uses as a fallback. A nil screen returns that fallback.
func (s *Screen) CellPixels() (w, h int, known bool) {
	if s == nil {
		return 8, 16, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prof.CellPxW > 0 && s.prof.CellPxH > 0 {
		return s.prof.CellPxW, s.prof.CellPxH, true
	}
	return 8, 16, false
}
