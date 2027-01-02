package application

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHandleOpenFileUsesActiveTabDirectory(t *testing.T) {
	h := newTestHarness(t)
	dir := t.TempDir()
	filename := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(filename, []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.open("notes", filename)

	handleOpenFile()

	if fileDialog == nil {
		t.Fatal("handleOpenFile did not create the file dialog")
	}
	if got := filepath.Clean(fileDialog.DirectoryField.GetText()); got != filepath.Clean(dir) {
		t.Errorf("DirectoryField = %q, want active tab directory %q", got, dir)
	}
	if got := fileDialog.FilenameField.GetText(); got != "" {
		t.Errorf("FilenameField = %q, want empty", got)
	}
}

func TestHandleOpenFileFallsBackToCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		setupTab func(h *testHarness)
	}{
		{
			name:     "no active tab",
			setupTab: func(*testHarness) {},
		},
		{
			name: "active tab has no filename",
			setupTab: func(h *testHarness) {
				h.open("", "")
			},
		},
		{
			name: "active tab directory does not exist",
			setupTab: func(h *testHarness) {
				h.open("", filepath.Join(t.TempDir(), "missing", "file.txt"))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHarness(t)
			tc.setupTab(h)

			handleOpenFile()

			if fileDialog == nil {
				t.Fatal("handleOpenFile did not create the file dialog")
			}
			if got := filepath.Clean(fileDialog.DirectoryField.GetText()); got != filepath.Clean(cwd) {
				t.Errorf("DirectoryField = %q, want CWD %q", got, cwd)
			}
		})
	}
}
