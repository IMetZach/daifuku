package profile

import (
	"strings"
	"testing"
)

func TestIdentityOrder(t *testing.T) {
	cases := []struct {
		name string
		env  Environ
		over string
		want string
		cols int
	}{
		{name: "explicit beats tmux", over: "kitty", env: Environ{"TMUX": "1", "TERM": "screen"}, want: "kitty", cols: ColorDirect},
		{name: "env profile", env: Environ{"DAIFUKU_PROFILE": "foot", "TERM": "xterm-256color"}, want: "foot", cols: ColorDirect},
		{name: "no color keeps name", env: Environ{"NO_COLOR": "1", "TERM": "xterm-kitty"}, want: "kitty", cols: ColorNone},
		{name: "tmux beats kitty term", env: Environ{"TMUX": "1", "TERM": "xterm-kitty"}, want: "tmux", cols: Color8},
		{name: "tmux pane", env: Environ{"TMUX_PANE": "%1", "TERM": "tmux-256color"}, want: "tmux", cols: Color256},
		{name: "screen sty", env: Environ{"STY": "123.pts", "TERM": "xterm-256color"}, want: "screen", cols: Color256},
		{name: "apple term program", env: Environ{"TERM_PROGRAM": "Apple_Terminal", "TERM": "xterm-256color"}, want: "apple-terminal", cols: Color256},
		{name: "wezterm program", env: Environ{"TERM_PROGRAM": "WezTerm", "TERM": "xterm-256color"}, want: "wezterm", cols: ColorDirect},
		{name: "wt session", env: Environ{"WT_SESSION": "abc", "TERM": "xterm-256color"}, want: "windows-terminal", cols: ColorDirect},
		{name: "kitty term", env: Environ{"TERM": "xterm-kitty"}, want: "kitty", cols: ColorDirect},
		{name: "xterm 256 is not direct", env: Environ{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, want: "xterm", cols: Color256},
		{name: "xterm direct", env: Environ{"TERM": "xterm-direct"}, want: "xterm-direct", cols: ColorDirect},
		{name: "unknown colorterm", env: Environ{"TERM": "dumb", "COLORTERM": "truecolor"}, want: "unknown", cols: ColorDirect},
		{name: "unknown 256", env: Environ{"TERM": "rxvt-256color"}, want: "unknown", cols: Color256},
		{name: "linux", env: Environ{"TERM": "linux"}, want: "linux", cols: Color16},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Detect(tc.env, tc.over)
			if p.Name != tc.want || p.Colors != tc.cols {
				t.Fatalf("got %s colors=%d, want %s colors=%d", p.Name, p.Colors, tc.want, tc.cols)
			}
		})
	}
}

func TestNO_COLORIgnoresEmptyUnset(t *testing.T) {
	p := Detect(Environ{"TERM": "xterm-kitty"}, "")
	if p.Monochrome || p.Colors != ColorDirect {
		t.Fatalf("%+v", p)
	}
	p = Detect(Environ{"TERM": "xterm-kitty", "NO_COLOR": ""}, "")
	if !p.Monochrome || p.Colors != ColorNone {
		t.Fatalf("empty NO_COLOR should count: %+v", p)
	}
}

func TestSequencesAvoidSGR10AndLegacyMouse(t *testing.T) {
	for _, name := range []string{"kitty", "xterm", "linux", "screen", "tmux", "alacritty", "headless", "unknown"} {
		p, ok := Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		for _, seq := range []string{p.Enter(), p.Exit()} {
			if strings.Contains(seq, "\x1b[0;10m") || strings.Contains(seq, "\x0f") || strings.Contains(seq, "\x1b(B") {
				t.Fatalf("%s reset leaked ACS bytes: %q", name, seq)
			}
			for _, bad := range []string{"?9h", "?1001h", "?1005h", "?1015h", "?47h", "?1047h"} {
				if strings.Contains(seq, bad) {
					t.Fatalf("%s enabled %s: %q", name, bad, seq)
				}
			}
		}
	}
}

func TestEnterExitGolden(t *testing.T) {
	h := Headless()
	if h.Enter() != "\x1b[?1049h\x1b[?25l\x1b[0m\x1b[2J\x1b[H" {
		t.Fatalf("headless enter %q", h.Enter())
	}
	if h.Exit() != "\x1b[0m\x1b[?25h\x1b[?1049l" {
		t.Fatalf("headless exit %q", h.Exit())
	}
	linux, _ := Lookup("linux")
	if linux.AltScreen || strings.Contains(linux.Enter(), "1049") || strings.Contains(linux.Enter(), "1006") {
		t.Fatalf("linux enter %q", linux.Enter())
	}
	k := kitty()
	if !k.SGRMouse || k.Mouse != MouseNone {
		t.Fatalf("kitty should support SGR mouse and leave it off: %+v", k)
	}
	if !strings.Contains(k.Enter(), "\x1b[?1049h") || strings.Contains(k.Enter(), "1006") || strings.Contains(k.Exit(), "1006") {
		t.Fatalf("kitty enter/exit should not enable mouse: %q %q", k.Enter(), k.Exit())
	}
	if !strings.Contains(k.Enter(), "\x1b[?2004h") {
		t.Fatalf("kitty enter %q", k.Enter())
	}
	k.Mouse = MouseSGR
	if !strings.Contains(k.Enter(), "\x1b[?1002h\x1b[?1006h") || !strings.Contains(k.Exit(), "\x1b[?1006l") {
		t.Fatalf("enabled kitty mouse %q %q", k.Enter(), k.Exit())
	}
	if got := k.WrapSync("Hi"); got != "\x1b[?2026hHi\x1b[?2026l" {
		t.Fatalf("sync %q", got)
	}
	if got := xterm().WrapSync("Hi"); got != "Hi" {
		t.Fatalf("xterm should not sync: %q", got)
	}
}

func TestMouseOffOnEveryProfile(t *testing.T) {
	for _, name := range []string{
		"kitty", "alacritty", "wezterm", "iterm2", "vte", "konsole", "foot",
		"xterm", "xterm-direct", "windows-terminal", "conhost", "tmux", "screen", "linux",
		"apple-terminal", "mintty", "unknown", "headless",
	} {
		p, ok := Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		if p.Mouse != MouseNone || p.Motion {
			t.Fatalf("%s enables mouse by default: %+v", name, p)
		}
		if strings.Contains(p.Enter(), "1006") || strings.Contains(p.Enter(), "1002") || strings.Contains(p.Enter(), "1003") {
			t.Fatalf("%s enter enables tracking: %q", name, p.Enter())
		}
	}
}

func TestWindowsConsoleIdentity(t *testing.T) {
	wt := detectOn(Environ{"WT_SESSION": "1", "TERM": "xterm-256color"}, "windows")
	if wt.Name != "windows-terminal" || wt.Direct != DirectColonEmpty || wt.BCE || wt.Focus || !wt.SyncOutput {
		t.Fatalf("windows terminal %+v", wt)
	}
	ch := detectOn(Environ{"TERM": "xterm-256color"}, "windows")
	if ch.Name != "conhost" || ch.Direct != DirectColonEmpty || ch.BCE || ch.SyncOutput || !ch.QueriesOK {
		t.Fatalf("conhost %+v", ch)
	}
	if detectOn(Environ{"TERM": "xterm-256color"}, "linux").Name != "xterm" {
		t.Fatal("linux should keep the xterm row")
	}
	if detectOn(Environ{"TERM": "xterm-kitty"}, "windows").Name != "kitty" {
		t.Fatal("specific TERM still wins on windows")
	}
	if detectOn(Environ{"TERM_PROGRAM": "mintty", "TERM": "xterm"}, "windows").Name != "mintty" {
		t.Fatal("mintty")
	}
	if detectOn(Environ{}, "windows").Name != "conhost" {
		t.Fatal("bare windows env")
	}
}

func TestConPTYDA1DoesNotRename(t *testing.T) {
	for _, name := range []string{"windows-terminal", "conhost"} {
		p, ok := Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		next := ApplyReplies(p, Replies{DA1: true, XTVersion: "WezTerm 20240203"})
		if next.Name != name {
			t.Fatalf("%s renamed to %s", name, next.Name)
		}
	}
}

func TestKittyHasNoBCE(t *testing.T) {
	if kitty().BCE {
		t.Fatal("kitty bce")
	}
	if !xterm().BCE {
		t.Fatal("xterm bce")
	}
	if linuxConsole().BrightBackground {
		t.Fatal("linux bright background")
	}
}
