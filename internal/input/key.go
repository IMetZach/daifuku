// Package input decodes raw terminal bytes into key events.
//
// Phase 1 understands UTF-8, C0 controls, and the xterm CSI / SS3
// sequences used by modern emulators for arrows, editing keys, and F1–F12.
// A lone ESC is distinguished from the start of a sequence by the caller
// waiting briefly and then calling Flush. Kitty's keyboard protocol is only
// recognized in its CSI u form; the full protocol (flags, event types,
// report-all-keys) is a later phase. SGR mouse is not decoded here because
// the screen does not enable mouse tracking yet. A well-formed mouse CSI
// that arrives anyway is consumed and dropped so the parser stays aligned.
package input

import (
	"fmt"
	"strings"
	"unicode"
)

// Mod is a bitmask of key modifiers.
type Mod uint8

const (
	ModShift Mod = 1 << iota
	ModAlt
	ModCtrl
)

// Code identifies a key that is not just a Unicode scalar.
type Code uint16

const (
	KeyRune Code = iota
	KeyEnter
	KeyBackspace
	KeyTab
	KeyEscape
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyHome
	KeyEnd
	KeyPgUp
	KeyPgDown
	KeyInsert
	KeyDelete
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
)

// String returns a short name such as "enter" or "f5".
func (c Code) String() string {
	if c >= KeyF1 && c <= KeyF12 {
		return fmt.Sprintf("f%d", int(c-KeyF1)+1)
	}
	switch c {
	case KeyRune:
		return "rune"
	case KeyEnter:
		return "enter"
	case KeyBackspace:
		return "backspace"
	case KeyTab:
		return "tab"
	case KeyEscape:
		return "escape"
	case KeyUp:
		return "up"
	case KeyDown:
		return "down"
	case KeyLeft:
		return "left"
	case KeyRight:
		return "right"
	case KeyHome:
		return "home"
	case KeyEnd:
		return "end"
	case KeyPgUp:
		return "pgup"
	case KeyPgDown:
		return "pgdown"
	case KeyInsert:
		return "insert"
	case KeyDelete:
		return "delete"
	default:
		return fmt.Sprintf("key(%d)", int(c))
	}
}

// Key is one decoded keypress. For Code == KeyRune, Rune is the character.
// Modified letters decoded from C0 bytes use KeyRune as well: Ctrl-C is
// Rune 'c' with ModCtrl set. Rune is otherwise 0.
type Key struct {
	Code Code
	Rune rune
	Mod  Mod
}

// IsCtrl reports whether k is the Ctrl form of r. Other modifiers may also
// be set. Letter case is ignored.
func (k Key) IsCtrl(r rune) bool {
	if k.Code != KeyRune || k.Mod&ModCtrl == 0 {
		return false
	}
	return k.Rune == r || k.Rune == unicode.ToLower(r) || k.Rune == unicode.ToUpper(r)
}

// String returns a readable name such as "q", "ctrl-c", "alt-a", or "up".
func (k Key) String() string {
	var b strings.Builder
	if k.Mod&ModCtrl != 0 {
		b.WriteString("ctrl-")
	}
	if k.Mod&ModAlt != 0 {
		b.WriteString("alt-")
	}
	if k.Mod&ModShift != 0 {
		b.WriteString("shift-")
	}
	switch k.Code {
	case KeyRune:
		switch k.Rune {
		case ' ':
			b.WriteString("space")
		default:
			if unicode.IsPrint(k.Rune) {
				b.WriteRune(k.Rune)
			} else {
				fmt.Fprintf(&b, "U+%04X", k.Rune)
			}
		}
	default:
		b.WriteString(k.Code.String())
	}
	return b.String()
}
