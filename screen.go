package daifuku

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/IMetZach/daifuku/internal/caps"
	"github.com/IMetZach/daifuku/internal/cell"
	"github.com/IMetZach/daifuku/internal/input"
	"github.com/IMetZach/daifuku/internal/plane"
	"github.com/IMetZach/daifuku/internal/profile"
	"github.com/IMetZach/daifuku/internal/term"
	"github.com/IMetZach/daifuku/internal/terminfo"
)

const (
	defaultCols  = 80
	defaultRows  = 24
	eventBuf     = 128
	escDelay     = 50 * time.Millisecond
	pollInterval = 50 * time.Millisecond
)

// Screen is a terminal drawing surface. Methods are safe to call from one
// goroutine while Events is received on another. Do not call the drawing
// methods concurrently with each other.
//
// The zero Screen is not useful; use Open. A single Screen per process is
// supported, because signal handlers are process-wide.
type Screen struct {
	mu          sync.Mutex
	in          io.Reader
	out         io.Writer
	fd          int
	prof        profile.Profile
	preload     []byte
	state       *term.State
	entered     bool
	closed      bool
	engine      *cell.Display
	root        *plane.Plane
	std         *Plane
	piles       []*Pile
	pileSeq     int
	cursorX     int
	cursorY     int
	cursorOn    bool
	cursorVis   bool
	events      chan Event
	quit        chan struct{}
	sigs        chan os.Signal
	wg          sync.WaitGroup
	signalsWG   sync.WaitGroup
	closeOnce   sync.Once
	quitOnce    sync.Once
	restoreOnce sync.Once
	images      imageTable
	tick        time.Duration
	tickWG      sync.WaitGroup
}

// Open takes over the terminal on stdin and stdout.
//
// It puts the terminal in raw mode, switches to the alternate screen, and
// hides the cursor. Keys and resize notifications are delivered on Events.
// Close restores the previous terminal state and is safe to call more than
// once, including on a nil Screen.
//
// The terminal is restored in three cases:
//
//   - Close, including a deferred Close when the calling goroutine panics
//   - SIGINT and SIGTERM, which restore immediately and then arrive as a
//     SignalEvent (the program should exit without drawing)
//   - a panic in the input or signal goroutine, which restores before the
//     process crashes
//
// Mouse tracking is off. Pass WithMouse if the application wants SGR
// reports; otherwise the terminal keeps text selection.
//
// Do not call os.Exit while a screen is open; it skips deferred Close.
// Ctrl-C is delivered as a KeyEvent (raw mode disables ISIG) and also, if
// a SIGINT arrives from outside the process, as a SignalEvent.
//
// Linux, macOS, and Windows 10 or newer are the tested targets. Other Unix
// systems use the same POSIX path but are not in CI. A Windows console
// without virtual-terminal processing returns ErrNoVirtualTerminal.
func Open(opts ...Option) (*Screen, error) {
	cfg := config{
		in:     os.Stdin,
		out:    os.Stdout,
		manage: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.in == nil || cfg.out == nil {
		return nil, errors.New("daifuku: nil input or output")
	}
	inFile, ok := cfg.in.(*os.File)
	if !ok {
		return nil, errors.New("daifuku: input must be an *os.File")
	}
	if cfg.sizeSet && (cfg.width < 1 || cfg.height < 1) {
		return nil, errors.New("daifuku: size must be positive")
	}

	prof := profile.Headless()
	if cfg.manage {
		prof = profile.Detect(profile.EnvironOf(os.Environ()), cfg.profile)
	} else if cfg.profile != "" {
		if p, ok := profile.Lookup(cfg.profile); ok {
			p.QueriesOK = false
			prof = p
		}
	}
	// Mouse tracking is opt-in. Profiles only record SGR support; text
	// selection stays with the terminal until the application asks.
	supported := prof.SGRMouse
	prof.Mouse = profile.MouseNone
	prof.Motion = false
	if cfg.mouseSet && supported && cfg.mouse != MouseOff {
		prof.Mouse = profile.MouseSGR
		if cfg.mouse == MouseAny {
			prof.Motion = true
		}
	}
	s := &Screen{
		in:     cfg.in,
		out:    cfg.out,
		fd:     -1,
		prof:   prof,
		events: make(chan Event, eventBuf),
		quit:   make(chan struct{}),
	}

	if cfg.manage {
		if !term.Available() {
			return nil, fmt.Errorf("%w (%s)", ErrUnsupportedOS, runtime.GOOS)
		}
		fd := int(inFile.Fd())
		if !term.IsTerminal(fd) {
			return nil, ErrNotATerminal
		}
		if runtime.GOOS == "windows" {
			// A generic xterm TERM on a Windows console is ConPTY or
			// conhost, not xterm. Windows Terminal was already selected
			// from WT_SESSION. Keep the mouse choice made above.
			next := profile.ForConsole(prof)
			next.Mouse = prof.Mouse
			next.Motion = prof.Motion
			prof = next
			s.prof = prof
		}
		st, err := term.MakeRaw(fd)
		if err != nil {
			if errors.Is(err, term.ErrNoVT) {
				return nil, fmt.Errorf("%w", ErrNoVirtualTerminal)
			}
			return nil, fmt.Errorf("daifuku: raw mode: %w", err)
		}
		s.state = st
		s.fd = fd
		if prof.Mouse == profile.MouseSGR {
			// Record-mode consoles need an explicit mouse flag. Virtual
			// terminal input ignores it and uses the sequences Enter writes.
			_ = term.EnableMouse(fd, true, prof.Motion)
		}
		if !cfg.sizeSet {
			w, h, err := term.GetSize(fd)
			if err != nil || w < 1 || h < 1 {
				// The size probe can fail or report 0x0 before the first
				// SIGWINCH. 80x24 is only the initial grid; a resize event
				// replaces it.
				w, h = defaultCols, defaultRows
			}
			cfg.width, cfg.height = w, h
		}
	} else if !cfg.sizeSet {
		cfg.width, cfg.height = defaultCols, defaultRows
	}

	if _, err := io.WriteString(s.out, s.prof.Enter()); err != nil {
		if s.state != nil {
			_ = s.state.Restore()
		}
		return nil, fmt.Errorf("daifuku: enter alternate screen: %w", err)
	}
	s.entered = true
	cw, ch := s.readCellPixels(cfg.width, cfg.height)
	budget := profile.DefaultQueryBudget
	if cfg.querySet {
		budget = cfg.queryTimeout
	}
	writeQuery := func(b []byte) error {
		_, err := s.out.Write(b)
		return err
	}
	if cfg.manage && s.prof.QueriesOK && budget > 0 && s.fd >= 0 {
		replies, preload, err := profile.Probe(s.fd, writeQuery, budget)
		if err == nil {
			s.prof = profile.ApplyReplies(s.prof, replies)
			s.prof = profile.ApplyGraphics(s.prof, replies)
			s.preload = preload
		}
	}
	// tmux is not identity-probed. A passthrough graphics query still
	// runs, and silence leaves pictures off. Screen is not queried.
	// The query has to be its own write. tmux 3.4 drops a passthrough
	// DCS that arrives in the same read as the enter sequences.
	graphicsOff := cfg.graphicsSet && cfg.graphics == GraphicsNone
	if cfg.manage && s.prof.Name == "tmux" && !graphicsOff && budget > 0 && s.fd >= 0 {
		time.Sleep(40 * time.Millisecond)
		replies, preload, err := profile.ProbePassthrough(s.fd, writeQuery, budget)
		if err == nil {
			s.prof = profile.ApplyGraphics(s.prof, replies)
			s.preload = append(s.preload, preload...)
		}
	}
	if s.prof.CellPxW == 0 {
		s.prof.CellPxW, s.prof.CellPxH = cw, ch
	}
	if cfg.graphicsSet && cfg.graphics != GraphicsAuto {
		s.prof = profile.ForceGraphics(s.prof, profile.Graphics(cfg.graphics))
	}
	if cfg.graphemeSet {
		s.prof.GraphemeClustering = cfg.grapheme
	}
	s.engine = cell.NewDisplay(cfg.width, cfg.height)
	s.engine.SetRender(renderOf(s.prof))
	s.engine.SetGraphemeClustering(s.prof.GraphemeClustering)
	s.root = plane.NewRoot(cfg.width, cfg.height)
	s.root.SetGraphemeClustering(s.prof.GraphemeClustering)
	s.std = &Plane{s: s, p: s.root}
	s.tick = cfg.tick

	// Register the signal watcher before the input loop starts. The input
	// loop closes Events only after every producer has stopped, so a
	// watcher that starts later could otherwise send on a closed channel.
	if cfg.manage {
		s.startSignals()
	}
	s.wg.Add(1)
	go s.readLoop()
	if s.tick > 0 {
		s.tickWG.Add(1)
		s.wg.Add(1)
		go s.tickLoop()
	}
	return s, nil
}

// Close leaves the alternate screen, shows the cursor, and restores the
// termios state captured by Open. It is safe to call more than once and on
// a nil Screen. A deferred Close runs when the calling goroutine panics.
func (s *Screen) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.stopLoops()
		s.wg.Wait()
		s.restore()
	})
	return nil
}

// Size returns the grid width and height in cells.
func (s *Screen) Size() (width, height int) {
	if s == nil {
		return 0, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return 0, 0
	}
	return s.engine.Size()
}

// Clear blanks the root plane. Planes created with NewPlane are left
// alone. The terminal updates on the next Flush.
func (s *Screen) Clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.root == nil {
		return
	}
	s.root.Clear()
}

// SetCell sets the rune and style at x, y on the root plane. Coordinates
// are zero-based and the origin is the top left. Cells outside the grid
// are ignored, as are zero-width scalars. A wide rune occupies more than
// one column; the extra columns are continuation cells and must fit on
// the row.
func (s *Screen) SetCell(x, y int, r rune, st Style) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.root == nil {
		return
	}
	s.root.SetCell(x, y, r, st)
}

// SetString writes text on one row starting at x, y. It does not wrap.
// Measurement follows the screen's grapheme-clustering mode: clusters when
// it is on, each code point when it is off. Runs past the right edge are
// clipped, and zero-width runs are skipped.
func (s *Screen) SetString(x, y int, text string, st Style) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.root == nil {
		return
	}
	s.root.SetString(x, y, text, st)
}

// Flush composites every plane into the cell grid, then writes the pending
// diff. Unchanged cells are not rewritten. After Close or a SignalEvent,
// Flush returns ErrClosed.
//
// If SetCursor is active, the hardware cursor is shown and parked on that
// cell after the diff. HideCursor reverses that. The default is hidden,
// which is how Open left the terminal.
func (s *Screen) Flush() error {
	if s == nil {
		return ErrClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.engine == nil || s.root == nil {
		return ErrClosed
	}
	s.engine.Present(plane.CompositeRoots(s.compositeRoots()))
	s.stampPlaceholders()
	if s.sixelNeedsClear() {
		s.engine.Invalidate()
		s.markInlineUnsent()
	}
	var buf bytes.Buffer
	if err := s.engine.Flush(&buf); err != nil {
		return err
	}
	// Kitty sequences stay inside the synchronized-output bracket with the
	// cells they belong to. Sixel and iTerm2 go out in a later write. Foot
	// draws the picture a few pixels wide when the cursor address and the
	// Sixel DCS arrive in the same read.
	var inline bytes.Buffer
	moved := s.emitGraphics(&buf, &inline)
	s.parkCursor(&buf)
	// A graphics sequence moves the hardware cursor after the diff's idea
	// of where it is. Forget that idea so the next frame uses an absolute
	// move. Doing it after parkCursor keeps a shown cursor from being
	// recorded at a cell the picture then leaves.
	if moved || inline.Len() > 0 {
		s.engine.ForgetCursor()
	}
	frame := s.prof.WrapSync(buf.String())
	if frame == "" && inline.Len() == 0 {
		return nil
	}
	if frame != "" {
		if err := writeAll(s.out, frame); err != nil {
			return err
		}
	}
	if inline.Len() == 0 {
		return nil
	}
	// Foot's Sixel parser corrupts the width when the DCS is in the same
	// read as the CUP in front of it. The pause keeps the two writes from
	// coalescing in the pty buffer.
	time.Sleep(15 * time.Millisecond)
	return writeAll(s.out, inline.String())
}

// SetCursor shows the hardware cursor and, on the next Flush, parks it at
// x, y. Coordinates are clamped to the screen. Open hides the cursor;
// nothing is shown until SetCursor.
func (s *Screen) SetCursor(x, y int) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursorX, s.cursorY = x, y
	s.cursorOn = true
}

// HideCursor hides the hardware cursor on the next Flush. Drawing is
// unchanged. This matches the state Open leaves the terminal in.
func (s *Screen) HideCursor() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursorOn = false
}

func (s *Screen) parkCursor(buf *bytes.Buffer) {
	seq := caps.XTerm()
	if !s.cursorOn {
		if s.cursorVis {
			buf.WriteString(seq.HideCursor)
			s.cursorVis = false
		}
		return
	}
	w, h := s.engine.Size()
	x, y := s.cursorX, s.cursorY
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= w {
		x = w - 1
	}
	if y >= h {
		y = h - 1
	}
	cx, cy, known := s.engine.Cursor()
	if !known || cx != x || cy != y {
		buf.WriteString(caps.CUP(y+1, x+1))
		s.engine.NoteCursor(x, y)
	}
	if !s.cursorVis {
		buf.WriteString(seq.ShowCursor)
		s.cursorVis = true
	}
}

func renderOf(p profile.Profile) cell.Render {
	return cell.Render{
		Colors:           p.Colors,
		Direct:           cell.DirectSyntax(p.Direct),
		BCE:              p.BCE,
		Italics:          p.Italics,
		DoubleUnderline:  p.DoubleUnderline,
		UnderlineStyles:  p.UnderlineStyles,
		BrightBackground: p.BrightBackground,
		SimulateAttrs:    p.SimulateAttrs,
	}
}

func writeAll(w io.Writer, s string) error {
	b := []byte(s)
	for len(b) > 0 {
		n, err := w.Write(b)
		if n > 0 {
			b = b[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// Terminal reports the profile Open selected: its name and how many colors
// it will emit. ColorDirect (1<<24) means 24-bit color. NO_COLOR reports 0.
func (s *Screen) Terminal() (name string, colors int) {
	if s == nil {
		return "", 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prof.Name, s.prof.Colors
}

// Events returns the stream of key, resize, signal, and optional tick
// events. The channel is closed after the input loop, the signal watcher,
// and the tick loop have all stopped, which happens on Close or when input
// reaches EOF. Do not close the channel.
func (s *Screen) Events() <-chan Event {
	if s == nil {
		return nil
	}
	return s.events
}

func (s *Screen) tickLoop() {
	defer s.recoverRestore()
	defer s.wg.Done()
	defer s.tickWG.Done()
	ticker := time.NewTicker(s.tick)
	defer ticker.Stop()
	for {
		select {
		case <-s.quit:
			return
		case tm := <-ticker.C:
			if !s.emit(TickEvent{Time: tm}) {
				return
			}
		}
	}
}

func (s *Screen) compositeRoots() []*plane.Plane {
	roots := make([]*plane.Plane, 0, 1+len(s.piles))
	if s.root != nil {
		roots = append(roots, s.root)
	}
	for _, p := range s.piles {
		if p != nil && p.root != nil && !p.closed {
			roots = append(roots, p.root)
		}
	}
	return roots
}

func (s *Screen) pileOf(pl *plane.Plane) *Pile {
	if pl == nil {
		return nil
	}
	root := pl
	for root.Parent() != nil {
		root = root.Parent()
	}
	if root == s.root || root.IsRoot() {
		return nil
	}
	for _, p := range s.piles {
		if p != nil && p.root == root {
			return p
		}
	}
	return nil
}

func (s *Screen) restore() {
	s.restoreOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		out := s.out
		entered := s.entered
		st := s.state
		s.entered = false
		s.state = nil
		if entered && out != nil {
			// Still in raw mode here, so the exit sequences are not echoed
			// or newline-translated. Termios is restored after the write.
			// prof.Exit resets every private mode this profile enabled,
			// then CSI 0 m (not a terminfo sgr0). A Kitty delete runs
			// first so an image id does not survive the alternate screen.
			if extra := s.graphicsCleanup(); extra != "" {
				_, _ = io.WriteString(out, extra)
			}
			_, _ = io.WriteString(out, s.prof.Exit())
		}
		s.mu.Unlock()
		if st != nil {
			_ = st.Restore()
		}
	})
}

func (s *Screen) recoverRestore() {
	if rec := recover(); rec != nil {
		s.restore()
		panic(rec)
	}
}

func (s *Screen) stopLoops() {
	s.quitOnce.Do(func() {
		close(s.quit)
	})
}

func (s *Screen) emit(ev Event) bool {
	// Prefer quit so a shutdown that has already started does not enqueue
	// another event. The send itself is safe only because Events stays open
	// until every producer, including the signal watcher, has returned.
	select {
	case <-s.quit:
		return false
	default:
	}
	select {
	case <-s.quit:
		return false
	case s.events <- ev:
		return true
	}
}

func (s *Screen) applyResize(width, height int) {
	if width < 1 || height < 1 {
		return
	}
	s.mu.Lock()
	if s.closed || s.engine == nil {
		s.mu.Unlock()
		return
	}
	changed := s.engine.Resize(width, height)
	if s.root != nil {
		s.root.Resize(width, height)
	}
	s.mu.Unlock()
	if changed {
		s.emit(ResizeEvent{Width: width, Height: height})
	}
}

func (s *Screen) handleSignal(sig os.Signal) {
	s.restore()
	s.emit(SignalEvent{Signal: sig})
}

func (s *Screen) readLoop() {
	defer s.recoverRestore()
	defer s.wg.Done()
	defer close(s.events)
	// Stop the signal watcher and the tick loop and wait for them before
	// closing Events. Close and EOF both take this path, so a resize,
	// SIGINT, or tick that is already in flight cannot send on a closed
	// channel.
	defer s.tickWG.Wait()
	defer s.signalsWG.Wait()
	defer s.stopLoops()

	f, ok := s.in.(*os.File)
	if !ok {
		return
	}
	s.readFD(int(f.Fd()))
}

func (s *Screen) readFD(fd int) {
	buf := make([]byte, 256)
	parser := input.NewParser()
	if seqs, err := terminfo.Load(os.Getenv("TERM")); err == nil {
		for _, seq := range seqs {
			parser.AddSequence(seq.Bytes, seq.Key)
		}
	}
	if len(s.preload) > 0 {
		if !s.dispatchReports(parser.PushReports(s.preload)) {
			return
		}
		s.preload = nil
	}
	var pendingAt time.Time

	for {
		select {
		case <-s.quit:
			return
		default:
		}

		wait := pollInterval
		if !pendingAt.IsZero() {
			elapsed := time.Since(pendingAt)
			if elapsed >= escDelay {
				if !s.flushPending(parser, &pendingAt) {
					return
				}
				continue
			}
			wait = escDelay - elapsed
		}

		n, err := term.PollRead(fd, buf, wait)
		if n > 0 {
			if !s.dispatchReports(parser.PushReports(buf[:n])) {
				return
			}
			if parser.Pending() {
				// Inter-byte timeout: each new chunk restarts the wait so a
				// slow but continuous CSI sequence is not cut in half.
				pendingAt = time.Now()
			} else {
				pendingAt = time.Time{}
			}
			continue
		}
		if err == nil || errors.Is(err, term.ErrTimeout) {
			if !pendingAt.IsZero() && time.Since(pendingAt) >= escDelay {
				if !s.flushPending(parser, &pendingAt) {
					return
				}
			}
			continue
		}
		return
	}
}

func (s *Screen) flushPending(p *input.Parser, pendingAt *time.Time) bool {
	ok := s.dispatchReports(p.FlushReports())
	if p.Pending() {
		*pendingAt = time.Now()
	} else {
		*pendingAt = time.Time{}
	}
	return ok
}

func (s *Screen) dispatchReports(rs []input.Report) bool {
	for _, r := range rs {
		var ev Event
		switch r.Kind {
		case input.ReportKey:
			ev = KeyEvent{Key: r.Key}
		case input.ReportMouse:
			ev = MouseEvent{
				X: r.Mouse.X, Y: r.Mouse.Y,
				Button: MouseButton(r.Mouse.Button),
				Action: MouseAction(r.Mouse.Action),
				Mod:    r.Mouse.Mod,
			}
		case input.ReportPaste:
			ev = PasteEvent{Text: r.Text}
		case input.ReportFocus:
			ev = FocusEvent{Focused: r.Focused}
		default:
			continue
		}
		if !s.emit(ev) {
			return false
		}
	}
	return true
}
