//go:build !unix && !windows

package term

import (
	"fmt"
	"runtime"
	"time"
)

// State is an empty placeholder on operating systems without a backend.
type State struct{}

// Available reports false when this OS has no backend.
func Available() bool { return false }

// IsTerminal reports false when this OS has no backend.
func IsTerminal(fd int) bool { return false }

// MakeRaw returns ErrUnsupported. Windows needs a console-mode backend;
// see docs/architecture.md.
func MakeRaw(fd int) (*State, error) {
	return nil, fmt.Errorf("%w (%s)", ErrUnsupported, runtime.GOOS)
}

// Restore is a no-op on operating systems without a backend.
func (s *State) Restore() error { return nil }

// GetSize returns ErrUnsupported.
func GetSize(fd int) (int, int, error) {
	return 0, 0, fmt.Errorf("%w (%s)", ErrUnsupported, runtime.GOOS)
}

// PixelSize reports no pixel size on operating systems without a backend.
func PixelSize(fd int) (int, int) { return 0, 0 }

// PollRead returns ErrUnsupported.
func PollRead(fd int, buf []byte, timeout time.Duration) (int, error) {
	return 0, fmt.Errorf("%w (%s)", ErrUnsupported, runtime.GOOS)
}
