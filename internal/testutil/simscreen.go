package testutil

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// SimulationScreen is a small in-memory screen for tests, replacing tcell v2's
// removed SimulationScreen. It is backed by tcell v3's mock terminal and the
// real screen implementation.
type SimulationScreen struct {
	tcell.Screen
	width   int
	height  int
	charset string
}

// NewSimulationScreen creates a simulation screen with a default 80x24 size.
func NewSimulationScreen(charset string) *SimulationScreen {
	s := &SimulationScreen{width: 80, height: 24, charset: charset}
	s.rebuild()
	return s
}

func (s *SimulationScreen) rebuild() {
	if s.Screen != nil {
		s.Screen.Fini()
	}
	mt := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(s.width), Y: vt.Row(s.height)})
	scr, err := tcell.NewTerminfoScreenFromTty(mt)
	if err != nil {
		panic(err)
	}
	if err := scr.Init(); err != nil {
		panic(err)
	}
	s.Screen = scr
}

// Init implements part of the old SimulationScreen API. The screen is already
// initialized by NewSimulationScreen / SetSize.
func (s *SimulationScreen) Init() error {
	if s.Screen == nil {
		s.rebuild()
	}
	return nil
}

// SetSize resizes the screen. tcell v3's mock terminal does not propagate size
// changes to an already-created screen, so rebuild it at the new size.
func (s *SimulationScreen) SetSize(width, height int) {
	s.width, s.height = width, height
	s.rebuild()
}

// Fini finalizes the underlying screen.
func (s *SimulationScreen) Fini() {
	if s.Screen != nil {
		s.Screen.Fini()
		s.Screen = nil
	}
}

// GetContent returns the cell contents in the old tcell v2 SimulationScreen
// shape so existing test helpers stay readable.
func (s *SimulationScreen) GetContent(x, y int) (mainc rune, combc []rune, style tcell.Style, width int) {
	str, style, width := s.Screen.Get(x, y)
	runes := []rune(str)
	if len(runes) == 0 {
		return 0, nil, style, width
	}
	return runes[0], runes[1:], style, width
}

// Decompose returns a style's foreground, background and attributes, matching
// the old tcell v2 Style.Decompose helper.
func Decompose(style tcell.Style) (fg, bg tcell.Color, attr tcell.AttrMask) {
	return style.GetForeground(), style.GetBackground(), style.GetAttributes()
}
