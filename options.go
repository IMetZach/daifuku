package daifuku

import (
	"io"
	"time"
)

type config struct {
	in           io.Reader
	out          io.Writer
	width        int
	height       int
	sizeSet      bool
	manage       bool
	profile      string
	queryTimeout time.Duration
	querySet     bool
	mouse        MouseTracking
	mouseSet     bool
	grapheme     bool
	graphemeSet  bool
}

// Option configures Open.
type Option func(*config)

// WithInput replaces stdin. r must be an *os.File so the input loop can
// poll it and shut down without abandoning a blocked read. os.Stdin and
// either end of an os.Pipe both qualify. A nil r is ignored.
func WithInput(r io.Reader) Option {
	return func(c *config) {
		if r != nil {
			c.in = r
		}
	}
}

// WithOutput replaces stdout. A nil w is ignored.
func WithOutput(w io.Writer) Option {
	return func(c *config) {
		if w != nil {
			c.out = w
		}
	}
}

// WithSize sets the initial grid size in cells and skips the window-size
// probe. Both dimensions must be positive. On a real terminal, a later
// SIGWINCH still replaces this size.
func WithSize(width, height int) Option {
	return func(c *config) {
		c.width = width
		c.height = height
		c.sizeSet = true
	}
}

// MouseTracking selects pointer reporting on profiles that support SGR 1006.
// Reporting is off until WithMouse is passed.
type MouseTracking int

const (
	// MouseButtons is button-event tracking (1002): press, release, and drag.
	MouseButtons MouseTracking = iota
	// MouseAny adds motion with no button down (1003).
	MouseAny
	// MouseOff leaves reporting disabled. That is also the default when
	// WithMouse is omitted.
	MouseOff
)

// WithMouse enables SGR mouse reporting. Without it, Open does not change
// mouse modes, so the terminal keeps text selection and copy-paste.
// MouseButtons enables 1002 and 1006. MouseAny enables 1003 and 1006.
// The Linux console and GNU screen do not support SGR mouse, so WithMouse
// leaves them off.
func WithMouse(mode MouseTracking) Option {
	return func(c *config) {
		c.mouse = mode
		c.mouseSet = true
	}
}

// WithProfile forces a profile name (kitty, xterm, tmux, linux, …).
// It is the API form of DAIFUKU_PROFILE and wins over the environment.
// Unknown names are ignored.
func WithProfile(name string) Option {
	return func(c *config) {
		c.profile = name
	}
}

// WithGraphemeClustering overrides the profile's width mode. True measures
// grapheme clusters (a ZWJ family is one cell). False measures each code
// point, which is where a terminal that does not cluster leaves the cursor.
// The override wins over both the profile default and a mode-2027 reply.
func WithGraphemeClustering(on bool) Option {
	return func(c *config) {
		c.grapheme = on
		c.graphemeSet = true
	}
}

// WithQueryTimeout caps terminal identity queries. Zero disables them.
// A negative duration, or omitting the option, uses the default budget
// (80ms). Queries never wait longer than this, even if the terminal is silent.
func WithQueryTimeout(d time.Duration) Option {
	return func(c *config) {
		c.queryTimeout = d
		c.querySet = true
	}
}

// WithoutTTY skips raw mode, signal handlers, and the terminal check.
// Escape sequences are still written to the output, so tests can assert
// them. Use this with WithInput, WithOutput, and WithSize.
func WithoutTTY() Option {
	return func(c *config) {
		c.manage = false
	}
}
