package widgets

import (
	"testing"

	"github.com/IMetZach/daifuku"
)

func reelDraw(data any, p *daifuku.Plane, focused bool) {
	name, _ := data.(string)
	st := daifuku.Style{}
	if focused {
		st = st.WithAttr(daifuku.Bold)
	}
	p.SetString(0, 0, name, st)
}

func TestReelOrderFocusAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 24, 18, false)
	yellow := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow))
	blue := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Blue))
	r, err := NewReel(p, ReelOptions{
		Border:       true,
		TabletBorder: true,
		FocusStyle:   yellow,
		TabletStyle:  blue,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	a := r.Add(2, "Alpha", reelDraw)
	b := r.Add(2, "Beta", reelDraw)
	c := r.Add(2, "Gamma", reelDraw)
	if r.Focused() != a {
		t.Fatal("first tablet should take focus")
	}
	r.Draw()
	flushContains(t, scr, out, "Alpha")
	flushContains(t, scr, out, "Beta")
	corner, ok := p.Cell(1, 1)
	if !ok || corner.Rune != '┌' || corner.Style.FG != yellow.FG {
		t.Fatalf("focus border %+v", corner)
	}
	if r.Next() != b || r.Focused().Data() != "Beta" {
		t.Fatal("next")
	}
	r.Draw()
	flushContains(t, scr, out, "Beta")
	if n := countCorners(p, yellow.FG); n != 1 {
		t.Fatalf("focused corners %d", n)
	}
	if n := countCorners(p, blue.FG); n < 1 {
		t.Fatal("unfocused tablet lost its border")
	}
	if r.Prev() != a {
		t.Fatal("prev")
	}
	if r.Prev() != a {
		t.Fatal("prev should stop at the first tablet")
	}
	r.Offer(keyCode(daifuku.KeyEnd))
	if r.Focused() != c {
		t.Fatal("end")
	}
	r.Offer(keyCode(daifuku.KeyHome))
	if r.Focused() != a {
		t.Fatal("home")
	}
	r.Delete(a)
	if r.Focused() != b {
		t.Fatalf("delete focus %v", r.Focused())
	}
	if r.Offer(keyRune('x', 0)) {
		t.Fatal("letter consumed")
	}
}

func countCorners(p *daifuku.Plane, fg daifuku.Color) int {
	w, h := p.Size()
	n := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c, ok := p.Cell(x, y)
			if ok && c.Rune == '┌' && c.Style.FG == fg {
				n++
			}
		}
	}
	return n
}

func TestReelCircular(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 16, false)
	r, err := NewReel(p, ReelOptions{Circular: true, TabletBorder: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	a := r.Add(1, "A", reelDraw)
	r.Add(1, "B", reelDraw)
	c := r.Add(1, "C", reelDraw)
	r.Offer(keyCode(daifuku.KeyUp))
	if r.Focused() != c {
		t.Fatal("circular prev")
	}
	r.Offer(keyCode(daifuku.KeyDown))
	if r.Focused() != a {
		t.Fatal("circular next")
	}
	r.Draw()
	if _, ok := p.Cell(0, 0); !ok {
		t.Fatal("draw")
	}
}

func TestReelMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 24, 18, true)
	r, err := NewReel(p, ReelOptions{Border: true, TabletBorder: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Add(2, "Alpha", reelDraw)
	r.Add(2, "Beta", reelDraw)
	g := r.Add(2, "Gamma", reelDraw)
	r.Draw()
	// Reel border at 0, tablets at y 1, 5, and 9.
	if !r.Offer(mouseAt(3, 10, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if r.Focused() != g {
		t.Fatalf("click focus %v", r.Focused().Data())
	}
	if !r.Offer(mouseAt(3, 10, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if r.Focused().Data() != "Beta" {
		t.Fatalf("wheel %v", r.Focused().Data())
	}
}

func TestReelIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 24, 18, false)
	r, err := NewReel(p, ReelOptions{Border: true, TabletBorder: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	a := r.Add(2, "Alpha", reelDraw)
	r.Add(2, "Beta", reelDraw)
	r.Draw()
	if r.Offer(mouseAt(3, 10, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if r.Focused() != a {
		t.Fatal("focus changed")
	}
}

func TestReelNil(t *testing.T) {
	if _, err := NewReel(nil, ReelOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
	if (*Reel)(nil).Next() != nil || (*Reel)(nil).Offer(keyCode(daifuku.KeyDown)) {
		t.Fatal("nil reel")
	}
}
