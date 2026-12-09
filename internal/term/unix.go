//go:build unix

package term

import (
	"errors"
	"io"
	"time"

	"golang.org/x/sys/unix"
	xterm "golang.org/x/term"
)

// State is a saved termios image returned by MakeRaw.
type State struct {
	fd   int
	orig *xterm.State
}

// Available reports whether this OS has a terminal backend.
func Available() bool { return true }

// IsTerminal reports whether fd is a terminal.
func IsTerminal(fd int) bool {
	return xterm.IsTerminal(fd)
}

// MakeRaw puts the terminal on fd into raw mode: no echo, non-canonical
// input, no signal generation (ISIG), and no output post-processing.
// Ctrl-C arrives as a byte so the input layer can deliver it as a key.
// External SIGINT and SIGTERM are still handled by the screen.
func MakeRaw(fd int) (*State, error) {
	orig, err := xterm.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	return &State{fd: fd, orig: orig}, nil
}

// Restore returns the terminal to the state captured by MakeRaw.
func (s *State) Restore() error {
	if s == nil || s.orig == nil {
		return nil
	}
	return xterm.Restore(s.fd, s.orig)
}

// GetSize returns the terminal width and height in cells.
func GetSize(fd int) (width, height int, err error) {
	return xterm.GetSize(fd)
}

// PixelSize returns the window size in pixels from TIOCGWINSZ. A zero
// result means the terminal did not report pixels; that is not an error.
func PixelSize(fd int) (width, height int) {
	wsz, err := unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
	if err != nil || wsz == nil {
		return 0, 0
	}
	return int(wsz.Xpixel), int(wsz.Ypixel)
}

// PollRead reads from a blocking fd, waiting up to timeout for data.
// ErrTimeout means the deadline passed. A zero-byte read is io.EOF.
// EINTR retries until the deadline so a signal is not mistaken for an
// incomplete escape sequence.
func PollRead(fd int, buf []byte, timeout time.Duration) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	deadline := time.Now().Add(timeout)
	for {
		remain := time.Until(deadline)
		if remain <= 0 {
			return 0, ErrTimeout
		}
		ms := int(remain / time.Millisecond)
		if ms < 1 {
			ms = 1
		}
		pfds := []unix.PollFd{{
			Fd:     int32(fd),
			Events: unix.POLLIN,
		}}
		n, err := unix.Poll(pfds, ms)
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return 0, err
		}
		if n == 0 {
			return 0, ErrTimeout
		}
		re := pfds[0].Revents
		if re&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0 && re&unix.POLLIN == 0 {
			return 0, io.EOF
		}
		rn, err := unix.Read(fd, buf)
		if err != nil {
			if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EWOULDBLOCK) {
				continue
			}
			return 0, err
		}
		if rn == 0 {
			return 0, io.EOF
		}
		return rn, nil
	}
}
