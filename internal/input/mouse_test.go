package input

import "testing"

func TestSGRMouse(t *testing.T) {
	cases := []struct {
		in   string
		act  MouseAction
		btn  MouseButton
		x, y int
		mod  Mod
	}{
		{in: "\x1b[<0;2;3M", act: MousePress, btn: ButtonLeft, x: 1, y: 2},
		{in: "\x1b[<0;2;3m", act: MouseRelease, btn: ButtonLeft, x: 1, y: 2},
		{in: "\x1b[<32;5;6M", act: MouseDrag, btn: ButtonLeft, x: 4, y: 5},
		{in: "\x1b[<35;1;1M", act: MouseMove, btn: ButtonNone, x: 0, y: 0},
		{in: "\x1b[<64;8;9M", act: MouseWheel, btn: ButtonWheelUp, x: 7, y: 8},
		{in: "\x1b[<65;1;1M", act: MouseWheel, btn: ButtonWheelDown, x: 0, y: 0},
		{in: "\x1b[<16;4;4M", act: MousePress, btn: ButtonLeft, x: 3, y: 3, mod: ModCtrl},
	}
	for _, tc := range cases {
		rs := NewParser().PushReports([]byte(tc.in))
		if len(rs) != 1 || rs[0].Kind != ReportMouse {
			t.Fatalf("%q -> %#v", tc.in, rs)
		}
		m := rs[0].Mouse
		if m.Action != tc.act || m.Button != tc.btn || m.X != tc.x || m.Y != tc.y || m.Mod != tc.mod {
			t.Fatalf("%q got %+v", tc.in, m)
		}
	}
}

func TestBracketedPasteAndFocus(t *testing.T) {
	p := NewParser()
	rs := p.PushReports([]byte("\x1b[200~hello\x1b[201~"))
	if len(rs) != 1 || rs[0].Kind != ReportPaste || rs[0].Text != "hello" {
		t.Fatalf("paste %#v", rs)
	}
	rs = p.PushReports([]byte("\x1b[I\x1b[O"))
	if len(rs) != 2 || !rs[0].Focused || rs[1].Focused || rs[0].Kind != ReportFocus {
		t.Fatalf("focus %#v", rs)
	}
}

func TestPasteSplitAcrossReads(t *testing.T) {
	p := NewParser()
	if rs := p.PushReports([]byte("\x1b[200~hel")); len(rs) != 0 || !p.inPaste {
		t.Fatalf("partial %#v paste %v", rs, p.inPaste)
	}
	rs := p.PushReports([]byte("lo\x1b[201~q"))
	if len(rs) != 2 || rs[0].Text != "hello" || rs[1].Key.Rune != 'q' {
		t.Fatalf("%#v", rs)
	}
}

func TestLegacyMouseNotEnabled(t *testing.T) {
	// A private CSI that is not SGR 1006 is still dropped, not a key.
	rs := NewParser().PushReports([]byte("\x1b[Mabc"))
	if len(rs) != 3 {
		t.Fatalf("legacy prefix should leave the payload as keys, got %#v", rs)
	}
}
