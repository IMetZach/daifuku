package widgets

import (
	"errors"
	"fmt"
	"image"
	"io"
	"time"

	"github.com/IMetZach/daifuku"
)

// VisualOptions configures a Visual. The zero Blitter is drawn as half
// blocks: eighths encode a bar height, not a picture, so leaving Blitter
// at zero does not select them. BlitterPixel with no pixel protocol uses
// sextants.
type VisualOptions struct {
	Scale   ScaleMode
	Blitter Blitter
	// Loop is how many extra times a finite animation plays. Zero plays
	// once. Negative repeats forever. Step still advances one frame; the
	// widget does not sleep or start a timer.
	Loop int
	// Z is the Kitty stacking order. Negative draws under text.
	Z     int
	Style daifuku.Style
}

// Visual is a picture on a plane, the ncvisual role: a still image, a
// GIF the application steps, or a FrameSource. Video codecs are not
// included. When the screen has a pixel protocol the picture is placed
// with it. Otherwise Draw uses a text blitter.
type Visual struct {
	plane  *daifuku.Plane
	opts   VisualOptions
	frames []Frame
	src    FrameSource
	index  int
	played int
	image  daifuku.ImageID
	err    error
}

// NewVisual places one image.
func NewVisual(plane *daifuku.Plane, img image.Image, opts VisualOptions) (*Visual, error) {
	if img == nil {
		return nil, fmt.Errorf("widgets: nil image")
	}
	return NewVisualFrames(plane, []Frame{{Image: img}}, opts)
}

// NewVisualFrames places a list of frames. The first frame is current.
// An empty list is an error.
func NewVisualFrames(plane *daifuku.Plane, frames []Frame, opts VisualOptions) (*Visual, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if len(frames) == 0 || frames[0].Image == nil {
		return nil, fmt.Errorf("widgets: empty image")
	}
	return &Visual{plane: plane, opts: opts, frames: frames}, nil
}

// NewVisualStream reads the first frame from src and returns a Visual
// that pulls another frame on each Step. io.EOF from the first call is
// an empty-image error. Later EOFs make Step return false.
func NewVisualStream(plane *daifuku.Plane, src FrameSource, opts VisualOptions) (*Visual, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if src == nil {
		return nil, fmt.Errorf("widgets: nil frame source")
	}
	f, err := src.Next()
	if err != nil {
		return nil, err
	}
	if f.Image == nil {
		return nil, fmt.Errorf("widgets: nil image")
	}
	return &Visual{plane: plane, opts: opts, frames: []Frame{f}, src: src}, nil
}

// DecodeVisual reads an image and places it. It is Decode plus NewVisual
// or NewVisualFrames.
func DecodeVisual(plane *daifuku.Plane, r io.Reader, opts VisualOptions) (*Visual, error) {
	frames, err := Decode(r)
	if err != nil {
		return nil, err
	}
	return NewVisualFrames(plane, frames, opts)
}

// Plane is the plane the visual draws on.
func (v *Visual) Plane() *daifuku.Plane {
	if v == nil {
		return nil
	}
	return v.plane
}

// Close removes the picture from the screen. The plane stays open.
func (v *Visual) Close() {
	if v == nil || v.plane == nil || v.image == 0 {
		return
	}
	v.plane.DeleteImage(v.image)
	v.image = 0
}

// Frame is the current frame index.
func (v *Visual) Frame() int {
	if v == nil {
		return 0
	}
	return v.index
}

// FrameCount is how many frames are buffered. A stream grows as Step
// pulls frames.
func (v *Visual) FrameCount() int {
	if v == nil {
		return 0
	}
	return len(v.frames)
}

// Delay is the current frame's delay. It is zero when the frame did not
// name one. Draw does not wait.
func (v *Visual) Delay() time.Duration {
	if v == nil || v.index < 0 || v.index >= len(v.frames) {
		return 0
	}
	return v.frames[v.index].Delay
}

// Err is the last stream error that was not io.EOF. It is nil when the
// stream ended cleanly or no error has happened.
func (v *Visual) Err() error {
	if v == nil {
		return nil
	}
	return v.err
}

// SetFrame selects a buffered frame by index. It does not pull from a stream.
func (v *Visual) SetFrame(i int) bool {
	if v == nil || i < 0 || i >= len(v.frames) || v.frames[i].Image == nil {
		return false
	}
	v.index = i
	return true
}

// Step advances one frame. For a stream it pulls the next frame and
// returns false on io.EOF or a read error. For a list it walks forward,
// then wraps when Loop asks it to. False means the animation stopped on
// the last frame.
func (v *Visual) Step() bool {
	if v == nil {
		return false
	}
	if v.src != nil {
		f, err := v.src.Next()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				v.err = err
			}
			return false
		}
		if f.Image == nil {
			v.err = fmt.Errorf("widgets: nil image")
			return false
		}
		v.frames = append(v.frames, f)
		v.index = len(v.frames) - 1
		return true
	}
	n := len(v.frames)
	if n == 0 {
		return false
	}
	if v.index+1 < n {
		v.index++
		return true
	}
	if v.opts.Loop < 0 || (v.opts.Loop > 0 && v.played < v.opts.Loop) {
		v.index = 0
		if v.opts.Loop > 0 {
			v.played++
		}
		return true
	}
	return false
}

// Draw paints the current frame. A pixel protocol places the picture.
// Otherwise the text blitter does. The caller Flushes.
func (v *Visual) Draw() {
	if v == nil || v.plane == nil || v.index < 0 || v.index >= len(v.frames) {
		return
	}
	frame := v.frames[v.index].Image
	if frame == nil {
		return
	}
	v.plane.Clear()
	w, h := v.plane.Size()
	if w < 1 || h < 1 {
		return
	}
	cellW, cellH := 8, 16
	if scr := v.plane.Screen(); scr != nil {
		cellW, cellH, _ = scr.CellPixels()
	}
	dst, ox, oy, cols, rows := layoutImage(frame, w, h, cellW, cellH, v.opts.Scale)
	scr := v.plane.Screen()
	graphics := scr != nil && scr.Info().Graphics != daifuku.GraphicsNone
	if graphics {
		id, err := v.plane.PutImage(daifuku.Image{
			ID:      v.image,
			X:       ox,
			Y:       oy,
			Columns: cols,
			Rows:    rows,
			PixW:    dst.Bounds().Dx(),
			PixH:    dst.Bounds().Dy(),
			Z:       v.opts.Z,
			Pixels:  dst.Pix,
		})
		if err == nil {
			v.image = id
			fillRect(v.plane, ox, oy, cols, rows, daifuku.Style{})
			return
		}
	}
	if v.image != 0 {
		v.plane.DeleteImage(v.image)
		v.image = 0
	}
	b := v.opts.Blitter
	if b == BlitterPixel {
		b = BlitterSextant
	}
	if b == 0 {
		b = BlitterHalf
	}
	v.plane.Clear()
	paintFallback(v.plane, dst, ox, oy, cols, rows, b, v.opts.Style)
}
