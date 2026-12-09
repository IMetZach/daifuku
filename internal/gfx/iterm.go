package gfx

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// EncodeITerm encodes an iTerm2 inline image (OSC 1337). png is the file
// bytes (typically a PNG). cols and rows are the cell rectangle. preserve
// keeps the image's aspect ratio inside that rectangle; otherwise the
// terminal stretches it. WezTerm accepts the same sequence.
//
// The terminator is BEL. size is the file length so a terminal can show
// progress; name is omitted.
func EncodeITerm(png []byte, cols, rows int, preserve bool) []byte {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	aspect := "0"
	if preserve {
		aspect = "1"
	}
	var b strings.Builder
	b.WriteString("\x1b]1337;File=inline=1")
	b.WriteString(";size=")
	b.WriteString(strconv.Itoa(len(png)))
	b.WriteString(";width=")
	b.WriteString(strconv.Itoa(cols))
	b.WriteString(";height=")
	b.WriteString(strconv.Itoa(rows))
	b.WriteString(";preserveAspectRatio=")
	b.WriteString(aspect)
	b.WriteByte(':')
	b.WriteString(base64.StdEncoding.EncodeToString(png))
	b.WriteByte(0x07)
	return []byte(b.String())
}
