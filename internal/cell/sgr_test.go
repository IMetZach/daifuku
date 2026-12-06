package cell

import (
	"io"
	"strings"
	"testing"
)

func TestSGRNeverUsesBoldOffAs21(t *testing.T) {
	bold := sgrStyle(Style{}.WithAttr(Bold))
	plain := sgrStyle(Style{})
	if bold != "\x1b[0;1m" || plain != "\x1b[0m" {
		t.Fatalf("bold %q plain %q", bold, plain)
	}
	if strings.Contains(bold, "21") || strings.Contains(plain, "21") || strings.Contains(plain, "37") || strings.Contains(plain, "40") {
		t.Fatal("reset used SGR 21 or ANSI white-on-black")
	}
	double := sgrFor(Style{}.WithUnderline(UnderlineDouble), defaultRender())
	if double != "\x1b[0;21m" {
		t.Fatalf("double underline %q", double)
	}
	curly := sgrFor(Style{}.WithUnderline(UnderlineCurly), defaultRender())
	if curly != "\x1b[0;4:3m" {
		t.Fatalf("curly %q", curly)
	}
	linux := defaultRender()
	linux.DoubleUnderline = false
	linux.UnderlineStyles = false
	if got := sgrFor(Style{}.WithUnderline(UnderlineDouble), linux); got != "\x1b[0;4m" {
		t.Fatalf("linux double %q", got)
	}
}

func TestDirectColorSyntax(t *testing.T) {
	st := Style{}.WithFG(RGB(1, 2, 3))
	r := defaultRender()
	if got := sgrFor(st, r); got != "\x1b[0;38;2;1;2;3m" {
		t.Fatalf("semi %q", got)
	}
	r.Direct = DirectColonEmpty
	if got := sgrFor(st, r); got != "\x1b[0;38:2::1:2:3m" {
		t.Fatalf("colon empty %q", got)
	}
	r.Direct = DirectColon
	if got := sgrFor(st, r); got != "\x1b[0;38:2:1:2:3m" {
		t.Fatalf("kitty %q", got)
	}
}

func TestColorDowngrade(t *testing.T) {
	st := Style{}.WithFG(RGB(255, 0, 0)).WithBG(Indexed(9))
	r := defaultRender()
	r.Colors = 256
	got := sgrFor(st, r)
	if strings.Contains(got, "38;2;") || strings.Contains(got, "38:2") {
		t.Fatalf("256-color profile emitted truecolor: %q", got)
	}
	if !strings.Contains(got, "38;5;") {
		t.Fatalf("expected 256-color cube, got %q", got)
	}
	r.Colors = 16
	r.BrightBackground = false
	got = sgrFor(Style{}.WithBG(Indexed(9)), r)
	if strings.Contains(got, "101") {
		t.Fatalf("bright background was emitted: %q", got)
	}
	r.Colors = 0
	got = sgrFor(Style{}.WithAttr(Bold).WithFG(RGB(1, 2, 3)), r)
	if got != "\x1b[0;1m" {
		t.Fatalf("monochrome %q", got)
	}
	r = defaultRender()
	r.Italics = false
	got = sgrFor(Style{}.WithAttr(Italic|Bold), r)
	if strings.Contains(got, ";3") {
		t.Fatalf("screen italics %q", got)
	}
	r.SimulateAttrs = true
	got = sgrFor(Style{}.WithAttr(Underline).WithFG(Indexed(RedIndex)), r)
	if strings.Contains(got, ";4") {
		t.Fatalf("linux underline+color %q", got)
	}
}

func TestNoBCEWritesSpaces(t *testing.T) {
	d := NewDisplay(4, 1)
	d.SetString(0, 0, "ab", Style{})
	if err := d.Flush(io.Discard); err != nil {
		t.Fatal(err)
	}
	d.Clear()
	d.SetRender(Render{BCE: false, Colors: 1 << 24, Italics: true, BrightBackground: true})
	got := flushString(t, d)
	if strings.Contains(got, "\x1b[K") {
		t.Fatalf("EL used without bce: %q", got)
	}
	if !strings.Contains(got, " ") {
		t.Fatalf("expected spaces, got %q", got)
	}
}

func TestSGRGolden(t *testing.T) {
	cases := []struct {
		name string
		st   Style
		want string
	}{
		{name: "default", st: Style{}, want: "\x1b[0m"},
		{name: "bold", st: Style{}.WithAttr(Bold), want: "\x1b[0;1m"},
		{name: "dim italic underline", st: Style{}.WithAttr(Dim | Italic | Underline), want: "\x1b[0;2;3;4m"},
		{name: "blink reverse strike", st: Style{}.WithAttr(Blink | Reverse | Strike), want: "\x1b[0;5;7;9m"},
		{name: "fg red", st: Style{}.WithFG(Indexed(RedIndex)), want: "\x1b[0;31m"},
		{name: "fg bright red", st: Style{}.WithFG(Indexed(9)), want: "\x1b[0;91m"},
		{name: "fg 256", st: Style{}.WithFG(Indexed(200)), want: "\x1b[0;38;5;200m"},
		{name: "fg rgb", st: Style{}.WithFG(RGB(1, 2, 3)), want: "\x1b[0;38;2;1;2;3m"},
		{name: "bg blue", st: Style{}.WithBG(Indexed(4)), want: "\x1b[0;44m"},
		{name: "bg bright blue", st: Style{}.WithBG(Indexed(12)), want: "\x1b[0;104m"},
		{name: "bg 256", st: Style{}.WithBG(Indexed(17)), want: "\x1b[0;48;5;17m"},
		{name: "bg rgb", st: Style{}.WithBG(RGB(9, 8, 7)), want: "\x1b[0;48;2;9;8;7m"},
		{name: "bold red on blue", st: Style{Attr: Bold, FG: Indexed(1), BG: Indexed(4)}, want: "\x1b[0;1;31;44m"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sgrStyle(tc.st); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

// RedIndex avoids importing the public constant. Index 1 is ANSI red.
const RedIndex = 1
