//go:build linux || darwin

package daifuku

import (
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestPTYScreenConcurrentResizeAndClose(t *testing.T) {
	guard := make(chan os.Signal, 32)
	signal.Notify(guard, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)
	defer signal.Stop(guard)
	stopGuard := make(chan struct{})
	defer close(stopGuard)
	go func() {
		for {
			select {
			case <-guard:
			case <-stopGuard:
				return
			}
		}
	}()

	for i := 0; i < 10; i++ {
		master, slave, err := openPTY()
		if err != nil {
			t.Skipf("pty unavailable: %v", err)
		}
		if err := unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
			Row: 24,
			Col: 80,
		}); err != nil {
			master.Close()
			slave.Close()
			t.Fatal(err)
		}

		drained := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, master)
			close(drained)
		}()

		s, err := Open(
			WithInput(slave),
			WithOutput(slave),
			WithQueryTimeout(0),
		)
		if err != nil {
			master.Close()
			slave.Close()
			t.Fatal(err)
		}

		done := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				case _, ok := <-s.Events():
					if !ok {
						return
					}
				}
			}
		}()
		go func() {
			defer wg.Done()
			pid := os.Getpid()
			n := 0
			for {
				select {
				case <-done:
					return
				default:
				}
				_ = unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
					Row: uint16(12 + n%6),
					Col: uint16(40 + n%8),
				})
				_ = syscall.Kill(pid, syscall.SIGWINCH)
				if n%2 == 0 {
					_ = syscall.Kill(pid, syscall.SIGINT)
				} else {
					_ = syscall.Kill(pid, syscall.SIGTERM)
				}
				n++
			}
		}()

		time.Sleep(time.Duration(i%3) * time.Millisecond)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		close(done)
		wg.Wait()

		_ = slave.Close()
		_ = master.Close()
		select {
		case <-drained:
		case <-time.After(2 * time.Second):
			t.Fatal("pty drain did not finish")
		}
	}
}
