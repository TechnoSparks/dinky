package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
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

func requireNoDialog(t *testing.T) {
	t.Helper()
	if modalPages.HasPage(messageDialogName) {
		t.Fatal("unexpected modal dialog was shown")
	}
}

func TestFileChangeWakeEvent(t *testing.T) {
	wake := tcell.NewEventKey(tcell.KeyRune, string(fileChangeWakeRune), fileChangeWakeModifiers)
	if !isFileChangeWakeEvent(wake) {
		t.Error("watcher wake event was not recognised")
	}
	normal := tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModNone)
	if isFileChangeWakeEvent(normal) {
		t.Error("normal key event was treated as a watcher wake event")
	}
}

func TestExternalChangeShowsNonModalMarkers(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "one\n")
	fb := h.open("one\n", path)

	checkForExternalFileChanges()
	requireNoDialog(t)
	if fb.diskDiverged || fb.diskDeleted {
		t.Fatal("markers set without any external change")
	}

	overwriteTempFile(t, path, "two\n")
	checkForExternalFileChanges()
	requireNoDialog(t)

	if !fb.diskDiverged || fb.diskDeleted {
		t.Fatalf("disk flags = diverged:%v deleted:%v, want true/false", fb.diskDiverged, fb.diskDeleted)
	}

	h.drawTabBar(80)
	if row := h.screenRow(0, 80); !strings.Contains(row, "! notes.txt") {
		t.Errorf("tab bar row = %q, want it to contain ! notes.txt", row)
	}
	if row := h.statusBarText(); !strings.Contains(row, "File Diverged  ") {
		t.Errorf("status bar row = %q, want File Diverged marker", row)
	}
	if statusBar.Filename != path {
		t.Errorf("status bar filename = %q, want %q", statusBar.Filename, path)
	}
	if row := h.statusBarText(); strings.Contains(row, "M  ") {
		t.Errorf("status bar row = %q, should not show M without local edits", row)
	}

	// Reverting to the baseline content clears the marker.
	overwriteTempFile(t, path, "one\n")
	checkForExternalFileChanges()
	if fb.diskDiverged || fb.diskDeleted {
		t.Fatal("markers did not clear when disk matched the baseline again")
	}
	h.drawTabBar(80)
	if row := h.screenRow(0, 80); strings.Contains(row, "! notes.txt") {
		t.Errorf("tab bar row = %q, alert marker should be gone", row)
	}
}

func TestExternalChangeModifiedStatusFormat(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "file.md", "disk\n")
	fb := h.open("disk\n", path)
	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "local ")

	overwriteTempFile(t, path, "external\n")
	checkForExternalFileChanges()

	if row := h.statusBarText(); !strings.Contains(row, "M  File Diverged  ") {
		t.Errorf("status bar row = %q, want M  File Diverged marker", row)
	}
}

func TestExternalChangeDeletionShowsMarker(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "gone.txt", "one\n")
	fb := h.open("one\n", path)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	checkForExternalFileChanges()
	requireNoDialog(t)

	if !fb.diskDiverged || !fb.diskDeleted {
		t.Fatalf("disk flags = diverged:%v deleted:%v, want true/true", fb.diskDiverged, fb.diskDeleted)
	}
	h.drawTabBar(80)
	if row := h.screenRow(0, 80); !strings.Contains(row, "! gone.txt") {
		t.Errorf("tab bar row = %q, want ! gone.txt", row)
	}
	if row := h.statusBarText(); !strings.Contains(row, "File Deleted  ") {
		t.Errorf("status bar row = %q, want File Deleted marker", row)
	}

	// Recreating with the original content clears the marker.
	overwriteTempFile(t, path, "one\n")
	checkForExternalFileChanges()
	if fb.diskDiverged || fb.diskDeleted {
		t.Fatal("deletion markers did not clear when the file returned")
	}
}

func TestExternalChangeIgnoresTouchWithoutContentChange(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "same\n")
	fb := h.open("same\n", path)

	overwriteTempFile(t, path, "same\n")
	checkForExternalFileChanges()
	if fb.diskDiverged || fb.diskDeleted {
		t.Error("metadata-only change with identical contents set markers")
	}
	requireNoDialog(t)
}

func TestReloadFromDiskAction(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "one\n")
	fb := h.open("one\n", path)

	overwriteTempFile(t, path, "two\n")
	checkForExternalFileChanges()

	handleReloadFile()
	if got := h.text(); got != "two\n" {
		t.Errorf("buffer after reload = %q, want %q", got, "two\\n")
	}
	if fb.buffer.Modified() {
		t.Error("buffer is still marked modified after reload")
	}
	if fb.diskDiverged || fb.diskDeleted {
		t.Error("disk markers still set after reload")
	}
	requireNoDialog(t)
}

func TestReloadFromDiskActionConfirmsWhenModified(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	fb := h.open("disk\n", path)
	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "local ")

	overwriteTempFile(t, path, "external\n")
	checkForExternalFileChanges()

	handleReloadFile()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("confirmation dialog was not shown for modified buffer")
	}
	messageDialog.OnButtonClick("Cancel", 1)
	if got := h.text(); got != "local disk\n" {
		t.Errorf("buffer after cancel = %q, want %q", got, "local disk\\n")
	}

	handleReloadFile()
	messageDialog.OnButtonClick("OK", 0)
	if got := h.text(); got != "external\n" {
		t.Errorf("buffer after confirm = %q, want %q", got, "external\\n")
	}
	if fb.buffer.Modified() {
		t.Error("buffer is still marked modified after reload")
	}
	if fb.diskDiverged {
		t.Error("disk marker still set after reload")
	}
}

func TestReloadFromDiskUpdatesLineEndings(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "crlf.txt", "a\nb\n")
	fb := h.open("a\nb\n", path)

	overwriteTempFile(t, path, "x\r\ny\r\nz\r\n")
	checkForExternalFileChanges()
	handleReloadFile()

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

func TestSaveConflictDialogChangedFile(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	fb := h.open("disk\n", path)

	overwriteTempFile(t, path, "external\n")
	checkForExternalFileChanges()

	// Cancel is focused by default and leaves everything unchanged.
	handleSaveFile()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save conflict dialog was not shown")
	}
	if len(messageDialog.Buttons) != 3 ||
		messageDialog.Buttons[0].GetLabel() != "Reload" ||
		messageDialog.Buttons[1].GetLabel() != "Overwrite" ||
		messageDialog.Buttons[2].GetLabel() != "Cancel" {
		t.Fatal("unexpected save conflict dialog buttons")
	}
	if !messageDialog.Buttons[2].HasFocus() {
		t.Error("Cancel should be focused in the save conflict dialog")
	}
	messageDialog.OnButtonClick("Cancel", 2)
	data, _ := os.ReadFile(path)
	if string(data) != "external\n" {
		t.Errorf("disk after Cancel = %q, want %q", data, "external\\n")
	}
	if !fb.diskDiverged {
		t.Error("marker should remain after Cancel")
	}

	// Reload loads the disk version and clears the marker without saving.
	handleSaveFile()
	messageDialog.OnButtonClick("Reload", 0)
	if got := h.text(); got != "external\n" {
		t.Errorf("buffer after Reload = %q, want %q", got, "external\\n")
	}
	if fb.diskDiverged {
		t.Error("marker should clear after Reload")
	}
	data, _ = os.ReadFile(path)
	if string(data) != "external\n" {
		t.Errorf("disk after Reload = %q, want %q", data, "external\\n")
	}
}

func TestSaveDetectsUnpolledExternalChange(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	h.open("disk\n", path)

	// Change the file, then save before the watcher polls.
	overwriteTempFile(t, path, "external\n")
	handleSaveFile()

	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("save did not detect the unpolled external change")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "external\n" {
		t.Errorf("disk changed without conflict prompt: %q", data)
	}
	messageDialog.OnButtonClick("Cancel", 2)
}

func TestReloadDetectsUnpolledExternalChange(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	h.open("disk\n", path)

	overwriteTempFile(t, path, "external\n")
	handleReloadFile()

	if got := h.text(); got != "external\n" {
		t.Errorf("buffer after reload = %q, want %q", got, "external\\n")
	}
	requireNoDialog(t)
}

func TestFailedSaveKeepsModifiedFlag(t *testing.T) {
	h := newTestHarness(t)
	path := filepath.Join(t.TempDir(), "missing-dir", "out.txt")
	fb := h.open("hello", "")

	fb.filename = path
	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "x")
	writeCurrentFileBuffer()

	if !fb.buffer.Modified() {
		t.Error("failed save cleared the modified flag")
	}
}

func TestSaveConflictOverwriteChangedFile(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "notes.txt", "disk\n")
	fb := h.open("disk\n", path)
	fb.buffer.Insert(buffer.Loc{X: 0, Y: 0}, "local ")

	overwriteTempFile(t, path, "external\n")
	checkForExternalFileChanges()

	handleSaveFile()
	messageDialog.OnButtonClick("Overwrite", 1)
	data, _ := os.ReadFile(path)
	if string(data) != "local disk\n" {
		t.Errorf("disk after Overwrite = %q, want %q", data, "local disk\\n")
	}
	if fb.diskDiverged || fb.buffer.Modified() {
		t.Error("marker/modified still set after Overwrite")
	}
	checkForExternalFileChanges()
	if fb.diskDiverged {
		t.Error("own overwrite was reported as external change")
	}
}

func TestSaveConflictDialogDeletedFile(t *testing.T) {
	h := newTestHarness(t)
	path := newTempFile(t, "gone.txt", "content\n")
	fb := h.open("content\n", path)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	checkForExternalFileChanges()

	handleSaveFile()
	if !modalPages.HasPage(messageDialogName) {
		t.Fatal("deletion save conflict dialog was not shown")
	}
	if len(messageDialog.Buttons) != 2 ||
		messageDialog.Buttons[0].GetLabel() != "Overwrite" ||
		messageDialog.Buttons[1].GetLabel() != "Cancel" {
		t.Fatal("unexpected deletion save conflict buttons")
	}
	if !messageDialog.Buttons[1].HasFocus() {
		t.Error("Cancel should be focused in the deletion save conflict dialog")
	}
	messageDialog.OnButtonClick("Cancel", 1)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("Cancel should not recreate the file, stat err = %v", err)
	}
	if !fb.diskDeleted {
		t.Error("deleted marker should remain after Cancel")
	}

	handleSaveFile()
	messageDialog.OnButtonClick("Overwrite", 0)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "content\n" {
		t.Errorf("recreated file = %q, want %q", data, "content\\n")
	}
	if fb.diskDeleted || fb.diskDiverged {
		t.Error("deleted marker still set after Overwrite")
	}
}

func TestMultipleFilesShowPerTabMarkers(t *testing.T) {
	h := newTestHarness(t)
	tabBarLine.SetRect(0, 0, 120, 1)
	firstPath := newTempFile(t, "first.txt", "first\n")
	secondPath := newTempFile(t, "second.txt", "second\n")
	first := h.open("first\n", firstPath)
	second := h.open("second\n", secondPath)

	overwriteTempFile(t, firstPath, "first changed\n")
	overwriteTempFile(t, secondPath, "second changed\n")
	checkForExternalFileChanges()
	requireNoDialog(t)

	if !first.diskDiverged || !second.diskDiverged {
		t.Fatalf("diverged flags = %v/%v, want both true", first.diskDiverged, second.diskDiverged)
	}
	h.drawTabBar(120)
	row := h.screenRow(0, 120)
	if !strings.Contains(row, "! first.txt") || !strings.Contains(row, "! second.txt") {
		t.Errorf("tab row = %q, want alerts on both tabs", row)
	}
	if row := h.statusBarText(); !strings.Contains(row, "File Diverged  ") || statusBar.Filename != secondPath {
		t.Errorf("active status row = %q filename = %q, want second file diverged", row, statusBar.Filename)
	}
	selectTab(first.uuid)
	if row := h.statusBarText(); !strings.Contains(row, "File Diverged  ") || statusBar.Filename != firstPath {
		t.Errorf("status after switching tabs = %q filename = %q, want first file diverged", row, statusBar.Filename)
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
	if fb.diskDiverged || fb.diskDeleted {
		t.Error("our own save was reported as an external change")
	}
	requireNoDialog(t)
}
