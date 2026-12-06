package daifuku

import "errors"

var (
	// ErrNotATerminal is returned when Open needs a real terminal and
	// the input file is not one. Tests and embedded writers pass
	// WithoutTTY and supply their own input and output.
	ErrNotATerminal = errors.New("daifuku: not a terminal")

	// ErrClosed is returned by Flush after Close or after a signal has
	// already restored the terminal.
	ErrClosed = errors.New("daifuku: screen is closed")

	// ErrUnsupportedOS is returned by Open on operating systems that do
	// not have a terminal backend yet. Windows is the expected case.
	ErrUnsupportedOS = errors.New("daifuku: terminal control is not implemented on this operating system")
)
