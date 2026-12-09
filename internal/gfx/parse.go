package gfx

import "strings"

// Query is the graphics half of the startup probe: a Kitty support query,
// a placeholder feature query, XTSMGRAPHICS for Sixel color registers and
// geometry, and CSI 16 t for the cell size in pixels. DA1 is sent by the
// profile probe; parameter 4 of that reply is Sixel.
func Query() []byte {
	var b []byte
	b = append(b, KittyQuery()...)
	b = append(b, KittyPlaceholderQuery()...)
	b = append(b, "\x1b[?1;1;0S"...)
	b = append(b, "\x1b[?1;2;0S"...)
	b = append(b, "\x1b[16t"...)
	return b
}

// KittyReply is one graphics APC response.
type KittyReply struct {
	// OK is true when the message is OK.
	OK bool
	// Placeholders is true when the reply echoes U=1.
	Placeholders bool
	// ID is the image id the terminal echoed, or 0 when it was absent.
	ID int
}

// ParseKittyAPC parses the body of an APC graphics reply, without the
// leading "G" and without the ST. A query echo (payload AAAA, or no OK)
// reports OK false.
func ParseKittyAPC(body string) KittyReply {
	head, msg, hasMsg := strings.Cut(body, ";")
	var r KittyReply
	if hasMsg && (msg == "OK" || strings.HasPrefix(msg, "OK")) {
		r.OK = true
	}
	for _, part := range strings.Split(head, ",") {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch k {
		case "i":
			r.ID = atoi(v)
		case "U":
			if v == "1" && r.OK {
				r.Placeholders = true
			}
		}
	}
	return r
}

// XTSM is one XTSMGRAPHICS report. Colors is the Sixel register count.
// Width and Height are the Sixel geometry in pixels. Sixel is set when
// the report is a successful answer (Ps=0) for a positive value.
type XTSM struct {
	Sixel  bool
	Colors int
	Width  int
	Height int
}

// ParseXTSM parses the CSI parameter bytes of an XTSMGRAPHICS report,
// including the leading '?'. xterm answers color queries as
// CSI ? 1 ; 0 ; <n> S and geometry as CSI ? 1 ; 0 ; <w> ; <h> S.
// A geometry reply whose first parameter is 2 is accepted as well.
func ParseXTSM(body string) XTSM {
	body = strings.TrimPrefix(body, "?")
	parts := strings.Split(body, ";")
	if len(parts) < 3 || parts[1] != "0" {
		return XTSM{}
	}
	switch len(parts) {
	case 3:
		n := atoi(parts[2])
		if parts[0] == "1" && n > 0 {
			return XTSM{Sixel: true, Colors: n}
		}
	case 4:
		w, h := atoi(parts[2]), atoi(parts[3])
		if (parts[0] == "1" || parts[0] == "2") && w > 0 && h > 0 {
			return XTSM{Sixel: true, Width: w, Height: h}
		}
	}
	return XTSM{}
}

// ParseCellSize parses the CSI parameter bytes of a CSI 16 t reply,
// which is CSI 6 ; height ; width t. The returned order is width, height
// in pixels. ok is false when the body is not that report.
func ParseCellSize(body string) (width, height int, ok bool) {
	h, w, found := strings.Cut(strings.TrimPrefix(body, "6;"), ";")
	if !found {
		return 0, 0, false
	}
	hi, wi := atoi(h), atoi(w)
	if hi < 1 || wi < 1 {
		return 0, 0, false
	}
	return wi, hi, true
}

// DA1Sixel reports whether a DA1 parameter list includes feature 4.
// body is the CSI parameter bytes, such as "?63;1;2;4;6". The service
// class (the first parameter) is not a feature bit, so "?64" is not Sixel.
func DA1Sixel(body string) bool {
	body = strings.TrimPrefix(body, "?")
	parts := strings.Split(body, ";")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts[1:] {
		if p == "4" {
			return true
		}
	}
	return false
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
