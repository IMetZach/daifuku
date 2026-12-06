// Package width reports how many terminal columns a rune occupies.
//
// Phase 1 treats every printable rune as one column. That is wrong for
// East Asian wide characters, emoji, combining marks, and ZWJ sequences,
// and it is intentionally temporary. The next Unicode phase should replace
// Rune with a real width function and lock it with property tests against
// Unicode EastAsianWidth, emoji presentation, and a grapheme-cluster
// segmentation table. Callers already advance the cursor by the returned
// width, so a correct implementation can land without an API change.
package width

// Rune returns the column width of r.
//
// Non-printing runes (C0 controls and DEL) return 0 and are not placed in
// a cell. Every other rune returns 1 in this phase, including wide and
// zero-width characters.
func Rune(r rune) int {
	if r < 0x20 || r == 0x7f {
		return 0
	}
	return 1
}
