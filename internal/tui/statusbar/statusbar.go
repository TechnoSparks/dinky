package statusbar

import (
	"dinky/internal/tui/stylecolor"
	"dinky/internal/tui/utils"
	"fmt"
	"time"

	runewidth "github.com/mattn/go-runewidth"
	"github.com/rivo/tview"

	"github.com/gdamore/tcell/v2"
)

const (
	MESSAGE_TIMEOUT = 5 * time.Second
	ERROR_TIMEOUT   = 15 * time.Second
)

type StatusBar struct {
	*tview.Box
	app              *tview.Application
	Style            tcell.Style
	MessageStyle     tcell.Style
	ErrorStyle       tcell.Style
	WarningStyle     tcell.Style
	Filename         string
	IsModified       bool
	DiskDiverged     bool
	DiskDeleted      bool
	Line             int
	Col              int
	LineEndings      string
	TabSize          int
	transientMessage string
	transientStyle   tcell.Style
	messageSeq       uint64
	IsOverwriteMode  bool
	UpdateHook       func(statusBar *StatusBar) // Hook for updating the status bar
}

func NewStatusBar(app *tview.Application) *StatusBar {
	fg := stylecolor.White
	bg := stylecolor.Blue

	return &StatusBar{
		Box:          tview.NewBox(),
		app:          app,
		Style:        tcell.StyleDefault.Foreground(fg).Background(bg),
		MessageStyle: tcell.StyleDefault.Foreground(fg).Background(stylecolor.Green),
		ErrorStyle:   tcell.StyleDefault.Foreground(fg).Background(stylecolor.Red),
		WarningStyle: tcell.StyleDefault.Foreground(fg).Background(stylecolor.Yellow),
	}
}

func (statusBar *StatusBar) ShowMessage(message string) {
	statusBar.showTransientMessage(message, statusBar.MessageStyle, MESSAGE_TIMEOUT)
}

func (statusBar *StatusBar) ShowWarning(message string) {
	statusBar.showTransientMessage(message, statusBar.WarningStyle, MESSAGE_TIMEOUT)
}

func (statusBar *StatusBar) ShowError(errorMessage string) {
	statusBar.showTransientMessage(errorMessage, statusBar.ErrorStyle, ERROR_TIMEOUT)
}

func (statusBar *StatusBar) showTransientMessage(message string, style tcell.Style, timeout time.Duration) {
	statusBar.transientMessage = message
	statusBar.transientStyle = style
	statusBar.scheduleMessageReset(timeout)
}

func (statusBar *StatusBar) scheduleMessageReset(timeOut time.Duration) {
	statusBar.messageSeq++
	seq := statusBar.messageSeq
	time.AfterFunc(timeOut, func() {
		statusBar.app.QueueUpdateDraw(func() {
			if statusBar.messageSeq != seq {
				return
			}
			statusBar.transientMessage = ""
		})
	})
}

func (statusBar *StatusBar) Draw(screen tcell.Screen) {
	if statusBar.UpdateHook != nil {
		statusBar.UpdateHook(statusBar)
	}

	x, y, width, _ := statusBar.GetInnerRect()

	style := statusBar.Style
	diskStatus := ""
	if statusBar.DiskDeleted {
		diskStatus = "File Deleted"
	} else if statusBar.DiskDiverged {
		diskStatus = "File Diverged"
	}

	// Ephemeral messages take over the whole left portion and its style.
	temporaryMessage := statusBar.transientMessage
	if temporaryMessage != "" {
		style = statusBar.transientStyle
	}

	overwrite := "    "
	if statusBar.IsOverwriteMode {
		overwrite = "OVR "
	}
	cursorMessage := fmt.Sprintf("%sLn %d, Col %d", overwrite, statusBar.Line, statusBar.Col)
	padding := 15 - runewidth.StringWidth(cursorMessage)
	for i := 0; i < padding; i++ {
		cursorMessage += " "
	}
	rightMessage := fmt.Sprintf("%s  Tab Size: %d  %s  F12: Menu", cursorMessage, statusBar.TabSize, statusBar.LineEndings)
	rx := width - runewidth.StringWidth(rightMessage) - 1

	// Leave a margin before the right-hand status information.
	const rightGap = 2
	leftMaxX := rx - rightGap
	if leftMaxX < x {
		leftMaxX = x
	}

	utils.DrawHorizontalLine(screen, x, y, width, style, ' ')

	leftX := x
	drawLeft := func(text string, textStyle tcell.Style) {
		if leftX >= leftMaxX || text == "" {
			return
		}
		clipped := runewidth.Truncate(text, leftMaxX-leftX, "")
		utils.DrawText(screen, leftX, y, clipped, textStyle)
		leftX += runewidth.StringWidth(clipped)
	}

	if temporaryMessage != "" {
		drawLeft(temporaryMessage, style)
	} else if diskStatus != "" {
		baseStyle := statusBar.Style
		if statusBar.IsModified {
			drawLeft("M  ", baseStyle)
		}
		badgeStyle := statusBar.WarningStyle
		if statusBar.DiskDeleted {
			badgeStyle = statusBar.ErrorStyle
		}
		drawLeft(diskStatus, badgeStyle)

		// The filename only appears if there is room for the separator and at
		// least one character; otherwise hide it completely.
		if remaining := leftMaxX - leftX; remaining > 2 {
			drawLeft("  ", baseStyle)
			drawLeft(truncateStatusText(statusBar.Filename, leftMaxX-leftX), baseStyle)
		}
	} else {
		baseStyle := statusBar.Style
		if statusBar.IsModified {
			drawLeft("M ", baseStyle)
		}
		drawLeft(truncateStatusText(statusBar.Filename, leftMaxX-leftX), baseStyle)
	}

	utils.DrawText(screen, rx, y, rightMessage, style)
}

func truncateStatusText(text string, maxWidth int) string {
	if maxWidth <= 0 || text == "" {
		return ""
	}
	if runewidth.StringWidth(text) <= maxWidth {
		return text
	}
	const ellipsis = "..."
	if maxWidth <= len(ellipsis) {
		return runewidth.Truncate(text, maxWidth, "")
	}
	return runewidth.Truncate(text, maxWidth, ellipsis)
}
