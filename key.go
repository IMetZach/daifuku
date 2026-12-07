package daifuku

import "github.com/IMetZach/daifuku/internal/input"

// Key is one decoded keypress.
type Key = input.Key

// KeyCode identifies a key that is not just a Unicode scalar.
type KeyCode = input.Code

// Mod is a bitmask of key modifiers.
type Mod = input.Mod

const (
	// ModShift is the shift modifier.
	ModShift = input.ModShift
	// ModAlt is the alt modifier.
	ModAlt = input.ModAlt
	// ModCtrl is the control modifier.
	ModCtrl = input.ModCtrl

	// KeyRune is a Unicode scalar. The scalar is Key.Rune.
	KeyRune = input.KeyRune
	// KeyEnter is Return.
	KeyEnter = input.KeyEnter
	// KeyBackspace is Backspace.
	KeyBackspace = input.KeyBackspace
	// KeyTab is Tab. Shift-Tab also uses this code, with ModShift.
	KeyTab = input.KeyTab
	// KeyEscape is a lone Escape key, after the short inter-byte wait.
	KeyEscape = input.KeyEscape
	// KeyUp is the up arrow.
	KeyUp = input.KeyUp
	// KeyDown is the down arrow.
	KeyDown = input.KeyDown
	// KeyLeft is the left arrow.
	KeyLeft = input.KeyLeft
	// KeyRight is the right arrow.
	KeyRight = input.KeyRight
	// KeyHome is Home.
	KeyHome = input.KeyHome
	// KeyEnd is End.
	KeyEnd = input.KeyEnd
	// KeyPgUp is Page Up.
	KeyPgUp = input.KeyPgUp
	// KeyPgDown is Page Down.
	KeyPgDown = input.KeyPgDown
	// KeyInsert is Insert.
	KeyInsert = input.KeyInsert
	// KeyDelete is the Delete key, not Backspace.
	KeyDelete = input.KeyDelete
	// KeyF1 is function key F1.
	KeyF1 = input.KeyF1
	// KeyF2 is function key F2.
	KeyF2 = input.KeyF2
	// KeyF3 is function key F3.
	KeyF3 = input.KeyF3
	// KeyF4 is function key F4.
	KeyF4 = input.KeyF4
	// KeyF5 is function key F5.
	KeyF5 = input.KeyF5
	// KeyF6 is function key F6.
	KeyF6 = input.KeyF6
	// KeyF7 is function key F7.
	KeyF7 = input.KeyF7
	// KeyF8 is function key F8.
	KeyF8 = input.KeyF8
	// KeyF9 is function key F9.
	KeyF9 = input.KeyF9
	// KeyF10 is function key F10.
	KeyF10 = input.KeyF10
	// KeyF11 is function key F11.
	KeyF11 = input.KeyF11
	// KeyF12 is function key F12.
	KeyF12 = input.KeyF12
)
