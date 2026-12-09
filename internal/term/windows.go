//go:build windows

package term

import (
	"errors"
	"io"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const cpUTF8 = 65001

// State is the console modes and code pages captured by MakeRaw.
type State struct {
	mu       sync.Mutex
	in, out  windows.Handle
	hasOut   bool
	inMode   uint32
	outMode  uint32
	inCP     uint32
	outCP    uint32
	vtInput  bool
	restored bool
	pending  []byte
	enc      Encoder
}

// Available reports that Windows has a console backend.
func Available() bool { return true }

// IsTerminal reports whether fd is a console handle.
func IsTerminal(fd int) bool {
	var mode uint32
	return windows.GetConsoleMode(handle(fd), &mode) == nil
}

// MakeRaw switches the console to raw VT mode.
//
// Input drops line input, echo, and processed input, and turns on
// ENABLE_VIRTUAL_TERMINAL_INPUT when the console accepts it. Output turns
// on ENABLE_VIRTUAL_TERMINAL_PROCESSING and DISABLE_NEWLINE_AUTO_RETURN,
// and both code pages become UTF-8 (65001). A console output handle that
// cannot enable virtual-terminal processing returns ErrNoVT: the renderer
// speaks escape sequences, and a legacy console would show them as text.
// Piped stdout is left alone.
//
// If virtual-terminal input is refused, later reads use ReadConsoleInput
// and translate records into the same byte sequences. Mouse records stay
// off until EnableMouse.
func MakeRaw(fd int) (*State, error) {
	in := handle(fd)
	var inMode uint32
	if err := windows.GetConsoleMode(in, &inMode); err != nil {
		return nil, err
	}
	s := &State{
		in:     in,
		inMode: inMode,
		inCP:   getConsoleCP(),
	}
	out, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err == nil {
		var outMode uint32
		if windows.GetConsoleMode(out, &outMode) == nil {
			s.out = out
			s.hasOut = true
			s.outMode = outMode
			s.outCP = getConsoleOutputCP()
		}
	}
	if err := s.enter(); err != nil {
		_ = s.Restore()
		return nil, err
	}
	installCtrlHandler()
	setActive(s)
	return s, nil
}

func (s *State) enter() error {
	_ = setConsoleCP(cpUTF8)
	if s.hasOut {
		_ = setConsoleOutputCP(cpUTF8)
		if err := enableOutputVT(s.out, s.outMode); err != nil {
			return err
		}
	}
	next := uint32(windows.ENABLE_VIRTUAL_TERMINAL_INPUT)
	if err := windows.SetConsoleMode(s.in, next); err != nil || !modeHas(s.in, windows.ENABLE_VIRTUAL_TERMINAL_INPUT) {
		s.vtInput = false
		return s.applyRecordMode()
	}
	s.vtInput = true
	return nil
}

func enableOutputVT(out windows.Handle, orig uint32) error {
	next := orig | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_WRAP_AT_EOL_OUTPUT |
		windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.DISABLE_NEWLINE_AUTO_RETURN
	if err := windows.SetConsoleMode(out, next); err != nil {
		next &^= windows.DISABLE_NEWLINE_AUTO_RETURN
		if err := windows.SetConsoleMode(out, next); err != nil {
			return ErrNoVT
		}
	}
	if !modeHas(out, windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) {
		return ErrNoVT
	}
	return nil
}

func (s *State) applyRecordMode() error {
	mode := uint32(windows.ENABLE_WINDOW_INPUT | windows.ENABLE_EXTENDED_FLAGS)
	if s.enc.Mouse {
		mode |= windows.ENABLE_MOUSE_INPUT
	} else {
		// Quick edit keeps text selection when the application did not
		// ask for mouse reports.
		mode |= windows.ENABLE_QUICK_EDIT_MODE
	}
	return windows.SetConsoleMode(s.in, mode)
}

// EnableMouse turns record-mode mouse reports on or off. Virtual-terminal
// input ignores this: the application enables SGR tracking with the usual
// escape sequences, and the console emits the bytes itself.
func EnableMouse(fd int, on, motion bool) error {
	s := activeState()
	if s == nil || handle(fd) != s.in {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enc.Mouse = on
	s.enc.Motion = motion
	if s.vtInput || s.restored {
		return nil
	}
	return s.applyRecordMode()
}

// Restore returns modes and code pages captured by MakeRaw. It is safe to
// call more than once, including from the console control handler.
func (s *State) Restore() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.restored {
		return nil
	}
	s.restored = true
	var err error
	if e := windows.SetConsoleMode(s.in, s.inMode); e != nil {
		err = e
	}
	if s.inCP != 0 {
		_ = setConsoleCP(s.inCP)
	}
	if s.hasOut {
		if e := windows.SetConsoleMode(s.out, s.outMode); e != nil && err == nil {
			err = e
		}
		if s.outCP != 0 {
			_ = setConsoleOutputCP(s.outCP)
		}
	}
	clearActive(s)
	return err
}

// PixelSize reports no pixel size. Windows cell pixels come from CSI 16 t
// when the console answers it, not from the console buffer info.
func PixelSize(fd int) (int, int) { return 0, 0 }

// GetSize returns the visible window in cells, not the scrollback buffer.
func GetSize(fd int) (int, int, error) {
	h := handle(fd)
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(h, &info); err != nil {
		out, e2 := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
		if e2 != nil {
			return 0, 0, err
		}
		if err = windows.GetConsoleScreenBufferInfo(out, &info); err != nil {
			return 0, 0, err
		}
	}
	w := int(info.Window.Right - info.Window.Left + 1)
	hgt := int(info.Window.Bottom - info.Window.Top + 1)
	if w < 1 || hgt < 1 {
		return 0, 0, errors.New("term: console size is empty")
	}
	return w, hgt, nil
}

// PollRead waits up to timeout for input. A raw console uses virtual-terminal
// bytes or translated input records. Any other handle, including the pipes
// tests use with WithoutTTY, is polled with PeekNamedPipe so a read cannot
// block past the deadline and cannot fail just because it is not a console.
func PollRead(fd int, buf []byte, timeout time.Duration) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	h := handle(fd)
	if s := activeState(); s != nil && s.in == h {
		return s.pollConsole(buf, timeout)
	}
	return pollPipe(h, buf, timeout)
}

func (s *State) pollConsole(buf []byte, timeout time.Duration) (int, error) {
	if n := s.drain(buf); n > 0 {
		return n, nil
	}
	ms := uint32(timeout / time.Millisecond)
	if timeout > 0 && ms == 0 {
		ms = 1
	}
	ev, err := windows.WaitForSingleObject(s.in, ms)
	if err != nil {
		return 0, err
	}
	if ev != windows.WAIT_OBJECT_0 {
		return 0, ErrTimeout
	}
	s.mu.Lock()
	vt := s.vtInput
	s.mu.Unlock()
	var queued uint32
	ok, _, e := procGetNumberOfConsoleInputEvents.Call(uintptr(s.in), uintptr(unsafe.Pointer(&queued)))
	if ok == 0 {
		return 0, e
	}
	if queued == 0 {
		return 0, ErrTimeout
	}
	if vt {
		var done uint32
		if err := windows.ReadFile(s.in, buf, &done, nil); err != nil {
			return 0, err
		}
		if done == 0 {
			return 0, ErrTimeout
		}
		return int(done), nil
	}
	chunk, err := s.readRecords()
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	s.pending = append(s.pending, chunk...)
	n := copy(buf, s.pending)
	s.pending = append([]byte(nil), s.pending[n:]...)
	s.mu.Unlock()
	if n == 0 {
		return 0, ErrTimeout
	}
	return n, nil
}

func pollPipe(h windows.Handle, buf []byte, timeout time.Duration) (int, error) {
	deadline := time.Now().Add(timeout)
	for {
		avail, err := peekAvail(h)
		if err != nil {
			if errors.Is(err, windows.ERROR_BROKEN_PIPE) {
				return 0, io.EOF
			}
			return 0, err
		}
		if avail > 0 {
			var done uint32
			if err := windows.ReadFile(h, buf, &done, nil); err != nil {
				if errors.Is(err, windows.ERROR_BROKEN_PIPE) {
					return 0, io.EOF
				}
				return 0, err
			}
			if done == 0 {
				return 0, io.EOF
			}
			return int(done), nil
		}
		if !time.Now().Before(deadline) {
			return 0, ErrTimeout
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func peekAvail(h windows.Handle) (uint32, error) {
	var avail uint32
	r, _, e := procPeekNamedPipe.Call(uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(&avail)), 0)
	if r == 0 {
		if e == nil {
			return 0, errors.New("term: peek named pipe")
		}
		return 0, e
	}
	return avail, nil
}

func (s *State) drain(buf []byte) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pending) == 0 {
		return 0
	}
	n := copy(buf, s.pending)
	s.pending = append([]byte(nil), s.pending[n:]...)
	return n
}

func (s *State) readRecords() ([]byte, error) {
	var count uint32
	r, _, e := procGetNumberOfConsoleInputEvents.Call(uintptr(s.in), uintptr(unsafe.Pointer(&count)))
	if r == 0 {
		return nil, e
	}
	if count == 0 {
		return nil, nil
	}
	if count > 32 {
		count = 32
	}
	recs := make([]inputRecord, count)
	n, err := readConsoleInput(s.in, recs)
	if err != nil {
		return nil, err
	}
	ox, oy := viewportOrigin(s)
	var out []byte
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := 0; i < n; i++ {
		out = append(out, s.encode(recs[i], ox, oy)...)
	}
	return out, nil
}

func (s *State) encode(rec inputRecord, ox, oy int) []byte {
	switch rec.EventType {
	case keyEvent:
		return s.enc.Key(decodeKey(rec.Info))
	case mouseEvent:
		return s.enc.Pointer(decodeMouse(rec.Info, ox, oy))
	case focusEvent:
		on := rec.Info[0] != 0 || rec.Info[1] != 0 || rec.Info[2] != 0 || rec.Info[3] != 0
		return Focus(on)
	default:
		return nil
	}
}

func viewportOrigin(s *State) (int, int) {
	h := s.in
	if s.hasOut {
		h = s.out
	}
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(h, &info) != nil {
		return 0, 0
	}
	return int(info.Window.Left), int(info.Window.Top)
}

const (
	keyEvent   = 0x0001
	mouseEvent = 0x0002
	focusEvent = 0x0010
)

type inputRecord struct {
	EventType uint16
	_         uint16
	Info      [16]byte
}

func decodeKey(b [16]byte) KeyRecord {
	down := uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
	repeat := int(uint16(b[4]) | uint16(b[5])<<8)
	vk := uint16(b[6]) | uint16(b[7])<<8
	r := rune(uint16(b[10]) | uint16(b[11])<<8)
	if r >= 0xD800 && r <= 0xDFFF {
		r = 0
	}
	state := uint32(b[12]) | uint32(b[13])<<8 | uint32(b[14])<<16 | uint32(b[15])<<24
	shift, alt, ctrl := controlKeys(state)
	return KeyRecord{Down: down != 0, Repeat: repeat, VK: vk, Rune: r, Shift: shift, Alt: alt, Ctrl: ctrl}
}

func decodeMouse(b [16]byte, ox, oy int) PointerRecord {
	x := int(int16(uint16(b[0]) | uint16(b[1])<<8))
	y := int(int16(uint16(b[2]) | uint16(b[3])<<8))
	buttons := uint32(b[4]) | uint32(b[5])<<8 | uint32(b[6])<<16 | uint32(b[7])<<24
	state := uint32(b[8]) | uint32(b[9])<<8 | uint32(b[10])<<16 | uint32(b[11])<<24
	flags := uint32(b[12]) | uint32(b[13])<<8 | uint32(b[14])<<16 | uint32(b[15])<<24
	shift, alt, ctrl := controlKeys(state)
	p := PointerRecord{
		X: x - ox, Y: y - oy,
		Buttons: buttons & (buttonLeft | buttonRight | buttonMiddle),
		Moved:   flags&0x1 != 0,
		Shift:   shift, Alt: alt, Ctrl: ctrl,
	}
	if flags&0x4 != 0 {
		delta := int16(buttons >> 16)
		if delta > 0 {
			p.Wheel = 1
		} else if delta < 0 {
			p.Wheel = -1
		}
		p.Buttons = 0
	}
	if flags&0x8 != 0 {
		delta := int16(buttons >> 16)
		if delta > 0 {
			p.HWheel = 1
		} else if delta < 0 {
			p.HWheel = -1
		}
		p.Buttons = 0
	}
	return p
}

func controlKeys(state uint32) (shift, alt, ctrl bool) {
	return state&0x10 != 0, state&0x3 != 0, state&0x0C != 0
}

func modeHas(h windows.Handle, bit uint32) bool {
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return false
	}
	return mode&bit != 0
}

func handle(fd int) windows.Handle {
	return windows.Handle(uintptr(fd))
}

var (
	kernel32                          = windows.NewLazySystemDLL("kernel32.dll")
	procGetNumberOfConsoleInputEvents = kernel32.NewProc("GetNumberOfConsoleInputEvents")
	procReadConsoleInputW             = kernel32.NewProc("ReadConsoleInputW")
	procSetConsoleCtrlHandler         = kernel32.NewProc("SetConsoleCtrlHandler")
	procGetConsoleCP                  = kernel32.NewProc("GetConsoleCP")
	procGetConsoleOutputCP            = kernel32.NewProc("GetConsoleOutputCP")
	procSetConsoleCP                  = kernel32.NewProc("SetConsoleCP")
	procAllocConsole                  = kernel32.NewProc("AllocConsole")
	procFreeConsole                   = kernel32.NewProc("FreeConsole")
	procWriteConsoleInputW            = kernel32.NewProc("WriteConsoleInputW")
	procPeekNamedPipe                 = kernel32.NewProc("PeekNamedPipe")
)

func getConsoleCP() uint32 {
	r, _, _ := procGetConsoleCP.Call()
	return uint32(r)
}

func getConsoleOutputCP() uint32 {
	r, _, _ := procGetConsoleOutputCP.Call()
	return uint32(r)
}

func setConsoleCP(cp uint32) error {
	r, _, e := procSetConsoleCP.Call(uintptr(cp))
	if r == 0 {
		return e
	}
	return nil
}

func setConsoleOutputCP(cp uint32) error {
	return windows.SetConsoleOutputCP(cp)
}

func readConsoleInput(h windows.Handle, recs []inputRecord) (int, error) {
	if len(recs) == 0 {
		return 0, nil
	}
	var n uint32
	r, _, e := procReadConsoleInputW.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&recs[0])),
		uintptr(len(recs)),
		uintptr(unsafe.Pointer(&n)),
	)
	if r == 0 {
		return 0, e
	}
	return int(n), nil
}

var (
	activeMu sync.Mutex
	active   *State
)

func setActive(s *State) {
	activeMu.Lock()
	active = s
	activeMu.Unlock()
}

func clearActive(s *State) {
	activeMu.Lock()
	if active == s {
		active = nil
	}
	activeMu.Unlock()
}

func activeState() *State {
	activeMu.Lock()
	defer activeMu.Unlock()
	return active
}
