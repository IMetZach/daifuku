package cell

import "testing"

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
