package daifuku

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func openGraphics(t *testing.T, opts ...Option) (*Screen, *bytes.Buffer) {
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
	base := []Option{
		WithInput(pr),
		WithOutput(&out),
		WithSize(8, 4),
		WithoutTTY(),
	}
	s, err := Open(append(base, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, &out
}

func redPixel() Image {
	return Image{
		X: 1, Y: 1,
		Columns: 1, Rows: 1,
		PixW: 1, PixH: 1,
		Pixels: []byte{255, 0, 0, 255},
	}
}

func TestPutImageRequiresProtocol(t *testing.T) {
	s, _ := openGraphics(t)
	if s.Info().Graphics != GraphicsNone {
		t.Fatalf("headless graphics %s", s.Info().Graphics)
	}
	_, err := s.Root().PutImage(redPixel())
	if !errors.Is(err, ErrNoGraphics) {
		t.Fatalf("err %v", err)
	}
	_, err = s.Root().PutImage(Image{PixW: 1, PixH: 1, Pixels: []byte{1}})
	if !errors.Is(err, ErrNoGraphics) {
		t.Fatalf("bad buffer should still be no-protocol, got %v", err)
	}
}

func TestPutImageKittyGolden(t *testing.T) {
	s, out := openGraphics(t, WithProfile("kitty"))
	if s.Info().Graphics != GraphicsKitty || s.Info().GraphicsPassthrough || s.Info().GraphicsPlaceholders {
		t.Fatalf("info %+v", s.Info())
	}
	id, err := s.Root().PutImage(redPixel())
	if err != nil || id == 0 {
		t.Fatal(err, id)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1b_Ga=t,f=32,s=1,v=1,i=1,q=2,m=0;/wAA/w==\x1b\\") {
		t.Fatalf("transmit missing in %q", got)
	}
	if !strings.Contains(got, "\x1b_Ga=p,i=1,p=1,q=2,C=1,c=1,r=1,z=0\x1b\\") {
		t.Fatalf("place missing in %q", got)
	}
	// Replacing the same id with the same pixels is not transmitted again.
	// A zero id would allocate a second picture.
	out.Reset()
	img := redPixel()
	img.ID = id
	if _, err := s.Root().PutImage(img); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1b_G") {
		t.Fatalf("stable image was retransmitted: %q", out.String())
	}
	s.Root().DeleteImage(id)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b_Ga=d,d=I,i=1,q=2\x1b\\") {
		t.Fatalf("delete missing in %q", out.String())
	}
}

func TestPutImageSixelAndITerm(t *testing.T) {
	s, out := openGraphics(t, WithGraphics(GraphicsSixel))
	if s.Info().Graphics != GraphicsSixel {
		t.Fatalf("graphics %s", s.Info().Graphics)
	}
	if _, err := s.Root().PutImage(redPixel()); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1bPq\"1;1;1;1#0;2;100;0;0#0@$-\x1b\\") {
		t.Fatalf("sixel missing in %q", out.String())
	}

	s2, out2 := openGraphics(t, WithGraphics(GraphicsITerm2))
	if _, err := s2.Root().PutImage(redPixel()); err != nil {
		t.Fatal(err)
	}
	if err := s2.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out2.String(), "\x1b]1337;File=inline=1;") || !strings.Contains(out2.String(), "width=1;height=1;preserveAspectRatio=0:") {
		t.Fatalf("iterm missing in %q", out2.String())
	}
}

func TestTmuxPlaceholdersPassthrough(t *testing.T) {
	s, out := openGraphics(t, WithProfile("tmux"), WithGraphics(GraphicsKitty))
	info := s.Info()
	if info.Graphics != GraphicsKitty || !info.GraphicsPassthrough || !info.GraphicsPlaceholders {
		t.Fatalf("info %+v", info)
	}
	// tmux is an 8-color row. The placeholder id must still be truecolor.
	if _, err := s.Root().PutImage(redPixel()); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1bPtmux;") {
		t.Fatalf("passthrough missing in %q", got)
	}
	if !strings.Contains(got, "a=p,U=1,i=1,q=2,c=1,r=1") {
		t.Fatalf("virtual placement missing in %q", got)
	}
	if !strings.Contains(got, "\U0010EEEE") {
		t.Fatalf("placeholder missing in %q", got)
	}
	if !strings.Contains(got, "38:2::0:0:1") {
		t.Fatalf("id color was quantized: %q", got)
	}
}

func TestGraphicsOverrideBeatsProfile(t *testing.T) {
	s, _ := openGraphics(t, WithProfile("kitty"), WithGraphics(GraphicsNone))
	if s.Info().Graphics != GraphicsNone {
		t.Fatalf("override lost: %s", s.Info().Graphics)
	}
	foot, _ := openGraphics(t, WithProfile("foot"))
	if foot.Info().Graphics != GraphicsSixel {
		t.Fatalf("foot %s", foot.Info().Graphics)
	}
	iterm, _ := openGraphics(t, WithProfile("iterm2"))
	if iterm.Info().Graphics != GraphicsITerm2 {
		t.Fatalf("iterm %s", iterm.Info().Graphics)
	}
	screen, out := openGraphics(t, WithProfile("screen"), WithGraphics(GraphicsKitty))
	if screen.Info().GraphicsPassthrough || screen.Info().GraphicsPlaceholders {
		t.Fatalf("screen should not wrap: %+v", screen.Info())
	}
	if _, err := screen.Root().PutImage(redPixel()); err != nil {
		t.Fatal(err)
	}
	if err := screen.Flush(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1bPtmux;") {
		t.Fatal("screen output was wrapped for tmux")
	}
}

func TestPutImageRejectsBadBuffer(t *testing.T) {
	s, _ := openGraphics(t, WithGraphics(GraphicsKitty))
	_, err := s.Root().PutImage(Image{PixW: 1, PixH: 1, Pixels: []byte{1, 2, 3}})
	if !errors.Is(err, ErrBadImage) {
		t.Fatalf("err %v", err)
	}
}

func TestCloseDeletesKittyImage(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	var out bytes.Buffer
	s, err := Open(WithInput(pr), WithOutput(&out), WithSize(4, 2), WithoutTTY(), WithGraphics(GraphicsKitty))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Root().PutImage(redPixel()); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b_Ga=d,d=A,q=2\x1b\\") {
		t.Fatalf("cleanup missing in %q", out.String())
	}
}
