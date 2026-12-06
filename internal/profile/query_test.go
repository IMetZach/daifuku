package profile

import (
	"os"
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

func TestApplyRepliesDoesNotDowngradeMonochrome(t *testing.T) {
	p := xterm()
	p.Monochrome = true
	p.Colors = ColorNone
	got := ApplyReplies(p, Replies{XTVersion: "WezTerm 1", RGB: true})
	if got.Name != "wezterm" || got.Colors != ColorNone {
		t.Fatalf("%+v", got)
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
