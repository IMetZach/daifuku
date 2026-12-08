package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func dotCount(r rune) int {
	if r < 0x2800 || r > 0x28FF {
		return 0
	}
	n := 0
	v := int(r - 0x2800)
	for v > 0 {
		n += v & 1
		v >>= 1
	}
	return n
}

func regionInk(p *daifuku.Plane, x0, x1, y0, y1 int) (blocks, dots int) {
	w, h := p.Size()
	if x1 > w {
		x1 = w
	}
	if y1 > h {
		y1 = h
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c, ok := p.Cell(x, y)
			if !ok || c.Width == 0 {
				continue
			}
			if c.Rune == '█' || c.Rune == '▀' || c.Rune == '▄' || c.Rune == '▌' || c.Rune == '▐' {
				blocks++
			}
			dots += dotCount(c.Rune)
			if c.Rune != ' ' && c.Rune != 0 {
				blocks += 0
			}
		}
	}
	return blocks, dots
}

func TestPlotBrailleBarsAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 10, 6, false)
	plot, err := NewPlot(p, PlotOptions{
		Title:      "load",
		FixedRange: true,
		Min:        0,
		Max:        10,
		Blitter:    BlitterBraille,
		Kind:       PlotBars,
	})
	if err != nil {
		t.Fatal(err)
	}
	plot.Add(0)
	plot.Add(10)
	plot.Draw()
	flushContains(t, scr, out, "load")
	if !strings.Contains(planeRow(p, 0), "load") {
		t.Fatalf("title %q", planeRow(p, 0))
	}
	_, left := regionInk(p, 0, 5, 1, 6)
	_, right := regionInk(p, 5, 10, 1, 6)
	if right <= left || right == 0 {
		t.Fatalf("braille ink left %d right %d", left, right)
	}
	if got := plot.Samples(); len(got) != 2 || got[1] != 10 {
		t.Fatalf("samples %v", got)
	}
	if !plot.Set(0, 10) || plot.Samples()[0] != 10 {
		t.Fatal("set")
	}
}

func TestPlotIntMatchesFloat(t *testing.T) {
	_, a, _ := openWidgets(t, 8, 5, false)
	_, b, _ := openWidgets(t, 8, 5, false)
	opts := PlotOptions{FixedRange: true, Min: 0, Max: 8, Blitter: BlitterQuad, Kind: PlotLine}
	fp, err := NewPlot(a, opts)
	if err != nil {
		t.Fatal(err)
	}
	ip, err := NewIntPlot(b, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []int64{0, 2, 4, 8, 3} {
		fp.Add(float64(v))
		ip.Add(v)
	}
	fp.Draw()
	ip.Draw()
	if planeText(a) != planeText(b) {
		t.Fatalf("float\n%s\nint\n%s", planeText(a), planeText(b))
	}
	if got := ip.Samples(); len(got) != 5 || got[4] != 3 {
		t.Fatalf("ints %v", got)
	}
}

func TestPlotBlittersHaveInk(t *testing.T) {
	for _, b := range []Blitter{BlitterEighth, BlitterHalf, BlitterQuad, BlitterBraille} {
		_, p, _ := openWidgets(t, 8, 5, false)
		plot, err := NewPlot(p, PlotOptions{FixedRange: true, Min: 0, Max: 10, Blitter: b})
		if err != nil {
			t.Fatal(err)
		}
		plot.Add(6)
		plot.Draw()
		ink := false
		w, h := p.Size()
		for y := 0; y < h && !ink; y++ {
			for x := 0; x < w; x++ {
				c, _ := p.Cell(x, y)
				if c.Drawn && c.Rune != ' ' && c.Rune != 0 {
					ink = true
					break
				}
			}
		}
		if !ink {
			t.Fatalf("blitter %d drew only spaces\n%s", b, planeText(p))
		}
	}
}

func TestPlotLineIsThinnerThanBars(t *testing.T) {
	opts := PlotOptions{FixedRange: true, Min: 0, Max: 10, Blitter: BlitterBraille}
	_, barsPlane, _ := openWidgets(t, 12, 6, false)
	_, linePlane, _ := openWidgets(t, 12, 6, false)
	opts.Kind = PlotBars
	bars, err := NewPlot(barsPlane, opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.Kind = PlotLine
	line, err := NewPlot(linePlane, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []float64{1, 3, 8, 4, 9} {
		bars.Add(v)
		line.Add(v)
	}
	bars.Draw()
	line.Draw()
	_, barDots := regionInk(barsPlane, 0, 12, 0, 6)
	_, lineDots := regionInk(linePlane, 0, 12, 0, 6)
	if lineDots == 0 || lineDots >= barDots {
		t.Fatalf("line dots %d bars %d", lineDots, barDots)
	}
}

func TestPlotPanZoomAndMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 8, 4, true)
	plot, err := NewPlot(p, PlotOptions{
		FixedRange: true,
		Min:        0,
		Max:        4,
		Slots:      2,
		Blitter:    BlitterEighth,
	})
	if err != nil {
		t.Fatal(err)
	}
	plot.Add(0)
	plot.Add(0)
	plot.Add(4)
	plot.Add(4)
	plot.Draw()
	left, _ := regionInk(p, 0, 4, 0, 4)
	if left == 0 {
		t.Fatal("tail window should be full")
	}
	if !plot.Offer(keyCode(daifuku.KeyLeft)) {
		t.Fatal("pan")
	}
	plot.Draw()
	left, _ = regionInk(p, 0, 4, 0, 4)
	right, _ := regionInk(p, 4, 8, 0, 4)
	if left != 0 || right == 0 {
		t.Fatalf("panned left %d right %d\n%s", left, right, planeText(p))
	}
	if !plot.Offer(keyCode(daifuku.KeyUp)) || !plot.Offer(keyRune('0', 0)) {
		t.Fatal("zoom keys")
	}
	if !plot.Offer(mouseAt(1, 1, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	plot.Offer(keyCode(daifuku.KeyEnd))
	plot.Draw()
	if n, _ := regionInk(p, 0, 4, 0, 4); n == 0 {
		t.Fatal("end should follow the full tail")
	}
}

func TestPlotIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 8, 4, false)
	plot, err := NewPlot(p, PlotOptions{Blitter: BlitterBraille})
	if err != nil {
		t.Fatal(err)
	}
	plot.Add(1)
	plot.Draw()
	before := planeText(p)
	if plot.Offer(mouseAt(1, 1, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("mouse handled while tracking is off")
	}
	plot.Draw()
	if planeText(p) != before {
		t.Fatal("wheel changed the plot without mouse tracking")
	}
}

func TestPlotNil(t *testing.T) {
	if _, err := NewPlot(nil, PlotOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
	if _, err := NewIntPlot(nil, PlotOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}
