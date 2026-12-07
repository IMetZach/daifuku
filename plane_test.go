package daifuku

import (
	"strings"
	"testing"
)

func TestPlaneCoversRootCell(t *testing.T) {
	s, out, _ := openTest(t, 8, 2)
	s.SetString(0, 0, "abcd", Style{})
	p := s.NewPlane(1, 0, 2, 1)
	if p == nil || p.Passthrough() != true {
		t.Fatal("new plane")
	}
	p.SetCell(0, 0, 'X', Style{})
	p.SetCell(1, 0, 'Y', Style{})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if body != "aXYd" {
		t.Fatalf("diff %q", body)
	}
	s.Clear()
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if strings.TrimPrefix(out.String(), enterSeq) == "aXYd" {
		t.Fatal("clear did not change the root")
	}
}

func TestUnderlineRoundTrip(t *testing.T) {
	s, out, _ := openTest(t, 4, 1)
	s.SetCell(0, 0, 'A', Style{}.WithUnderline(UnderlineDouble))
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if !strings.Contains(body, "\x1b[0;21mA") {
		t.Fatalf("double underline dropped: %q", body)
	}
}

func TestCursorParksOnce(t *testing.T) {
	s, out, _ := openTest(t, 6, 3)
	s.SetCursor(2, 1)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if !strings.Contains(body, "\x1b[2;3H") || !strings.Contains(body, "\x1b[?25h") {
		t.Fatalf("cursor %q", body)
	}
	n := out.Len()
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if out.Len() != n {
		t.Fatalf("second flush moved the cursor again: %q", out.String()[n:])
	}
	s.HideCursor()
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "\x1b[?25l") {
		t.Fatalf("hide %q", out.String())
	}
}

func TestInfoHeadlessMouseOff(t *testing.T) {
	s, _, _ := openTest(t, 4, 2)
	info := s.Info()
	if info.Name != "headless" || info.MouseEnabled || info.Colors != ColorDirect {
		t.Fatalf("%+v", info)
	}
	if StringWidth("あ") != 2 || StringWidth("a") != 1 {
		t.Fatalf("width あ=%d a=%d", StringWidth("あ"), StringWidth("a"))
	}
}

func TestSubplaneClipOnScreen(t *testing.T) {
	s, out, _ := openTest(t, 6, 2)
	parent := s.NewPlane(1, 0, 2, 1)
	parent.SetBase(Style{}.WithBG(Indexed(Blue)))
	child := parent.NewPlane(1, 0, 3, 1)
	child.SetString(0, 0, "XYZ", Style{})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if strings.Contains(body, "XYZ") {
		t.Fatalf("child escaped the parent: %q", body)
	}
	if !strings.Contains(body, "XY") && !strings.Contains(body, "X") {
		t.Fatalf("clipped child missing: %q", body)
	}
}
