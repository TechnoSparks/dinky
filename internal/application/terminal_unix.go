//go:build unix

package application

import "syscall"

// drainInput discards all bytes currently waiting to be read from fd.
// fd must be non-blocking.
func drainInput(fd int) {
	buf := make([]byte, 256)
	for {
		n, err := syscall.Read(fd, buf)
		if err == syscall.EINTR {
			continue
		}
		if err != nil || n <= 0 {
			return
		}
	}
}

// flushTerminalInput discards any pending terminal input. This clears escape
// sequences (such as mouse reports) that arrived while the screen was shutting
// down, before the shell has a chance to read and echo them.
func flushTerminalInput() {
	fd, err := syscall.Open("/dev/tty", syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return
	}
	defer syscall.Close(fd)
	drainInput(fd)
}
