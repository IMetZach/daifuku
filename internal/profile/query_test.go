package profile

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseReplies(t *testing.T) {
	raw := "\x1bP>|WezTerm 20240203\x1b\\" +
		"\x1bP1+r524742=31\x1b\\" +
		"\x1b[>0;277;0c" +
		"\x1b[?64;1;2c" +
		"qz"
	r, rest := parseReplies([]byte(raw))
	if r.XTVersion != "WezTerm 20240203" || !r.RGB || r.DA2 != ">0;277;0" || !r.DA1 {
		t.Fatalf("%+v", r)
	}
	if string(rest) != "qz" {
		t.Fatalf("rest %q", rest)
	}
	p := ApplyReplies(unknownBase("dumb"), r)
	if p.Name != "wezterm" || p.Colors != ColorDirect {
		t.Fatalf("upgrade %+v", p)
	}
}

func TestMode2027UpgradesOnlyWhenSet(t *testing.T) {
	set := "\x1b[?2027$p\x1b[?2027;1$yqz"
	r, rest := parseReplies([]byte(set))
	if !r.GraphemeSet || string(rest) != "qz" {
		t.Fatalf("set reply %+v rest %q", r, rest)
	}
	x := ApplyReplies(xterm(), r)
	if !x.GraphemeClustering || x.Name != "xterm" {
		t.Fatalf("xterm after set %+v", x)
	}

	reset, _ := parseReplies([]byte("\x1b[?2027;2$y"))
	if reset.GraphemeSet {
		t.Fatal("reset should not set clustering")
	}
	w := ApplyReplies(wezterm(), reset)
	if !w.GraphemeClustering || w.Name != "wezterm" {
		t.Fatalf("wezterm reset downgraded %+v", w)
	}

	unknown, _ := parseReplies([]byte("\x1b[?2027;0$y"))
	if unknown.GraphemeSet {
		t.Fatal("unrecognized mode should not set clustering")
	}
	perm, _ := parseReplies([]byte("\x1b[?2027;3$y"))
	if !perm.GraphemeSet {
		t.Fatal("permanently set should enable clustering")
	}
	other, _ := parseReplies([]byte("\x1b[?2026;1$y"))
	if other.GraphemeSet {
		t.Fatal("a different mode must not enable grapheme clustering")
	}

	// Identity upgrade takes the new profile's default and does not copy
	// xterm's clustering-off onto wezterm. A set reply can still enable
	// a row whose default is off.
	up := ApplyReplies(xterm(), Replies{XTVersion: "WezTerm 1"})
	if up.Name != "wezterm" || !up.GraphemeClustering {
		t.Fatalf("upgrade %+v", up)
	}
	kittyOn := ApplyReplies(xterm(), Replies{XTVersion: "kitty 0.32", GraphemeSet: true})
	if kittyOn.Name != "kitty" || !kittyOn.GraphemeClustering {
		t.Fatalf("kitty upgrade %+v", kittyOn)
	}

	// Screen and tmux are not queried. A reply does not change them.
	scr := ApplyReplies(screenBase(), Replies{GraphemeSet: true})
	if scr.GraphemeClustering || scr.BracketedPaste {
		t.Fatalf("screen %+v", scr)
	}
	tm := ApplyReplies(tmuxBase(), Replies{GraphemeSet: false})
	if !tm.GraphemeClustering {
		t.Fatal("tmux clustering was cleared")
	}
	if !strings.Contains(queryRequest, "\x1b[?2027$p") {
		t.Fatalf("query %q", queryRequest)
	}
}

func TestApplyRepliesDoesNotDowngradeMonochrome(t *testing.T) {
	p := xterm()
	p.Monochrome = true
	p.Colors = ColorNone
	got := ApplyReplies(p, Replies{XTVersion: "WezTerm 1", RGB: true})
	if got.Name != "wezterm" || got.Colors != ColorNone {
		t.Fatalf("%+v", got)
	}
}

func TestGraphicsReplies(t *testing.T) {
	raw := "\x1b_Gi=31;OK\x1b\\" +
		"\x1b_Gi=32,e=T,U=1;OK\x1b\\" +
		"\x1b[?63;1;2;4;6c" +
		"\x1b[?1;0;256S" +
		"\x1b[6;20;10t" +
		"q"
	r, rest := parseReplies([]byte(raw))
	if !r.Kitty || !r.KittyPlaceholders || !r.Sixel || r.SixelColors != 256 || r.CellW != 10 || r.CellH != 20 {
		t.Fatalf("%+v", r)
	}
	if string(rest) != "q" {
		t.Fatalf("rest %q", rest)
	}
	// Service class 64 is not feature 4, and a query echo is not OK.
	plain, _ := parseReplies([]byte("\x1b[?64;1;2c\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\"))
	if plain.Sixel || plain.Kitty {
		t.Fatalf("false positive %+v", plain)
	}
	// A Kitty OK wins, including on an xterm row that also reported Sixel.
	if got := ApplyGraphics(xterm(), r); got.Graphics != GraphicsKitty || got.CellPxW != 10 {
		t.Fatalf("kitty wins %+v", got)
	}
	sixelOnly := Replies{Sixel: true, SixelColors: 256, CellW: 10, CellH: 20}
	x := ApplyGraphics(xterm(), sixelOnly)
	if x.Graphics != GraphicsSixel || x.SixelColors != 256 || x.CellPxW != 10 || x.CellPxH != 20 {
		t.Fatalf("xterm graphics %+v", x)
	}
	// Kitty wins over a profile that already named Sixel, and over iTerm2.
	k := ApplyGraphics(foot(), Replies{Kitty: true, Sixel: true})
	if k.Graphics != GraphicsKitty || k.Placeholders {
		t.Fatalf("foot upgraded %+v", k)
	}
	// iTerm2 keeps OSC 1337 when the only positive reply is Sixel.
	it := ApplyGraphics(iterm2(), Replies{Sixel: true})
	if it.Graphics != GraphicsITerm2 {
		t.Fatalf("iterm %+v", it)
	}
	tm := ApplyGraphics(tmuxBase(), Replies{Kitty: true})
	if tm.Graphics != GraphicsKitty || !tm.Passthrough || !tm.Placeholders {
		t.Fatalf("tmux %+v", tm)
	}
	forced := ForceGraphics(kitty(), GraphicsNone)
	if forced.Graphics != GraphicsNone {
		t.Fatal("force off")
	}
	screenKitty := ForceGraphics(screenBase(), GraphicsKitty)
	if screenKitty.Graphics != GraphicsKitty || screenKitty.Passthrough || screenKitty.Placeholders {
		t.Fatalf("screen override %+v", screenKitty)
	}
}

func TestProbeBudgetDoesNotHang(t *testing.T) {
	// PollRead on a pipe with no data returns when the timeout elapses.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	start := time.Now()
	_, _, err = Probe(int(pr.Fd()), func(b []byte) error { return nil }, 40*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("probe blocked for %s", time.Since(start))
	}
}
