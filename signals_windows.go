//go:build windows

package daifuku

import (
	"time"

	"github.com/IMetZach/daifuku/internal/term"
)

// startSignals watches console control events and the window size. Windows
// has no SIGWINCH, so the size is polled. Ctrl-Break, close, logoff, and
// shutdown restore the console and arrive as SignalEvent. A typed Ctrl-C is
// a KeyEvent because raw mode turns processed input off; CTRL_C_EVENT is
// still delivered when a host sends it.
func (s *Screen) startSignals() {
	s.wg.Add(1)
	s.signalsWG.Add(1)
	go s.watchConsole()
}

func (s *Screen) watchConsole() {
	defer s.wg.Done()
	defer s.signalsWG.Done()
	defer s.recoverRestore()
	ch := make(chan term.ConsoleSignal, 4)
	stop := term.NotifyConsole(ch)
	defer stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	lastW, lastH, _ := term.GetSize(s.fd)
	for {
		select {
		case <-s.quit:
			return
		case sig := <-ch:
			s.handleSignal(sig)
		case <-tick.C:
			w, h, err := term.GetSize(s.fd)
			if err != nil || w < 1 || h < 1 {
				continue
			}
			if w == lastW && h == lastH {
				continue
			}
			lastW, lastH = w, h
			s.applyResize(w, h)
		}
	}
}
