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
		Name:               p.Name,
		Colors:             p.Colors,
		BCE:                p.BCE,
		AltScreen:          p.AltScreen,
		BracketedPaste:     p.BracketedPaste,
		Focus:              p.Focus,
		SyncOutput:         p.SyncOutput,
		SGRMouse:           p.SGRMouse,
		MouseEnabled:       p.Mouse == profile.MouseSGR,
		Italics:            p.Italics,
		UnderlineStyles:    p.UnderlineStyles,
		DoubleUnderline:    p.DoubleUnderline,
		BrightBackground:   p.BrightBackground,
		QueriesOK:          p.QueriesOK,
		Monochrome:         p.Monochrome,
		GraphemeClustering: p.GraphemeClustering,
	}
}
