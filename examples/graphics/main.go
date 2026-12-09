// Command graphics draws a picture with whatever pixel protocol the
// terminal has, or with a text blitter when it has none.
//
//	go run ./examples/graphics
//	go run ./examples/graphics photo.png
//	go run ./examples/graphics clip.mp4
//
// A still image is decoded in-process (PNG, JPEG, GIF, WebP, BMP, TIFF).
// A video is decoded only when an ffmpeg binary is on PATH. That program
// is not linked and not required; without it the example plays a generated
// animation instead. q quits. n or space steps a frame. The widget does
// not time the frames; this loop sleeps the GIF delay, or one frame time
// reported by the stream.
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"time"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func main() {
	scr, err := daifuku.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()
	if err := run(scr, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "graphics: %v\n", err)
		os.Exit(1)
	}
}

func run(scr *daifuku.Screen, args []string) error {
	w, h := scr.Size()
	if h < 2 {
		h = 2
	}
	info := scr.Info()
	status := scr.NewPlane(0, 0, w, 1)
	body := scr.NewPlane(0, 1, w, h-1)
	vis, closer, note, err := openVisual(body, args)
	if err != nil {
		return err
	}
	defer func() {
		if closer != nil {
			closer()
		}
		if vis != nil {
			vis.Close()
		}
	}()

	draw := func() {
		cw, ch, known := scr.CellPixels()
		knownText := "fallback 8x16"
		if known {
			knownText = "from the terminal"
		}
		label := fmt.Sprintf("%s  %s  cell %dx%d %s  frame %d/%d  %s",
			info.Name, info.Graphics, cw, ch, knownText, vis.Frame()+1, vis.FrameCount(), note)
		status.Clear()
		status.SetString(0, 0, label, daifuku.Style{}.WithAttr(daifuku.Bold))
		vis.Draw()
	}
	draw()
	if err := scr.Flush(); err != nil {
		return err
	}
	for ev := range scr.Events() {
		switch e := ev.(type) {
		case daifuku.KeyEvent:
			if e.Key.IsCtrl('c') || e.Key.Rune == 'q' || e.Key.Rune == 'Q' {
				return nil
			}
			if e.Key.Rune == 'n' || e.Key.Rune == ' ' || e.Key.Code == daifuku.KeyRight {
				if vis.Step() {
					draw()
					_ = scr.Flush()
					if d := vis.Delay(); d > 0 && d < 2*time.Second {
						time.Sleep(d)
					}
				}
			}
		case daifuku.SignalEvent:
			return nil
		case daifuku.ResizeEvent:
			closer()
			vis.Close()
			status.Close()
			body.Close()
			status = scr.NewPlane(0, 0, e.Width, 1)
			bodyH := e.Height - 1
			if bodyH < 1 {
				bodyH = 1
			}
			body = scr.NewPlane(0, 1, e.Width, bodyH)
			vis, closer, note, err = openVisual(body, args)
			if err != nil {
				return err
			}
			draw()
			_ = scr.Flush()
		}
	}
	return nil
}

func openVisual(plane *daifuku.Plane, args []string) (*widgets.Visual, func(), string, error) {
	noop := func() {}
	if len(args) == 0 {
		vis, err := widgets.NewVisualFrames(plane, generated(), widgets.VisualOptions{
			Scale: widgets.ScaleFit,
		})
		return vis, noop, "generated", err
	}
	f, err := os.Open(args[0])
	if err != nil {
		return nil, noop, "", err
	}
	frames, decErr := widgets.Decode(f)
	f.Close()
	if decErr == nil {
		vis, err := widgets.NewVisualFrames(plane, frames, widgets.VisualOptions{Scale: widgets.ScaleFit})
		return vis, noop, "decoded", err
	}
	w, h := plane.Size()
	cw, ch, _ := plane.Screen().CellPixels()
	src, err := newFFmpeg(args[0], w*cw, h*ch)
	if err != nil {
		vis, gerr := widgets.NewVisualFrames(plane, generated(), widgets.VisualOptions{Scale: widgets.ScaleFit})
		if gerr != nil {
			return nil, noop, "", gerr
		}
		return vis, noop, "no ffmpeg; generated", nil
	}
	vis, err := widgets.NewVisualStream(plane, src, widgets.VisualOptions{Scale: widgets.ScaleStretch})
	if err != nil {
		src.Close()
		return nil, noop, "", err
	}
	return vis, src.Close, "ffmpeg", nil
}

func generated() []widgets.Frame {
	const n = 8
	frames := make([]widgets.Frame, n)
	for i := 0; i < n; i++ {
		img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
		for y := 0; y < 32; y++ {
			for x := 0; x < 64; x++ {
				img.SetNRGBA(x, y, color.NRGBA{
					R: uint8(x * 4),
					G: uint8(y * 8),
					B: uint8(i * 30),
					A: 255,
				})
			}
		}
		for y := 4; y < 28; y++ {
			x := 4 + i*6
			if x < 64 {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			}
		}
		frames[i] = widgets.Frame{Image: img, Delay: 80 * time.Millisecond}
	}
	return frames
}
