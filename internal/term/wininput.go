package term

import (
	"fmt"
	"unicode/utf8"
)

// Virtual-key codes used when a Windows console does not provide
// ENABLE_VIRTUAL_TERMINAL_INPUT. The numbers are the Win32 VK_* values.
const (
	vkBack   = 0x08
	vkTab    = 0x09
	vkReturn = 0x0D
	vkEscape = 0x1B
	vkPrior  = 0x21
	vkNext   = 0x22
	vkEnd    = 0x23
	vkHome   = 0x24
	vkLeft   = 0x25
	vkUp     = 0x26
	vkRight  = 0x27
	vkDown   = 0x28
	vkInsert = 0x2D
	vkDelete = 0x2E
	vkF1     = 0x70
)

// Button bits match the Win32 mouse button flags.
const (
	buttonLeft   = 0x1
	buttonRight  = 0x2
	buttonMiddle = 0x4
)

// KeyRecord is one key transition from a console input record.
type KeyRecord struct {
	Down   bool
	Repeat int
	VK     uint16
	Rune   rune
	Shift  bool
	Alt    bool
	Ctrl   bool
}

// PointerRecord is one mouse record. X and Y are zero-based viewport cells.
// Wheel is notches away from the user (positive) or toward the user.
// HWheel is notches to the right (positive) or left.
type PointerRecord struct {
	X, Y             int
	Buttons          uint32
	Wheel, HWheel    int
	Moved            bool
	Shift, Alt, Ctrl bool
}

// Encoder turns console records into the byte sequences the shared parser
// already understands. Mouse stays off until Mouse is set, which is the
// record-mode form of WithMouse.
type Encoder struct {
	Mouse  bool
	Motion bool
	held   uint32
}

// Key encodes a key press. Releases are ignored. The sequence is repeated
// for the record's repeat count, capped so a stuck key cannot flood the parser.
func (e *Encoder) Key(k KeyRecord) []byte {
	if !k.Down {
		return nil
	}
	seq := encodeKey(k)
	if len(seq) == 0 {
		return nil
	}
	n := k.Repeat
	if n < 1 {
		n = 1
	}
	if n > 32 {
		n = 32
	}
	if n == 1 {
		return seq
	}
	out := make([]byte, 0, len(seq)*n)
	for i := 0; i < n; i++ {
		out = append(out, seq...)
	}
	return out
}

// Pointer encodes SGR 1006 reports. With Mouse false it returns nothing,
// so text selection stays with the console.
func (e *Encoder) Pointer(p PointerRecord) []byte {
	if e == nil || !e.Mouse {
		return nil
	}
	mod := 0
	if p.Shift {
		mod |= 4
	}
	if p.Alt {
		mod |= 8
	}
	if p.Ctrl {
		mod |= 16
	}
	var out []byte
	if p.Wheel != 0 {
		return wheelBytes(64, p.Wheel, mod, p.X, p.Y)
	}
	if p.HWheel != 0 {
		return wheelBytes(66, p.HWheel, mod, p.X, p.Y)
	}
	cur := p.Buttons & (buttonLeft | buttonRight | buttonMiddle)
	prev := e.held
	for _, b := range []struct {
		bit  uint32
		code int
	}{
		{buttonLeft, 0},
		{buttonMiddle, 1},
		{buttonRight, 2},
	} {
		was := prev&b.bit != 0
		now := cur&b.bit != 0
		switch {
		case !was && now:
			out = append(out, sgr(b.code|mod, p.X, p.Y, 'M')...)
		case was && !now:
			out = append(out, sgr(b.code|mod, p.X, p.Y, 'm')...)
		}
	}
	if p.Moved && cur != 0 {
		out = append(out, sgr(32|lowestButton(cur)|mod, p.X, p.Y, 'M')...)
	} else if p.Moved && cur == 0 && e.Motion {
		out = append(out, sgr(32|3|mod, p.X, p.Y, 'M')...)
	}
	e.held = cur
	return out
}

// Focus encodes CSI I / CSI O.
func Focus(on bool) []byte {
	if on {
		return []byte("\x1b[I")
	}
	return []byte("\x1b[O")
}

func encodeKey(k KeyRecord) []byte {
	if seq, ok := specialKey(k); ok {
		return seq
	}
	if k.Ctrl {
		switch {
		case k.Rune >= 'a' && k.Rune <= 'z':
			return []byte{byte(k.Rune - 'a' + 1)}
		case k.Rune >= 'A' && k.Rune <= 'Z':
			return []byte{byte(k.Rune - 'A' + 1)}
		}
	}
	if k.Rune == 0 || k.Rune == utf8.RuneError {
		return nil
	}
	if k.Rune < 0x20 && k.Rune != '\t' {
		return []byte{byte(k.Rune)}
	}
	var out []byte
	if k.Alt && k.Rune >= 0x20 {
		out = append(out, 0x1b)
	}
	var tmp [utf8.UTFMax]byte
	n := utf8.EncodeRune(tmp[:], k.Rune)
	return append(out, tmp[:n]...)
}

func specialKey(k KeyRecord) ([]byte, bool) {
	mod := 1
	if k.Shift {
		mod += 1
	}
	if k.Alt {
		mod += 2
	}
	if k.Ctrl {
		mod += 4
	}
	switch k.VK {
	case vkUp:
		return csiArrow('A', mod), true
	case vkDown:
		return csiArrow('B', mod), true
	case vkRight:
		return csiArrow('C', mod), true
	case vkLeft:
		return csiArrow('D', mod), true
	case vkHome:
		return csiTilde(1, mod), true
	case vkInsert:
		return csiTilde(2, mod), true
	case vkDelete:
		return csiTilde(3, mod), true
	case vkEnd:
		return csiTilde(4, mod), true
	case vkPrior:
		return csiTilde(5, mod), true
	case vkNext:
		return csiTilde(6, mod), true
	case vkTab:
		if k.Shift {
			return []byte("\x1b[Z"), true
		}
		return []byte("\t"), true
	case vkReturn:
		return []byte("\r"), true
	case vkBack:
		return []byte{0x7f}, true
	case vkEscape:
		return []byte{0x1b}, true
	}
	if k.VK >= vkF1 && k.VK < vkF1+12 {
		return csiTilde(fKeyNumber(int(k.VK-vkF1)), mod), true
	}
	return nil, false
}

func fKeyNumber(i int) int {
	// vt220 tilde numbers skip 16 and 22.
	n := []int{11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 23, 24}
	return n[i]
}

func csiArrow(final byte, mod int) []byte {
	if mod <= 1 {
		return []byte{0x1b, '[', final}
	}
	return []byte(fmt.Sprintf("\x1b[1;%d%c", mod, final))
}

func csiTilde(n, mod int) []byte {
	if mod <= 1 {
		if n == 1 {
			return []byte("\x1b[H")
		}
		if n == 4 {
			return []byte("\x1b[F")
		}
		return []byte(fmt.Sprintf("\x1b[%d~", n))
	}
	return []byte(fmt.Sprintf("\x1b[%d;%d~", n, mod))
}

func wheelBytes(base, notches, mod, x, y int) []byte {
	code := base
	if notches < 0 {
		code = base + 1
		notches = -notches
	}
	if notches > 8 {
		notches = 8
	}
	if notches < 1 {
		notches = 1
	}
	var out []byte
	for i := 0; i < notches; i++ {
		out = append(out, sgr(code|mod, x, y, 'M')...)
	}
	return out
}

func lowestButton(bits uint32) int {
	switch {
	case bits&buttonLeft != 0:
		return 0
	case bits&buttonMiddle != 0:
		return 1
	default:
		return 2
	}
}

func sgr(cb, x, y int, final byte) []byte {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return []byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", cb, x+1, y+1, final))
}
