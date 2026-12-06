package input

import (
	"strings"
	"unicode/utf8"
)

// Parser turns a stream of raw bytes into keys. Escape sequences may be
// split across Push calls. Flush should be called when no further byte has
// arrived within a short timeout (the screen uses 50ms) so a lone ESC is
// delivered as Escape instead of waiting forever for a CSI terminator.
type Parser struct {
	buf   []byte
	extra []seqKey
}

// seqKey is an optional terminfo key string matched before the built-in
// decoder. Longer sequences win.
type seqKey struct {
	bytes string
	key   Key
}

// NewParser returns an empty parser.
func NewParser() *Parser {
	return &Parser{}
}

// AddSequence installs one extra key string, typically from terminfo. Extra
// sequences are matched before the built-in CSI decoder. Longer sequences win.
func (p *Parser) AddSequence(seq string, key Key) {
	if seq == "" {
		return
	}
	p.extra = append(p.extra, seqKey{bytes: seq, key: key})
}

// Pending reports whether an incomplete sequence is buffered.
func (p *Parser) Pending() bool {
	return len(p.buf) > 0
}

// Push appends data and returns every key that is now complete.
func (p *Parser) Push(data []byte) []Key {
	if len(data) == 0 {
		return nil
	}
	p.buf = append(p.buf, data...)
	return p.drain(false)
}

// Flush finishes whatever is buffered. A lone or incomplete ESC becomes
// Escape and the leftover bytes are parsed as ordinary input. Incomplete
// UTF-8 is dropped one byte at a time.
func (p *Parser) Flush() []Key {
	if len(p.buf) == 0 {
		return nil
	}
	return p.drain(true)
}

func (p *Parser) drain(force bool) []Key {
	var keys []Key
	for len(p.buf) > 0 {
		k, n, ready, emit := p.next(force)
		if !ready || n <= 0 || n > len(p.buf) {
			if force && len(p.buf) > 0 && (n <= 0 || !ready) {
				// Force must make progress. Drop one byte rather than spin.
				p.buf = p.buf[1:]
				continue
			}
			return keys
		}
		p.buf = p.buf[n:]
		if emit {
			keys = append(keys, k)
		}
	}
	return keys
}

func (p *Parser) next(force bool) (k Key, n int, ready, emit bool) {
	if k, n, ready, emit, ok := p.matchExtra(force); ok {
		return k, n, ready, emit
	}
	b := p.buf[0]
	switch {
	case b == 0x1b:
		return p.parseESC(force)
	case b == '\r':
		if len(p.buf) > 1 && p.buf[1] == '\n' {
			return Key{Code: KeyEnter}, 2, true, true
		}
		return Key{Code: KeyEnter}, 1, true, true
	case b == '\n':
		return Key{Code: KeyEnter}, 1, true, true
	case b == '\t':
		return Key{Code: KeyTab}, 1, true, true
	case b == 0x7f || b == 0x08:
		return Key{Code: KeyBackspace}, 1, true, true
	case b < 0x20:
		return ctrlKey(b), 1, true, true
	default:
		return p.parseRune(force)
	}
}

func (p *Parser) matchExtra(force bool) (Key, int, bool, bool, bool) {
	if len(p.extra) == 0 || len(p.buf) == 0 {
		return Key{}, 0, false, false, false
	}
	best := -1
	pending := false
	have := string(p.buf)
	for i, s := range p.extra {
		if strings.HasPrefix(s.bytes, have) && len(s.bytes) > len(have) {
			pending = true
			continue
		}
		if strings.HasPrefix(have, s.bytes) && (best < 0 || len(s.bytes) > len(p.extra[best].bytes)) {
			best = i
		}
	}
	if best >= 0 {
		return p.extra[best].key, len(p.extra[best].bytes), true, true, true
	}
	if pending && !force {
		return Key{}, 0, false, false, true
	}
	return Key{}, 0, false, false, false
}

func (p *Parser) parseRune(force bool) (Key, int, bool, bool) {
	r, size := utf8.DecodeRune(p.buf)
	if !utf8.FullRune(p.buf) {
		if !force {
			return Key{}, 0, false, false
		}
		return Key{}, 1, true, false
	}
	if r == utf8.RuneError && size == 1 {
		return Key{}, 1, true, false
	}
	return Key{Code: KeyRune, Rune: r}, size, true, true
}

func (p *Parser) parseESC(force bool) (Key, int, bool, bool) {
	if len(p.buf) == 1 {
		if force {
			return Key{Code: KeyEscape}, 1, true, true
		}
		return Key{}, 0, false, false
	}
	switch p.buf[1] {
	case '[':
		return p.parseCSI(force)
	case 'O':
		if len(p.buf) < 3 {
			if force {
				return Key{Code: KeyEscape}, 1, true, true
			}
			return Key{}, 0, false, false
		}
		if k, ok := ss3Key(p.buf[2]); ok {
			return k, 3, true, true
		}
		return Key{Code: KeyEscape}, 1, true, true
	default:
		r, size := utf8.DecodeRune(p.buf[1:])
		if !utf8.FullRune(p.buf[1:]) {
			if force {
				return Key{Code: KeyEscape}, 1, true, true
			}
			return Key{}, 0, false, false
		}
		if r == utf8.RuneError && size == 1 {
			return Key{Code: KeyEscape}, 1, true, true
		}
		if size == 1 && (p.buf[1] < 0x20 || p.buf[1] == 0x7f) {
			return Key{Code: KeyEscape}, 1, true, true
		}
		return Key{Code: KeyRune, Rune: r, Mod: ModAlt}, 1 + size, true, true
	}
}

func (p *Parser) parseCSI(force bool) (Key, int, bool, bool) {
	// buf starts with ESC [. Scan to a final byte in 0x40–0x7e.
	i := 2
	for i < len(p.buf) {
		c := p.buf[i]
		if c >= 0x40 && c <= 0x7e {
			k, emit := decodeCSI(p.buf[2:i], c)
			return k, i + 1, true, emit
		}
		if i >= 48 {
			return Key{Code: KeyEscape}, 1, true, true
		}
		i++
	}
	if i >= 48 {
		return Key{Code: KeyEscape}, 1, true, true
	}
	if force {
		return Key{Code: KeyEscape}, 1, true, true
	}
	return Key{}, 0, false, false
}

func decodeCSI(params []byte, final byte) (Key, bool) {
	nums, ok := splitParams(params)
	if !ok {
		return Key{}, false
	}
	mod := Mod(0)
	if len(nums) >= 2 {
		mod = xtermMod(nums[1])
	}
	switch final {
	case 'A':
		return Key{Code: KeyUp, Mod: mod}, true
	case 'B':
		return Key{Code: KeyDown, Mod: mod}, true
	case 'C':
		return Key{Code: KeyRight, Mod: mod}, true
	case 'D':
		return Key{Code: KeyLeft, Mod: mod}, true
	case 'H':
		return Key{Code: KeyHome, Mod: mod}, true
	case 'F':
		return Key{Code: KeyEnd, Mod: mod}, true
	case 'Z':
		return Key{Code: KeyTab, Mod: mod | ModShift}, true
	case '~':
		if len(nums) == 0 {
			return Key{}, false
		}
		code, found := tildeKey(nums[0])
		if !found {
			return Key{}, false
		}
		return Key{Code: code, Mod: mod}, true
	case 'u':
		// Kitty keyboard protocol, progressive form: CSI codepoint ; mod u.
		// This is enough to round-trip printable keys. Flags and event types
		// are left for the dedicated keyboard-protocol phase.
		if len(nums) == 0 || nums[0] < 0 {
			return Key{}, false
		}
		return Key{Code: KeyRune, Rune: rune(nums[0]), Mod: mod}, true
	default:
		return Key{}, false
	}
}

func splitParams(p []byte) ([]int, bool) {
	if len(p) == 0 {
		return nil, true
	}
	// Private-parameter prefixes ('<', '=', '>', '?') mark mouse reports
	// and device queries. Reject them so the caller drops the sequence.
	if p[0] >= '<' && p[0] <= '?' {
		return nil, false
	}
	var nums []int
	cur := 0
	has := false
	for _, c := range p {
		switch {
		case c >= '0' && c <= '9':
			has = true
			cur = cur*10 + int(c-'0')
			if cur > 1_000_000 {
				return nil, false
			}
		case c == ';':
			if !has {
				nums = append(nums, 0)
			} else {
				nums = append(nums, cur)
			}
			cur = 0
			has = false
		default:
			return nil, false
		}
	}
	if !has {
		nums = append(nums, 0)
	} else {
		nums = append(nums, cur)
	}
	return nums, true
}

// xtermMod decodes the xterm modifier parameter. The parameter is 1 plus a
// bitmask: shift=1, alt=2, ctrl=4.
func xtermMod(p int) Mod {
	if p <= 1 {
		return 0
	}
	v := p - 1
	var m Mod
	if v&0x1 != 0 {
		m |= ModShift
	}
	if v&0x2 != 0 {
		m |= ModAlt
	}
	if v&0x4 != 0 {
		m |= ModCtrl
	}
	return m
}

func tildeKey(n int) (Code, bool) {
	switch n {
	case 1:
		return KeyHome, true
	case 2:
		return KeyInsert, true
	case 3:
		return KeyDelete, true
	case 4:
		return KeyEnd, true
	case 5:
		return KeyPgUp, true
	case 6:
		return KeyPgDown, true
	case 11:
		return KeyF1, true
	case 12:
		return KeyF2, true
	case 13:
		return KeyF3, true
	case 14:
		return KeyF4, true
	case 15:
		return KeyF5, true
	case 17:
		return KeyF6, true
	case 18:
		return KeyF7, true
	case 19:
		return KeyF8, true
	case 20:
		return KeyF9, true
	case 21:
		return KeyF10, true
	case 23:
		return KeyF11, true
	case 24:
		return KeyF12, true
	default:
		return 0, false
	}
}

func ss3Key(b byte) (Key, bool) {
	switch b {
	case 'A':
		return Key{Code: KeyUp}, true
	case 'B':
		return Key{Code: KeyDown}, true
	case 'C':
		return Key{Code: KeyRight}, true
	case 'D':
		return Key{Code: KeyLeft}, true
	case 'H':
		return Key{Code: KeyHome}, true
	case 'F':
		return Key{Code: KeyEnd}, true
	case 'P':
		return Key{Code: KeyF1}, true
	case 'Q':
		return Key{Code: KeyF2}, true
	case 'R':
		return Key{Code: KeyF3}, true
	case 'S':
		return Key{Code: KeyF4}, true
	default:
		return Key{}, false
	}
}

func ctrlKey(b byte) Key {
	switch b {
	case 0x00:
		return Key{Code: KeyRune, Rune: ' ', Mod: ModCtrl}
	case 0x1c:
		return Key{Code: KeyRune, Rune: '\\', Mod: ModCtrl}
	case 0x1d:
		return Key{Code: KeyRune, Rune: ']', Mod: ModCtrl}
	case 0x1e:
		return Key{Code: KeyRune, Rune: '^', Mod: ModCtrl}
	case 0x1f:
		return Key{Code: KeyRune, Rune: '_', Mod: ModCtrl}
	default:
		if b >= 1 && b <= 26 {
			return Key{Code: KeyRune, Rune: rune('a' + b - 1), Mod: ModCtrl}
		}
		return Key{Code: KeyRune, Rune: rune(b), Mod: ModCtrl}
	}
}
