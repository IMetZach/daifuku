package widgets

import (
	"math"
	"testing"

	"github.com/IMetZach/daifuku"
)

func countRune(p *daifuku.Plane, r rune) int {
	w, h := p.Size()
	n := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			c, ok := p.Cell(x, y)
			if !ok {
				break
			}
			if c.Rune == r {
				n++
			}
			step := c.Width
			if step < 1 {
				step = 1
			}
			x += step
		}
	}
	return n
}

func TestProgbarFillAndKeys(t *testing.T) {
	scr, p, out := openWidgets(t, 10, 1, false)
	bar, err := NewProgbar(p, ProgbarOptions{Step: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if countRune(p, '█') != 0 {
		t.Fatal("empty bar drew blocks")
	}
	bar.Set(0.5)
	bar.Draw()
	flushContains(t, scr, out, "█")
	if countRune(p, '█') != 5 {
		t.Fatalf("half filled %d", countRune(p, '█'))
	}
	bar.Set(1)
	bar.Draw()
	if countRune(p, '█') != 10 {
		t.Fatalf("full %d", countRune(p, '█'))
	}
	bar.Offer(keyCode(daifuku.KeyHome))
	if bar.Progress() != 0 {
		t.Fatal("home")
	}
	bar.Offer(keyRune('+', 0))
	if math.Abs(bar.Progress()-0.1) > 1e-9 {
		t.Fatalf("plus %v", bar.Progress())
	}
	bar.Offer(keyCode(daifuku.KeyEnd))
	if bar.Progress() != 1 {
		t.Fatal("end")
	}
	bar.Set(2)
	if bar.Progress() != 1 {
		t.Fatal("clamp")
	}
	bar.Set(0.55)
	bar.Draw()
	if countRune(p, '▌') == 0 && countRune(p, '█') != 5 {
		t.Fatalf("partial missing, blocks %d", countRune(p, '█'))
	}
}

func TestProgbarRetrogradeAndVertical(t *testing.T) {
	_, p, _ := openWidgets(t, 8, 1, false)
	bar, err := NewProgbar(p, ProgbarOptions{Retrograde: true})
	if err != nil {
		t.Fatal(err)
	}
	bar.Set(0.5)
	bar.Draw()
	left, _ := p.Cell(0, 0)
	right, _ := p.Cell(7, 0)
	if left.Rune == '█' || right.Rune != '█' {
		t.Fatalf("retrograde left %q right %q", left.Text, right.Text)
	}
	_, tall, _ := openWidgets(t, 2, 8, false)
	vert, err := NewProgbar(tall, ProgbarOptions{Vertical: true})
	if err != nil {
		t.Fatal(err)
	}
	vert.Set(0.5)
	vert.Draw()
	top, _ := tall.Cell(0, 0)
	bottom, _ := tall.Cell(0, 7)
	if top.Rune == '█' || bottom.Rune != '█' {
		t.Fatalf("vertical top %q bottom %q", top.Text, bottom.Text)
	}
	back, err := NewProgbar(tall, ProgbarOptions{Vertical: true, Retrograde: true})
	if err != nil {
		t.Fatal(err)
	}
	back.Set(0.5)
	back.Draw()
	top, _ = tall.Cell(0, 0)
	bottom, _ = tall.Cell(0, 7)
	if top.Rune != '█' || bottom.Rune == '█' {
		t.Fatalf("retro vertical top %q bottom %q", top.Text, bottom.Text)
	}
}

func TestProgbarMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 11, 1, true)
	bar, err := NewProgbar(p, ProgbarOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !bar.Offer(mouseAt(10, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if bar.Progress() != 1 {
		t.Fatalf("click %v", bar.Progress())
	}
	if !bar.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MouseDrag)) {
		t.Fatal("drag")
	}
	if bar.Progress() != 0 {
		t.Fatalf("drag %v", bar.Progress())
	}
}

func TestProgbarIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 11, 1, false)
	bar, err := NewProgbar(p, ProgbarOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bar.Set(0.25)
	if bar.Offer(mouseAt(10, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if bar.Progress() != 0.25 {
		t.Fatal("progress changed")
	}
}

func TestProgbarNil(t *testing.T) {
	if _, err := NewProgbar(nil, ProgbarOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}
