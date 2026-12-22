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
	graphics     GraphicsProto
	graphicsSet  bool
	tick         time.Duration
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

// GraphicsProto selects the pixel protocol Open will use.
type GraphicsProto int

const (
	// GraphicsNone leaves pictures to the text blitters. It is also what
	// Info reports when no protocol was detected.
	GraphicsNone GraphicsProto = iota
	// GraphicsKitty is the Kitty graphics protocol: transmit, place,
	// delete, z-index, and chunked base64. Inside tmux the screen uses
	// Unicode placeholders and a passthrough wrapper.
	GraphicsKitty
	// GraphicsSixel is DEC Sixel with a palette built in pure Go.
	GraphicsSixel
	// GraphicsITerm2 is OSC 1337 inline images. WezTerm accepts it too.
	GraphicsITerm2
	// GraphicsAuto queries the terminal and otherwise uses the profile.
	// Omitting WithGraphics does the same thing.
	GraphicsAuto
)

// String is the protocol name, for logs and the graphics example.
func (g GraphicsProto) String() string {
	switch g {
	case GraphicsKitty:
		return "kitty"
	case GraphicsSixel:
		return "sixel"
	case GraphicsITerm2:
		return "iterm2"
	case GraphicsAuto:
		return "auto"
	default:
		return "none"
	}
}

// WithGraphics forces a pixel protocol or turns pixel graphics off.
// GraphicsAuto, and omitting the option, query the terminal and fall
// back to the profile. An explicit value wins over both, the same way
// WithGraphemeClustering wins over the width probe. Forcing a protocol
// the terminal does not implement will write sequences it may ignore
// or print. GNU screen stays on text blitters unless this option names
// a protocol; that override is not wrapped, and screen does not pass
// the sequences through reliably.
func WithGraphics(p GraphicsProto) Option {
	return func(c *config) {
		c.graphics = p
		c.graphicsSet = true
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

// WithTick delivers TickEvent on Events every d. A non-positive duration
// is ignored. Without this option the screen never emits ticks, so an
// idle application does not wake. The first tick arrives after d, not
// immediately.
func WithTick(d time.Duration) Option {
	return func(c *config) {
		if d > 0 {
			c.tick = d
		}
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
