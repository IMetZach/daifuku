package profile

import (
	"strings"
	"time"

	"github.com/IMetZach/daifuku/internal/gfx"
	"github.com/IMetZach/daifuku/internal/term"
)

// DefaultQueryBudget is the startup cap for terminal queries. A terminal
// that does not answer is not waited on past this.
const DefaultQueryBudget = 80 * time.Millisecond

// queryRequest is one write: XTVERSION, XTGETTCAP TN and RGB, DA2, DA3,
// DA1, and DECRQM for mode 2027 (grapheme-cluster processing). DA1 is only
// a "something answered" signal. ConPTY answers it itself, ahead of the
// outer terminal, so it is never used as an identity. None of these block
// past the budget. Mode 2027 is upgrade-only: a set reply turns clustering
// on, and silence or reset leaves the profile default.
const queryRequest = "\x1b[>0q" +
	"\x1bP+q544e\x1b\\" +
	"\x1bP+q524742\x1b\\" +
	"\x1b[>c" +
	"\x1b[=c" +
	"\x1b[c" +
	"\x1b[?2027$p"

// Replies is what a probe managed to parse before the deadline.
type Replies struct {
	XTVersion string
	RGB       bool
	DA2       string
	DA1       bool
	// GraphemeSet is true when DECRPM says mode 2027 is set (1) or
	// permanently set (3). Reset, permanently reset, and "not recognized"
	// leave this false so the profile default stands.
	GraphemeSet bool
	// Kitty is a graphics-protocol OK. KittyPlaceholders is U=1 on a
	// feature reply. Open uses placeholders for tmux only.
	Kitty             bool
	KittyPlaceholders bool
	// Sixel is DA1 feature 4 or a successful XTSMGRAPHICS report.
	Sixel       bool
	SixelColors int
	// CellW and CellH are the CSI 16 t reply: cell width and height in
	// pixels. The wire order is height then width.
	CellW, CellH int
}

// Probe writes the query set and reads until budget elapses. Bytes that are
// not query replies are returned as preload so a key pressed during startup
// is not lost. A silent terminal returns zero replies and a nil error.
// The write includes the graphics queries (Kitty, XTSMGRAPHICS, CSI 16 t).
func Probe(fd int, write func([]byte) error, budget time.Duration) (Replies, []byte, error) {
	payload := append([]byte(queryRequest), gfx.Query()...)
	return probeBytes(fd, write, payload, budget)
}

// ProbePassthrough sends the graphics queries inside a tmux passthrough
// DCS. Identity queries stay off for multiplexers; this one only asks
// about pictures and cell size. No reply means graphics stay off, which
// is what happens when allow-passthrough is not set.
func ProbePassthrough(fd int, write func([]byte) error, budget time.Duration) (Replies, []byte, error) {
	return probeBytes(fd, write, gfx.WrapTmux(gfx.Query()), budget)
}

func probeBytes(fd int, write func([]byte) error, payload []byte, budget time.Duration) (Replies, []byte, error) {
	if budget <= 0 {
		return Replies{}, nil, nil
	}
	if err := write(payload); err != nil {
		return Replies{}, nil, err
	}
	deadline := time.Now().Add(budget)
	var buf []byte
	tmp := make([]byte, 256)
	for {
		remain := time.Until(deadline)
		if remain <= 0 {
			break
		}
		n, err := term.PollRead(fd, tmp, remain)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			break
		}
	}
	replies, rest := parseReplies(buf)
	return replies, rest, nil
}

// ApplyReplies upgrades a profile when a reply is positive. Silence never
// downgrades. Multiplexers are not passed here; QueriesOK is false for them.
func ApplyReplies(p Profile, r Replies) Profile {
	if p.Name == "tmux" || p.Name == "screen" || p.Name == "linux" {
		return p
	}
	// Modes already written at startup stay as they were. A reply may
	// change identity and color depth. Mode 2027 can only turn grapheme
	// clustering on.
	keep := p
	if name, ok := nameFromVersion(r.XTVersion); ok && (p.Name == "unknown" || p.Name == "xterm") {
		if next, found := Lookup(name); found {
			next.AltScreen = keep.AltScreen
			next.BracketedPaste = keep.BracketedPaste
			next.Focus = keep.Focus
			next.Mouse = keep.Mouse
			next.Motion = keep.Motion
			next.Smkx = keep.Smkx
			if keep.Monochrome {
				next.Colors = ColorNone
				next.Monochrome = true
			}
			p = next
		}
	}
	if r.RGB && (p.Name == "unknown" || p.Name == "xterm") && !p.Monochrome {
		p.Colors = ColorDirect
		if p.Name == "xterm" {
			p.Name = "xterm-direct"
			p.Direct = DirectColonEmpty
		}
	}
	// After any identity swap, so an xterm default of false is not copied
	// onto a terminal that clusters, and a positive reply can still enable
	// a row whose default is off.
	if r.GraphemeSet {
		p.GraphemeClustering = true
	}
	return p
}

// Resolve applies any positive replies in buf. An empty buffer leaves p
// unchanged. Multiplexers ignore the buffer, the same as ApplyReplies.
func Resolve(p Profile, buf []byte) Profile {
	if len(buf) == 0 {
		return p
	}
	r, _ := parseReplies(buf)
	return ApplyReplies(p, r)
}

func nameFromVersion(v string) (string, bool) {
	switch {
	case strings.Contains(v, "WezTerm"):
		return "wezterm", true
	case strings.Contains(strings.ToLower(v), "kitty"):
		return "kitty", true
	case strings.HasPrefix(v, "foot"):
		return "foot", true
	case strings.Contains(v, "iTerm2"):
		return "iterm2", true
	case strings.Contains(v, "Konsole"):
		return "konsole", true
	case strings.Contains(v, "VTE"):
		return "vte", true
	default:
		return "", false
	}
}

// parseReplies pulls XTVERSION, XTGETTCAP, and DA replies out of buf.
// Unrecognized leading bytes are kept, in order, as user input.
func parseReplies(buf []byte) (Replies, []byte) {
	buf = gfx.UnwrapTmux(buf)
	var r Replies
	var rest []byte
	for len(buf) > 0 {
		if buf[0] != 0x1b {
			rest = append(rest, buf[0])
			buf = buf[1:]
			continue
		}
		n, ok, kind, payload := consumeReply(buf)
		if !ok {
			rest = append(rest, buf...)
			break
		}
		buf = buf[n:]
		switch kind {
		case "xtversion":
			r.XTVersion = payload
		case "rgb":
			r.RGB = true
		case "da2":
			r.DA2 = payload
		case "decrpm":
			if graphemeModeSet(payload) {
				r.GraphemeSet = true
			}
		case "da1":
			r.DA1 = true
			if gfx.DA1Sixel(payload) {
				r.Sixel = true
			}
		case "kitty":
			kr := gfx.ParseKittyAPC(payload)
			if kr.OK {
				r.Kitty = true
				if kr.Placeholders {
					r.KittyPlaceholders = true
				}
			}
		case "xtsm":
			x := gfx.ParseXTSM(payload)
			if x.Sixel {
				r.Sixel = true
			}
			if x.Colors > r.SixelColors {
				r.SixelColors = x.Colors
			}
		case "cellpx":
			if w, h, ok := gfx.ParseCellSize(payload); ok {
				r.CellW, r.CellH = w, h
			}
		}
	}
	return r, rest
}

// consumeReply reports the length of one reply at the start of buf.
func consumeReply(buf []byte) (n int, ok bool, kind, payload string) {
	if len(buf) < 2 || buf[0] != 0x1b {
		return 0, false, "", ""
	}
	if buf[1] == 'P' {
		end := indexST(buf)
		if end < 0 {
			return 0, false, "", ""
		}
		body := string(buf[2:end])
		switch {
		case strings.HasPrefix(body, ">|"):
			return end + 2, true, "xtversion", body[2:]
		case strings.HasPrefix(body, "1+r") && strings.Contains(strings.ToUpper(body), "524742"):
			return end + 2, true, "rgb", body
		default:
			// Some other DCS. If it is a complete ST-terminated sequence,
			// drop it rather than deliver it as keys. Incomplete DCS falls
			// through as user input via ok=false only when ST is missing.
			return end + 2, true, "drop", ""
		}
	}
	if buf[1] == '_' {
		end := indexST(buf)
		if end < 0 {
			return 0, false, "", ""
		}
		body := string(buf[2:end])
		if strings.HasPrefix(body, "G") || strings.HasPrefix(body, "g") {
			return end + 2, true, "kitty", body[1:]
		}
		return end + 2, true, "drop", ""
	}
	if buf[1] != '[' {
		return 0, false, "", ""
	}
	i := 2
	for i < len(buf) && i < 64 {
		c := buf[i]
		if c >= 0x40 && c <= 0x7e {
			body := string(buf[2:i])
			final := c
			switch {
			case final == 'c' && strings.HasPrefix(body, ">"):
				return i + 1, true, "da2", body
			case final == 'c' && (strings.HasPrefix(body, "?") || body == ""):
				return i + 1, true, "da1", body
			case final == 'c' && strings.HasPrefix(body, "="):
				return i + 1, true, "drop", ""
			case final == 'p' && body == "?2027$":
				// Echo of the DECRQM query. Drop it so a later DECRPM is
				// still parsed.
				return i + 1, true, "drop", ""
			case final == 'y' && strings.HasPrefix(body, "?") && strings.HasSuffix(body, "$"):
				return i + 1, true, "decrpm", body
			case final == 'S' && strings.HasPrefix(body, "?"):
				return i + 1, true, "xtsm", body
			case final == 't' && strings.HasPrefix(body, "6;"):
				return i + 1, true, "cellpx", body
			default:
				return 0, false, "", ""
			}
		}
		i++
	}
	return 0, false, "", ""
}

// graphemeModeSet reports whether a DECRPM body says mode 2027 is on.
// body is the CSI parameter bytes, including the intermediate '$',
// for example "?2027;1$". Pm 1 is set and Pm 3 is permanently set.
func graphemeModeSet(body string) bool {
	inner := strings.TrimSuffix(strings.TrimPrefix(body, "?"), "$")
	mode, pm, ok := strings.Cut(inner, ";")
	if !ok || mode != "2027" {
		return false
	}
	return pm == "1" || pm == "3"
}

func indexST(buf []byte) int {
	// ST is ESC \ . Also accept the 8-bit C1 ST (0x9c) though we rarely see it.
	for i := 2; i < len(buf)-1; i++ {
		if buf[i] == 0x1b && buf[i+1] == '\\' {
			return i
		}
	}
	return -1
}
