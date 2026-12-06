// Package width reports how many terminal columns a string occupies.
//
// The tables are Unicode 15.0.0 via github.com/rivo/uniseg (UAX #29 grapheme
// clusters, East Asian Width, and emoji presentation). That library is pure
// Go. There is no standard terminal width, and uniseg deliberately differs
// from C wcwidth; docs/compat/quirks.md Q-UTF-8-2 records that emulators
// disagree with each other too. A measured per-terminal table is future
// probe work, not a guess layered on top of this one.
//
// Ambiguous East Asian width is 1. A later profile can set it to 2 where a
// terminal is known to use ambiguous-wide (xterm cjkWidth). Callers already
// advance by the returned width.
package width

import (
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// UnicodeVersion is the Unicode revision the grapheme and width tables follow.
const UnicodeVersion = "15.0.0"

// Grapheme is one user-perceived character and the columns it occupies.
// Width is 0 for controls and for marks that do not form their own cluster
// with a base (they are part of the previous cluster instead). A width of
// 2 or more is a wide cluster; the cell grid stores the extra columns as
// continuation cells.
type Grapheme struct {
	Text  string
	Width int
}

// String returns the total column width of s.
func String(s string) int {
	return uniseg.StringWidth(s)
}

// Rune returns the column width of a single code point. Combining marks,
// variation selectors, and other zero-width scalars return 0. This is not
// the width of a multi-code-point grapheme; use Graphemes for that.
func Rune(r rune) int {
	if r == utf8.RuneError {
		return 0
	}
	return uniseg.StringWidth(string(r))
}

// Graphemes splits s into grapheme clusters. The state is carried across
// clusters so a joiner or regional indicator stays attached to its sequence.
func Graphemes(s string) []Grapheme {
	if s == "" {
		return nil
	}
	var out []Grapheme
	state := -1
	rest := s
	for len(rest) > 0 {
		var cluster string
		var w int
		cluster, rest, w, state = uniseg.FirstGraphemeClusterInString(rest, state)
		if cluster == "" {
			break
		}
		out = append(out, Grapheme{Text: cluster, Width: w})
	}
	return out
}
