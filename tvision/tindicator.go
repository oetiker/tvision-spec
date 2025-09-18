package tvision

import "fmt"

// TIndicator displays the current line and column position
// Used primarily in editors to show cursor position
type TIndicator struct {
	TViewCore  // Value embedding, no pointer
	Location TPoint // Current cursor location to display
}

// NewTIndicator creates a new indicator
func NewTIndicator(bounds TRect) *TIndicator {
	i := &TIndicator{
		TViewCore: NewTViewCore(bounds),
		Location:  TPoint{X: 1, Y: 1}, // Default to line 1, column 1
	}
	// No Self pointer needed!
	i.growMode = GfGrowLoY | GfGrowHiX | GfGrowHiY
	return i
}

// Select implements TView interface
func (i *TIndicator) Select(mode SelectMode) {
	i.selectBasic(i, mode)
}

// SetState implements TView interface
func (i *TIndicator) SetState(flags StateFlags, enable bool) {
	i.setStateHelper(i, flags, enable)
}

// Focus implements TView interface
func (i *TIndicator) Focus() bool {
	return i.focusHelper(i)
}

// Locate implements TView interface
func (i *TIndicator) Locate(bounds TRect) {
	i.locateHelper(i, bounds)
}

// DragView implements TView interface
func (i *TIndicator) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	i.dragViewHelper(i, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (i *TIndicator) Show() {
	i.showHelper(i)
}

// Hide implements TView interface
func (i *TIndicator) Hide() {
	i.hideHelper(i)
}

// BlockCursor implements TView interface
func (i *TIndicator) BlockCursor() {
	i.blockCursorHelper(i)
}

// NormalCursor implements TView interface
func (i *TIndicator) NormalCursor() {
	i.normalCursorHelper(i)
}

// ShutDown implements TView interface
func (i *TIndicator) ShutDown() {
	i.shutDownHelper(i)
}

// Draw renders the indicator
func (i *TIndicator) Draw() {
	// Get color from theme
	color := GetThemeColor(ThemeIndicatorNormal)
	
	// Create the position string
	// Format: "Line:Col" or "LLL:CCC" depending on available space
	var posStr string
	size := i.bounds.Size()
	if size.X >= 12 {
		// Full format with labels
		posStr = fmt.Sprintf(" %d:%d ", i.Location.Y, i.Location.X)
	} else if size.X >= 7 {
		// Compact format
		posStr = fmt.Sprintf("%d:%d", i.Location.Y, i.Location.X)
	} else {
		// Very compact - just line number
		posStr = fmt.Sprintf("%d", i.Location.Y)
	}
	
	// Create a draw buffer
	buf := NewTDrawBuffer(size.X)
	
	// Fill with spaces first
	buf.MoveChar(0, ' ', color, size.X)
	
	// Center the text if there's room
	startX := 0
	if len(posStr) < size.X {
		startX = (size.X - len(posStr)) / 2
	}
	
	// Write the position string
	buf.MoveStr(startX, posStr, color)
	
	// Write the buffer to screen
	i.writeLine(0, 0, size.X, 1, buf)
}

// writeLine writes a draw buffer to the view
func (i *TIndicator) writeLine(x, y, width, height int, buf *TDrawBuffer) {
	data := buf.GetData()
	for idx := 0; idx < width && idx < len(data); idx++ {
		i.WriteChar(x+idx, y, data[idx].Ch, data[idx].Attr)
	}
}

// SetValue updates the cursor position display
func (i *TIndicator) SetValue(location TPoint) {
	if i.Location != location {
		i.Location = location
		DrawView(i)
	}
}

// GetValue returns the current cursor position
func (i *TIndicator) GetValue() TPoint {
	return i.Location
}

