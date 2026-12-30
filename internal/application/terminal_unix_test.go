//go:build unix

package application

import (
	"os"
	"syscall"
	"testing"
)

func TestDrainInput(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	fd := int(r.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("garbage\x1b[<35;76;54M")); err != nil {
		t.Fatal(err)
	}

	drainInput(fd)

	// Bytes written after draining must still be readable.
	if _, err := w.Write([]byte("ok")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 8)
	n, err := syscall.Read(fd, buf)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(buf[:n]); got != "ok" {
		t.Fatalf("after drain read %q, want %q", got, "ok")
	}
}
