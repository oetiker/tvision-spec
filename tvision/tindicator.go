package tvision

import "fmt"

// TIndicator displays the current line and column position
// Used primarily in editors to show cursor position
type TIndicator struct {
	TViewCore        // Value embedding, no pointer
	Location  TPoint // Current cursor location to display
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

// Draw renders the indicator
func (i *TIndicator) drawHelper(actual TView) {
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
		i.DrawView()
	}
}

// GetValue returns the current cursor position
func (i *TIndicator) GetValue() TPoint {
	return i.Location
}
