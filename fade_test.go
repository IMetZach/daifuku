package daifuku

import "testing"

func TestDefaultPaletteAndBlend(t *testing.T) {
	pal := DefaultPalette()
	if pal[0] != RGB(0, 0, 0) || pal[15] != RGB(255, 255, 255) {
		t.Fatalf("ansi ends %+v %+v", pal[0], pal[15])
	}
	if pal[16] != RGB(0, 0, 0) || pal[231] != RGB(255, 255, 255) {
		t.Fatalf("cube ends %+v %+v", pal[16], pal[231])
	}
	if pal[232] != RGB(8, 8, 8) || pal[255] != RGB(238, 238, 238) {
		t.Fatalf("gray %+v %+v", pal[232], pal[255])
	}
	a, b := RGB(0, 0, 0), RGB(100, 50, 0)
	if Blend(a, b, 0) != a || Blend(a, b, 1) != b {
		t.Fatal("blend ends")
	}
	mid := Blend(a, b, 0.5)
	if mid != RGB(50, 25, 0) {
		t.Fatalf("mid %+v", mid)
	}
	idx := Blend(Indexed(1), Indexed(15), 1)
	if idx != pal[15] && idx != Indexed(15) {
		// t=1 returns b unchanged
		if idx != Indexed(15) {
			t.Fatalf("indexed end %+v", idx)
		}
	}
}

func TestPlaneFadeSnapshotRestore(t *testing.T) {
	s, _, _ := openTest(t, 4, 1)
	p := s.NewPlane(0, 0, 4, 1)
	p.SetBase(Style{}.WithFG(RGB(200, 100, 50)).WithBG(RGB(10, 20, 30)))
	p.SetString(0, 0, "Hi", Style{}.WithFG(RGB(200, 0, 0)).WithBG(RGB(0, 0, 200)))
	snap := p.Snapshot()
	p.FadeOut(1)
	c, ok := p.Cell(0, 0)
	if !ok || c.Style.FG != RGB(0, 0, 0) || c.Style.BG != RGB(0, 0, 0) {
		t.Fatalf("fadeout %+v", c)
	}
	if c.Text != "H" {
		t.Fatalf("glyph lost %q", c.Text)
	}
	p.Restore(snap)
	c, _ = p.Cell(0, 0)
	if c.Style.FG != RGB(200, 0, 0) || c.Text != "H" {
		t.Fatalf("restore %+v", c)
	}
	p.FadeIn(0)
	c, _ = p.Cell(0, 0)
	if c.Style.FG != RGB(0, 0, 0) {
		t.Fatalf("fadein 0 %+v", c)
	}
	p.FadeIn(1)
	c, _ = p.Cell(0, 0)
	if c.Style.FG != RGB(200, 0, 0) {
		t.Fatalf("fadein 1 %+v", c)
	}
	p.Fade(0.5)
	c, _ = p.Cell(0, 0)
	if c.Style.FG != RGB(100, 0, 0) {
		t.Fatalf("half fade %+v", c.Style.FG)
	}
	p.Resize(2, 1)
	p.Restore(snap)
	w, h := p.Size()
	if w != 4 || h != 1 {
		t.Fatalf("restore size %dx%d", w, h)
	}
	c, _ = p.Cell(1, 0)
	if c.Text != "i" {
		t.Fatalf("restore after resize %+v", c)
	}
}

func TestFadeIndexedUsesPalette(t *testing.T) {
	s, _, _ := openTest(t, 2, 1)
	p := s.NewPlane(0, 0, 2, 1)
	p.SetCell(0, 0, 'A', Style{}.WithFG(Indexed(15)))
	p.Fade(1)
	c, _ := p.Cell(0, 0)
	if c.Style.FG != RGB(0, 0, 0) {
		t.Fatalf("indexed fade %+v", c.Style.FG)
	}
}
