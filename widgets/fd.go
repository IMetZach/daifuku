package widgets

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/IMetZach/daifuku"
)

// ErrNilFile is returned when NewFDPlane is given a nil file.
var ErrNilFile = errors.New("widgets: nil file")

// FDOptions configures an FDPlane or a Subprocess. The view follows new
// output unless NoFollow is set. MaxLines caps the scrollback; zero means
// 4096. OnLine is called for each complete line and may return false to
// stop reading. It must not call Close. OnDone runs once, from the reader
// goroutine, when the stream ends.
type FDOptions struct {
	NoFollow bool
	MaxLines int
	OnLine   func(line string) bool
	OnDone   func(err error)
	Style    daifuku.Style
}

// FDPlane copies bytes from a file into a scrolling plane.
//
// The file is read on a goroutine owned by the plane. Draw, Offer, and
// Lines are safe to call from the goroutine that owns the screen; the
// reader never draws. Close closes the file and waits for the reader to
// finish. Up, Down, Page Up, Page Down, Home, and End scroll. End follows
// the tail again. The wheel scrolls when mouse tracking is on.
type FDPlane struct {
	plane    *daifuku.Plane
	file     *os.File
	opts     FDOptions
	kill     func()
	wait     func()
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex
	lines    []string
	buf      bytes.Buffer
	follow   bool
	top      int
	err      error
	finished bool
}

// Subprocess runs a command and streams its combined stdout and stderr
// into an FDPlane. Close kills the process if it is still running.
type Subprocess struct {
	fd  *FDPlane
	cmd *exec.Cmd
}

// SubprocessOptions is an FDPlane plus the child process environment.
// Env nil means the child inherits the current environment.
type SubprocessOptions struct {
	FDOptions
	Env []string
	Dir string
}

// NewFDPlane starts reading f. The plane takes ownership of f and closes
// it in Close. f nil returns ErrNilFile.
func NewFDPlane(plane *daifuku.Plane, f *os.File, opts FDOptions) (*FDPlane, error) {
	if f == nil {
		return nil, ErrNilFile
	}
	return startFD(plane, f, opts, nil, nil)
}

// NewSubprocess starts name with args and streams its output. name empty
// returns ErrEmpty. The child is not run through a shell.
func NewSubprocess(plane *daifuku.Plane, name string, args []string, opts SubprocessOptions) (*Subprocess, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if name == "" {
		return nil, ErrEmpty
	}
	cmd := exec.Command(name, args...)
	cmd.Env = opts.Env
	cmd.Dir = opts.Dir
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		return nil, err
	}
	pw.Close()
	fd, err := startFD(plane, pr, opts.FDOptions, func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}, func() { _ = cmd.Wait() })
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		pr.Close()
		return nil, err
	}
	return &Subprocess{fd: fd, cmd: cmd}, nil
}

func startFD(plane *daifuku.Plane, f *os.File, opts FDOptions, kill, wait func()) (*FDPlane, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if opts.MaxLines < 1 {
		opts.MaxLines = 4096
	}
	fp := &FDPlane{
		plane:  plane,
		file:   f,
		opts:   opts,
		kill:   kill,
		wait:   wait,
		done:   make(chan struct{}),
		follow: !opts.NoFollow,
	}
	fp.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	go fp.read()
	return fp, nil
}

func (f *FDPlane) read() {
	buf := make([]byte, 4096)
	var err error
	for {
		var n int
		n, err = f.file.Read(buf)
		if n > 0 && f.ingest(buf[:n]) {
			err = nil
			break
		}
		if err != nil {
			break
		}
	}
	if errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) {
		err = nil
	}
	f.finish(err)
	if f.wait != nil {
		f.wait()
	}
	close(f.done)
}

func (f *FDPlane) ingest(b []byte) (stop bool) {
	f.mu.Lock()
	f.buf.Write(b)
	data := f.buf.Bytes()
	var ready []string
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		line := string(data[:i])
		line = strings.TrimSuffix(line, "\r")
		ready = append(ready, line)
		data = data[i+1:]
	}
	f.buf.Reset()
	f.buf.Write(data)
	f.lines = append(f.lines, ready...)
	if len(f.lines) > f.opts.MaxLines {
		drop := len(f.lines) - f.opts.MaxLines
		f.lines = append([]string(nil), f.lines[drop:]...)
		f.top -= drop
		if f.top < 0 {
			f.top = 0
		}
	}
	cb := f.opts.OnLine
	f.mu.Unlock()
	if cb == nil {
		return false
	}
	for _, ln := range ready {
		if !cb(ln) {
			return true
		}
	}
	return false
}

func (f *FDPlane) finish(err error) {
	f.mu.Lock()
	if f.finished {
		f.mu.Unlock()
		return
	}
	f.finished = true
	f.err = err
	cb := f.opts.OnDone
	f.mu.Unlock()
	if cb != nil {
		cb(err)
	}
}

// Plane is the plane the stream draws on.
func (f *FDPlane) Plane() *daifuku.Plane {
	if f == nil {
		return nil
	}
	return f.plane
}

// Close closes the file and waits for the reader to exit. It is safe to
// call more than once.
func (f *FDPlane) Close() error {
	if f == nil {
		return nil
	}
	f.once.Do(func() {
		if f.kill != nil {
			f.kill()
		}
		if f.file != nil {
			_ = f.file.Close()
		}
		<-f.done
	})
	f.mu.Lock()
	err := f.err
	f.mu.Unlock()
	return err
}

// Lines returns a copy of the complete lines, not including a trailing
// partial line.
func (f *FDPlane) Lines() []string {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.lines...)
}

// Text joins complete lines with '\n'.
func (f *FDPlane) Text() string {
	return strings.Join(f.Lines(), "\n")
}

// Follow reports whether Draw pins the view to the newest line.
func (f *FDPlane) Follow() bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.follow
}

// SetFollow pins or releases the tail.
func (f *FDPlane) SetFollow(on bool) {
	if f == nil {
		return
	}
	f.mu.Lock()
	f.follow = on
	f.mu.Unlock()
}

// Offer scrolls the view. End resumes following. The wheel scrolls when
// mouse tracking is on.
func (f *FDPlane) Offer(ev daifuku.Event) bool {
	if f == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return f.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(f.plane) {
		return false
	}
	return f.offerMouse(me)
}

func (f *FDPlane) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyUp:
		f.scroll(-1)
		return true
	case daifuku.KeyDown:
		f.scroll(1)
		return true
	case daifuku.KeyPgUp:
		f.scroll(-f.viewHeight())
		return true
	case daifuku.KeyPgDown:
		f.scroll(f.viewHeight())
		return true
	case daifuku.KeyHome:
		f.mu.Lock()
		f.follow = false
		f.top = 0
		f.mu.Unlock()
		return true
	case daifuku.KeyEnd:
		f.SetFollow(true)
		return true
	default:
		return false
	}
}

func (f *FDPlane) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MouseWheel {
		return false
	}
	if _, _, inside := local(f.plane, me.X, me.Y); !inside {
		return false
	}
	switch me.Button {
	case daifuku.ButtonWheelUp:
		f.scroll(-1)
		return true
	case daifuku.ButtonWheelDown:
		f.scroll(1)
		return true
	default:
		return false
	}
}

func (f *FDPlane) scroll(delta int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.follow = false
	n := len(f.lines)
	if f.buf.Len() > 0 {
		n++
	}
	h := f.viewHeight()
	maxTop := n - h
	if maxTop < 0 {
		maxTop = 0
	}
	f.top = clamp(f.top+delta, 0, maxTop)
	if f.top >= maxTop {
		f.follow = true
	}
}

func (f *FDPlane) viewHeight() int {
	if f.plane == nil {
		return 1
	}
	_, h := f.plane.Size()
	if h < 1 {
		return 1
	}
	return h
}

// Draw paints the visible lines. A partial trailing line is shown last.
func (f *FDPlane) Draw() {
	if f == nil || f.plane == nil {
		return
	}
	w, h := f.plane.Size()
	lines, top := f.prepare(h)
	fillRect(f.plane, 0, 0, w, h, f.opts.Style)
	for i := 0; i < h; i++ {
		idx := top + i
		if idx >= len(lines) {
			break
		}
		put(f.plane, 0, i, pad(lines[idx], w), f.opts.Style)
	}
}

func (f *FDPlane) prepare(h int) ([]string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	lines := append([]string(nil), f.lines...)
	if f.buf.Len() > 0 {
		lines = append(lines, f.buf.String())
	}
	if h < 1 {
		h = 1
	}
	maxTop := len(lines) - h
	if maxTop < 0 {
		maxTop = 0
	}
	if f.follow {
		f.top = maxTop
	}
	if f.top > maxTop {
		f.top = maxTop
	}
	if f.top < 0 {
		f.top = 0
	}
	return lines, f.top
}

// Plane is the plane the subprocess draws on.
func (s *Subprocess) Plane() *daifuku.Plane {
	if s == nil || s.fd == nil {
		return nil
	}
	return s.fd.Plane()
}

// Close kills the process if it is still running, closes the pipe, and
// waits for the reader. It is safe to call more than once.
func (s *Subprocess) Close() error {
	if s == nil || s.fd == nil {
		return nil
	}
	return s.fd.Close()
}

// Lines returns the complete lines received so far.
func (s *Subprocess) Lines() []string {
	if s == nil || s.fd == nil {
		return nil
	}
	return s.fd.Lines()
}

// Text joins complete lines with '\n'.
func (s *Subprocess) Text() string {
	if s == nil || s.fd == nil {
		return ""
	}
	return s.fd.Text()
}

// Offer scrolls the output.
func (s *Subprocess) Offer(ev daifuku.Event) bool {
	if s == nil || s.fd == nil {
		return false
	}
	return s.fd.Offer(ev)
}

// Draw paints the visible output.
func (s *Subprocess) Draw() {
	if s != nil && s.fd != nil {
		s.fd.Draw()
	}
}

// SetFollow pins or releases the tail.
func (s *Subprocess) SetFollow(on bool) {
	if s != nil && s.fd != nil {
		s.fd.SetFollow(on)
	}
}
