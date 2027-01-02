package application

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/rivo/tview"
)

// fileChangePollInterval controls how often open files are checked for
// changes made outside Dinky. The check only stats the file; its contents are
// read (and hashed) when the file metadata changes.
const fileChangePollInterval = time.Second

// Watcher wake-up events are injected as an otherwise-unused key event so the
// watcher goroutine never blocks on the UI event loop.
const (
	fileChangeWakeRune      = '\uE000'
	fileChangeWakeModifiers = tcell.ModCtrl | tcell.ModAlt
)

// diskFileState is a snapshot of a file as it was last seen on disk.
type diskFileState struct {
	exists  bool
	info    os.FileInfo
	size    int64
	modTime time.Time
	hash    [sha256.Size]byte
}

func diskStateFromFileInfo(info os.FileInfo, contents []byte) diskFileState {
	return diskFileState{
		exists:  true,
		info:    info,
		size:    int64(len(contents)),
		modTime: info.ModTime(),
		hash:    sha256.Sum256(contents),
	}
}

func readDiskFile(filename string) ([]byte, diskFileState, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, diskFileState{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, diskFileState{}, err
	}
	contents, err := io.ReadAll(file)
	if err != nil {
		return nil, diskFileState{}, err
	}
	return contents, diskStateFromFileInfo(info, contents), nil
}

// diskStateFromContents builds a snapshot using the contents already in hand
// plus the current file metadata, avoiding an extra read of the file.
func diskStateFromContents(filename string, contents []byte) diskFileState {
	info, err := os.Stat(filename)
	if err != nil {
		return diskFileState{}
	}
	return diskStateFromFileInfo(info, contents)
}

func setTabDiskAlert(fb *FileBuffer) {
	if tabBarLine != nil {
		tabBarLine.SetTabAlert(fb.uuid, fb.diskDiverged || fb.diskDeleted)
	}
}

func (fb *FileBuffer) setDiskSynced(state diskFileState) {
	fb.diskBaseline = state
	fb.diskObserved = state
	fb.diskDiverged = false
	fb.diskDeleted = false
	setTabDiskAlert(fb)
}

// updateDiskStatus checks whether the file on disk still matches the buffer's
// saved baseline and updates the non-modal divergence flags. It returns true
// when the alert state changed.
func (fb *FileBuffer) updateDiskStatus() bool {
	if fb.filename == "" {
		return false
	}

	previousDiverged := fb.diskDiverged
	previousDeleted := fb.diskDeleted

	diverged := false
	deleted := false

	info, err := os.Stat(fb.filename)
	if err != nil {
		if !os.IsNotExist(err) {
			return false
		}
		fb.diskObserved = diskFileState{}
		if fb.diskBaseline.exists {
			diverged = true
			deleted = true
		}
	} else {
		var state diskFileState
		switch {
		case fb.diskBaseline.exists && fb.diskBaseline.info != nil &&
			os.SameFile(info, fb.diskBaseline.info) &&
			info.Size() == fb.diskBaseline.size &&
			info.ModTime().Equal(fb.diskBaseline.modTime):
			// Unchanged since the last load/save/reload.
			state = fb.diskBaseline
			fb.diskObserved = state
		case fb.diskObserved.exists && fb.diskObserved.info != nil &&
			os.SameFile(info, fb.diskObserved.info) &&
			info.Size() == fb.diskObserved.size &&
			info.ModTime().Equal(fb.diskObserved.modTime):
			state = fb.diskObserved
		default:
			_, newState, readErr := readDiskFile(fb.filename)
			if readErr != nil {
				if os.IsNotExist(readErr) && fb.diskBaseline.exists {
					fb.diskObserved = diskFileState{}
					diverged = true
					deleted = true
				} else {
					return false
				}
			} else {
				state = newState
				fb.diskObserved = state
				if fb.diskBaseline.exists && fb.diskBaseline.hash == state.hash {
					// Content matches the baseline (e.g. touched or restored);
					// refresh metadata without flagging divergence.
					fb.diskBaseline = state
				}
			}
		}
		if !deleted {
			diverged = !fb.diskBaseline.exists || fb.diskBaseline.hash != state.hash
		}
	}

	if diverged == previousDiverged && deleted == previousDeleted {
		return false
	}
	fb.diskDiverged = diverged
	fb.diskDeleted = deleted
	setTabDiskAlert(fb)
	return true
}

// reloadFromDisk replaces the buffer contents with the current contents of the
// file on disk and marks the buffer as unmodified.
func (fb *FileBuffer) reloadFromDisk() error {
	contents, state, err := readDiskFile(fb.filename)
	if err != nil {
		return err
	}

	fb.buffer.ReloadFromBytes(contents)
	fb.setDiskSynced(state)
	fb.editor.Relocate()
	if fb == currentFileBuffer {
		syncMenuFromBuffer(fb.buffer)
	}
	return nil
}

// checkForExternalFileChanges polls all open files and updates their tab/status
// markers. It must run on the tview main loop.
func checkForExternalFileChanges() {
	for _, fb := range fileBuffers {
		if fb.filename == "" {
			continue
		}
		fb.updateDiskStatus()
	}
}

func handleReloadFile() tview.Primitive {
	fb := getFileBufferByID(fileBufferID)
	if fb == nil || fb.filename == "" {
		statusBar.ShowWarning("No file to reload")
		return nil
	}
	fb.updateDiskStatus()
	if fb.diskDeleted {
		statusBar.ShowError("Cannot reload: file was deleted or moved on disk")
		return nil
	}
	if !fb.diskDiverged {
		statusBar.ShowMessage("File is already up to date")
		return nil
	}

	reload := func() {
		if err := fb.reloadFromDisk(); err != nil {
			ShowOkDialog("Reload failed",
				fmt.Sprintf("Could not reload %s:\n%v", filepath.Base(fb.filename), err), nil)
			return
		}
		statusBar.ShowMessage("Reloaded " + filepath.Base(fb.filename))
	}

	if fb.buffer.Modified() {
		return ShowConfirmDialog("File has unsaved changes. Reload anyway?", reload, func() {})
	}
	reload()
	return nil
}

func showSaveConflictDialog(fb *FileBuffer) {
	name := filepath.Base(fb.filename)

	if fb.diskDeleted {
		ShowMessageDialog("File deleted on disk",
			fmt.Sprintf("%s was deleted or moved on disk.\n\nSaving now will recreate the file.", name),
			[]string{"Overwrite", "Cancel"},
			func() {
				CloseMessageDialog()
			},
			func(button string, index int) {
				CloseMessageDialog()
				if index == 0 {
					writeFileBufferTo(fb, fb.filename, nil)
				}
			})
		messageDialog.FocusButton(1)
		return
	}

	message := fmt.Sprintf("%s has changed on disk since it was loaded.\n\n"+
		"Reload to load the disk version, Overwrite to replace it with your buffer, "+
		"or Cancel to keep editing.", name)
	if fb.buffer.Modified() {
		message += "\n\nYour buffer has unsaved changes. Reloading will discard them."
	}

	ShowMessageDialog("File changed on disk", message,
		[]string{"Reload", "Overwrite", "Cancel"},
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			switch index {
			case 0:
				if err := fb.reloadFromDisk(); err != nil {
					ShowOkDialog("Reload failed",
						fmt.Sprintf("Could not reload %s:\n%v", name, err), nil)
					return
				}
				statusBar.ShowMessage("Reloaded " + name)
			case 1:
				writeFileBufferTo(fb, fb.filename, nil)
			}
		})
	// Default to the non-destructive choice.
	messageDialog.FocusButton(2)
}

// startExternalChangeWatcher polls open files for external changes. The
// returned function stops the watcher.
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
				app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, string(fileChangeWakeRune), fileChangeWakeModifiers))
			}
		}
	}()

	return func() {
		close(stop)
	}
}

func isFileChangeWakeEvent(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyRune &&
		event.Str() == string(fileChangeWakeRune) &&
		event.Modifiers() == fileChangeWakeModifiers
}
