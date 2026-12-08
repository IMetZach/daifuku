package daifuku

import (
	"github.com/IMetZach/daifuku/internal/profile"
	"github.com/IMetZach/daifuku/internal/width"
)

// StringWidth returns the number of terminal columns s occupies when
// grapheme clustering is on.
//
// The count is Unicode 15.0.0 grapheme clusters, ambiguous East Asian
// width 1, with emoji, ZWJ, and variation selectors kept on one cell.
// It is not C wcwidth. SetString on a Screen uses Screen.StringWidth,
// which follows that screen's profile and may count each code point
// instead.
func StringWidth(s string) int {
	return width.String(s)
}

// Columns returns the column width of s for one clustering mode. True
// matches StringWidth. False sums each code point, so a ZWJ family that
// StringWidth calls 2 columns is 6.
func Columns(s string, graphemeClustering bool) int {
	return width.Measure(s, graphemeClustering)
}

// DetectClustering reports whether Open would measure grapheme clusters
// for this environment. environ is an os.Environ-style list. override is
// the DAIFUKU_PROFILE / WithProfile name, or empty. reply is the bytes a
// mode-2027 query returned, including silence. A set or permanently-set
// DECRPM turns clustering on. Silence, reset, and a profile that is not
// queried leave the profile default. WithGraphemeClustering is applied
// only by Open and is not consulted here.
func DetectClustering(environ []string, override string, reply []byte) bool {
	p := profile.Detect(profile.EnvironOf(environ), override)
	if p.QueriesOK {
		p = profile.Resolve(p, reply)
	}
	return p.GraphemeClustering
}

// StringWidth returns how many columns text occupies on this screen.
// It follows the profile, a mode-2027 reply, and WithGraphemeClustering.
// A nil Screen reports the clustered width.
func (s *Screen) StringWidth(text string) int {
	if s == nil {
		return width.String(text)
	}
	s.mu.Lock()
	on := s.prof.GraphemeClustering
	s.mu.Unlock()
	return width.Measure(text, on)
}
