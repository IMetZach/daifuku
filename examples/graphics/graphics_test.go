package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestGraphicsExampleOffscreen(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	var out bytes.Buffer
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&out),
		daifuku.WithSize(20, 8),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	w, h := scr.Size()
	body := scr.NewPlane(0, 1, w, h-1)
	vis, closer, note, err := openVisual(body, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closer()
	defer vis.Close()
	if note != "generated" {
		t.Fatalf("note %s", note)
	}
	vis.Draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b_G") {
		t.Fatal("kitty profile did not place the generated frame")
	}
	if !vis.Step() {
		t.Fatal("generated animation should step")
	}
}

func TestOptionalFFmpegFrame(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not on PATH")
	}
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	dir := t.TempDir()
	path := dir + "/one.png"
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	src, err := newFFmpeg(path, 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	frame, err := src.Next()
	if err != nil {
		t.Fatal(err)
	}
	if frame.Image == nil || frame.Image.Bounds().Dx() != 4 || frame.Image.Bounds().Dy() != 4 {
		t.Fatalf("frame bounds %v", frame.Image)
	}
	c := frame.Image.At(0, 0)
	r, _, _, _ := c.RGBA()
	if r == 0 {
		t.Fatal("ffmpeg frame lost the red pixel")
	}
}
