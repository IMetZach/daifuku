//go:build darwin

package daifuku

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

func openPTY() (master, slave *os.File, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	// Opening /dev/ptmx and reading the slave name with TIOCPTYGNAME is
	// enough on macOS. Grant/unlock ioctls are not required for a slave
	// opened by the same process, and a mismatched request would fail the
	// pty tests on CI.
	name, err := ptsnameDarwin(master)
	if err != nil {
		master.Close()
		return nil, nil, err
	}
	slave, err = os.OpenFile(name, os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("open slave: %w", err)
	}
	return master, slave, nil
}

func ptsnameDarwin(master *os.File) (string, error) {
	// TIOCPTYGNAME packs a 128-byte output buffer into the request.
	buf := make([]byte, 128)
	_, _, errno := unix.Syscall(
		unix.SYS_IOCTL,
		uintptr(master.Fd()),
		uintptr(unix.TIOCPTYGNAME),
		uintptr(unsafe.Pointer(&buf[0])),
	)
	if errno != 0 {
		return "", fmt.Errorf("TIOCPTYGNAME: %w", errno)
	}
	for i, c := range buf {
		if c == 0 {
			if i == 0 {
				return "", fmt.Errorf("TIOCPTYGNAME returned an empty name")
			}
			return string(buf[:i]), nil
		}
	}
	return "", fmt.Errorf("TIOCPTYGNAME was not NUL-terminated")
}
