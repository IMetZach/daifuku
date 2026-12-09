package widgets

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
	"golang.org/x/image/bmp"
)

func openPlain(t *testing.T, w, h int, opts ...daifuku.Option) (*daifuku.Screen, *daifuku.Plane, *bytes.Buffer) {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	var out bytes.Buffer
	base := []daifuku.Option{
		daifuku.WithInput(pr),
		daifuku.WithOutput(&out),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithGraphics(daifuku.GraphicsNone),
	}
	scr, err := daifuku.Open(append(base, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	p := scr.NewPlane(0, 0, w, h)
	if p == nil {
		t.Fatal("nil plane")
	}
	return scr, p, &out
}

func TestSextantRuneHoles(t *testing.T) {
	if sextantRune(0) != ' ' || sextantRune(21) != '▌' || sextantRune(42) != '▐' || sextantRune(63) != '█' {
		t.Fatal("unified sextants")
	}
	if sextantRune(1) != '\U0001FB00' {
		t.Fatalf("first sextant %U", sextantRune(1))
	}
	// Mask 48 is the two lower sextants, past both holes.
	if sextantRune(48) != 0x1FB00+48-1-2 {
		t.Fatalf("lower %U", sextantRune(48))
	}
}

func TestPlotSextantAndPixelFallback(t *testing.T) {
	_, p, _ := openPlain(t, 1, 1)
	plot, err := NewPlot(p, PlotOptions{FixedRange: true, Min: 0, Max: 10, Blitter: BlitterSextant})
	if err != nil {
		t.Fatal(err)
	}
	plot.Add(10)
	plot.Draw()
	cell, ok := p.Cell(0, 0)
	if !ok || cell.Rune != '█' {
		t.Fatalf("full sextant %q", cell.Rune)
	}
	plot.Set(0, 0)
	plot.Draw()
	cell, _ = p.Cell(0, 0)
	if cell.Rune != sextantRune(48) {
		t.Fatalf("bottom sextants %U want %U", cell.Rune, sextantRune(48))
	}

	_, p2, _ := openPlain(t, 1, 1)
	pix, err := NewIntPlot(p2, PlotOptions{FixedRange: true, Min: 0, Max: 10, Blitter: BlitterPixel})
	if err != nil {
		t.Fatal(err)
	}
	pix.Add(10)
	pix.Draw()
	cell, _ = p2.Cell(0, 0)
	if cell.Rune != '█' {
		t.Fatalf("pixel fallback %q", cell.Rune)
	}
}

func TestPlotPixelProtocol(t *testing.T) {
	scr, p, out := openPlain(t, 4, 3, daifuku.WithGraphics(daifuku.GraphicsKitty))
	plot, err := NewPlot(p, PlotOptions{Blitter: BlitterPixel, Kind: PlotLine})
	if err != nil {
		t.Fatal(err)
	}
	plot.Add(1)
	plot.Add(3)
	plot.Draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b_Ga=t,") {
		t.Fatalf("pixel plot did not transmit: %q", out.String())
	}
	plot.Close()
}

func TestVisualHalfFallback(t *testing.T) {
	_, p, _ := openPlain(t, 1, 1)
	img := image.NewNRGBA(image.Rect(0, 0, 8, 16))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	for y := 8; y < 16; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
		}
	}
	vis, err := NewVisual(p, img, VisualOptions{Scale: ScaleNone})
	if err != nil {
		t.Fatal(err)
	}
	vis.Draw()
	cell, ok := p.Cell(0, 0)
	if !ok || cell.Rune != '▀' {
		t.Fatalf("half %q", cell.Rune)
	}
	if cell.Style.FG.R != 255 || cell.Style.BG.B != 255 {
		t.Fatalf("colors fg %v bg %v", cell.Style.FG, cell.Style.BG)
	}
}

func TestVisualKittyAndGIFSteps(t *testing.T) {
	scr, p, out := openPlain(t, 4, 3, daifuku.WithGraphics(daifuku.GraphicsKitty))
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{G: 255, A: 255})
	vis, err := NewVisual(p, img, VisualOptions{Scale: ScaleStretch})
	if err != nil {
		t.Fatal(err)
	}
	vis.Draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b_Ga=t,") {
		t.Fatalf("visual transmit missing: %q", out.String())
	}
	vis.Close()

	frames := []Frame{
		{Image: img},
		{Image: image.NewNRGBA(image.Rect(0, 0, 1, 1))},
	}
	list, err := NewVisualFrames(p, frames, VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !list.Step() || list.Frame() != 1 {
		t.Fatal("step")
	}
	if list.Step() {
		t.Fatal("loop 0 should stop")
	}
	list.opts.Loop = 1
	if !list.Step() || list.Frame() != 0 {
		t.Fatalf("wrap frame %d", list.Frame())
	}
}

func TestDecodePNGAndGIFAndBMP(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	frames, err := Decode(&buf)
	if err != nil || len(frames) != 1 || frames[0].Delay != 0 {
		t.Fatal(err, frames)
	}

	pal := color.Palette{color.RGBA{}, color.RGBA{R: 255, A: 255}}
	g := &gif.GIF{
		Image: []*image.Paletted{
			image.NewPaletted(image.Rect(0, 0, 2, 2), pal),
			image.NewPaletted(image.Rect(0, 0, 2, 2), pal),
		},
		Delay:    []int{5, 10},
		Disposal: []byte{gif.DisposalNone, gif.DisposalBackground},
		Config:   image.Config{Width: 2, Height: 2, ColorModel: pal},
	}
	g.Image[1].SetColorIndex(1, 1, 1)
	buf.Reset()
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	frames, err = Decode(&buf)
	if err != nil || len(frames) != 2 {
		t.Fatalf("gif %+v %v", frames, err)
	}
	// GIF delays are centiseconds. 5 is 50ms and 10 is 100ms.
	if frames[0].Delay.Milliseconds() != 50 || frames[1].Delay.Milliseconds() != 100 {
		t.Fatalf("delay %s %s", frames[0].Delay, frames[1].Delay)
	}

	buf.Reset()
	if err := bmp.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	frames, err = Decode(&buf)
	if err != nil || len(frames) != 1 {
		t.Fatal(err)
	}
	c := color.NRGBAModel.Convert(frames[0].Image.At(0, 0)).(color.NRGBA)
	if c.R != 10 || c.G != 20 || c.B != 30 {
		t.Fatalf("bmp color %+v", c)
	}
}

type memFrames struct {
	frames []Frame
	i      int
	fail   error
}

func (m *memFrames) Next() (Frame, error) {
	if m.fail != nil {
		return Frame{}, m.fail
	}
	if m.i >= len(m.frames) {
		return Frame{}, io.EOF
	}
	f := m.frames[m.i]
	m.i++
	return f, nil
}

func TestVisualStream(t *testing.T) {
	_, p, _ := openPlain(t, 2, 2)
	src := &memFrames{frames: []Frame{
		{Image: image.NewNRGBA(image.Rect(0, 0, 1, 1))},
		{Image: image.NewNRGBA(image.Rect(0, 0, 1, 1))},
	}}
	vis, err := NewVisualStream(p, src, VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vis.FrameCount() != 1 || !vis.Step() || vis.FrameCount() != 2 || vis.Frame() != 1 {
		t.Fatalf("stream count %d frame %d", vis.FrameCount(), vis.Frame())
	}
	if vis.Step() || vis.Err() != nil {
		t.Fatal("eof should stop cleanly")
	}
	vis.Draw()
}

func TestBrailleAndSextantFallback(t *testing.T) {
	_, p, _ := openPlain(t, 1, 1)
	img := image.NewNRGBA(image.Rect(0, 0, 8, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	vis, err := NewVisual(p, img, VisualOptions{Scale: ScaleNone, Blitter: BlitterBraille})
	if err != nil {
		t.Fatal(err)
	}
	vis.Draw()
	cell, _ := p.Cell(0, 0)
	if cell.Rune != 0x28FF {
		t.Fatalf("braille %U", cell.Rune)
	}
	vis, err = NewVisual(p, img, VisualOptions{Scale: ScaleNone, Blitter: BlitterSextant})
	if err != nil {
		t.Fatal(err)
	}
	vis.Draw()
	cell, _ = p.Cell(0, 0)
	if cell.Rune != '█' {
		t.Fatalf("sextant %q", cell.Rune)
	}
}

func TestQuadrantFallback(t *testing.T) {
	_, p, _ := openPlain(t, 1, 1)
	// One cell at the 8x16 fallback. Quadrant samples 2 by 2.
	img := image.NewNRGBA(image.Rect(0, 0, 8, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	vis, err := NewVisual(p, img, VisualOptions{Scale: ScaleNone, Blitter: BlitterQuad})
	if err != nil {
		t.Fatal(err)
	}
	vis.Draw()
	cell, _ := p.Cell(0, 0)
	if cell.Rune != '█' {
		t.Fatalf("quad %q", cell.Rune)
	}
}
