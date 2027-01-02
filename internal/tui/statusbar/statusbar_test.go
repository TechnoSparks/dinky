package statusbar

import (
	"dinky/internal/testutil"
	"strings"
	"testing"

	"dinky/internal/tui/stylecolor"

	"github.com/gdamore/tcell/v3"
	"github.com/rivo/tview"
)

func newTestScreen(t *testing.T, width, height int) *testutil.SimulationScreen {
	t.Helper()

	screen := testutil.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("failed to initialize simulation screen: %v", err)
	}
	screen.SetSize(width, height)
	t.Cleanup(screen.Fini)
	return screen
}

func screenRow(screen *testutil.SimulationScreen, y int, width int) string {
	runes := make([]rune, 0, width)
	for x := 0; x < width; x++ {
		mainc, _, _, _ := screen.GetContent(x, y)
		if mainc == 0 {
			mainc = ' '
		}
		runes = append(runes, mainc)
	}
	return string(runes)
}

func styleAt(screen *testutil.SimulationScreen, x, y int) tcell.Style {
	_, _, style, _ := screen.GetContent(x, y)
	return style
}

func assertStyleColors(t *testing.T, got tcell.Style, want tcell.Style, context string) {
	t.Helper()

	gotFG, gotBG, _ := testutil.Decompose(got)
	wantFG, wantBG, _ := testutil.Decompose(want)
	if gotFG != wantFG || gotBG != wantBG {
		t.Errorf("%s: got fg/bg %v/%v, want %v/%v", context, gotFG, gotBG, wantFG, wantBG)
	}
}

// startTestApplication runs a tview application on a SimulationScreen so that
// QueueUpdateDraw (used by the status bar's timeout timers) can be serviced.
func startTestApplication(t *testing.T) *tview.Application {
	t.Helper()

	screen := testutil.NewSimulationScreen("UTF-8")
	app := tview.NewApplication()
	app.SetScreen(screen)
	screen.SetSize(100, 10)
	app.SetRoot(tview.NewBox(), true)

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = app.Run()
	}()

	// Wait for the event loop to be running before the test starts queueing.
	app.QueueUpdate(func() {})

	t.Cleanup(func() {
		app.Stop()
		<-done
	})

	return app
}

func TestNewStatusBar(t *testing.T) {
	app := tview.NewApplication()
	statusBar := NewStatusBar(app)

	if statusBar == nil {
		t.Fatal("NewStatusBar returned nil")
	}
	if statusBar.Box == nil {
		t.Fatal("NewStatusBar returned a nil Box")
	}
	if statusBar.app != app {
		t.Error("NewStatusBar did not store the application")
	}

	tests := []struct {
		name       string
		style      tcell.Style
		wantFG     tcell.Color
		wantBG     tcell.Color
		styleLabel string
	}{
		{name: "normal", style: statusBar.Style, wantFG: stylecolor.White, wantBG: stylecolor.Blue, styleLabel: "Style"},
		{name: "message", style: statusBar.MessageStyle, wantFG: stylecolor.White, wantBG: stylecolor.Green, styleLabel: "MessageStyle"},
		{name: "error", style: statusBar.ErrorStyle, wantFG: stylecolor.White, wantBG: stylecolor.Red, styleLabel: "ErrorStyle"},
		{name: "warning", style: statusBar.WarningStyle, wantFG: stylecolor.White, wantBG: stylecolor.Yellow, styleLabel: "WarningStyle"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fg, bg := tt.style.GetForeground(), tt.style.GetBackground()
			if fg != tt.wantFG || bg != tt.wantBG {
				t.Errorf("%s fg/bg = %v/%v, want %v/%v", tt.styleLabel, fg, bg, tt.wantFG, tt.wantBG)
			}
		})
	}
}

func TestShowMessageWarningErrorLatestWinsAndStyles(t *testing.T) {
	app := startTestApplication(t)
	statusBar := NewStatusBar(app)
	statusBar.SetRect(0, 0, 100, 1)
	screen := newTestScreen(t, 100, 1)

	drawAndRead := func() string {
		t.Helper()
		statusBar.Draw(screen)
		return screenRow(screen, 0, 100)
	}

	statusBar.ShowMessage("saved")
	if statusBar.transientMessage != "saved" {
		t.Errorf("ShowMessage did not store the message: %q", statusBar.transientMessage)
	}
	row := drawAndRead()
	if !strings.Contains(row, "saved") {
		t.Errorf("message row %q does not contain message text", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.MessageStyle, "message style")

	statusBar.ShowWarning("careful")
	if statusBar.transientMessage != "careful" {
		t.Errorf("ShowWarning did not store the warning: %q", statusBar.transientMessage)
	}
	row = drawAndRead()
	if !strings.Contains(row, "careful") {
		t.Errorf("warning row %q does not contain warning text", row)
	}
	if strings.Contains(row, "saved") {
		t.Errorf("warning row %q still contains the message", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.WarningStyle, "warning style")

	statusBar.ShowError("boom")
	if statusBar.transientMessage != "boom" {
		t.Errorf("ShowError did not store the error: %q", statusBar.transientMessage)
	}
	row = drawAndRead()
	if !strings.Contains(row, "boom") {
		t.Errorf("error row %q does not contain error text", row)
	}
	if strings.Contains(row, "careful") || strings.Contains(row, "saved") {
		t.Errorf("error row %q still contains older text", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.ErrorStyle, "error style")

	// A new info message replaces the old error.
	statusBar.ShowMessage("saved again")
	row = drawAndRead()
	if !strings.Contains(row, "saved again") || strings.Contains(row, "boom") {
		t.Errorf("message row %q should replace the error", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.MessageStyle, "message style after error")

	// Clearing the transient message returns to the normal style.
	statusBar.transientMessage = ""
	statusBar.Filename = "file.txt"
	row = drawAndRead()
	if !strings.Contains(row, "file.txt") {
		t.Errorf("normal row %q does not contain filename", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.Style, "normal style")
}

func TestDrawOutput(t *testing.T) {
	tests := []struct {
		name         string
		statusBar    StatusBar
		wantContains []string
		wantMissing  []string
	}{
		{
			name: "plain LF file",
			statusBar: StatusBar{
				Filename:    "notes.txt",
				Line:        1,
				Col:         0,
				TabSize:     4,
				LineEndings: "LF",
			},
			wantContains: []string{"notes.txt", "    Ln 1, Col 0", "Tab Size: 4", "LF", "F12: Menu"},
			wantMissing:  []string{"M notes.txt", "OVR"},
		},
		{
			name: "modified overwrite CRLF file",
			statusBar: StatusBar{
				Filename:        "todo.md",
				IsModified:      true,
				Line:            12,
				Col:             7,
				IsOverwriteMode: true,
				TabSize:         8,
				LineEndings:     "CRLF",
			},
			wantContains: []string{"M todo.md", "OVR Ln 12, Col 7", "Tab Size: 8", "CRLF", "F12: Menu"},
			wantMissing:  []string{"    Ln"},
		},
		{
			name: "file diverged",
			statusBar: StatusBar{
				Filename:     "file.md",
				DiskDiverged: true,
				Line:         1,
				Col:          1,
				TabSize:      4,
				LineEndings:  "LF",
			},
			wantContains: []string{"File Diverged  file.md"},
			wantMissing:  []string{"M  File Diverged"},
		},
		{
			name: "modified file diverged",
			statusBar: StatusBar{
				Filename:     "file.md",
				IsModified:   true,
				DiskDiverged: true,
				Line:         1,
				Col:          1,
				TabSize:      4,
				LineEndings:  "LF",
			},
			wantContains: []string{"M  File Diverged  file.md"},
		},
		{
			name: "modified file deleted",
			statusBar: StatusBar{
				Filename:     "file.md",
				IsModified:   true,
				DiskDeleted:  true,
				DiskDiverged: true,
				Line:         1,
				Col:          1,
				TabSize:      4,
				LineEndings:  "LF",
			},
			wantContains: []string{"M  File Deleted  file.md"},
			wantMissing:  []string{"File Diverged"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := newTestScreen(t, 100, 1)
			statusBar := tt.statusBar
			statusBar.Box = tview.NewBox()
			statusBar.app = tview.NewApplication()
			statusBar.SetRect(0, 0, 100, 1)

			statusBar.Draw(screen)
			row := screenRow(screen, 0, 100)

			for _, want := range tt.wantContains {
				if !strings.Contains(row, want) {
					t.Errorf("row %q does not contain %q", row, want)
				}
			}
			for _, unwanted := range tt.wantMissing {
				if strings.Contains(row, unwanted) {
					t.Errorf("row %q unexpectedly contains %q", row, unwanted)
				}
			}
		})
	}
}

func TestDrawDiskBadgeUsesLocalizedStyle(t *testing.T) {
	screen := newTestScreen(t, 100, 1)
	statusBar := NewStatusBar(tview.NewApplication())
	statusBar.SetRect(0, 0, 100, 1)
	statusBar.Filename = "file.md"
	statusBar.DiskDiverged = true
	statusBar.Line = 1
	statusBar.Col = 1
	statusBar.TabSize = 4
	statusBar.LineEndings = "LF"

	statusBar.Draw(screen)

	row := screenRow(screen, 0, 100)
	if !strings.Contains(row, "File Diverged  file.md") {
		t.Fatalf("row = %q, want File Diverged  file.md", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.WarningStyle, "diverged badge")
	filenameX := len("File Diverged  ")
	assertStyleColors(t, styleAt(screen, filenameX, 0), statusBar.Style, "filename after diverged badge")
	assertStyleColors(t, styleAt(screen, 90, 0), statusBar.Style, "right side")

	// Modified adds a normal-style M before the coloured badge.
	statusBar.IsModified = true
	screen = newTestScreen(t, 100, 1)
	statusBar.Draw(screen)
	if !strings.Contains(screenRow(screen, 0, 100), "M  File Diverged  file.md") {
		t.Errorf("row = %q, want M  File Diverged  file.md", screenRow(screen, 0, 100))
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.Style, "modified marker")
	assertStyleColors(t, styleAt(screen, 3, 0), statusBar.WarningStyle, "modified diverged badge")

	// Deleted uses the existing error style.
	statusBar.IsModified = false
	statusBar.DiskDeleted = true
	screen = newTestScreen(t, 100, 1)
	statusBar.Draw(screen)
	if !strings.Contains(screenRow(screen, 0, 100), "File Deleted  file.md") {
		t.Errorf("row = %q, want File Deleted  file.md", screenRow(screen, 0, 100))
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.ErrorStyle, "deleted badge")
}

func TestDrawTemporaryMessageOverridesDiskBadge(t *testing.T) {
	screen := newTestScreen(t, 100, 1)
	statusBar := NewStatusBar(tview.NewApplication())
	statusBar.SetRect(0, 0, 100, 1)
	statusBar.Filename = "file.md"
	statusBar.DiskDiverged = true
	statusBar.transientMessage = "Find: match"
	statusBar.transientStyle = statusBar.MessageStyle

	statusBar.Draw(screen)

	row := screenRow(screen, 0, 100)
	if !strings.Contains(row, "Find: match") || strings.Contains(row, "File Diverged") {
		t.Fatalf("row = %q, want temporary message without badge", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.MessageStyle, "temporary message")

	// When the message clears, the localized badge returns.
	statusBar.transientMessage = ""
	screen = newTestScreen(t, 100, 1)
	statusBar.Draw(screen)
	row = screenRow(screen, 0, 100)
	if !strings.Contains(row, "File Diverged  file.md") {
		t.Errorf("row = %q, want badge to return", row)
	}
	assertStyleColors(t, styleAt(screen, 0, 0), statusBar.WarningStyle, "badge after message")
	assertStyleColors(t, styleAt(screen, len("File Diverged  "), 0), statusBar.Style, "filename after message")
}

func TestDrawTruncatesAndHidesFilenameBeforeRightStatus(t *testing.T) {
	longName := "very/long/path/to/some/really-long-file-name.md"

	screen := newTestScreen(t, 80, 1)
	statusBar := NewStatusBar(tview.NewApplication())
	statusBar.SetRect(0, 0, 80, 1)
	statusBar.Filename = longName
	statusBar.DiskDiverged = true
	statusBar.Line = 1
	statusBar.Col = 1
	statusBar.TabSize = 4
	statusBar.LineEndings = "LF"

	statusBar.Draw(screen)
	row := screenRow(screen, 0, 80)
	if !strings.Contains(row, "File Diverged  ") {
		t.Errorf("row = %q, want diverged badge", row)
	}
	if !strings.Contains(row, "...") {
		t.Errorf("row = %q, expected truncated filename with ellipsis", row)
	}
	if strings.Contains(row, longName) {
		t.Errorf("row = %q unexpectedly contains full long filename", row)
	}
	if !strings.Contains(row, "Ln 1, Col 1") || !strings.Contains(row, "F12: Menu") {
		t.Errorf("row = %q lost right-side status", row)
	}

	// At width 61 the right block starts at x=17 and the left side must leave
	// two blank columns before it. Only the badge fits, so the filename is
	// hidden completely.
	screen = newTestScreen(t, 61, 1)
	statusBar.SetRect(0, 0, 61, 1)
	statusBar.Draw(screen)
	row = screenRow(screen, 0, 61)
	if !strings.Contains(row, "File Diverged") {
		t.Errorf("row = %q, want badge", row)
	}
	if strings.Contains(row, "very") || strings.Contains(row, "...") {
		t.Errorf("row = %q, filename should be hidden with no room", row)
	}
	if strings.Contains(row, "File Di") && row[15:17] != "  " {
		t.Errorf("row = %q, expected two-column gap before right status", row)
	}
}

func TestUpdateHookIsCalledBeforeDraw(t *testing.T) {
	screen := newTestScreen(t, 100, 1)
	statusBar := NewStatusBar(tview.NewApplication())
	statusBar.SetRect(0, 0, 100, 1)

	hookCalls := 0
	statusBar.UpdateHook = func(sb *StatusBar) {
		hookCalls++
		sb.Filename = "from-hook.txt"
		sb.Line = 42
		sb.Col = 3
	}

	statusBar.Draw(screen)
	if hookCalls != 1 {
		t.Errorf("UpdateHook calls = %d, want 1", hookCalls)
	}
	row := screenRow(screen, 0, 100)
	if !strings.Contains(row, "from-hook.txt") || !strings.Contains(row, "Ln 42, Col 3") {
		t.Errorf("draw did not use values set by UpdateHook: %q", row)
	}

	statusBar.Draw(screen)
	if hookCalls != 2 {
		t.Errorf("UpdateHook calls after second draw = %d, want 2", hookCalls)
	}
}

func TestStatusBarSnapshot(t *testing.T) {
	sb := NewStatusBar(tview.NewApplication())
	sb.Filename = "notes.txt"
	sb.Line = 2
	sb.Col = 5
	sb.TabSize = 4
	sb.LineEndings = "LF"

	screen := newTestScreen(t, 80, 1)
	sb.SetRect(0, 0, 80, 1)
	sb.Draw(screen)
	screen.Show()
	testutil.AssertGolden(t, "statusbar_normal", screen.Snapshot())

	sb.IsModified = true
	sb.DiskDiverged = true
	screen = newTestScreen(t, 80, 1)
	sb.SetRect(0, 0, 80, 1)
	sb.Draw(screen)
	screen.Show()
	testutil.AssertGolden(t, "statusbar_diverged", screen.Snapshot())
}
