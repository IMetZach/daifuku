package daifuku

import "github.com/IMetZach/daifuku/internal/width"

// StringWidth returns the number of terminal columns s occupies.
//
// The count uses the same grapheme clusters as SetString: Unicode 15.0.0
// via the width package, ambiguous East Asian width 1, and emoji, ZWJ, and
// variation selectors kept on one cell. It is not C wcwidth.
func StringWidth(s string) int {
	return width.String(s)
}
