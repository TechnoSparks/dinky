package application

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sedwards2009/smidgen/micro/buffer"
)

func newTempFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// overwriteTempFile changes a file's contents and guarantees the modification
// time moves forward so the test does not depend on filesystem timestamp
// granularity.
func overwriteTempFile(t *testing.T, path, contents string) {
	t.Helper()
	previous, _ := os.Stat(path)
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	modTime := time.Now()
	if previous != nil && !modTime.After(previous.ModTime()) {
		modTime = previous.ModTime().Add(time.Second)
	}
	if err := os.Chtimes(path, modTime, modTime); err != nil {
		t.Fatal(err)
	}
}

func requireChangeDialog(t *testing.T) {
	t.Helper()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("file change dialog was not shown")
	}
	if len(messageDialog.Buttons) != 2 {
		t.Fatalf("dialog has %d buttons, want 2", len(messageDialog.Buttons))
	}
	if got := messageDialog.Buttons[0].GetLabel(); got != "Reload" {
		t.Errorf("first button = %q, want Reload", got)
	}
	if got := messageDialog.Buttons[1].GetLabel(); got != "Dismiss" {
		t.Errorf("second button = %q, want Dismiss", got)
	}
}

func TestExternalChangeReloadAndDismiss(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "one\n")
	fb := h.open("one\n", path)

	checkForExternalFileChanges()
	if modalPages.HasPage(messageDialogName) {
		t.Fatal("dialog shown without any external change")
	}

	overwriteTempFile(t, path, "two\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)

	messageDialog.OnButtonClick("Reload", 0)
	if got := h.text(); got != "two\n" {
		t.Errorf("buffer after reload = %q, want %q", got, "two\\n")
	}
	if fb.buffer.Modified() {
		t.Error("buffer is still marked modified after reload")
	}
	if modalPages.HasPage(messageDialogName) {
		t.Error("dialog still open after Reload")
	}

	// Dismiss keeps the current buffer and suppresses the same change.
	overwriteTempFile(t, path, "three\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)

	messageDialog.OnButtonClick("Dismiss", 1)
	if got := h.text(); got != "two\n" {
		t.Errorf("buffer after dismiss = %q, want %q", got, "two\\n")
	}
	checkForExternalFileChanges()
	if modalPages.HasPage(messageDialogName) {
		t.Error("dismissed change was prompted again")
	}

	// A later change is reported again.
	overwriteTempFile(t, path, "four\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)
}

func TestExternalChangeDismissOnEscape(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "one\n")
	h.open("one\n", path)

	overwriteTempFile(t, path, "two\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)

	messageDialog.OnClose()
	if got := h.text(); got != "one\n" {
		t.Errorf("buffer after escape = %q, want %q", got, "one\\n")
	}
	if modalPages.HasPage(messageDialogName) {
		t.Error("dialog still open after escape")
	}
	checkForExternalFileChanges()
	if modalPages.HasPage(messageDialogName) {
		t.Error("escape-dismissed change was prompted again")
	}
}

func TestExternalChangeIgnoresTouchWithoutContentChange(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "same\n")
	h.open("same\n", path)

	overwriteTempFile(t, path, "same\n")
	checkForExternalFileChanges()
	if modalPages.HasPage(messageDialogName) {
		t.Error("metadata-only change with identical contents showed a dialog")
	}
}

func TestExternalChangeWarnsWhenBufferModifiedAndFocusesDismiss(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	fb := h.open("disk\n", path)
	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "local ")

	overwriteTempFile(t, path, "external\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)

	if !messageDialog.Buttons[1].HasFocus() {
		t.Error("Dismiss should be focused when the buffer has unsaved changes")
	}

	messageDialog.OnButtonClick("Reload", 0)
	if got := h.text(); got != "external\n" {
		t.Errorf("buffer after reload = %q, want %q", got, "external\\n")
	}
	if fb.buffer.Modified() {
		t.Error("buffer is still marked modified after reload")
	}
}

func TestExternalChangeReloadUpdatesLineEndings(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "crlf.txt", "a\nb\n")
	fb := h.open("a\nb\n", path)

	overwriteTempFile(t, path, "x\r\ny\r\nz\r\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)
	messageDialog.OnButtonClick("Reload", 0)

	if !isBufferCRLF(fb.buffer) {
		t.Error("buffer line endings were not updated to CRLF")
	}
	if got := fb.buffer.Line(0); got != "x" {
		t.Errorf("line 0 = %q, want x", got)
	}
	if got := fb.buffer.Line(2); got != "z" {
		t.Errorf("line 2 = %q, want z", got)
	}
}

func TestExternalChangeQueuesMultipleFiles(t *testing.T) {
	h := newTestHarness(t)
	firstPath := newTempFile(t, "first.txt", "first\n")
	secondPath := newTempFile(t, "second.txt", "second\n")
	first := h.open("first\n", firstPath)
	second := h.open("second\n", secondPath)

	overwriteTempFile(t, firstPath, "first changed\n")
	overwriteTempFile(t, secondPath, "second changed\n")
	checkForExternalFileChanges()
	requireChangeDialog(t)

	// The first buffer's dialog is shown first.
	messageDialog.OnButtonClick("Reload", 0)
	if got := string(first.buffer.LineArray.Bytes()); got != "first changed\n" {
		t.Errorf("first buffer = %q", got)
	}
	// The second dialog follows immediately.
	requireChangeDialog(t)
	messageDialog.OnButtonClick("Reload", 0)
	if got := string(second.buffer.LineArray.Bytes()); got != "second changed\n" {
		t.Errorf("second buffer = %q", got)
	}
	if modalPages.HasPage(messageDialogName) {
		t.Error("dialog still open after all files were reloaded")
	}
}

func TestSavingFileDoesNotPromptAsExternalChange(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "save.txt", "one\n")
	fb := h.open("one\n", path)

	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "saved ")
	writeCurrentFileBuffer()

	if fb.buffer.Modified() {
		t.Error("buffer is still marked modified after save")
	}
	checkForExternalFileChanges()
	if modalPages.HasPage(messageDialogName) {
		t.Error("our own save was reported as an external change")
	}
}
