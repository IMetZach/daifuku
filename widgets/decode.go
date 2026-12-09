package widgets

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"time"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// Frame is one picture and how long the file asked to show it.
// Delay is zero for a still image. The widget does not sleep; the
// application reads Delay and calls Step when it wants the next frame.
type Frame struct {
	Image image.Image
	Delay time.Duration
}

// FrameSource yields decoded frames. Next returns io.EOF when the stream
// is finished. Daifuku does not decode video and does not link ffmpeg.
// A program that has an external decoder implements FrameSource.
type FrameSource interface {
	Next() (Frame, error)
}

// Decode reads one image. PNG, JPEG, and GIF use the standard library.
// WebP, BMP, and TIFF use golang.org/x/image, which is BSD. A GIF is
// returned as composited frames; every other format is one frame with a
// zero delay.
func Decode(r io.Reader) ([]Frame, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("widgets: empty image")
	}
	if isGIF(data) {
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("widgets: gif: %w", err)
		}
		frames := compositeGIF(g)
		if len(frames) == 0 {
			return nil, fmt.Errorf("widgets: gif has no frames")
		}
		return frames, nil
	}
	img, err := decodeStill(data)
	if err != nil {
		return nil, err
	}
	return []Frame{{Image: img}}, nil
}

func isGIF(data []byte) bool {
	return len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a")
}

func decodeStill(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err == nil {
		return img, nil
	}
	if img, err2 := webp.Decode(bytes.NewReader(data)); err2 == nil {
		return img, nil
	}
	if img, err2 := bmp.Decode(bytes.NewReader(data)); err2 == nil {
		return img, nil
	}
	if img, err2 := tiff.Decode(bytes.NewReader(data)); err2 == nil {
		return img, nil
	}
	return nil, fmt.Errorf("widgets: image: %w", err)
}

func compositeGIF(g *gif.GIF) []Frame {
	if g == nil || len(g.Image) == 0 {
		return nil
	}
	w, h := g.Config.Width, g.Config.Height
	if w < 1 {
		w = g.Image[0].Bounds().Dx()
	}
	if h < 1 {
		h = g.Image[0].Bounds().Dy()
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, w, h))
	out := make([]Frame, 0, len(g.Image))
	for i, fr := range g.Image {
		var disp byte
		if i < len(g.Disposal) {
			disp = g.Disposal[i]
		}
		var prev *image.NRGBA
		if disp == byte(gif.DisposalPrevious) {
			prev = copyNRGBA(canvas)
		}
		draw.Draw(canvas, fr.Bounds(), fr, fr.Bounds().Min, draw.Over)
		shot := copyNRGBA(canvas)
		delay := 0
		if i < len(g.Delay) {
			delay = g.Delay[i]
		}
		out = append(out, Frame{Image: shot, Delay: time.Duration(delay) * 10 * time.Millisecond})
		switch disp {
		case byte(gif.DisposalBackground):
			clearRect(canvas, fr.Bounds())
		case byte(gif.DisposalPrevious):
			if prev != nil {
				canvas = prev
			}
		}
	}
	return out
}

func copyNRGBA(src *image.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func clearRect(img *image.NRGBA, r image.Rectangle) {
	r = r.Intersect(img.Bounds())
	zero := color.NRGBA{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetNRGBA(x, y, zero)
		}
	}
}
