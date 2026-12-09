// Package profile is the curated terminal table from docs/compat.
//
// Identity is decided in the order recommendations.md specifies: an explicit
// name, then NO_COLOR, then a multiplexer, then TERM_PROGRAM, then TERM.
// A multiplexer is never upgraded into the outer emulator. Compiled terminfo
// and timed queries are overlays; they do not replace sgr0, mouse encoding,
// alternate-screen mode, or the direct-color syntax chosen here.
package profile

import "strings"

// Colors is how many colors the profile will emit. ColorDirect means 24-bit.
const (
	ColorNone   = 0
	Color8      = 8
	Color16     = 16
	Color256    = 256
	ColorDirect = 1 << 24
)

// DirectSyntax is the wire form of an RGB triple.
type DirectSyntax int

const (
	// DirectSemicolon is CSI 38;2;R;G;B. Used for Alacritty, VTE, and any
	// terminal known only through COLORTERM.
	DirectSemicolon DirectSyntax = iota
	// DirectColonEmpty is CSI 38:2::R:G:B (empty color-space id), the
	// xterm+direct form.
	DirectColonEmpty
	// DirectColon is CSI 38:2:R:G:B, kitty's xterm+direct2 form, without
	// the empty color-space field.
	DirectColon
)

// Graphics is the pixel protocol a profile uses when queries are silent.
// A positive query can upgrade GraphicsNone. It does not downgrade a
// protocol the profile already named.
type Graphics int

const (
	// GraphicsNone means text blitters only.
	GraphicsNone Graphics = iota
	// GraphicsKitty is the Kitty graphics protocol.
	GraphicsKitty
	// GraphicsSixel is DEC Sixel.
	GraphicsSixel
	// GraphicsITerm2 is OSC 1337 inline images.
	GraphicsITerm2
)

// MouseSupport is the tracking daifuku will enable.
type MouseSupport int

const (
	MouseNone MouseSupport = iota
	// MouseSGR is button-event tracking (1002) plus SGR encoding (1006).
	// 1003 is selected separately when the application asks for hover.
	MouseSGR
)

// Profile is one row of the capability table.
type Profile struct {
	Name           string
	Colors         int
	Direct         DirectSyntax
	BCE            bool
	AltScreen      bool
	BracketedPaste bool
	Focus          bool
	SyncOutput     bool
	// SGRMouse is whether this terminal can speak SGR 1006. It does not
	// enable tracking. Mouse stays MouseNone until the application calls
	// WithMouse, so text selection is left to the terminal.
	SGRMouse bool
	Mouse    MouseSupport
	// Motion selects any-event tracking (1003) instead of button-event (1002).
	// It is set only when WithMouse(MouseAny) is used.
	Motion           bool
	QueriesOK        bool
	Italics          bool
	DoubleUnderline  bool
	UnderlineStyles  bool
	BrightBackground bool
	// SimulateAttrs is set for the Linux console, where underline and dim
	// are drawn with color and cannot be combined with an explicit color.
	SimulateAttrs bool
	Smkx          bool
	// Monochrome is set when NO_COLOR is present. Other fields stay.
	Monochrome bool
	// GraphemeClustering is whether a ZWJ sequence or variation selector
	// occupies one cell. When false, width is the sum of each code point,
	// which is where a terminal that does not cluster leaves the cursor.
	// A mode-2027 reply of set or permanently set turns this on. Silence
	// and reset leave the profile default.
	GraphemeClustering bool
	// Graphics is the pixel protocol. GraphicsNone leaves pictures to
	// the text blitters.
	Graphics Graphics
	// Placeholders is Kitty's U+10EEEE path. It is set for tmux, where
	// the multiplexer stores the cells and the outer terminal paints them.
	Placeholders bool
	// Passthrough wraps graphics sequences for tmux. GNU screen does not
	// get one; its graphics stay off unless the program forces a protocol.
	Passthrough bool
	// CellPxW and CellPxH are one cell in pixels. Zero means unknown.
	CellPxW, CellPxH int
	// SixelColors is the XTSMGRAPHICS register count. Zero means the
	// encoder default.
	SixelColors int
}

// Environ is the process environment as key/value pairs.
type Environ map[string]string

// EnvironOf parses os.Environ() style entries.
func EnvironOf(env []string) Environ {
	out := make(Environ, len(env))
	for _, e := range env {
		k, v, ok := strings.Cut(e, "=")
		if !ok {
			continue
		}
		out[k] = v
	}
	return out
}

// Detect selects a profile. override, when non-empty, is the explicit API
// name (DAIFUKU_PROFILE or WithProfile) and wins over the environment.
func Detect(env Environ, override string) Profile {
	if env == nil {
		env = Environ{}
	}
	p, ok := Lookup(override)
	if !ok {
		p = detectIdentity(env)
	}
	if _, set := env["NO_COLOR"]; set {
		p.Colors = ColorNone
		p.Monochrome = true
	}
	return p
}

// Lookup returns a named profile. The name match is case-insensitive.
func Lookup(name string) (Profile, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "":
		return Profile{}, false
	case "kitty":
		return kitty(), true
	case "alacritty":
		return alacritty(), true
	case "wezterm":
		return wezterm(), true
	case "iterm2", "iterm":
		return iterm2(), true
	case "vte", "gnome", "gnome-terminal":
		return vte(), true
	case "konsole":
		return konsole(), true
	case "foot":
		return foot(), true
	case "xterm-direct":
		return xtermDirect(), true
	case "xterm", "xterm-256color":
		return xterm(), true
	case "windows-terminal", "ms-terminal":
		return windowsTerminal(), true
	case "conhost", "conpty":
		return conhost(), true
	case "tmux":
		return tmuxBase(), true
	case "screen":
		return screenBase(), true
	case "linux":
		return linuxConsole(), true
	case "apple-terminal", "apple_terminal", "nsterm":
		return appleTerminal(), true
	case "mintty":
		return mintty(), true
	case "unknown":
		return unknownBase(""), true
	case "headless":
		return Headless(), true
	default:
		return Profile{}, false
	}
}

// Headless is the profile WithoutTTY uses. It matches the phase-1 enter
// and exit sequences: alternate screen, no mouse, no paste, no queries.
func Headless() Profile {
	return Profile{
		Name:               "headless",
		Colors:             ColorDirect,
		Direct:             DirectSemicolon,
		BCE:                true,
		AltScreen:          true,
		Italics:            true,
		DoubleUnderline:    true,
		UnderlineStyles:    true,
		BrightBackground:   true,
		GraphemeClustering: true,
	}
}

func detectIdentity(env Environ) Profile {
	term := env["TERM"]
	if p, ok := Lookup(env["DAIFUKU_PROFILE"]); ok {
		return adjustColorDepth(p, term)
	}
	// Multiplexers win over the outer emulator, including TERM=xterm-kitty
	// inherited from outside tmux.
	if env["TMUX"] != "" || env["TMUX_PANE"] != "" || hasPrefix(term, "tmux") {
		return tmux(term)
	}
	if env["STY"] != "" || term == "screen" || hasPrefix(term, "screen-") || hasPrefix(term, "screen.") {
		return screen(term)
	}
	switch env["TERM_PROGRAM"] {
	case "Apple_Terminal":
		return appleTerminal()
	case "mintty":
		return mintty()
	case "iTerm.app", "iTerm2":
		return iterm2()
	case "WezTerm":
		return wezterm()
	}
	if env["WT_SESSION"] != "" {
		return windowsTerminal()
	}
	if p, ok := fromTERM(term); ok {
		return p
	}
	return unknown(term, env["COLORTERM"])
}

// ForConsole replaces a generic row with the Windows console host profile.
// Open calls it only when stdin is actually a console. TERM=xterm-256color
// on Windows is what ConPTY sets; it is not evidence of xterm. Windows
// Terminal is already chosen from WT_SESSION, and mintty from TERM_PROGRAM,
// so those rows are left alone. A monochrome flag from NO_COLOR is kept.
func ForConsole(p Profile) Profile {
	switch p.Name {
	case "xterm", "xterm-direct", "unknown":
		c := conhost()
		if p.Monochrome {
			c.Colors = ColorNone
			c.Monochrome = true
		}
		return c
	default:
		return p
	}
}

func fromTERM(term string) (Profile, bool) {
	switch {
	case term == "xterm-kitty" || term == "kitty" || hasPrefix(term, "xterm-kitty"):
		return kitty(), true
	case term == "alacritty" || hasPrefix(term, "alacritty"):
		return alacritty(), true
	case term == "wezterm" || hasPrefix(term, "wezterm"):
		return wezterm(), true
	case term == "iterm2" || term == "iTerm2.app" || hasPrefix(term, "iterm2"):
		return iterm2(), true
	case term == "vte" || term == "gnome" || hasPrefix(term, "vte") || hasPrefix(term, "gnome"):
		return vte(), true
	case term == "konsole" || hasPrefix(term, "konsole"):
		return konsole(), true
	case term == "foot" || hasPrefix(term, "foot"):
		return foot(), true
	case term == "ms-terminal" || hasPrefix(term, "ms-terminal"):
		return windowsTerminal(), true
	case term == "linux" || hasPrefix(term, "linux-"):
		return linuxConsole(), true
	case term == "nsterm" || hasPrefix(term, "nsterm"):
		return appleTerminal(), true
	case term == "xterm-direct" || hasPrefix(term, "xterm-direct"):
		return xtermDirect(), true
	case term == "xterm" || hasPrefix(term, "xterm-"):
		return xterm(), true
	default:
		return Profile{}, false
	}
}

func adjustColorDepth(p Profile, term string) Profile {
	// An explicit profile keeps its color depth. TERM is not allowed to
	// upgrade kitty into something else; this helper only fills tmux/screen
	// when Lookup returned the base row.
	return p
}

func tmux(term string) Profile {
	p := tmuxBase()
	p.Colors = depthFromName(term, Color8)
	if strings.Contains(term, "direct") {
		p.Colors = ColorDirect
		p.Direct = DirectColonEmpty
	}
	return p
}

func screen(term string) Profile {
	p := screenBase()
	p.Colors = depthFromName(term, Color8)
	// screen 4 does not do direct color. screen 5 is limited and off unless
	// configured; do not advertise it from the name alone.
	return p
}

func unknown(term, colorterm string) Profile {
	p := unknownBase(term)
	switch {
	case strings.Contains(term, "direct") || colortermTrue(colorterm):
		p.Colors = ColorDirect
		p.Direct = DirectSemicolon
	case strings.Contains(term, "256color"):
		p.Colors = Color256
	case strings.Contains(term, "16color"):
		p.Colors = Color16
	default:
		p.Colors = Color16
	}
	return p
}

func depthFromName(term string, fallback int) int {
	switch {
	case strings.Contains(term, "direct"):
		return ColorDirect
	case strings.Contains(term, "256color"):
		return Color256
	case strings.Contains(term, "16color"):
		return Color16
	default:
		return fallback
	}
}

func colortermTrue(v string) bool {
	switch strings.ToLower(v) {
	case "truecolor", "24bit", "direct":
		return true
	default:
		return false
	}
}

func hasPrefix(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

func baseModern(name string) Profile {
	return Profile{
		Name:             name,
		Colors:           ColorDirect,
		AltScreen:        true,
		BracketedPaste:   true,
		Focus:            true,
		SGRMouse:         true,
		QueriesOK:        true,
		Italics:          true,
		DoubleUnderline:  true,
		UnderlineStyles:  true,
		BrightBackground: true,
		Smkx:             true,
		BCE:              true,
	}
}

func kitty() Profile {
	p := baseModern("kitty")
	p.Direct = DirectColon
	p.BCE = false
	p.SyncOutput = true
	p.Graphics = GraphicsKitty
	return p
}

func alacritty() Profile {
	p := baseModern("alacritty")
	p.Direct = DirectSemicolon
	p.SyncOutput = true
	return p
}

func wezterm() Profile {
	p := baseModern("wezterm")
	p.Direct = DirectColonEmpty
	p.SyncOutput = true
	p.GraphemeClustering = true
	p.Graphics = GraphicsKitty
	return p
}

func iterm2() Profile {
	p := baseModern("iterm2")
	p.Direct = DirectColonEmpty
	p.SyncOutput = true
	p.Focus = false // not confirmed in the iTerm2 test notes
	p.Graphics = GraphicsITerm2
	return p
}

func vte() Profile {
	p := baseModern("vte")
	p.Direct = DirectSemicolon
	p.SyncOutput = false // adoption table: not yet
	p.Focus = false
	return p
}

func konsole() Profile {
	p := baseModern("konsole")
	p.Direct = DirectColonEmpty
	p.SyncOutput = false
	p.Graphics = GraphicsSixel
	return p
}

func foot() Profile {
	p := baseModern("foot")
	p.Direct = DirectColonEmpty
	p.SyncOutput = true
	p.GraphemeClustering = true
	p.Graphics = GraphicsSixel
	return p
}

func xterm() Profile {
	p := baseModern("xterm")
	p.Colors = Color256
	p.Direct = DirectColonEmpty
	p.SyncOutput = false
	p.BCE = true
	return p
}

func xtermDirect() Profile {
	p := xterm()
	p.Name = "xterm-direct"
	p.Colors = ColorDirect
	return p
}

func windowsTerminal() Profile {
	p := baseModern("windows-terminal")
	p.Direct = DirectColonEmpty
	p.SyncOutput = true
	p.BCE = false // partial (ECH failed); write spaces
	p.Focus = false
	return p
}

// conhost is the Windows console host and ConPTY when WT_SESSION is absent.
// ConPTY answers DA1 itself; ApplyReplies does not treat that as identity.
// Direct color uses the same colon-empty form as Windows Terminal because
// both speak the console's virtual-terminal parser. bce is unverified, so
// the diff writes spaces. Synchronized output is not advertised.
func conhost() Profile {
	return Profile{
		Name:             "conhost",
		Colors:           ColorDirect,
		Direct:           DirectColonEmpty,
		BCE:              false,
		AltScreen:        true,
		BracketedPaste:   true,
		Focus:            false,
		SyncOutput:       false,
		SGRMouse:         true,
		QueriesOK:        true,
		Italics:          true,
		DoubleUnderline:  true,
		UnderlineStyles:  true,
		BrightBackground: true,
		Smkx:             true,
	}
}

func tmuxBase() Profile {
	return Profile{
		Name:               "tmux",
		Colors:             Color8,
		Direct:             DirectColonEmpty,
		BCE:                false,
		AltScreen:          true,
		BracketedPaste:     true,
		Focus:              true,
		SGRMouse:           true,
		QueriesOK:          false,
		Italics:            true,
		BrightBackground:   true,
		Smkx:               true,
		GraphemeClustering: true,
	}
}

func screenBase() Profile {
	return Profile{
		Name:             "screen",
		Colors:           Color8,
		BCE:              false,
		AltScreen:        true,
		BracketedPaste:   false, // screen 4.09 accepts 2004 and still pastes raw text
		Mouse:            MouseNone,
		QueriesOK:        false,
		Italics:          false, // screen 4 maps SGR 3 to standout
		BrightBackground: true,
		Smkx:             true,
	}
}

func linuxConsole() Profile {
	return Profile{
		Name:             "linux",
		Colors:           Color16,
		BCE:              false, // disputed across kernel entries
		AltScreen:        false,
		Mouse:            MouseNone,
		QueriesOK:        false,
		Italics:          false,
		BrightBackground: false, // SGR 100–107 do not set a bright background
		SimulateAttrs:    true,
		Smkx:             false,
	}
}

func appleTerminal() Profile {
	return Profile{
		Name:             "apple-terminal",
		Colors:           Color256, // direct color is disputed; stay at 256
		BCE:              false,
		AltScreen:        true,
		BracketedPaste:   true,
		SGRMouse:         true,
		QueriesOK:        false,
		Italics:          true,
		DoubleUnderline:  true,
		BrightBackground: true,
		Smkx:             true,
	}
}

func mintty() Profile {
	p := baseModern("mintty")
	p.Direct = DirectSemicolon
	p.Graphics = GraphicsSixel
	return p
}

func unknownBase(term string) Profile {
	p := baseModern("unknown")
	if term != "" {
		p.Name = "unknown"
	}
	p.Colors = Color16
	p.Direct = DirectSemicolon
	p.BCE = false
	p.Focus = false
	p.SyncOutput = false
	p.UnderlineStyles = false
	return p
}

// Enter is the sequence Open writes. It never includes SGR 10, SI, or ESC ( B.
func (p Profile) Enter() string {
	var b strings.Builder
	if p.AltScreen {
		b.WriteString("\x1b[?1049h")
	}
	b.WriteString("\x1b[?25l\x1b[0m")
	if p.AltScreen {
		b.WriteString("\x1b[2J")
	}
	b.WriteString("\x1b[H")
	b.WriteString(p.enableModes())
	return b.String()
}

// Exit reverses Enter. Attribute reset is CSI 0 m, not a terminfo sgr0.
func (p Profile) Exit() string {
	var b strings.Builder
	if p.SyncOutput {
		b.WriteString("\x1b[?2026l")
	}
	b.WriteString(p.disableModes())
	b.WriteString("\x1b[0m\x1b[?25h")
	if p.AltScreen {
		b.WriteString("\x1b[?1049l")
	}
	return b.String()
}

func (p Profile) enableModes() string {
	var b strings.Builder
	if p.Smkx {
		b.WriteString("\x1b[?1h\x1b=")
	}
	if p.BracketedPaste {
		b.WriteString("\x1b[?2004h")
	}
	if p.Focus {
		b.WriteString("\x1b[?1004h")
	}
	if p.Mouse == MouseSGR {
		if p.Motion {
			b.WriteString("\x1b[?1003h\x1b[?1006h")
		} else {
			b.WriteString("\x1b[?1002h\x1b[?1006h")
		}
	}
	return b.String()
}

func (p Profile) disableModes() string {
	var b strings.Builder
	if p.Mouse == MouseSGR {
		// 1003 is included so a hover-enabled session is cleared even when
		// the default tracking mode was 1002.
		b.WriteString("\x1b[?1003l\x1b[?1002l\x1b[?1006l")
	}
	if p.Focus {
		b.WriteString("\x1b[?1004l")
	}
	if p.BracketedPaste {
		b.WriteString("\x1b[?2004l")
	}
	if p.Smkx {
		b.WriteString("\x1b[?1l\x1b>")
	}
	return b.String()
}

// WrapSync brackets one frame with mode 2026 when the profile allows it.
func (p Profile) WrapSync(frame string) string {
	if frame == "" || !p.SyncOutput {
		return frame
	}
	return "\x1b[?2026h" + frame + "\x1b[?2026l"
}
