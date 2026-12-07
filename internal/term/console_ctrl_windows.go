//go:build windows

package term

import (
	"sync"

	"golang.org/x/sys/windows"
)

// ConsoleSignal is a console control event. It implements os.Signal so the
// screen can deliver it on the same path as SIGINT.
type ConsoleSignal uint32

const (
	// CtrlC is CTRL_C_EVENT. Raw mode disables processed input, so a typed
	// Ctrl-C is usually a key instead. The event still arrives from some hosts.
	CtrlC ConsoleSignal = 0
	// CtrlBreak is CTRL_BREAK_EVENT.
	CtrlBreak ConsoleSignal = 1
	// CtrlClose is CTRL_CLOSE_EVENT, sent when the console window closes.
	CtrlClose ConsoleSignal = 2
	// CtrlLogoff is CTRL_LOGOFF_EVENT.
	CtrlLogoff ConsoleSignal = 5
	// CtrlShutdown is CTRL_SHUTDOWN_EVENT.
	CtrlShutdown ConsoleSignal = 6
)

// Signal marks ConsoleSignal as an os.Signal.
func (ConsoleSignal) Signal() {}

// String returns a short name for logs.
func (s ConsoleSignal) String() string {
	switch s {
	case CtrlC:
		return "ctrl-c"
	case CtrlBreak:
		return "ctrl-break"
	case CtrlClose:
		return "ctrl-close"
	case CtrlLogoff:
		return "ctrl-logoff"
	case CtrlShutdown:
		return "ctrl-shutdown"
	default:
		return "console-control"
	}
}

var (
	ctrlMu      sync.Mutex
	ctrlCh      chan<- ConsoleSignal
	ctrlOnce    sync.Once
	ctrlHandler uintptr
)

func installCtrlHandler() {
	ctrlOnce.Do(func() {
		ctrlHandler = windows.NewCallback(func(ctrl uintptr) uintptr {
			onConsoleCtrl(ConsoleSignal(ctrl))
			return 1
		})
		_, _, _ = procSetConsoleCtrlHandler.Call(ctrlHandler, 1)
	})
}

func onConsoleCtrl(sig ConsoleSignal) {
	if s := activeState(); s != nil {
		_ = s.Restore()
	}
	ctrlMu.Lock()
	ch := ctrlCh
	ctrlMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- sig:
	default:
	}
}

// NotifyConsole registers ch for control events and returns a stop function.
// The handler stays installed for the process. Stop only detaches ch.
func NotifyConsole(ch chan<- ConsoleSignal) func() {
	installCtrlHandler()
	ctrlMu.Lock()
	ctrlCh = ch
	ctrlMu.Unlock()
	return func() {
		ctrlMu.Lock()
		if ctrlCh == ch {
			ctrlCh = nil
		}
		ctrlMu.Unlock()
	}
}
