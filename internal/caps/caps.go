// Package caps is the capability layer.
//
// Phase 1 ships one curated xterm/DEC vocabulary. Terminfo parsing, terminal
// queries, and the compatibility workarounds collected under docs/compat/
// should fill this same Set and fall back to XTerm when a capability is
// missing. Callers in the cell and screen layers must not hard-code
// sequences of their own except through Cursor helpers below.
package caps

// Set is the sequence vocabulary the screen speaks.
type Set struct {
	EnterAlt   string
	ExitAlt    string
	HideCursor string
	ShowCursor string
	Clear      string
	Home       string
	Reset      string
	EraseLine  string
}

// Enter switches to the alternate screen, hides the cursor, resets SGR,
// and clears. The cursor is left at the origin.
func (s Set) Enter() string {
	return s.EnterAlt + s.HideCursor + s.Reset + s.Clear + s.Home
}

// Exit resets SGR, shows the cursor, and leaves the alternate screen.
func (s Set) Exit() string {
	return s.Reset + s.ShowCursor + s.ExitAlt
}

// FullClear resets SGR, clears the screen, and homes the cursor. Resize
// uses it because the emulator's reflow is not trustworthy.
func (s Set) FullClear() string {
	return s.Reset + s.Clear + s.Home
}

// XTerm returns sequences understood by xterm and the modern emulators
// that follow it (kitty, Alacritty, WezTerm, iTerm2, VTE, Windows Terminal
// once VT processing is enabled).
//
// Alternate screen is DECSET 1049 (save cursor, switch buffer), not the
// older 47/1047 pair. 1049 is smcup/rmcup on current xterm terminfo.
func XTerm() Set {
	return Set{
		EnterAlt:   "\x1b[?1049h",
		ExitAlt:    "\x1b[?1049l",
		HideCursor: "\x1b[?25l",
		ShowCursor: "\x1b[?25h",
		Clear:      "\x1b[2J",
		Home:       "\x1b[H",
		Reset:      "\x1b[0m",
		EraseLine:  "\x1b[K",
	}
}
