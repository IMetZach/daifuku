// Package term is the terminal-control layer: raw mode, window size, and
// timed reads.
//
// POSIX systems (linux, darwin, and other Unix) use golang.org/x/term for
// termios and golang.org/x/sys/unix for poll. Other operating systems,
// including Windows, return ErrUnsupported. A Windows backend needs console
// modes and window-size input records; see docs/architecture.md.
package term

import "errors"

// ErrTimeout is returned by PollRead when no byte arrives before the deadline.
var ErrTimeout = errors.New("term: timeout")

// ErrUnsupported is returned on operating systems without a backend.
var ErrUnsupported = errors.New("term: unsupported platform")
