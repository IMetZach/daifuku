package gfx

// WrapTmux wraps one sequence in a tmux passthrough DCS. ESC bytes inside
// the sequence are doubled, which is what tmux unescapes before forwarding
// the bytes to the outer terminal. The outer terminal never sees the
// wrapper. This requires `set -g allow-passthrough on` (tmux 3.3a and
// later). GNU screen has no equivalent that is safe to emit, so callers
// leave graphics off there.
func WrapTmux(seq []byte) []byte {
	out := make([]byte, 0, len(seq)+16)
	out = append(out, "\x1bPtmux;"...)
	for _, c := range seq {
		if c == 0x1b {
			out = append(out, 0x1b)
		}
		out = append(out, c)
	}
	out = append(out, "\x1b\\"...)
	return out
}

// WrapTmuxSequences wraps each APC, DCS, or OSC sequence in seq. A byte
// that is not the start of one of those is copied unchanged.
func WrapTmuxSequences(seq []byte) []byte {
	var out []byte
	for len(seq) > 0 {
		n := sequenceLen(seq)
		if n <= 0 {
			out = append(out, seq[0])
			seq = seq[1:]
			continue
		}
		out = append(out, WrapTmux(seq[:n])...)
		seq = seq[n:]
	}
	return out
}

func sequenceLen(seq []byte) int {
	if len(seq) < 2 || seq[0] != 0x1b {
		return 0
	}
	switch seq[1] {
	case '_', 'P':
		end := indexST(seq)
		if end < 0 {
			return 0
		}
		return end + 2
	case ']':
		for i := 2; i < len(seq); i++ {
			if seq[i] == 0x07 {
				return i + 1
			}
			if seq[i] == 0x1b && i+1 < len(seq) && seq[i+1] == '\\' {
				return i + 2
			}
		}
		return 0
	default:
		return 0
	}
}

// UnwrapTmux removes tmux passthrough wrappers and leaves every other byte
// in order. An unfinished wrapper is left as-is so a partial read is not
// mistaken for a reply.
func UnwrapTmux(buf []byte) []byte {
	var out []byte
	for len(buf) > 0 {
		if len(buf) >= 7 && string(buf[:7]) == "\x1bPtmux;" {
			inner, rest, ok := unwrapOne(buf)
			if !ok {
				out = append(out, buf...)
				break
			}
			out = append(out, inner...)
			buf = rest
			continue
		}
		out = append(out, buf[0])
		buf = buf[1:]
	}
	return out
}

func unwrapOne(buf []byte) (inner, rest []byte, ok bool) {
	i := 7 // len("\x1bPtmux;")
	for i < len(buf) {
		if buf[i] == 0x1b && i+1 < len(buf) {
			if buf[i+1] == 0x1b {
				inner = append(inner, 0x1b)
				i += 2
				continue
			}
			if buf[i+1] == '\\' {
				return inner, buf[i+2:], true
			}
		}
		inner = append(inner, buf[i])
		i++
	}
	return nil, nil, false
}

func indexST(buf []byte) int {
	for i := 2; i < len(buf)-1; i++ {
		if buf[i] == 0x1b && buf[i+1] == '\\' {
			return i
		}
	}
	return -1
}
