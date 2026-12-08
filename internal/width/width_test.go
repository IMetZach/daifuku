package width

import (
	"strings"
	"testing"
	"testing/quick"
	"unicode/utf8"
)

func TestControlsAndMarksAreZero(t *testing.T) {
	for _, r := range []rune{0, '\n', '\t', '\x1b', 0x7f, '\u0301', '\uFE0F', '\u200D', '\u00AD'} {
		if got := Rune(r); got != 0 {
			t.Fatalf("rune %U width %d, want 0", r, got)
		}
	}
}

func TestKnownWidths(t *testing.T) {
	cases := []struct {
		s    string
		n    int
		cols int
	}{
		{s: "A", n: 1, cols: 1},
		{s: "hello", n: 5, cols: 5},
		{s: "あ", n: 1, cols: 2},
		{s: "日本語", n: 3, cols: 6},
		{s: "😀", n: 1, cols: 2},
		{s: "e\u0301", n: 1, cols: 1}, // e + combining acute
		{s: "❤", n: 1, cols: 1},       // text presentation by default
		{s: "❤️", n: 1, cols: 2},      // VS16 forces emoji width
		{s: "👨‍👩‍👧", n: 1, cols: 2},   // ZWJ family
		{s: "🏳️‍🌈", n: 1, cols: 2},    // regional indicators + ZWJ + VS16
		{s: "aあb", n: 3, cols: 4},
		{s: "\u2E3A", n: 1, cols: 3}, // two-em dash
	}
	for _, tc := range cases {
		gs := Graphemes(tc.s)
		if len(gs) != tc.n {
			t.Fatalf("%q clusters %d (%#v), want %d", tc.s, len(gs), gs, tc.n)
		}
		if got := String(tc.s); got != tc.cols {
			t.Fatalf("%q width %d, want %d", tc.s, got, tc.cols)
		}
	}
}

func TestCodePointWidthSplitsZWJFamily(t *testing.T) {
	const family = "👨‍👩‍👧"
	if got := Measure(family, true); got != 2 {
		t.Fatalf("clustered family width %d, want 2", got)
	}
	if got := Measure(family, false); got != 6 {
		t.Fatalf("code-point family width %d, want 6", got)
	}
	segs := Segments(family, false)
	if len(segs) != 3 {
		t.Fatalf("code-point segments %d (%#v), want 3", len(segs), segs)
	}
	sum := 0
	joined := ""
	for _, g := range segs {
		sum += g.Width
		joined += g.Text
	}
	if sum != 6 || joined != family {
		t.Fatalf("sum %d joined %q", sum, joined)
	}
	if got := Measure("e\u0301", false); got != 1 {
		t.Fatalf("combining code-point width %d, want 1", got)
	}
	if got := Measure("❤️", false); got != 1 {
		t.Fatalf("VS16 code-point width %d, want 1", got)
	}
	if got := Measure("❤️", true); got != 2 {
		t.Fatalf("VS16 clustered width %d, want 2", got)
	}
}

func TestWidthSumsMatchStringWidth(t *testing.T) {
	f := func(s string) bool {
		if !utf8.ValidString(s) {
			return true
		}
		sum := 0
		for _, g := range Graphemes(s) {
			if g.Text == "" || g.Width < 0 || g.Width > 4 {
				return false
			}
			sum += g.Width
		}
		return sum == String(s)
	}
	cfg := &quick.Config{MaxCount: 400}
	if err := quick.Check(f, cfg); err != nil {
		t.Fatal(err)
	}
}

func TestCombiningDoesNotWidenBase(t *testing.T) {
	f := func(base rune) bool {
		if base < 0x20 || base == 0x7f || !utf8.ValidRune(base) {
			return true
		}
		// Skip scalars that are themselves extenders or controls.
		if Rune(base) == 0 {
			return true
		}
		plain := String(string(base))
		with := String(string(base) + "\u0301")
		gs := Graphemes(string(base) + "\u0301")
		if len(gs) != 1 {
			// Some bases refuse the combining mark. That is still one or
			// more clusters whose widths sum to the string width.
			return String(string(base)+"\u0301") == sumWidths(gs)
		}
		return with == plain && gs[0].Width == plain
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 300}); err != nil {
		t.Fatal(err)
	}
}

func sumWidths(gs []Grapheme) int {
	n := 0
	for _, g := range gs {
		n += g.Width
	}
	return n
}

func TestPropertySampleIncludesWideAndEmoji(t *testing.T) {
	var b strings.Builder
	b.WriteString("aあ😀e\u0301")
	if String(b.String()) != 1+2+2+1 {
		t.Fatalf("sample width %d", String(b.String()))
	}
}
