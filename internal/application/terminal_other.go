//go:build !unix

package application

// flushTerminalInput is a no-op on non-Unix platforms.
func flushTerminalInput() {}
