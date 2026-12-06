package width

import "testing"

func TestControlsAreZero(t *testing.T) {
	for _, r := range []rune{0, '\n', '\t', '\x1b', 0x7f} {
		if got := Rune(r); got != 0 {
			t.Fatalf("rune %q width %d, want 0", r, got)
		}
	}
}

func TestPhase1PrintableIsOneColumn(t *testing.T) {
	// Phase 1 deliberately does not measure Unicode width. These cases
	// lock that temporary behavior so the Unicode phase has to update
	// the test when it lands real widths:
	//   'A'  -> 1
	//   'あ' -> 2 (East Asian Wide)
	//   '😀' -> 2 (emoji)
	//   combining acute -> 0
	for _, r := range []rune{'A', 'あ', '😀', '\u0301'} {
		if got := Rune(r); got != 1 {
			t.Fatalf("rune %q width %d, want 1 in phase 1", r, got)
		}
	}
}
