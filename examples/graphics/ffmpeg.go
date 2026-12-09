package main

import (
	"fmt"
	"image"
	"io"
	"os/exec"
	"time"

	"github.com/IMetZach/daifuku/widgets"
)

// ffsrc shells out to an ffmpeg binary when one is on PATH and reads raw
// RGBA frames from its stdout. The daifuku module does not import, link, or
// vendor ffmpeg, and this example does not require it. If the binary is
// missing, newFFmpeg returns an error and the example plays the generated
// animation instead.
type ffsrc struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
	w, h   int
}

func newFFmpeg(path string, w, h int) (*ffsrc, error) {
	bin, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("ffmpeg is not on PATH")
	}
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	// Even dimensions keep a yuv scaler from rejecting the size.
	if w%2 != 0 {
		w--
	}
	if h%2 != 0 {
		h--
	}
	cmd := exec.Command(bin,
		"-nostdin", "-loglevel", "error",
		"-i", path,
		"-vf", fmt.Sprintf("scale=%d:%d", w, h),
		"-f", "rawvideo", "-pix_fmt", "rgba",
		"pipe:1",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &ffsrc{cmd: cmd, stdout: stdout, w: w, h: h}, nil
}

// Next implements widgets.FrameSource. A short read is io.EOF at the end
// of the file and an error otherwise.
func (f *ffsrc) Next() (widgets.Frame, error) {
	buf := make([]byte, f.w*f.h*4)
	if _, err := io.ReadFull(f.stdout, buf); err != nil {
		return widgets.Frame{}, err
	}
	img := image.NewNRGBA(image.Rect(0, 0, f.w, f.h))
	copy(img.Pix, buf)
	return widgets.Frame{Image: img, Delay: 33 * time.Millisecond}, nil
}

// Close stops ffmpeg. It is safe to call more than once.
func (f *ffsrc) Close() {
	if f == nil || f.cmd == nil {
		return
	}
	_ = f.stdout.Close()
	if f.cmd.Process != nil {
		_ = f.cmd.Process.Kill()
		_, _ = f.cmd.Process.Wait()
	}
	f.cmd = nil
}
