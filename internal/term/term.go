// Package term is the terminal-control layer: raw mode, window size, and
// timed reads.
//
// POSIX systems use golang.org/x/term for termios and golang.org/x/sys/unix
// for poll. Windows uses console modes and virtual-terminal processing.
// Other operating systems return ErrUnsupported.
package term

import "errors"

// ErrTimeout is returned by PollRead when no byte arrives before the deadline.
var ErrTimeout = errors.New("term: timeout")

// ErrUnsupported is returned on operating systems without a backend.
var ErrUnsupported = errors.New("term: unsupported platform")

// ErrNoVT is returned by MakeRaw when a Windows console refuses
// ENABLE_VIRTUAL_TERMINAL_PROCESSING. The screen turns that into
// a public error. Unix MakeRaw does not return it.
var ErrNoVT = errors.New("term: virtual terminal processing is unavailable")
