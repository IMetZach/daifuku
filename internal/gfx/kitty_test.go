package gfx

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestKittyTransmitGolden(t *testing.T) {
	rgba := []byte{0xFF, 0x00, 0x00, 0xFF}
	got, err := KittyTransmit(7, 1, 1, rgba, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1b_Ga=t,f=32,s=1,v=1,i=7,q=2,m=0;/wAA/w==\x1b\\"
	if string(got) != want {
		t.Fatalf("transmit\n got %q\nwant %q", got, want)
	}
}

func TestKittyPlaceDeleteZGolden(t *testing.T) {
	place := string(KittyPlace(7, 1, 4, 2, -1, 2))
	if place != "\x1b_Ga=p,i=7,p=1,q=2,C=1,c=4,r=2,z=-1\x1b\\" {
		t.Fatalf("place %q", place)
	}
	del := string(KittyDelete(7, true, 2))
	if del != "\x1b_Ga=d,d=I,i=7,q=2\x1b\\" {
		t.Fatalf("delete %q", del)
	}
	all := string(KittyDeleteAll(true, 2))
	if all != "\x1b_Ga=d,d=A,q=2\x1b\\" {
		t.Fatalf("delete all %q", all)
	}
	z := string(KittyDeleteZ(3, true, 2))
	if z != "\x1b_Ga=d,d=Z,z=3,q=2\x1b\\" {
		t.Fatalf("delete z %q", z)
	}
	virt := string(KittyVirtual(7, 4, 2, 2))
	if virt != "\x1b_Ga=p,U=1,i=7,q=2,c=4,r=2\x1b\\" {
		t.Fatalf("virtual %q", virt)
	}
}

func TestKittyChunksRoundTrip(t *testing.T) {
	const w, h = 32, 32
	rgba := bytes.Repeat([]byte{1, 2, 3, 4}, w*h)
	got, err := KittyTransmit(1, w, h, rgba, 2)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if !strings.Contains(s, "m=1;") || !strings.Contains(s, "\x1b_Gm=0;") {
		t.Fatalf("expected two chunks, got %d bytes", len(got))
	}
	if !strings.HasPrefix(s, "\x1b_Ga=t,f=32,s=32,v=32,i=1,q=2,m=1;") {
		t.Fatalf("first control %q", s[:80])
	}
	var payload []byte
	rest := s
	for len(rest) > 0 {
		i := strings.Index(rest, ";")
		end := strings.Index(rest, "\x1b\\")
		if i < 0 || end < 0 || i > end {
			t.Fatalf("chunk framing %q", rest[:40])
		}
		payload = append(payload, rest[i+1:end]...)
		rest = rest[end+2:]
	}
	raw, err := base64.StdEncoding.DecodeString(string(payload))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, rgba) {
		t.Fatalf("round trip %d vs %d", len(raw), len(rgba))
	}
	// Every chunk but the last is the protocol maximum, a multiple of 4.
	firstEnd := strings.Index(s, "\x1b\\")
	firstPayload := s[strings.Index(s, ";")+1 : firstEnd]
	if len(firstPayload) != KittyChunk {
		t.Fatalf("first chunk %d", len(firstPayload))
	}
}

func TestKittyPlaceholderSpec(t *testing.T) {
	// The protocol's 2x2 example for id 42: U+0305 is 0 and U+030D is 1.
	// Truecolor id 42 is RGB 0,0,42 (B is the low byte).
	type cell struct {
		col, row int
		want     string
	}
	cells := []cell{
		{0, 0, "\U0010EEEE\u0305\u0305"},
		{1, 0, "\U0010EEEE\u0305\u030D"},
		{0, 1, "\U0010EEEE\u030D\u0305"},
		{1, 1, "\U0010EEEE\u030D\u030D"},
	}
	for _, c := range cells {
		got, r, g, b, ok := Placeholder(42, c.col, c.row)
		if !ok || got != c.want || r != 0 || g != 0 || b != 42 {
			t.Fatalf("(%d,%d) %q color %d,%d,%d ok %v", c.col, c.row, got, r, g, b, ok)
		}
	}
	// High byte 2 uses the third diacritic. 2<<24|42.
	got, _, _, b, ok := Placeholder((2<<24)|42, 0, 0)
	if !ok || b != 42 || !strings.HasSuffix(got, "\u0305\u0305\u030E") {
		t.Fatalf("high byte %q ok %v", got, ok)
	}
	if _, _, _, _, ok := Placeholder(1, len(diacritics), 0); ok {
		t.Fatal("column past the diacritic table should fail")
	}
}

func TestKittyQueryBytes(t *testing.T) {
	if string(KittyQuery()) != "\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\" {
		t.Fatalf("query %q", KittyQuery())
	}
	if string(KittyPlaceholderQuery()) != "\x1b_Ga=q,i=32,e=T,U=1\x1b\\" {
		t.Fatalf("feature %q", KittyPlaceholderQuery())
	}
}

func TestKittyRejectsBadBuffer(t *testing.T) {
	if _, err := KittyTransmit(1, 1, 1, []byte{1, 2, 3}, 2); err == nil {
		t.Fatal("expected a size error")
	}
}
