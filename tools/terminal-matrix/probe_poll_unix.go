//go:build unix

package main

import (
	"time"

	"golang.org/x/sys/unix"
)

// readBudget waits up to budget for bytes on a tty. A read deadline is not
// reliable on every pty, so this polls.
func readBudget(fd int, budget time.Duration) []byte {
	var buf []byte
	tmp := make([]byte, 256)
	deadline := time.Now().Add(budget)
	for {
		remain := time.Until(deadline)
		if remain <= 0 {
			break
		}
		ms := int(remain.Milliseconds())
		if ms < 1 {
			ms = 1
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, ms)
		if n <= 0 || err != nil {
			break
		}
		nread, rerr := unix.Read(fd, tmp)
		if nread > 0 {
			buf = append(buf, tmp[:nread]...)
		}
		if nread == 0 || rerr != nil {
			break
		}
	}
	return buf
}
