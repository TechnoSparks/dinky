package application

import (
	"dinky/internal/tui/dialog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingFileWithExistingParentOpensNewBuffer(t *testing.T) {
	h := newTestHarness(t)
	filename := filepath.Join(t.TempDir(), "new.txt")

	if msg := loadFile(filename); msg != "" {
		t.Fatalf("loadFile returned error %q, want none", msg)
	}
	if len(fileBuffers) != 1 {
		t.Fatalf("len(fileBuffers) = %d, want 1", len(fileBuffers))
	}
	if got := fileBuffers[0].filename; got != filename {
		t.Errorf("filename = %q, want %q", got, filename)
	}
	if fileBuffers[0].diskBaseline.exists {
		t.Error("new file should not have an existing disk baseline")
	}
	if got := h.statusBarText(); !strings.Contains(got, "New file") {
		t.Errorf("status bar = %q, want New file message", got)
	}
}

func TestLoadMissingFileWithMissingParentWarns(t *testing.T) {
	h := newTestHarness(t)
	t.Chdir(t.TempDir())
	filename := filepath.Join("missing-dir", "new.txt")

	if msg := loadFile(filename); msg != "" {
		t.Fatalf("loadFile returned error %q, want none", msg)
	}
	if len(fileBuffers) != 1 {
		t.Fatalf("len(fileBuffers) = %d, want 1", len(fileBuffers))
	}
	if got := fileBuffers[0].filename; got != filename {
		t.Errorf("filename = %q, want %q", got, filename)
	}
	want := "Directory 'missing-dir' does not exist"
	if got := h.statusBarText(); !strings.Contains(got, want) {
		t.Errorf("status bar = %q, want %q", got, want)
	}
}

func TestLoadUnreadableFileReturnsErrorWithoutBuffer(t *testing.T) {
	newTestHarness(t)
	dir := t.TempDir()

	if msg := loadFile(dir); msg == "" {
		t.Fatal("loadFile returned no error for a directory")
	}
	if len(fileBuffers) != 0 {
		t.Errorf("len(fileBuffers) = %d, want 0", len(fileBuffers))
	}
}

func TestSaveMissingDirectoryOffersCreateDirectory(t *testing.T) {
	h := newTestHarness(t)
	dir := filepath.Join(t.TempDir(), "created", "nested")
	filename := filepath.Join(dir, "file.txt")
	fb := h.open("hello", filename)
	statusBar.ShowWarning("Directory '" + dir + "' does not exist")

	writeCurrentFileBuffer()

	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}
	if len(messageDialog.Buttons) != 2 ||
		messageDialog.Buttons[0].GetLabel() != "Create Directory" ||
		messageDialog.Buttons[1].GetLabel() != "Cancel" {
		t.Fatalf("buttons = %v, want Create Directory and Cancel", buttonLabels(messageDialog))
	}

	messageDialog.OnButtonClick("Create Directory", 0)

	if modalPages.HasPage(messageDialogName) {
		t.Error("message dialog page was not removed")
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("directory %q was not created: %v", dir, err)
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("saved file could not be read: %v", err)
	}
	if got := strings.TrimSpace(string(data)); got != "hello" {
		t.Errorf("saved contents = %q, want hello", got)
	}
	if fb.buffer.Modified() {
		t.Error("buffer remained modified after successful retry")
	}
	if got := h.statusBarText(); !strings.Contains(got, "Wrote file") {
		t.Errorf("status bar = %q, want save success message", got)
	}
}

func TestSaveMissingDirectoryCancelDoesNotCreateDirectory(t *testing.T) {
	h := newTestHarness(t)
	dir := filepath.Join(t.TempDir(), "canceled")
	filename := filepath.Join(dir, "file.txt")
	h.open("hello", filename)

	writeCurrentFileBuffer()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}

	messageDialog.OnButtonClick("Cancel", 1)

	if modalPages.HasPage(messageDialogName) {
		t.Error("message dialog page was not removed")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("directory %q should not exist, stat err = %v", dir, err)
	}
}

func TestSaveMissingDirectoryEscapeCancels(t *testing.T) {
	h := newTestHarness(t)
	dir := filepath.Join(t.TempDir(), "escaped")
	filename := filepath.Join(dir, "file.txt")
	h.open("hello", filename)

	writeCurrentFileBuffer()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}

	messageDialog.OnClose()

	if modalPages.HasPage(messageDialogName) {
		t.Error("message dialog page was not removed")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("directory %q should not exist, stat err = %v", dir, err)
	}
}

func TestSaveMissingDirectoryRetryWriteFailureShowsOkDialog(t *testing.T) {
	h := newTestHarness(t)
	dir := filepath.Join(t.TempDir(), "created")
	filename := filepath.Join(dir, strings.Repeat("a", 300))
	h.open("hello", filename)

	writeCurrentFileBuffer()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}

	messageDialog.OnButtonClick("Create Directory", 0)

	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("directory %q was not created: %v", dir, err)
	}
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("retry failure did not open a message dialog")
	}
	if len(messageDialog.Buttons) != 1 || messageDialog.Buttons[0].GetLabel() != "OK" {
		t.Fatalf("buttons = %v, want only OK", buttonLabels(messageDialog))
	}
}

func TestSaveMissingDirectoryRetryChecksDiskConflict(t *testing.T) {
	h := newTestHarness(t)
	dir := filepath.Join(t.TempDir(), "race")
	filename := filepath.Join(dir, "file.txt")
	h.open("hello", filename)

	writeCurrentFileBuffer()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}

	messageDialog.OnButtonClick("Create Directory", 0)

	if len(messageDialog.Buttons) != 3 ||
		messageDialog.Buttons[0].GetLabel() != "Reload" ||
		messageDialog.Buttons[1].GetLabel() != "Overwrite" ||
		messageDialog.Buttons[2].GetLabel() != "Cancel" {
		t.Fatalf("buttons = %v, want conflict dialog", buttonLabels(messageDialog))
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "external" {
		t.Errorf("file was overwritten without confirmation: %q", got)
	}
}

func TestWriteFileBufferToFailureDoesNotChangeFilename(t *testing.T) {
	h := newTestHarness(t)
	orig := filepath.Join(t.TempDir(), "orig.txt")
	if err := os.WriteFile(orig, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	fb := h.open("hello", orig)
	target := filepath.Join(t.TempDir(), "missing", "new.txt")

	called := false
	writeFileBufferTo(fb, target, func(string) { called = true })

	if fb.filename != orig {
		t.Errorf("filename = %q, want unchanged %q", fb.filename, orig)
	}
	if called {
		t.Error("onSaved was called for a failed save")
	}
}

func TestWriteFileBufferToSuccessCallsOnSaved(t *testing.T) {
	h := newTestHarness(t)
	orig := filepath.Join(t.TempDir(), "orig.txt")
	if err := os.WriteFile(orig, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	fb := h.open("hello", orig)
	target := filepath.Join(t.TempDir(), "new.txt")

	var savedPath string
	writeFileBufferTo(fb, target, func(path string) {
		savedPath = path
		fb.filename = path
	})

	if savedPath != target {
		t.Errorf("onSaved path = %q, want %q", savedPath, target)
	}
	if fb.filename != target {
		t.Errorf("filename = %q, want %q", fb.filename, target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "hello" {
		t.Errorf("saved contents = %q, want hello", got)
	}
}

func TestRetryFileSaveForSaveAsPromptsWhenTargetAppears(t *testing.T) {
	h := newTestHarness(t)
	orig := filepath.Join(t.TempDir(), "orig.txt")
	if err := os.WriteFile(orig, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	fb := h.open("hello", orig)
	target := filepath.Join(t.TempDir(), "new.txt")
	if err := os.WriteFile(target, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}

	called := false
	retryFileSave(fb, target, func(string) { called = true })

	if len(messageDialog.Buttons) != 2 ||
		messageDialog.Buttons[0].GetLabel() != "Overwrite" ||
		messageDialog.Buttons[1].GetLabel() != "Cancel" {
		t.Fatalf("buttons = %v, want Overwrite and Cancel", buttonLabels(messageDialog))
	}
	if !messageDialog.Buttons[1].HasFocus() {
		t.Error("Cancel button should be focused by default")
	}

	messageDialog.OnButtonClick("Overwrite", 0)

	if !called {
		t.Error("onSaved was not called after overwrite")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "hello" {
		t.Errorf("saved contents = %q, want hello", got)
	}
	if fb.filename != orig {
		t.Errorf("filename = %q, want unchanged %q", fb.filename, orig)
	}
}

func TestSaveOtherErrorShowsOkDialog(t *testing.T) {
	h := newTestHarness(t)
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.open("hello", filepath.Join(blocker, "file.txt"))

	writeCurrentFileBuffer()

	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save failure did not open a message dialog")
	}
	if len(messageDialog.Buttons) != 1 || messageDialog.Buttons[0].GetLabel() != "OK" {
		t.Fatalf("buttons = %v, want only OK", buttonLabels(messageDialog))
	}
}

func buttonLabels(d *dialog.MessageDialog) []string {
	labels := make([]string, len(d.Buttons))
	for i, b := range d.Buttons {
		labels[i] = b.GetLabel()
	}
	return labels
}
