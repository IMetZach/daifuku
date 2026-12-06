package daifuku

import "github.com/IMetZach/daifuku/internal/input"

// Key is one decoded keypress.
type Key = input.Key

// KeyCode identifies a key that is not just a Unicode scalar.
type KeyCode = input.Code

// Mod is a bitmask of key modifiers.
type Mod = input.Mod

const (
	ModShift = input.ModShift
	ModAlt   = input.ModAlt
	ModCtrl  = input.ModCtrl

	KeyRune      = input.KeyRune
	KeyEnter     = input.KeyEnter
	KeyBackspace = input.KeyBackspace
	KeyTab       = input.KeyTab
	KeyEscape    = input.KeyEscape
	KeyUp        = input.KeyUp
	KeyDown      = input.KeyDown
	KeyLeft      = input.KeyLeft
	KeyRight     = input.KeyRight
	KeyHome      = input.KeyHome
	KeyEnd       = input.KeyEnd
	KeyPgUp      = input.KeyPgUp
	KeyPgDown    = input.KeyPgDown
	KeyInsert    = input.KeyInsert
	KeyDelete    = input.KeyDelete
	KeyF1        = input.KeyF1
	KeyF2        = input.KeyF2
	KeyF3        = input.KeyF3
	KeyF4        = input.KeyF4
	KeyF5        = input.KeyF5
	KeyF6        = input.KeyF6
	KeyF7        = input.KeyF7
	KeyF8        = input.KeyF8
	KeyF9        = input.KeyF9
	KeyF10       = input.KeyF10
	KeyF11       = input.KeyF11
	KeyF12       = input.KeyF12
)
