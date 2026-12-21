//go:build unix

package daifuku

import (
	"bytes"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestConcurrentSignalShutdown races SIGINT, SIGTERM, SIGWINCH, resize, and
// Close. The input loop must not close Events while the signal watcher is
// still sending.
func TestConcurrentSignalShutdown(t *testing.T) {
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

	for i := 0; i < 25; i++ {
		runSignalShutdownCycle(t, i)
	}
}

func runSignalShutdownCycle(t *testing.T, i int) {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()

	var out bytes.Buffer
	s, err := Open(
		WithInput(pr),
		WithOutput(&out),
		WithSize(20, 5),
		WithoutTTY(),
	)
	if err != nil {
		t.Fatal(err)
	}
	// WithoutTTY skips handlers so ordinary tests can run off a terminal.
	// Install the real watcher here to exercise SIGINT, SIGTERM, and SIGWINCH.
	s.startSignals()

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
			_ = syscall.Kill(pid, syscall.SIGWINCH)
			if n%2 == 0 {
				_ = syscall.Kill(pid, syscall.SIGINT)
			} else {
				_ = syscall.Kill(pid, syscall.SIGTERM)
			}
			n++
		}
	}()

	time.Sleep(time.Duration(i%4) * time.Millisecond)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	close(done)

	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown goroutines did not finish")
	}

	select {
	case _, ok := <-s.Events():
		if ok {
			t.Fatal("event remained after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Events was not closed after signal shutdown")
	}
}
