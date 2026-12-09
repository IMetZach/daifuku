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
	// not have a terminal backend. Windows, Linux, and macOS have one.
	ErrUnsupportedOS = errors.New("daifuku: terminal control is not implemented on this operating system")

	// ErrNoVirtualTerminal is returned by Open when a Windows console
	// cannot enable virtual-terminal processing. The renderer writes
	// escape sequences, so a legacy console would show those bytes as
	// text. Windows 10 version 1511 and later, Windows Terminal, and
	// current conhost support the mode. Output that is not a console,
	// such as a pipe, is left unchanged.
	ErrNoVirtualTerminal = errors.New("daifuku: virtual terminal processing is not available")

	// ErrNoGraphics is returned by PutImage when the screen has no pixel
	// protocol. The caller draws with a text blitter instead.
	ErrNoGraphics = errors.New("daifuku: no pixel graphics protocol")

	// ErrBadImage is returned by PutImage when the pixel buffer is empty,
	// does not match PixW and PixH, or is larger than the screen will store.
	ErrBadImage = errors.New("daifuku: image pixel buffer has the wrong size")
)
