package tvision

import "github.com/oetiker/tvision-go/internal/platform"

// NewTestScreen creates a TScreen for testing purposes
// This is exported for use in tests but not part of the public API
func NewTestScreen(terminal platform.TerminalInterface) *TScreen {
	width, height := terminal.GetScreenSize()
	
	screen := &TScreen{
		terminal:      terminal,
		width:         width,
		height:        height,
		dirty:         make(map[TPoint]bool),
		doubleClickMs: 500,
	}
	
	// Allocate screen buffer
	screen.buffer = make([][]TScreenCell, height)
	for y := 0; y < height; y++ {
		screen.buffer[y] = make([]TScreenCell, width)
		for x := 0; x < width; x++ {
			screen.buffer[y][x] = TScreenCell{
				Ch:   ' ',
				Attr: NewColorAttrBIOS(0x07),
			}
		}
	}
	
	screen.ShowCursor(false)
	terminal.Clear()
	
	return screen
}