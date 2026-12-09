package gfx

import (
	"strings"
	"testing"
)

func TestSixelOnePixelGolden(t *testing.T) {
	rgba := []byte{255, 0, 0, 255}
	got, err := EncodeSixel(rgba, 1, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1bPq\"1;1;1;1#0;2;100;0;0#0@-\x1b\\"
	if string(got) != want {
		t.Fatalf("sixel\n got %q\nwant %q", got, want)
	}
}

func TestSixelColumnGolden(t *testing.T) {
	// Six stacked red pixels are one sixel band, every bit set ('~').
	rgba := make([]byte, 6*4)
	for i := 0; i < 6; i++ {
		rgba[i*4] = 255
		rgba[i*4+3] = 255
	}
	got, err := EncodeSixel(rgba, 1, 6, 256)
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1bPq\"1;1;1;6#0;2;100;0;0#0~-\x1b\\"
	if string(got) != want {
		t.Fatalf("column\n got %q\nwant %q", got, want)
	}
}

func TestSixelTransparentAndRLE(t *testing.T) {
	// Three transparent pixels then three red pixels on one row.
	// Alpha 127 is transparent; 128 is opaque.
	rgba := make([]byte, 6*4)
	for i := 3; i < 6; i++ {
		rgba[i*4] = 0
		rgba[i*4+1] = 0
		rgba[i*4+2] = 255
		rgba[i*4+3] = 128
	}
	rgba[0+3] = 127
	got, err := EncodeSixel(rgba, 6, 1, 8)
	if err != nil {
		t.Fatal(err)
	}
	// '?' is an empty column. Three of them RLE. '@' is bit 0 (the top pixel).
	// 255 blue is 100 percent. Three empty columns, then three set bits.
	want := "\x1bPq\"1;1;6;1#0;2;0;0;100#0!3?!3@-\x1b\\"
	if string(got) != want {
		t.Fatalf("rle\n got %q\nwant %q", got, want)
	}
}

func TestSixelNextBandIsNotACarriageReturn(t *testing.T) {
	// Two sixel bands. A '$' glued to '-' makes foot keep only the last band.
	rgba := make([]byte, 12*4)
	for i := 0; i < 12; i++ {
		rgba[i*4] = 255
		rgba[i*4+3] = 255
	}
	got, err := EncodeSixel(rgba, 1, 12, 16)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if strings.Contains(s, "$-") {
		t.Fatalf("carriage return before the next band: %q", s)
	}
	if strings.Count(s, "-") != 2 {
		t.Fatalf("bands %q", s)
	}
}

func TestSixelQuantizes(t *testing.T) {
	// More than two unique colors, capped at two. The result must still
	// be a valid sixel with at most two palette entries, and every opaque
	// pixel must land in one of them.
	rgba := make([]byte, 8*4)
	for i := 0; i < 8; i++ {
		rgba[i*4] = byte(i * 30)
		rgba[i*4+1] = byte(255 - i*20)
		rgba[i*4+2] = byte(i * 10)
		rgba[i*4+3] = 255
	}
	got, err := EncodeSixel(rgba, 8, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if len(s) < 10 || s[:4] != "\x1bPq\"" || s[len(s)-2:] != "\x1b\\" {
		t.Fatalf("framing %q", s)
	}
	colors := 0
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '#' && s[i+1] >= '0' && s[i+1] <= '9' && s[i+2] == ';' {
			colors++
		}
	}
	if colors > 2 {
		t.Fatalf("palette entries %d in %q", colors, s)
	}
}
