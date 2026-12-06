package cell

import (
	"strconv"
	"strings"
)

// sgrStyle returns a complete SGR sequence for st. It always starts with
// reset (0) so attributes cannot leak from the previous pen. The zero
// Style is "\x1b[0m".
func sgrStyle(st Style) string {
	parts := make([]string, 0, 8)
	parts = append(parts, "0")
	if st.Attr&Bold != 0 {
		parts = append(parts, "1")
	}
	if st.Attr&Dim != 0 {
		parts = append(parts, "2")
	}
	if st.Attr&Italic != 0 {
		parts = append(parts, "3")
	}
	if st.Attr&Underline != 0 {
		parts = append(parts, "4")
	}
	if st.Attr&Blink != 0 {
		parts = append(parts, "5")
	}
	if st.Attr&Reverse != 0 {
		parts = append(parts, "7")
	}
	if st.Attr&Strike != 0 {
		parts = append(parts, "9")
	}
	parts = appendColor(parts, st.FG, false)
	parts = appendColor(parts, st.BG, true)
	return "\x1b[" + strings.Join(parts, ";") + "m"
}

func appendColor(parts []string, c Color, bg bool) []string {
	switch c.Kind {
	case ColorDefault:
		return parts
	case ColorIndexed:
		if c.Index < 8 {
			base := 30
			if bg {
				base = 40
			}
			return append(parts, strconv.Itoa(base+int(c.Index)))
		}
		if c.Index < 16 {
			base := 90
			if bg {
				base = 100
			}
			return append(parts, strconv.Itoa(base+int(c.Index-8)))
		}
		cmd := "38"
		if bg {
			cmd = "48"
		}
		return append(parts, cmd, "5", strconv.Itoa(int(c.Index)))
	case ColorRGB:
		cmd := "38"
		if bg {
			cmd = "48"
		}
		return append(parts, cmd, "2",
			strconv.Itoa(int(c.R)),
			strconv.Itoa(int(c.G)),
			strconv.Itoa(int(c.B)))
	default:
		return parts
	}
}
