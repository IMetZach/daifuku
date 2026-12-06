package daifuku

import "io"

type config struct {
	in      io.Reader
	out     io.Writer
	width   int
	height  int
	sizeSet bool
	manage  bool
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

// WithoutTTY skips raw mode, signal handlers, and the terminal check.
// Escape sequences are still written to the output, so tests can assert
// them. Use this with WithInput, WithOutput, and WithSize.
func WithoutTTY() Option {
	return func(c *config) {
		c.manage = false
	}
}
