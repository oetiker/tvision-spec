package platform

import (
	"github.com/gdamore/tcell/v2"
)

func init() {
	// Ensure terminfo overrides are loaded before any tcell screens are created
	EnsureTerminfoOverrides()
}

// Platform provides the low-level terminal/console interface
type Platform interface {
	Init() error
	Shutdown()
	
	GetScreenSize() (width, height int)
	SetCursorPos(x, y int)
	SetCursorStyle(style CursorStyle)
	
	PollEvent() interface{} // Returns platform-specific event
	PostEvent(event interface{})
	
	Clear()
	Refresh()
	DrawCell(x, y int, ch rune, fg, bg Color)
	DrawText(x, y int, text string, fg, bg Color)
	
	Beep()
	
	SupportsColor() bool
	SupportsUTF8() bool
}

type CursorStyle int

const (
	CursorNone CursorStyle = iota
	CursorUnderline
	CursorBlock
	CursorBar
)

type Color uint32

const (
	ColorDefault Color = iota
	ColorBlack
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorWhite
)

// Terminal implements Platform using tcell
type Terminal struct {
	screen tcell.Screen
	events chan interface{}
}

func NewTerminal() *Terminal {
	return &Terminal{
		events: make(chan interface{}, 100),
	}
}

func (t *Terminal) Init() error {
	var err error
	t.screen, err = tcell.NewScreen()
	if err != nil {
		return err
	}
	
	if err := t.screen.Init(); err != nil {
		return err
	}
	
	t.screen.EnableMouse()
	t.screen.Clear()
	return nil
}

func (t *Terminal) Shutdown() {
	if t.screen != nil {
		t.screen.Fini()
	}
}

func (t *Terminal) GetScreenSize() (width, height int) {
	if t.screen != nil {
		return t.screen.Size()
	}
	return 80, 25 // Default size
}

func (t *Terminal) Sync() {
	if t.screen != nil {
		t.screen.Sync()
	}
}

func (t *Terminal) SetCursorPos(x, y int) {
	if t.screen != nil {
		t.screen.ShowCursor(x, y)
	}
}

func (t *Terminal) SetCursorStyle(style CursorStyle) {
	// tcell doesn't directly support cursor styles
	if t.screen != nil {
		if style == CursorNone {
			t.screen.HideCursor()
		}
	}
}

func (t *Terminal) PollEvent() interface{} {
	if t.screen != nil {
		// Use PollEvent which blocks until event is available
		// For non-blocking, we'd need HasPendingEvent() check first
		return t.screen.PollEvent()
	}
	return nil
}

// HasPendingEvent checks if an event is available without blocking
func (t *Terminal) HasPendingEvent() bool {
	if t.screen != nil {
		return t.screen.HasPendingEvent()
	}
	return false
}

func (t *Terminal) PostEvent(event interface{}) {
	if tcellEvent, ok := event.(tcell.Event); ok && t.screen != nil {
		t.screen.PostEvent(tcellEvent)
	}
}

func (t *Terminal) Clear() {
	if t.screen != nil {
		t.screen.Clear()
	}
}

func (t *Terminal) Refresh() {
	if t.screen != nil {
		t.screen.Show()
	}
}

func (t *Terminal) DrawCell(x, y int, ch rune, fg, bg Color) {
	if t.screen != nil {
		style := tcell.StyleDefault.
			Foreground(colorToTcell(fg)).
			Background(colorToTcell(bg))
		t.screen.SetContent(x, y, ch, nil, style)
	}
}

func (t *Terminal) DrawText(x, y int, text string, fg, bg Color) {
	if t.screen != nil {
		style := tcell.StyleDefault.
			Foreground(colorToTcell(fg)).
			Background(colorToTcell(bg))
		for i, ch := range text {
			t.screen.SetContent(x+i, y, ch, nil, style)
		}
	}
}

func (t *Terminal) Beep() {
	if t.screen != nil {
		t.screen.Beep()
	}
}

func (t *Terminal) SupportsColor() bool {
	if t.screen != nil {
		return t.screen.Colors() > 0
	}
	return false
}

func (t *Terminal) SupportsUTF8() bool {
	return true // tcell handles UTF-8
}

func colorToTcell(c Color) tcell.Color {
	switch c {
	case ColorBlack:
		return tcell.ColorBlack
	case ColorRed:
		return tcell.ColorRed
	case ColorGreen:
		return tcell.ColorGreen
	case ColorYellow:
		return tcell.ColorYellow
	case ColorBlue:
		return tcell.ColorBlue
	case ColorMagenta:
		return tcell.ColorPurple
	case ColorCyan:
		return tcell.ColorTeal
	case ColorWhite:
		return tcell.ColorWhite
	default:
		return tcell.ColorDefault
	}
}