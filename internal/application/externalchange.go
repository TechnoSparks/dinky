package application

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/sedwards2009/smidgen/micro/buffer"
)

// fileChangePollInterval controls how often open files are checked for
// changes made outside Dinky. The check only stats the file; its contents are
// read (and hashed) when the file metadata changes.
const fileChangePollInterval = time.Second

// diskFileState is a snapshot of a file as it was last seen on disk.
type diskFileState struct {
	exists  bool
	info    os.FileInfo
	size    int64
	modTime time.Time
	hash    [sha256.Size]byte
}

// pendingFileChangeUUIDs holds buffers waiting for a change dialog, in order.
// Only one dialog is ever shown at a time.
var pendingFileChangeUUIDs []string

func readDiskFile(filename string) ([]byte, diskFileState, error) {
	info, err := os.Stat(filename)
	if err != nil {
		return nil, diskFileState{}, err
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		return nil, diskFileState{}, err
	}
	return contents, diskFileState{
		exists:  true,
		info:    info,
		size:    int64(len(contents)),
		modTime: info.ModTime(),
		hash:    sha256.Sum256(contents),
	}, nil
}

func captureDiskFileState(filename string) diskFileState {
	_, state, err := readDiskFile(filename)
	if err != nil {
		return diskFileState{}
	}
	return state
}

// checkForExternalChange reports whether the file on disk now differs from the
// state last recorded for this buffer. Renamed/replaced files (including
// atomic saves by other editors) are detected via the file identity check.
func (fb *FileBuffer) checkForExternalChange() bool {
	if fb.filename == "" {
		return false
	}

	info, err := os.Stat(fb.filename)
	if err != nil {
		return false
	}

	previous := fb.diskState
	if previous.exists && previous.info != nil &&
		os.SameFile(info, previous.info) &&
		info.Size() == previous.size &&
		info.ModTime().Equal(previous.modTime) {
		return false
	}

	_, state, err := readDiskFile(fb.filename)
	if err != nil {
		return false
	}

	fb.diskState = state
	if !previous.exists {
		return true
	}
	return previous.hash != state.hash
}

// reloadFromDisk replaces the buffer contents with the current contents of the
// file on disk and marks the buffer as unmodified.
func (fb *FileBuffer) reloadFromDisk() error {
	contents, state, err := readDiskFile(fb.filename)
	if err != nil {
		return err
	}

	replaceBufferContents(fb.buffer, contents)
	fb.diskState = state
	fb.editor.Relocate()
	if fb == currentFileBuffer {
		syncMenuFromBuffer(fb.buffer)
	}
	return nil
}

func replaceBufferContents(buf *buffer.Buffer, contents []byte) {
	lineArray := buffer.NewLineArray(uint64(len(contents)), buffer.FFAuto, bytes.NewReader(contents))
	if lineArray.Endings == buffer.FFDos {
		buf.Settings["fileformat"] = "dos"
	} else {
		lineArray.Endings = buffer.FFUnix
		buf.Settings["fileformat"] = "unix"
	}

	buf.SharedBuffer.LineArray = lineArray
	buf.HasSuggestions = false
	buf.UndoStack = new(buffer.TEStack)
	buf.RedoStack = new(buffer.TEStack)

	buf.DeselectCursors()
	buf.RelocateCursors()

	buf.UpdateRules()
	if buf.LinesNum() > 0 {
		buf.MarkModified(0, buf.LinesNum()-1)
	}
	buf.ClearModified()
}

func queuePendingFileChange(uuid string) {
	if slices.Contains(pendingFileChangeUUIDs, uuid) {
		return
	}
	pendingFileChangeUUIDs = append(pendingFileChangeUUIDs, uuid)
}

func removePendingFileChange(uuid string) {
	if idx := slices.Index(pendingFileChangeUUIDs, uuid); idx >= 0 {
		pendingFileChangeUUIDs = slices.Delete(pendingFileChangeUUIDs, idx, idx+1)
	}
}

// checkForExternalFileChanges polls all open files and shows the next change
// dialog when one is due. It must run on the tview main loop.
func checkForExternalFileChanges() {
	for _, fb := range fileBuffers {
		if fb.filename == "" {
			continue
		}
		if fb.checkForExternalChange() {
			queuePendingFileChange(fb.uuid)
		}
	}
	showNextPendingFileChange()
}

func showNextPendingFileChange() {
	// Never stack a change dialog on top of another modal dialog.
	if modalPages == nil || modalPages.GetPageCount() > 1 {
		return
	}

	for len(pendingFileChangeUUIDs) > 0 {
		uuid := pendingFileChangeUUIDs[0]
		pendingFileChangeUUIDs = pendingFileChangeUUIDs[1:]

		fb := getFileBufferByID(uuid)
		if fb == nil || fb.filename == "" {
			continue
		}

		showFileChangedDialog(fb)
		return
	}
}

func showFileChangedDialog(fb *FileBuffer) {
	name := filepath.Base(fb.filename)
	modified := fb.buffer.Modified()

	message := fmt.Sprintf("%s has changed on disk.\n\nReload it to see the new contents.", name)
	if modified {
		message += "\n\nYour buffer has unsaved changes. Reloading will discard them."
	}

	ShowMessageDialog("File changed on disk", message, []string{"Reload", "Dismiss"},
		func() {
			// Escape/close keeps the current buffer contents.
			CloseMessageDialog()
			removePendingFileChange(fb.uuid)
			statusBar.ShowMessage("Kept current contents of " + name)
			showNextPendingFileChange()
		},
		func(button string, index int) {
			CloseMessageDialog()
			removePendingFileChange(fb.uuid)
			if index == 0 {
				if err := fb.reloadFromDisk(); err != nil {
					ShowOkDialog("Reload failed",
						fmt.Sprintf("Could not reload %s:\n%v", name, err),
						showNextPendingFileChange)
					return
				}
				statusBar.ShowMessage("Reloaded " + name)
			} else {
				statusBar.ShowMessage("Kept current contents of " + name)
			}
			showNextPendingFileChange()
		})

	// When local edits would be lost, default to the non-destructive choice.
	if modified {
		messageDialog.FocusButton(1)
	}
}

// startExternalChangeWatcher starts polling open files for external changes.
// The returned function stops the watcher.
func startExternalChangeWatcher() func() {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(fileChangePollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				select {
				case <-stop:
					return
				default:
				}
				app.QueueUpdateDraw(checkForExternalFileChanges)
			}
		}
	}()

	return func() {
		close(stop)
	}
}
