package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Snapshot renders the screen's virtual cells as normalized text: one line per
// row, trailing spaces removed, trailing blank rows dropped. Wide cells are
// written once and skip their trailing placeholder cell.
func (s *SimulationScreen) Snapshot() string {
	width, height := s.Size()
	lines := make([]string, 0, height)
	for y := 0; y < height; y++ {
		var b strings.Builder
		for x := 0; x < width; {
			str, _, cellWidth := s.Get(x, y)
			if str == "" {
				str = " "
			}
			b.WriteString(str)
			if cellWidth <= 0 {
				cellWidth = 1
			}
			x += cellWidth
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n") + "\n"
}

// AssertGolden compares got against testdata/<name>.golden in the calling test
// package. Set UPDATE_GOLDEN=1 to refresh snapshots.
func AssertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatalf("create testdata: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden %s: %v", path, err)
		}
		return
	}
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden %s (run with UPDATE_GOLDEN=1): %v", path, err)
	}
	want := string(wantBytes)
	if got != want {
		t.Errorf("snapshot mismatch for %s\n--- want ---\n%s--- got ---\n%s", name, want, got)
	}
}

// WaitFor polls cond until it returns true or the timeout expires.
func WaitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("condition not met within %s", timeout)
}

// WaitForScreen polls until the screen snapshot contains text.
func WaitForScreen(t *testing.T, s *SimulationScreen, text string, timeout time.Duration) {
	t.Helper()
	WaitFor(t, timeout, func() bool {
		return strings.Contains(s.Snapshot(), text)
	})
}
