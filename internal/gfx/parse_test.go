package gfx

import (
	"bytes"
	"testing"
)

func TestParseKittyReplies(t *testing.T) {
	ok := ParseKittyAPC("i=31;OK")
	if !ok.OK || ok.ID != 31 || ok.Placeholders {
		t.Fatalf("basic %+v", ok)
	}
	feat := ParseKittyAPC("i=32,e=T,U=1;OK")
	if !feat.OK || !feat.Placeholders || feat.ID != 32 {
		t.Fatalf("feature %+v", feat)
	}
	// Keys may arrive in any order. U=1 without OK is not a capability.
	swapped := ParseKittyAPC("U=1,i=32,e=T;OK")
	if !swapped.OK || !swapped.Placeholders {
		t.Fatalf("order %+v", swapped)
	}
	echo := ParseKittyAPC("i=31,s=1,v=1,a=q,t=d,f=24;AAAA")
	if echo.OK {
		t.Fatal("query echo is not support")
	}
	bad := ParseKittyAPC("i=31;EINVAL:unknown")
	if bad.OK {
		t.Fatal("error should not count as support")
	}
}

func TestParseXTSMAndCellAndDA1(t *testing.T) {
	colors := ParseXTSM("?1;0;256")
	if !colors.Sixel || colors.Colors != 256 {
		t.Fatalf("colors %+v", colors)
	}
	geom := ParseXTSM("?1;0;800;600")
	if !geom.Sixel || geom.Width != 800 || geom.Height != 600 {
		t.Fatalf("geom %+v", geom)
	}
	alt := ParseXTSM("?2;0;640;480")
	if !alt.Sixel || alt.Width != 640 || alt.Height != 480 {
		t.Fatalf("alt geom %+v", alt)
	}
	if ParseXTSM("?1;1;256").Sixel {
		t.Fatal("a non-report Ps must not count")
	}
	w, h, ok := ParseCellSize("6;20;10")
	if !ok || w != 10 || h != 20 {
		t.Fatalf("cell %d %d %v", w, h, ok)
	}
	if _, _, ok := ParseCellSize("4;20;10"); ok {
		t.Fatal("window-size report is not a cell size")
	}
	if !DA1Sixel("?63;1;2;4;6") {
		t.Fatal("vt340 feature 4")
	}
	if DA1Sixel("?64;1;2;6;9;15;22") {
		t.Fatal("service class 64 is not feature 4")
	}
	if DA1Sixel("?4") {
		t.Fatal("a service class of 4 has no feature list")
	}
}

func TestTmuxPassthroughRoundTrip(t *testing.T) {
	seq := KittyQuery()
	wrapped := WrapTmux(seq)
	want := "\x1bPtmux;\x1b\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\x1b\\\x1b\\"
	if string(wrapped) != want {
		t.Fatalf("wrap %q", wrapped)
	}
	if !bytes.Equal(UnwrapTmux(wrapped), seq) {
		t.Fatal("unwrap")
	}
	blob := append(append([]byte{}, KittyQuery()...), KittyPlaceholderQuery()...)
	back := UnwrapTmux(WrapTmuxSequences(blob))
	if !bytes.Equal(back, blob) {
		t.Fatalf("sequences %q", back)
	}
	// An ordinary DCS is not a passthrough wrapper.
	plain := []byte("\x1bP>|kitty\x1b\\")
	if !bytes.Equal(UnwrapTmux(plain), plain) {
		t.Fatal("xtversion was unwrapped")
	}
}

func TestQueryContainsProtocols(t *testing.T) {
	q := string(Query())
	for _, part := range []string{
		string(KittyQuery()),
		string(KittyPlaceholderQuery()),
		"\x1b[?1;1;0S",
		"\x1b[?1;2;0S",
		"\x1b[16t",
	} {
		if !bytes.Contains([]byte(q), []byte(part)) {
			t.Fatalf("query missing %q", part)
		}
	}
}
