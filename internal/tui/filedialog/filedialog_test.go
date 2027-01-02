package filedialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/rivo/tview"
)

func TestWorkDirButtonLabel(t *testing.T) {
	app := tview.NewApplication()
	fileDialog := NewFileDialog(app)
	if got, want := fileDialog.WorkDirButton.GetLabel(), "[::u]W[::U]ork Dir"; got != want {
		t.Errorf("WorkDirButton label = %q, want %q", got, want)
	}
}

func TestWorkDirButtonJumpsToCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	app := tview.NewApplication()
	fileDialog := NewFileDialog(app)
	fileDialog.DirectoryField.SetText(t.TempDir())

	fileDialog.WorkDirButton.InputHandler()(
		tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone),
		func(tview.Primitive) {},
	)

	if got := filepath.Clean(fileDialog.DirectoryField.GetText()); got != filepath.Clean(cwd) {
		t.Errorf("DirectoryField = %q, want %q", got, cwd)
	}
}

func TestAltWJumpsToCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	app := tview.NewApplication()
	fileDialog := NewFileDialog(app)
	fileDialog.DirectoryField.SetText(t.TempDir())

	event := fileDialog.handleShortcuts(tcell.NewEventKey(tcell.KeyRune, "w", tcell.ModAlt))
	if event != nil {
		t.Errorf("Alt+W was not consumed")
	}

	if got := filepath.Clean(fileDialog.DirectoryField.GetText()); got != filepath.Clean(cwd) {
		t.Errorf("DirectoryField = %q, want %q", got, cwd)
	}
}
