//go:build linux || darwin

package daifuku

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestMain(m *testing.M) {
	switch os.Getenv("DAIFUKU_PTY_CHILD") {
	case "":
		os.Exit(m.Run())
	case "demo":
		os.Exit(ptyChildDemo())
	case "panic":
		ptyChildPanic()
		os.Exit(0)
	case "signal":
		os.Exit(ptyChildSignal())
	case "race":
		os.Exit(ptyChildShutdownRace())
	default:
		fmt.Fprintln(os.Stderr, "unknown DAIFUKU_PTY_CHILD")
		os.Exit(2)
	}
}

func ptyChildDemo() int {
	scr, err := Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		return 2
	}
	defer scr.Close()
	scr.SetString(0, 0, "pty-ok", Style{})
	if err := scr.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "flush: %v\n", err)
		return 3
	}
	timeout := time.After(4 * time.Second)
	for {
		select {
		case <-timeout:
			fmt.Fprintln(os.Stderr, "timeout")
			return 4
		case ev, ok := <-scr.Events():
			if !ok {
				return 0
			}
			switch ev := ev.(type) {
			case ResizeEvent:
				scr.Clear()
				scr.SetString(0, 0, fmt.Sprintf("size %dx%d", ev.Width, ev.Height), Style{})
				if err := scr.Flush(); err != nil {
					fmt.Fprintf(os.Stderr, "flush: %v\n", err)
					return 5
				}
			case KeyEvent:
				if ev.Key.Code == KeyRune && ev.Key.Mod == 0 && ev.Key.Rune == 'q' {
					return 0
				}
			case SignalEvent:
				return 0
			}
		}
	}
}

func ptyChildPanic() {
	scr, err := Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		os.Exit(2)
	}
	defer scr.Close()
	scr.SetString(0, 0, "panic-ok", Style{})
	if err := scr.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "flush: %v\n", err)
		os.Exit(3)
	}
	panic("boom")
}

func ptyChildSignal() int {
	scr, err := Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		return 2
	}
	defer scr.Close()
	scr.SetString(0, 0, "sig-ok", Style{})
	if err := scr.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "flush: %v\n", err)
		return 3
	}
	timeout := time.After(4 * time.Second)
	for {
		select {
		case <-timeout:
			fmt.Fprintln(os.Stderr, "timeout")
			return 4
		case ev, ok := <-scr.Events():
			if !ok {
				return 0
			}
			if _, ok := ev.(SignalEvent); ok {
				return 0
			}
		}
	}
}

func TestPTYRoundTrip(t *testing.T) {
	out := startPTYChild(t, "demo", 80, 24)
	waitOutput(t, out, "pty-ok", 3*time.Second)

	setWinsize(t, out.master, 40, 12)
	if err := out.cmd.Process.Signal(syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	// The diff skips cells that are already blank, so the space in
	// "size 40x12" is a cursor move rather than a literal 0x20.
	waitOutput(t, out, "size", 3*time.Second)
	waitOutput(t, out, "40x12", 3*time.Second)

	if _, err := out.master.Write([]byte{'q'}); err != nil {
		t.Fatal(err)
	}
	out.wait(t, 0)
	if !strings.Contains(out.String(), exitSeq) {
		t.Fatalf("missing exit sequence in %q", out.String())
	}
	if !strings.Contains(out.String(), enterSeq) {
		t.Fatalf("missing enter sequence in %q", out.String())
	}
}

func TestPTYPanicRestores(t *testing.T) {
	out := startPTYChild(t, "panic", 80, 24)
	waitOutput(t, out, "panic-ok", 3*time.Second)
	err := out.waitErr(t)
	if err == nil {
		t.Fatal("panic child exited 0")
	}
	if !strings.Contains(out.String(), exitSeq) {
		t.Fatalf("panic did not restore: %q", out.String())
	}
}

func TestPTYSignalRestores(t *testing.T) {
	out := startPTYChild(t, "signal", 80, 24)
	waitOutput(t, out, "sig-ok", 3*time.Second)
	if err := out.cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	out.wait(t, 0)
	if !strings.Contains(out.String(), exitSeq) {
		t.Fatalf("signal did not restore: %q", out.String())
	}
}

func ptyChildShutdownRace() int {
	scr, err := Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		return 2
	}
	scr.SetString(0, 0, "race-ok", Style{})
	if err := scr.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "flush: %v\n", err)
		_ = scr.Close()
		return 3
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		timeout := time.After(4 * time.Second)
		for {
			select {
			case <-timeout:
				_ = scr.Close()
				return
			case ev, ok := <-scr.Events():
				if !ok {
					_ = scr.Close()
					return
				}
				if _, ok := ev.(SignalEvent); ok {
					_ = scr.Close()
					return
				}
			}
		}
	}()
	<-done
	return 0
}

func TestPTYConcurrentSignalShutdown(t *testing.T) {
	for i := 0; i < 8; i++ {
		out := startPTYChild(t, "race", 80, 24)
		waitOutput(t, out, "race-ok", 3*time.Second)
		deadline := time.Now().Add(150 * time.Millisecond)
		for time.Now().Before(deadline) {
			setWinsize(t, out.master, 40+i%5, 12+i%3)
			_ = out.cmd.Process.Signal(syscall.SIGWINCH)
		}
		sig := syscall.SIGINT
		if i%2 == 1 {
			sig = syscall.SIGTERM
		}
		if err := out.cmd.Process.Signal(sig); err != nil {
			t.Fatal(err)
		}
		// Keep resizing while the child restores the terminal and Close
		// races the signal watcher against Events shutdown.
		for j := 0; j < 10; j++ {
			setWinsize(t, out.master, 50+j, 15)
			_ = out.cmd.Process.Signal(syscall.SIGWINCH)
		}
		out.wait(t, 0)
		if !strings.Contains(out.String(), exitSeq) {
			t.Fatalf("shutdown race did not restore: %q", out.String())
		}
	}
}

type ptyChild struct {
	master *os.File
	cmd    *exec.Cmd
	mu     sync.Mutex
	buf    bytes.Buffer
	done   chan struct{}
	reaped bool
}

func startPTYChild(t *testing.T, mode string, cols, rows int) *ptyChild {
	t.Helper()
	master, slave, err := openPTY()
	if err != nil {
		t.Skipf("pty unavailable: %v", err)
	}
	if err := unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	}); err != nil {
		slave.Close()
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "DAIFUKU_PTY_CHILD="+mode, "TERM=xterm-256color")
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
		Ctty:    0,
	}
	if err := cmd.Start(); err != nil {
		slave.Close()
		t.Fatal(err)
	}
	slave.Close()

	child := &ptyChild{master: master, cmd: cmd, done: make(chan struct{})}
	go func() {
		defer close(child.done)
		buf := make([]byte, 1024)
		for {
			n, err := master.Read(buf)
			if n > 0 {
				child.mu.Lock()
				child.buf.Write(buf[:n])
				child.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		if !child.reaped && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			child.reaped = true
		}
		_ = master.Close()
		<-child.done
	})
	return child
}

func (p *ptyChild) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.buf.String()
}

func (p *ptyChild) wait(t *testing.T, code int) {
	t.Helper()
	err := p.waitErr(t)
	if code == 0 && err != nil {
		t.Fatalf("exit: %v\noutput: %q", err, p.String())
	}
	if code != 0 && err == nil {
		t.Fatalf("exit 0, want %d\noutput: %q", code, p.String())
	}
}

func (p *ptyChild) waitErr(t *testing.T) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- p.cmd.Wait() }()
	select {
	case err := <-done:
		p.reaped = true
		select {
		case <-p.done:
		case <-time.After(time.Second):
		}
		return err
	case <-time.After(5 * time.Second):
		_ = p.cmd.Process.Kill()
		err := <-done
		p.reaped = true
		t.Fatalf("child timed out: %v\noutput: %q", err, p.String())
		return err
	}
}

func waitOutput(t *testing.T, child *ptyChild, sub string, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if strings.Contains(child.String(), sub) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q\noutput: %q", sub, child.String())
}

func setWinsize(t *testing.T, master *os.File, cols, rows int) {
	t.Helper()
	err := unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	})
	if err != nil {
		t.Fatal(err)
	}
}
