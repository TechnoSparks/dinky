package application

import (
	"context"
	"dinky/internal/application/filtercommandaction"
	"dinky/internal/application/settingstype"
	"dinky/internal/gpm"
	"dinky/internal/tui/dialog"
	"dinky/internal/tui/filedialog"
	"dinky/internal/tui/settingsdialog"
	"dinky/internal/tui/style"
	"dinky/internal/updater"
	"dinky/internal/utility"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/google/renameio/v2"
	"github.com/rivo/tview"
	"github.com/sedwards2009/smidgen"
	"github.com/sedwards2009/smidgen/micro/buffer"
	"github.com/sedwards2009/smidgen/micro/clipboard"
)

const (
	ACTION_NEW                        = "NewFile"
	ACTION_CLOSE_FILE                 = "CloseFile"
	ACTION_OPEN_FILE                  = "OpenFile"
	ACTION_RELOAD_FILE                = "ReloadFile"
	ACTION_SAVE_FILE                  = "SaveFile"
	ACTION_SAVE_FILE_AS               = "SaveFileAs"
	ACTION_OPEN_FILE_MENU             = "OpenFileMenu"
	ACTION_OPEN_EDIT_MENU             = "OpenEditMenu"
	ACTION_OPEN_SELECTION_MENU        = "OpenSelectionMenu"
	ACTION_OPEN_GO_MENU               = "OpenGoMenu"
	ACTION_OPEN_TRANSFORM_MENU        = "OpenTransformMenu"
	ACTION_OPEN_VIEW_MENU             = "OpenViewMenu"
	ACTION_OPEN_HELP_MENU             = "OpenHelpMenu"
	ACTION_TOGGLE_SOFT_WRAP           = "ToggleSoftWrap"
	ACTION_TOGGLE_MATCH_BRACKET       = "ToggleMatchBracket"
	ACTION_SET_TAB_SIZE               = "SetTabSize"
	ACTION_SET_TAB_CHARACTER          = "SetTabCharacter"
	ACTION_SET_LINE_ENDINGS           = "SetLineEndings"
	ACTION_SET_SYNTAX_HIGHLIGHTING    = "SetSyntaxHighlighting"
	ACTION_SET_VERTICAL_RULER         = "SetVerticalRuler"
	ACTION_GO_TO_LINE                 = "GoToLine"
	ACTION_QUIT                       = "Quit"
	ACTION_FIND                       = "Find"
	ACTION_FIND_NEXT                  = "FindNext"
	ACTION_FIND_PREVIOUS              = "FindPrevious"
	ACTION_ABOUT                      = "About"
	ACTION_CHECK_UPDATES              = "CheckForUpdates"
	ACTION_NEXT_EDITOR                = "NextEditor"
	ACTION_PREVIOUS_EDITOR            = "PreviousEditor"
	ACTION_CONVERT_TAB_SPACES         = "ConvertTabSpaces"
	ACTION_TOGGLE_WHITESPACE          = "ToggleWhitespace"
	ACTION_TOGGLE_TRAILING_WHITESPACE = "ToggleTrailingWhitespace"
	ACTION_FIND_AND_REPLACE           = "FindAndReplace"
	ACTION_SETTINGS                   = "Settings"
	ACTION_OPEN_SETTINGS_FILE         = "OpenSettingsFile"
	ACTION_SUSPEND                    = "Suspend"
	ACTION_TO_UPPERCASE               = "ToUppercase"
	ACTION_TO_LOWERCASE               = "ToLowercase"
	ACTION_URL_ENCODE                 = "UrlEncode"
	ACTION_URL_DECODE                 = "UrlDecode"
	ACTION_SORT_LINES                 = "SortLines"
	ACTION_REVERSE_LINES              = "ReverseLines"
	ACTION_FORMAT_JSON                = "FormatJSON"
	ACTION_HARD_WORD_WRAP             = "HardWordWrap"
	ACTION_NEXT_BOOKMARK              = "NextBookmark"
	ACTION_PREVIOUS_BOOKMARK          = "PreviousBookmark"
	ACTION_FILTER_EXTERNAL_COMMAND    = "FilterExternalCommands"
)

var dinkyActionMapping map[string]func() tview.Primitive

func init() {
	dinkyActionMapping = map[string]func() tview.Primitive{
		ACTION_NEW:                        handleNewFile,
		ACTION_CLOSE_FILE:                 handleCloseFile,
		ACTION_OPEN_FILE:                  handleOpenFile,
		ACTION_RELOAD_FILE:                handleReloadFile,
		ACTION_OPEN_FILE_MENU:             handleOpenFileMenu,
		ACTION_OPEN_EDIT_MENU:             handleOpenEditMenu,
		ACTION_OPEN_SELECTION_MENU:        handleOpenSelectionMenu,
		ACTION_OPEN_GO_MENU:               handleOpenGoMenu,
		ACTION_OPEN_TRANSFORM_MENU:        handleOpenTransformMenu,
		ACTION_OPEN_VIEW_MENU:             handleOpenViewMenu,
		ACTION_OPEN_HELP_MENU:             handleOpenHelpMenu,
		ACTION_SAVE_FILE:                  handleSaveFile,
		ACTION_SAVE_FILE_AS:               handleSaveFileAs,
		ACTION_TOGGLE_SOFT_WRAP:           handleSoftWrap,
		ACTION_TOGGLE_MATCH_BRACKET:       handleMatchBracket,
		ACTION_SET_TAB_SIZE:               handleSetTabSize,
		ACTION_SET_TAB_CHARACTER:          handleSetTabCharacter,
		ACTION_SET_LINE_ENDINGS:           handleSetLineEndings,
		ACTION_SET_SYNTAX_HIGHLIGHTING:    handleSetSyntaxHighlighting,
		ACTION_SET_VERTICAL_RULER:         handleSetVerticalRuler,
		ACTION_GO_TO_LINE:                 handleGoToLine,
		ACTION_QUIT:                       handleQuit,
		ACTION_ABOUT:                      handleAbout,
		ACTION_CHECK_UPDATES:              handleCheckForUpdates,
		ACTION_FIND:                       handleFind,
		ACTION_FIND_NEXT:                  handleFindNext,
		ACTION_FIND_PREVIOUS:              handleFindPrevious,
		ACTION_NEXT_EDITOR:                handleNextEditor,
		ACTION_PREVIOUS_EDITOR:            handlePreviousEditor,
		ACTION_CONVERT_TAB_SPACES:         handleConvertTabSpaces,
		ACTION_TOGGLE_WHITESPACE:          handleToggleWhitespace,
		ACTION_TOGGLE_TRAILING_WHITESPACE: handleToggleTrailingWhitespace,
		ACTION_FIND_AND_REPLACE:           handleFindAndReplace,
		ACTION_SETTINGS:                   handleSettings,
		ACTION_OPEN_SETTINGS_FILE:         handleOpenSettingsFile,
		ACTION_SUSPEND:                    handleSuspend,
		ACTION_TO_UPPERCASE:               handleToUppercase,
		ACTION_TO_LOWERCASE:               handleToLowercase,
		ACTION_URL_ENCODE:                 handleURLEncode,
		ACTION_URL_DECODE:                 handleURLDecode,
		ACTION_SORT_LINES:                 handleSortLines,
		ACTION_REVERSE_LINES:              handleReverseLines,
		ACTION_FORMAT_JSON:                handleFormatJSON,
		ACTION_HARD_WORD_WRAP:             handleHardWordWrap,
		ACTION_NEXT_BOOKMARK:              handleNextBookmark,
		ACTION_PREVIOUS_BOOKMARK:          handlePreviousBookmark,
		ACTION_FILTER_EXTERNAL_COMMAND:    handleFilterExternalCommand,
	}
}

func handleDinkyAction(id string) tview.Primitive {
	if f, ok := dinkyActionMapping[id]; ok {
		return f()
	}
	return nil
}

func handleNewFile() tview.Primitive {
	newFile("", "")
	return nil
}

var fileDialog *filedialog.FileDialog

const fileDialogName = "fileDialog"

func showFileDialog(title string, mode filedialog.FileDialogMode, defaultPath string,
	completedFunc func(accepted bool, filePath string)) tview.Primitive {

	if fileDialog == nil {
		fileDialog = filedialog.NewFileDialog(app)
		style.StyleFileDialog(fileDialog)
		fileDialog.SetSmidgenKeybindings(smidgenDefaultKeyBindings)
	}
	fileDialog.SetTitle(title)
	if defaultPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "/"
		}
		fileDialog.SetPath(cwd)
	} else {
		fileDialog.SetPath(defaultPath)
	}
	fileDialog.SetMode(mode)
	fileDialog.SetCompletedFunc(completedFunc)
	modalPages.AddPage(fileDialogName, fileDialog, true, true)
	return fileDialog
}

func hideFileDialog() {
	if fileDialog != nil {
		modalPages.RemovePage(fileDialogName)
	}
}

var listDialog *dialog.ListDialog

const listDialogName = "listDialog"

func ShowListDialog(options dialog.ListDialogOptions) tview.Primitive {
	if listDialog == nil {
		listDialog = dialog.NewListDialog(app)
		style.StyleListDialog(listDialog)
	}
	modalPages.AddPage(listDialogName, listDialog, true, true)
	listDialog.Open(options)
	style.StyleListDialog(listDialog)
	return listDialog
}

func hideListDialog() {
	if listDialog != nil {
		listDialog.Close()
		modalPages.RemovePage(listDialogName)
	}
}

func handleOpenFile() tview.Primitive {
	defaultPath := ""
	if fileBuffer := getFileBufferByID(fileBufferID); fileBuffer != nil && fileBuffer.filename != "" {
		dir := filepath.Dir(fileBuffer.filename)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			defaultPath = dir
		}
	}
	return showFileDialog("Open File", filedialog.OPEN_FILE_MODE, defaultPath, func(accepted bool, filePath string) {
		hideFileDialog()
		if !accepted {
			return
		}
		if msg := loadFile(filePath); msg != "" {
			ShowOkDialog("Error loading file", msg, nil)
		}
	})
}

func bufferToBytes(buffer *buffer.Buffer) []byte {
	return buffer.LineArray.Bytes()
}

func writeFile(filename string, buf *buffer.Buffer) (ok bool, message string) {
	ok, message, _ = writeFileWithDiskState(filename, buf)
	return ok, message
}

// writeFileWithDiskState writes the file and also returns a snapshot of the
// written bytes, so callers don't need to re-read the file to update tracking.
func writeFileWithDiskState(filename string, buf *buffer.Buffer) (ok bool, message string, state diskFileState) {
	// Keep the on-disk line endings consistent with Dinky's EOL setting.
	if isBufferCRLF(buf) {
		buf.LineArray.Endings = buffer.FFDos
	} else {
		buf.LineArray.Endings = buffer.FFUnix
	}

	// Each buffer takes the "Ensure Final Newline" default when it is opened.
	ensureFinalNewline, _ := buf.Settings["eofnewline"].(bool)
	needFinalNewline := ensureFinalNewline && buf.LinesNum() > 0 &&
		len(buf.LineBytes(buf.LinesNum()-1)) > 0

	contents := bufferToBytes(buf)
	if needFinalNewline {
		if buf.LineArray.Endings == buffer.FFDos {
			contents = append(contents, '\r', '\n')
		} else {
			contents = append(contents, '\n')
		}
	}

	err := renameio.WriteFile(filename, contents, 0644)
	if err != nil {
		return false, "Error writing file: " + err.Error(), diskFileState{}
	}

	// Build the disk snapshot from the exact bytes we wrote plus metadata.
	if info, statErr := os.Stat(filename); statErr == nil {
		state = diskStateFromFileInfo(info, contents)
	}

	// Add the final newline to the buffer itself so the editor reflects it
	// immediately after saving, rather than only after reopening the file.
	// Restore the cursors afterwards, as Insert moves any cursor at the end.
	if needFinalNewline {
		cursors := buf.GetCursors()
		cursorLocs := make([]buffer.Loc, len(cursors))
		for i, cursor := range cursors {
			cursorLocs[i] = cursor.Loc
		}
		buf.Insert(buf.End(), "\n")
		for i, cursor := range cursors {
			cursor.Loc = cursorLocs[i]
		}
	}

	return true, "Wrote file " + filename, state
}

func handleSaveFile() tview.Primitive {
	fileBuffer := getFileBufferByID(fileBufferID)
	if fileBuffer == nil {
		return nil
	}
	if fileBuffer.filename == "" {
		return handleSaveFileAs()
	}
	// Check synchronously so a change made since the last poll is not
	// overwritten without prompting.
	fileBuffer.updateDiskStatus()
	if fileBuffer.diskDiverged || fileBuffer.diskDeleted {
		showSaveConflictDialog(fileBuffer)
		return nil
	}
	writeCurrentFileBuffer()
	return nil
}

func writeCurrentFileBuffer() {
	fileBuffer := getFileBufferByID(fileBufferID)
	if fileBuffer == nil {
		return
	}
	writeFileBufferTo(fileBuffer, fileBuffer.filename, nil)
}

func writeFileBufferTo(fileBuffer *FileBuffer, filename string, onSaved func(string)) {
	ok, message, state := writeFileWithDiskState(filename, fileBuffer.buffer)
	if ok {
		fileBuffer.buffer.ClearModified()
		if !state.exists {
			state = diskStateFromContents(filename, bufferToBytes(fileBuffer.buffer))
		}
		fileBuffer.setDiskSynced(state)
		if onSaved != nil {
			onSaved(filename)
		}
		statusBar.ShowMessage(message)
		return
	}

	dir := filepath.Dir(filename)
	if _, err := os.Stat(dir); err != nil && os.IsNotExist(err) {
		showMissingDirectorySaveDialog(fileBuffer, filename, dir, onSaved)
		return
	}
	ShowOkDialog("Error Saving File", message, nil)
}

func showMissingDirectorySaveDialog(fileBuffer *FileBuffer, filename string, dir string, onSaved func(string)) {
	ShowMessageDialog("Error Saving File",
		fmt.Sprintf("Directory '%s' does not exist.\n\nCreate it and save?", dir),
		[]string{"Create Directory", "Cancel"},
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			if index != 0 {
				return
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				ShowOkDialog("Error Saving File", "Error creating directory: "+err.Error(), nil)
				return
			}
			retryFileSave(fileBuffer, filename, onSaved)
		})
}

func retryFileSave(fileBuffer *FileBuffer, filename string, onSaved func(string)) {
	if filename == fileBuffer.filename {
		// Re-run the normal save checks: another process may have created or
		// changed the file while the dialog was open.
		fileBuffer.updateDiskStatus()
		if fileBuffer.diskDiverged || fileBuffer.diskDeleted {
			showSaveConflictDialog(fileBuffer)
			return
		}
		writeFileBufferTo(fileBuffer, filename, onSaved)
		return
	}
	if info, err := os.Stat(filename); err == nil && !info.IsDir() {
		showSaveAsTargetExistsDialog(fileBuffer, filename, onSaved)
		return
	}
	writeFileBufferTo(fileBuffer, filename, onSaved)
}

func showSaveAsTargetExistsDialog(fileBuffer *FileBuffer, filename string, onSaved func(string)) {
	ShowMessageDialog("File created on disk",
		fmt.Sprintf("%s was created on disk while saving.\n\nOverwrite it with your buffer?", filepath.Base(filename)),
		[]string{"Overwrite", "Cancel"},
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			if index == 0 {
				writeFileBufferTo(fileBuffer, filename, onSaved)
			}
		})
	messageDialog.FocusButton(1)
}

func handleSaveFileAs() tview.Primitive {
	fileBuffer := getFileBufferByID(fileBufferID)
	return showFileDialog("Save File As", filedialog.SAVE_FILE_MODE, fileBuffer.filename,
		func(accepted bool, filePath string) {
			hideFileDialog()
			if !accepted {
				return
			}
			writeFileBufferTo(fileBuffer, filePath, func(savedPath string) {
				fileBuffer.filename = savedPath
				tabBarLine.SetTabTitle(fileBuffer.uuid, filepath.Base(savedPath))
			})
		})
}

func handleCloseFile() tview.Primitive {
	fileBuffer := getFileBufferByID(fileBufferID)
	if fileBuffer.buffer.Modified() {
		return ShowConfirmDialog("File has unsaved changes. Close anyway?", func() {
			closeFile(fileBufferID)
			if len(fileBuffers) == 0 {
				handleQuit()
			}
		}, func() {})
	} else {
		closeFile(fileBufferID)
		if len(fileBuffers) == 0 {
			handleQuit()
		}
	}
	return nil
}

func closeFile(fileBufferID string) {
	tabBarLine.RemoveTab(fileBufferID)
	editorPages.RemovePage(fileBufferID)

	for i, fileBuffer := range fileBuffers {
		if fileBuffer.uuid == fileBufferID {
			fileBuffers = append(fileBuffers[:i], fileBuffers[i+1:]...)
			break
		}
	}

	if len(fileBuffers) == 0 {
		fileBufferID = ""
	} else {
		selectTab(fileBuffers[0].uuid)
	}
}

func handleOpenFileMenu() tview.Primitive {
	menuBar.Open(0)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenEditMenu() tview.Primitive {
	menuBar.Open(1)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenSelectionMenu() tview.Primitive {
	menuBar.Open(2)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenGoMenu() tview.Primitive {
	menuBar.Open(3)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenTransformMenu() tview.Primitive {
	menuBar.Open(4)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenViewMenu() tview.Primitive {
	menuBar.Open(5)
	app.SetFocus(menuBar)
	return nil
}

func handleOpenHelpMenu() tview.Primitive {
	menuBar.Open(6)
	app.SetFocus(menuBar)
	return nil
}

func handleSoftWrap() tview.Primitive {
	buffer := currentFileBuffer.buffer
	on := buffer.Settings["softwrap"].(bool)
	buffer.Settings["softwrap"] = !on
	currentFileBuffer.editor.ActionController().GetView().StartCol = 0
	syncSoftWrap(menus, !on)
	return nil
}

func handleMatchBracket() tview.Primitive {
	buffer := currentFileBuffer.buffer
	on := buffer.Settings["matchbrace"].(bool)
	buffer.Settings["matchbrace"] = !on
	syncMatchBracket(menus, !on)
	return nil
}

func handleSmidgenAction(id string) tview.Primitive {
	// Cut/Copy falling back to their linewise variants when there is
	// no active selection, mirroring the keyboard behaviour.
	if id == smidgen.ActionCut {
		ac := currentFileBuffer.editor.ActionController()
		if !ac.Cut() {
			ac.CutLine()
		}
		return nil
	}
	if id == smidgen.ActionCopy {
		ac := currentFileBuffer.editor.ActionController()
		if !ac.Copy() {
			ac.CopyLine()
		}
		return nil
	}

	action := currentFileBuffer.editor.MapActionNameToAction(id)
	if action != nil {
		action()
		if id == "ToggleRuler" {
			syncMenuFromBuffer(currentFileBuffer.buffer)
		}
	}
	return nil
}

func handleAbout() tview.Primitive {
	return ShowOkDialog("About", "Dinky - A little text editor\n"+
		"\n"+
		"Version: "+getDinkyVersion()+"\n"+
		"Version time: "+getDinkyVersionTime()+"\n"+
		"Website: https://github.com/TechnoSparks/dinky\n"+
		"(c) 2025-2026 Simon Edwards\n"+
		"(c) 2026 Shahmi Saidi (TechnoSparks)",
		nil)
}

func hasUnsavedChanges() bool {
	for _, fb := range fileBuffers {
		if fb.buffer.Modified() {
			return true
		}
	}
	return false
}

func handleCheckForUpdates() tview.Primitive {
	if hasUnsavedChanges() {
		return ShowOkDialog("Check for Updates",
			"Save or close modified files before updating.", nil)
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()

		rel, err := updater.LatestRelease(ctx)
		app.QueueUpdateDraw(func() {
			if err != nil {
				ShowOkDialog("Check for Updates",
					"Could not check for updates:\n"+err.Error(), nil)
				return
			}

			if !updater.IsNewer(getDinkyVersion(), rel.TagName) {
				ShowOkDialog("Check for Updates",
					"You are up to date.\n\nCurrent: "+getDinkyVersion()+
						"\nLatest:  "+rel.TagName, nil)
				return
			}

			cmd := updateCommand()

			msg := "A new version is available.\n\n" +
				"Current: " + getDinkyVersion() + "\n" +
				"Latest:  " + rel.TagName + "\n\n" +
				"Update automatically, or copy the command to run manually."

			ShowMessageDialog("Check for Updates", msg, []string{"Update now", "Copy command", "Cancel"},
				func() { CloseMessageDialog() },
				func(button string, index int) {
					CloseMessageDialog()
					switch index {
					case 0:
						performUpdate()
					case 1:
						_ = clipboard.ClipboardWriteAll(cmd)
						ShowOkDialog("Update command",
							"Command copied to clipboard. Run it in a terminal.", nil)
					}
				})
		})
	}()

	return nil
}

func updateCommand() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	exe, _ = filepath.Abs(exe)
	exe, _ = filepath.EvalSymlinks(exe)
	installDir := filepath.Dir(exe)

	return "curl -fsSL https://raw.githubusercontent.com/TechnoSparks/dinky/main/install.sh | " +
		"sh -s -- --install-dir " + shellQuote(installDir) + " -y"
}

func performUpdate() {
	cmd := updateCommand()
	if cmd == "" {
		ShowOkDialog("Update", "Could not locate current binary.", nil)
		return
	}
	pendingInstallerCommand = cmd
	app.Stop()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func handleSetTabSize() tview.Primitive {
	buttons := []string{"2", "4", "8", "16", "Cancel"}
	return ShowMessageDialog("Tab Size", "Select tab size:", buttons,
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			if index < len(buttons)-1 { // Not cancel
				var tabSize float64
				switch index {
				case 0:
					tabSize = 2
				case 1:
					tabSize = 4
				case 2:
					tabSize = 8
				case 3:
					tabSize = 16
				}
				currentFileBuffer.buffer.Settings["tabsize"] = tabSize
				statusBar.ShowMessage("Tab size set to " + button)
			}
		})
}

func handleSetTabCharacter() tview.Primitive {
	buffer := currentFileBuffer.buffer
	buttons := []string{"Tab", "Space", "Cancel"}
	return ShowMessageDialog("Tab Character", "Select tab character:", buttons,
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			if index < len(buttons)-1 { // Not cancel
				switch index {
				case 0:
					buffer.Settings["tabstospaces"] = false
					statusBar.ShowMessage("Tab character set to Tab")
				case 1:
					buffer.Settings["tabstospaces"] = true
					statusBar.ShowMessage("Tab character set to Space")
				}
				syncMenuFromBuffer(buffer)
			}
		})
}

func handleSetLineEndings() tview.Primitive {
	buffer := currentFileBuffer.buffer
	buttons := []string{"LF (Unix)", "CRLF (DOS)", "Cancel"}
	return ShowMessageDialog("Line Endings", "Select line ending style:", buttons,
		func() {
			CloseMessageDialog()
		},
		func(button string, index int) {
			CloseMessageDialog()
			if index < len(buttons)-1 { // Not cancel
				switch index {
				case 0:
					buffer.SetOptionNative("fileformat", "unix")
					statusBar.ShowMessage("Line endings set to LF (Unix)")
				case 1:
					buffer.SetOptionNative("fileformat", "dos")
					statusBar.ShowMessage("Line endings set to CRLF (DOS)")
				}
				syncMenuFromBuffer(buffer)
			}
		})
}

func handleSetSyntaxHighlighting() tview.Primitive {
	var buffer *buffer.Buffer
	if currentFileBuffer.buffer != nil {
		buffer = currentFileBuffer.buffer
	}

	if buffer == nil {
		statusBar.ShowMessage("No file open")
		return nil
	}

	// Get all available syntax files
	syntaxes := smidgen.ListSyntaxes()

	// Create list items from syntax files
	items := []dialog.ListItem{}
	items = append(items, dialog.ListItem{Text: "Auto-detect", Value: ""})

	for _, syntaxName := range syntaxes {
		// Capitalize the first letter for display
		displayName := strings.Title(syntaxName)
		items = append(items, dialog.ListItem{Text: displayName, Value: syntaxName})
	}

	currentFiletype := buffer.FileType()
	if currentFiletype == "Unknown" || currentFiletype == "" {
		currentFiletype = ""
	}

	return ShowListDialog(dialog.ListDialogOptions{
		Title:           "Set Syntax Highlighting",
		Message:         "Select syntax highlighting mode:",
		Buttons:         []string{"OK", "Cancel"},
		Width:           50,
		Height:          20,
		DefaultSelected: currentFiletype,
		Items:           items,
		OnCancel: func() {
			hideListDialog()
		},
		OnAccept: func(value string, buttonIndex int) {
			hideListDialog()
			if buttonIndex == 1 { // Cancel button
				return
			}

			if value == "" {
				// Auto-detect - reset filetype and trigger detection
				buffer.Settings["filetype"] = "unknown"
				statusBar.ShowMessage("Syntax highlighting set to auto-detect")
			} else {
				// Set specific syntax
				buffer.Settings["filetype"] = value
				statusBar.ShowMessage("Syntax highlighting set to " + strings.Title(value))
			}
			buffer.UpdateRules()
			syncMenuFromBuffer(buffer)
		},
	})
}

func handleSetVerticalRuler() tview.Primitive {
	var buffer *buffer.Buffer
	if currentFileBuffer.buffer != nil {
		buffer = currentFileBuffer.buffer
	}

	currentVerticalRuler := int(buffer.Settings["colorcolumn"].(float64))
	defaultValue := ""
	if currentVerticalRuler > 0 {
		defaultValue = strconv.Itoa(currentVerticalRuler)
	}

	return ShowInputDialog("Vertical Ruler", "Enter column number (0 = off):", defaultValue,
		func() {
			// On cancel
			CloseInputDialog()
		},
		func(value string, index int) {
			CloseInputDialog()
			if index == 0 || index == -1 { // OK button or Enter key in input field
				if value == "" {
					buffer.Settings["colorcolumn"] = 0.0
					statusBar.ShowMessage("Vertical ruler disabled")
					syncMenuFromBuffer(buffer)
					return
				}

				columnNum, err := strconv.Atoi(value)
				if err != nil || columnNum < 0 {
					statusBar.ShowError("Invalid column number")
					return
				}

				buffer.Settings["colorcolumn"] = float64(columnNum)
				if columnNum == 0 {
					statusBar.ShowMessage("Vertical ruler disabled")
				} else {
					statusBar.ShowMessage("Vertical ruler set to " + value)
				}
				syncMenuFromBuffer(buffer)
			}
		}, numericInputFilter)
}

func handleQuit() tview.Primitive {
	var closeNextFileBuffer func() tview.Primitive
	closeNextFileBuffer = func() tview.Primitive {
		if len(fileBuffers) > 0 {
			fileBuffer := fileBuffers[0]
			if fileBuffer.buffer.Modified() {
				selectTab(fileBuffer.uuid)
				return ShowConfirmDialog("File has unsaved changes. Close anyway?", func() {
					closeFile(fileBuffer.uuid)
					nextFocus := closeNextFileBuffer()
					if nextFocus != nil {
						app.SetFocus(nextFocus)
					}
				}, func() {})
			} else {
				closeFile(fileBuffer.uuid)
				nextFocus := closeNextFileBuffer()
				if nextFocus != nil {
					app.SetFocus(nextFocus)
				}
			}
		} else {
			app.Stop()
		}
		return nil
	}
	return closeNextFileBuffer()
}

func handleFind() tview.Primitive {
	currentFileBuffer.openFindbar()
	return currentFileBuffer.findbar
}

// Find Next: open findbar if needed, then search forward
func handleFindNext() tview.Primitive {
	currentFileBuffer.openFindbar()
	currentFileBuffer.findbar.SearchDown()
	return nil
}

// Find Previous: open findbar if needed, then search backward
func handleFindPrevious() tview.Primitive {
	currentFileBuffer.openFindbar()
	currentFileBuffer.findbar.SearchUp()
	return nil
}

func handleNextEditor() tview.Primitive {
	if len(fileBuffers) < 2 {
		return nil
	}

	for i, fileBuffer := range fileBuffers {
		if fileBuffer.uuid == fileBufferID {
			nextIndex := (i + 1) % len(fileBuffers)
			selectTab(fileBuffers[nextIndex].uuid)
			break
		}
	}
	return nil
}

func handlePreviousEditor() tview.Primitive {
	if len(fileBuffers) < 2 {
		return nil
	}

	for i, fileBuffer := range fileBuffers {
		if fileBuffer.uuid == fileBufferID {
			prevIndex := (i - 1 + len(fileBuffers)) % len(fileBuffers)
			selectTab(fileBuffers[prevIndex].uuid)
			break
		}
	}
	return nil
}

func handleConvertTabSpaces() tview.Primitive {
	currentFileBuffer.editor.Buffer().Retab()

	expandTab, ok := currentFileBuffer.buffer.Settings["tabstospaces"]
	var msg string
	if !ok || !expandTab.(bool) {
		msg = "Converted all tabs to spaces"
	} else {
		msg = "Converted all spaces to tabs"
	}
	statusBar.ShowMessage(msg)
	return nil
}

func handleToggleWhitespace() tview.Primitive {
	buffer := currentFileBuffer.buffer
	showchars := buffer.Settings["showchars"].(string)
	on := showchars != ""
	if !on {
		buffer.Settings["showchars"] = "space=·,tab=→"
	} else {
		buffer.Settings["showchars"] = ""
	}
	syncShowWhitespace(menus, !on)
	return nil
}

func handleToggleTrailingWhitespace() tview.Primitive {
	buffer := currentFileBuffer.buffer
	on := buffer.Settings["hltrailingws"].(bool)
	buffer.Settings["hltrailingws"] = !on
	syncShowTrailingWhitespace(menus, !on)
	return nil
}

func handleFindAndReplace() tview.Primitive {
	currentFileBuffer.openFindbar()
	currentFileBuffer.findbar.Expand()
	return currentFileBuffer.findbar
}

func applySettingsToOpenBuffers(newSettings settingstype.Settings) {
	for _, fileBuffer := range fileBuffers {
		fileBuffer.buffer.Settings["matchbrace"] = newSettings.ShowMatchBracket
		fileBuffer.buffer.Settings["ruler"] = newSettings.ShowLineNumbers
		fileBuffer.buffer.Settings["showwhitespace"] = newSettings.ShowWhitespace
		fileBuffer.buffer.Settings["softwrap"] = newSettings.SoftWrap
		if newSettings.SoftWrap {
			fileBuffer.editor.ActionController().GetView().StartCol = 0
		}
		fileBuffer.buffer.Settings["tabsize"] = float64(newSettings.TabSize)
		fileBuffer.buffer.Settings["tabstospaces"] = newSettings.TabCharacter == "space"
		fileBuffer.buffer.Settings["hltrailingws"] = newSettings.ShowTrailingWhitespace
		fileBuffer.buffer.Settings["colorcolumn"] = newSettings.VerticalRuler
		fileBuffer.buffer.Settings["eofnewline"] = newSettings.EnsureFinalNewline
		fileBuffer.maxLineWidthValid = false
	}
	if currentFileBuffer != nil {
		syncMenuFromBuffer(currentFileBuffer.buffer)
	}
}

var settingsDialog *settingsdialog.SettingsDialog

func handleSettings() tview.Primitive {
	settingsDialogName := "settings"
	if settingsDialog == nil {
		settingsDialog = settingsdialog.NewSettingsDialog(app)
		style.StyleSettingsDialog(settingsDialog)
		settingsDialog.SetCloseFunc(func() {
			modalPages.RemovePage(settingsDialogName)
		})
		settingsDialog.OpenSettingsFileFunc = func() { handleOpenSettingsFile() }
		settingsDialog.SetOkFunc(func(newSettings settingstype.Settings) {
			settings = newSettings
			SaveSettings(settings)
			applySettingsToOpenBuffers(settings)
			if warning := loadEditorColorScheme(settings.ColorScheme); warning != "" {
				statusBar.ShowWarning(warning)
			}
			clipboard.SetMode(settings.Clipboard)
			clipboard.SetCopyOnSelect(settings.CopyOnSelect)
		})
	}
	settingsDialog.SetSettings(settings)
	modalPages.AddPage(settingsDialogName, settingsDialog, true, true)
	return settingsDialog
}

func handleOpenSettingsFile() tview.Primitive {
	path := userSettingsPath()
	if path == "" {
		return nil
	}
	// Make sure the file exists so it can be edited.
	if _, err := os.Stat(path); err != nil {
		if err := SaveSettings(settings); err != nil {
			statusBar.ShowWarning("Could not create settings file: " + err.Error())
			return nil
		}
	}

	// Reuse an existing tab for the settings file if one is open.
	for _, fb := range fileBuffers {
		if fb.filename == path {
			selectTab(fb.uuid)
			app.SetFocus(fb.editor)
			return fb.editor
		}
	}

	if msg := loadFile(path); msg != "" {
		statusBar.ShowWarning(msg)
		return nil
	}
	if currentFileBuffer != nil {
		app.SetFocus(currentFileBuffer.editor)
	}
	return nil
}

func handleSuspend() tview.Primitive {
	app.Suspend(func() {
		// Stop GPM before suspending — the connection goes stale across SIGTSTP.
		if gpmClient != nil {
			gpmClient.Stop()
			gpmClient = nil
		}
		// Send SIGTSTP to put the process in the background
		syscall.Kill(syscall.Getpid(), syscall.SIGTSTP)
		// Reconnect GPM after the process resumes.
		if client, err := gpm.Connect(func(ev tcell.Event) { app.QueueEvent(ev) }); err != nil {
			log.Printf("GPM reconnect failed: %v", err)
		} else if client != nil {
			gpmClient = client
			gpmClient.Start()
		}
	})
	return nil
}

func transformSelection(transformFunc func(string) string) {
	if !currentFileBuffer.editor.Cursor().HasSelection() {
		statusBar.ShowWarning("No text selected")
		return
	}
	currentFileBuffer.editor.ActionController().TransformSelection(func(lines []string) []string {
		result := make([]string, len(lines))
		for i, line := range lines {
			result[i] = transformFunc(line)
		}
		return result
	})
}

func handleToUppercase() tview.Primitive {
	transformSelection(func(s string) string {
		return strings.ToUpper(s)
	})
	return nil
}

func handleToLowercase() tview.Primitive {
	transformSelection(func(s string) string {
		return strings.ToLower(s)
	})
	return nil
}

func handleURLEncode() tview.Primitive {
	transformSelection(func(s string) string {
		return url.QueryEscape(s)
	})
	return nil
}

func handleURLDecode() tview.Primitive {
	transformSelection(func(s string) string {
		decoded, err := url.QueryUnescape(s)
		if err != nil {
			statusBar.ShowWarning("Invalid URL encoding: " + err.Error())
			return s
		}
		return decoded
	})
	return nil
}

func handleSortLines() tview.Primitive {
	if !currentFileBuffer.editor.Cursor().HasSelection() {
		statusBar.ShowWarning("No text selected")
		return nil
	}
	currentFileBuffer.editor.ActionController().TransformSelection(func(lines []string) []string {
		lastLine := lines[len(lines)-1]
		if lastLine == "" { // Leave the last line out of the sort if it is zero length.
			result := append([]string(nil), lines[:len(lines)-1]...)
			slices.Sort(result)
			result = append(result, lastLine)
			return result
		} else {
			result := append([]string(nil), lines...)
			slices.Sort(result)
			return result
		}
	})
	return nil
}

func handleReverseLines() tview.Primitive {
	if !currentFileBuffer.editor.Cursor().HasSelection() {
		statusBar.ShowWarning("No text selected")
		return nil
	}
	currentFileBuffer.editor.ActionController().TransformSelection(func(lines []string) []string {
		lastLine := lines[len(lines)-1]
		if lastLine == "" { // Leave the last line out of the sort if it is zero length.
			result := append([]string(nil), lines[:len(lines)-1]...)
			slices.Reverse(result)
			result = append(result, lastLine)
			return result
		} else {
			result := append([]string(nil), lines...)
			slices.Reverse(result)
			return result
		}
	})
	return nil
}

func handleFormatJSON() tview.Primitive {
	if !currentFileBuffer.editor.Cursor().HasSelection() {
		statusBar.ShowWarning("No text selected")
		return nil
	}

	currentFileBuffer.editor.ActionController().TransformSelection(func(lines []string) []string {
		jsonStr := strings.Join(lines, "\n")
		var jsonObj interface{}
		err := json.Unmarshal([]byte(jsonStr), &jsonObj)
		if err != nil {
			statusBar.ShowWarning("Invalid JSON: " + err.Error())
			return lines
		}

		var indentChar string
		if currentFileBuffer.buffer.Settings["tabstospaces"].(bool) {
			// Spaces for indentation
			indentChar = strings.Repeat(" ", int(currentFileBuffer.buffer.Settings["tabsize"].(float64)))
		} else {
			indentChar = "\t"
		}

		// Marshal with indentation
		formattedJSON, err := json.MarshalIndent(jsonObj, "", indentChar)
		if err != nil {
			statusBar.ShowWarning("Error: " + err.Error())
			return lines
		}
		// Split back into lines
		return strings.Split(string(formattedJSON), "\n")
	})
	return nil
}

func handleHardWordWrap() tview.Primitive {
	if !currentFileBuffer.editor.Cursor().HasSelection() {
		statusBar.ShowWarning("No text selected")
		return nil
	}

	// Determine the wrap width
	wrapWidth := 0
	verticalRuler := int(currentFileBuffer.buffer.Settings["colorcolumn"].(float64))
	if verticalRuler <= 0 {
		statusBar.ShowWarning("No vertical ruler set")
		return nil
	}

	wrapWidth = verticalRuler
	currentFileBuffer.editor.ActionController().TransformSelection(func(lines []string) []string {
		if len(lines) == 0 {
			return lines
		}

		var result []string
		var paragraphLines []string

		// Process lines, grouping consecutive non-blank lines into paragraphs
		for _, line := range lines {
			trimmedLine := strings.TrimSpace(line)
			if trimmedLine == "" {
				// Blank line: wrap accumulated paragraph and add blank line
				if len(paragraphLines) > 0 {
					wrappedParagraph := utility.WrapParagraph(paragraphLines, wrapWidth)
					result = append(result, wrappedParagraph...)
					paragraphLines = nil
				}
				result = append(result, line)
			} else {
				// Non-blank line: accumulate for paragraph
				paragraphLines = append(paragraphLines, line)
			}
		}

		// Wrap any remaining paragraph
		if len(paragraphLines) > 0 {
			wrappedParagraph := utility.WrapParagraph(paragraphLines, wrapWidth)
			result = append(result, wrappedParagraph...)
		}

		return result
	})
	return nil
}

func bookmarkMove(down bool) {
	buf := currentFileBuffer.buffer
	cursor := currentFileBuffer.editor.Cursor()
	var row int
	var result int
	if down {
		row, result = buf.NextBookmark(cursor.Y)
	} else {
		row, result = buf.PreviousBookmark(cursor.Y)
	}
	if result != buffer.BookmarkResultNotFound {
		currentFileBuffer.editor.ActionController().GotoLoc(buffer.Loc{X: 0, Y: row})
		if result == buffer.BookmarkResultWrap {
			statusBar.ShowMessage("Next bookmark wrapped around")
		}
	} else {
		statusBar.ShowWarning("No bookmarks found")
	}
}

func handleNextBookmark() tview.Primitive {
	bookmarkMove(true)
	return nil
}

func handlePreviousBookmark() tview.Primitive {
	bookmarkMove(false)
	return nil
}

func handleFilterExternalCommand() tview.Primitive {
	return filtercommandaction.HandleFilterExternalCommand(app, modalPages, currentFileBuffer.editor,
		smidgenSingleLineKeyBindings, statusBar)
}
