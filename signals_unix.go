//go:build unix

package daifuku

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/IMetZach/daifuku/internal/term"
)

// startSignals installs process-wide handlers before Open returns, so a
// signal that arrives immediately after Open is not lost.
func (s *Screen) startSignals() {
	s.sigs = make(chan os.Signal, 4)
	signal.Notify(s.sigs, syscall.SIGWINCH, syscall.SIGINT, syscall.SIGTERM)
	s.wg.Add(1)
	s.signalsWG.Add(1)
	go s.watchSignals()
}

func (s *Screen) watchSignals() {
	defer s.wg.Done()
	defer s.signalsWG.Done()
	defer s.recoverRestore()
	defer signal.Stop(s.sigs)
	for {
		select {
		case <-s.quit:
			return
		case sig := <-s.sigs:
			switch sig {
			case syscall.SIGWINCH:
				w, h, err := term.GetSize(s.fd)
				if err != nil || w < 1 || h < 1 {
					continue
				}
				s.applyResize(w, h)
			case syscall.SIGINT, syscall.SIGTERM:
				// Restore before delivering the event. If the program
				// ignores the event, the terminal is already usable.
				s.handleSignal(sig)
			}
		}
	}
}
