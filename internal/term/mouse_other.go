//go:build !windows

package term

// EnableMouse is a no-op off Windows. Unix mouse tracking is the escape
// sequences the profile writes, not a console mode.
func EnableMouse(fd int, on, motion bool) error { return nil }
