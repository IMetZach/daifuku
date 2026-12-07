package daifuku

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/IMetZach/daifuku/internal/term"
)

const (
	enterSeq = "\x1b[?1049h\x1b[?25l\x1b[0m\x1b[2J\x1b[H"
	exitSeq  = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

func openTest(t *testing.T, w, h int) (*Screen, *bytes.Buffer, *os.File) {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	s, err := Open(
		WithInput(pr),
		WithOutput(&out),
		WithSize(w, h),
		WithoutTTY(),
	)
	if err != nil {
		pr.Close()
		pw.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.Close()
		pw.Close()
		pr.Close()
	})
	return s, &out, pw
}

func readEvent(t *testing.T, s *Screen) Event {
	t.Helper()
	select {
	case ev, ok := <-s.Events():
		if !ok {
			t.Fatal("event channel closed")
		}
		return ev
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event")
		return nil
	}
}

func TestOpenHeadlessEnterSequence(t *testing.T) {
	s, out, _ := openTest(t, 20, 5)
	if got := out.String(); got != enterSeq {
		t.Fatalf("enter sequence %q", got)
	}
	w, h := s.Size()
	if w != 20 || h != 5 {
		t.Fatalf("size %dx%d", w, h)
	}
}

func TestScreenDiffAndClose(t *testing.T) {
	s, out, _ := openTest(t, 20, 5)
	s.SetString(0, 0, "Hi", Style{})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if body != "Hi" {
		t.Fatalf("diff %q", body)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if strings.TrimPrefix(out.String(), enterSeq) != "Hi" {
		t.Fatal("second flush wrote more bytes")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), exitSeq) != 1 {
		t.Fatalf("exit sequence count in %q", out.String())
	}
	if err := s.Flush(); !errors.Is(err, ErrClosed) {
		t.Fatalf("flush after close: %v", err)
	}
}

func TestDeferredCloseOnPanic(t *testing.T) {
	s, out, _ := openTest(t, 10, 4)
	func() {
		defer func() { _ = recover() }()
		defer s.Close()
		panic("boom")
	}()
	if !strings.Contains(out.String(), exitSeq) {
		t.Fatalf("panic path did not restore: %q", out.String())
	}
}

func TestSignalRestoresAndEmits(t *testing.T) {
	s, out, _ := openTest(t, 10, 4)
	s.handleSignal(syscall.SIGINT)
	ev := readEvent(t, s)
	sig, ok := ev.(SignalEvent)
	if !ok || sig.Signal != syscall.SIGINT {
		t.Fatalf("event %#v", ev)
	}
	if !strings.Contains(out.String(), exitSeq) {
		t.Fatalf("missing exit sequence in %q", out.String())
	}
	if err := s.Flush(); !errors.Is(err, ErrClosed) {
		t.Fatalf("flush after signal: %v", err)
	}
	// A second signal must not append another exit sequence.
	s.handleSignal(syscall.SIGTERM)
	if strings.Count(out.String(), "\x1b[?1049l") != 1 {
		t.Fatalf("restored more than once: %q", out.String())
	}
}

func TestApplyResize(t *testing.T) {
	s, _, _ := openTest(t, 20, 5)
	s.applyResize(40, 12)
	ev := readEvent(t, s)
	rz, ok := ev.(ResizeEvent)
	if !ok || rz.Width != 40 || rz.Height != 12 {
		t.Fatalf("event %#v", ev)
	}
	w, h := s.Size()
	if w != 40 || h != 12 {
		t.Fatalf("size %dx%d", w, h)
	}
	s.applyResize(40, 12)
	select {
	case ev := <-s.Events():
		t.Fatalf("duplicate resize %#v", ev)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestScreenKeys(t *testing.T) {
	s, _, pw := openTest(t, 20, 5)
	if _, err := pw.Write([]byte("q")); err != nil {
		t.Fatal(err)
	}
	ev := readEvent(t, s)
	key, ok := ev.(KeyEvent)
	if !ok || key.Key.Rune != 'q' || key.Key.Code != KeyRune {
		t.Fatalf("event %#v", ev)
	}

	if _, err := pw.Write([]byte{0x03}); err != nil {
		t.Fatal(err)
	}
	ev = readEvent(t, s)
	key, ok = ev.(KeyEvent)
	if !ok || !key.Key.IsCtrl('c') {
		t.Fatalf("ctrl-c %#v", ev)
	}

	if _, err := pw.Write([]byte("\x1b[A")); err != nil {
		t.Fatal(err)
	}
	ev = readEvent(t, s)
	key, ok = ev.(KeyEvent)
	if !ok || key.Key.Code != KeyUp {
		t.Fatalf("up %#v", ev)
	}
	select {
	case extra := <-s.Events():
		t.Fatalf("unexpected extra event %#v", extra)
	case <-time.After(120 * time.Millisecond):
	}
}

func TestMouseTrackingIsOptIn(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	var out bytes.Buffer
	s, err := Open(WithInput(pr), WithOutput(&out), WithSize(20, 5), WithoutTTY(), WithProfile("kitty"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "1006") || strings.Contains(out.String(), "1002") {
		t.Fatalf("default kitty session enabled mouse: %q", out.String())
	}
	s.Close()
	if strings.Contains(out.String(), "1006") {
		t.Fatalf("exit disabled mouse that was never enabled: %q", out.String())
	}

	out.Reset()
	s, err = Open(WithInput(pr), WithOutput(&out), WithSize(20, 5), WithoutTTY(), WithProfile("kitty"), WithMouse(MouseButtons))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[?1002h\x1b[?1006h") {
		t.Fatalf("button tracking missing: %q", out.String())
	}
	s.Close()
	if !strings.Contains(out.String(), "\x1b[?1006l") {
		t.Fatalf("mouse was not disabled on exit: %q", out.String())
	}

	out.Reset()
	s, err = Open(WithInput(pr), WithOutput(&out), WithSize(20, 5), WithoutTTY(), WithProfile("kitty"), WithMouse(MouseAny))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[?1003h\x1b[?1006h") {
		t.Fatalf("any-event tracking missing: %q", out.String())
	}
	s.Close()

	out.Reset()
	s, err = Open(WithInput(pr), WithOutput(&out), WithSize(20, 5), WithoutTTY(), WithProfile("linux"), WithMouse(MouseButtons))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "1006") {
		t.Fatalf("linux enabled SGR mouse: %q", out.String())
	}
	s.Close()
}

func TestScreenMousePasteFocus(t *testing.T) {
	s, _, pw := openTest(t, 20, 8)
	if _, err := pw.Write([]byte("\x1b[<0;2;3M")); err != nil {
		t.Fatal(err)
	}
	ev := readEvent(t, s)
	me, ok := ev.(MouseEvent)
	if !ok || me.Action != MousePress || me.X != 1 || me.Y != 2 || me.Button != ButtonLeft {
		t.Fatalf("%#v", ev)
	}
	if _, err := pw.Write([]byte("\x1b[200~yo\x1b[201~")); err != nil {
		t.Fatal(err)
	}
	ev = readEvent(t, s)
	paste, ok := ev.(PasteEvent)
	if !ok || paste.Text != "yo" {
		t.Fatalf("%#v", ev)
	}
	if _, err := pw.Write([]byte("\x1b[I")); err != nil {
		t.Fatal(err)
	}
	ev = readEvent(t, s)
	focus, ok := ev.(FocusEvent)
	if !ok || !focus.Focused {
		t.Fatalf("%#v", ev)
	}
}

func TestScreenLoneEscape(t *testing.T) {
	s, _, pw := openTest(t, 10, 3)
	if _, err := pw.Write([]byte{0x1b}); err != nil {
		t.Fatal(err)
	}
	ev := readEvent(t, s)
	key, ok := ev.(KeyEvent)
	if !ok || key.Key.Code != KeyEscape {
		t.Fatalf("escape %#v", ev)
	}
}

func TestOpenRequiresTerminal(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	_, err = Open(WithInput(pr), WithOutput(io.Discard))
	if !term.Available() {
		if !errors.Is(err, ErrUnsupportedOS) {
			t.Fatalf("got %v", err)
		}
		return
	}
	if !errors.Is(err, ErrNotATerminal) {
		t.Fatalf("got %v", err)
	}
}

func TestOpenRejectsNonFileInput(t *testing.T) {
	_, err := Open(WithInput(strings.NewReader("x")), WithOutput(io.Discard), WithoutTTY())
	if err == nil || !strings.Contains(err.Error(), "*os.File") {
		t.Fatalf("got %v", err)
	}
}

func TestOpenRejectsBadSize(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	_, err = Open(WithInput(pr), WithOutput(io.Discard), WithSize(0, 10), WithoutTTY())
	if err == nil {
		t.Fatal("expected size error")
	}
}

func TestNilClose(t *testing.T) {
	var s *Screen
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}
