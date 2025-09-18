package tvision

import (
	"strings"
)

// TMemo is a simple multi-line text editor
// It's a simpler version of TEditor, suitable for small text inputs
type TMemo struct {
	TScroller  // Value embedding, no pointer
	lines      []string   // The text lines
	cursorX    int        // Cursor column position (0-based)
	cursorY    int        // Cursor line position (0-based)
	selStart   TPoint     // Selection start point
	selEnd     TPoint     // Selection end point
	selecting  bool       // Currently selecting text
	modified   bool       // Text has been modified
	maxLength  int        // Maximum text length (0 = unlimited)
	indicator  *TIndicator // Optional position indicator
}

// NewTMemo creates a new memo editor
func NewTMemo(bounds TRect, hScrollBar, vScrollBar *TScrollBar, indicator *TIndicator, bufSize int) *TMemo {
	m := &TMemo{
		TScroller:  *NewTScroller(bounds, hScrollBar, vScrollBar),
		lines:      []string{""},  // Start with one empty line
		cursorX:    0,
		cursorY:    0,
		selStart:   TPoint{X: -1, Y: -1},
		selEnd:     TPoint{X: -1, Y: -1},
		selecting:  false,
		modified:   false,
		maxLength:  bufSize,
		indicator:  indicator,
	}
	m.growMode = GfGrowHiX | GfGrowHiY
	m.eventMask = EvMouseDown | EvKeyDown | EvCommand | EvBroadcast
	// ShowCursor() - cursor visibility handled by view state
	// No Self pointer needed!
	
	// Set initial scroll limits
	m.SetLimit(0, 1)  // Start with 1 line
	
	return m
}

// Select implements TView interface
func (m *TMemo) Select(mode SelectMode) {
	m.selectBasic(m, mode)
}

// SetState implements TView interface
func (m *TMemo) SetState(flags StateFlags, enable bool) {
	m.setStateHelper(m, flags, enable)
}

// Focus implements TView interface
func (m *TMemo) Focus() bool {
	return m.focusHelper(m)
}

// Locate implements TView interface
func (m *TMemo) Locate(bounds TRect) {
	m.locateHelper(m, bounds)
}

// DragView implements TView interface
func (m *TMemo) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (m *TMemo) Show() {
	m.showHelper(m)
}

// Hide implements TView interface
func (m *TMemo) Hide() {
	m.hideHelper(m)
}

// BlockCursor implements TView interface
func (m *TMemo) BlockCursor() {
	m.blockCursorHelper(m)
}

// NormalCursor implements TView interface
func (m *TMemo) NormalCursor() {
	m.normalCursorHelper(m)
}

// ShutDown implements TView interface
func (m *TMemo) ShutDown() {
	m.shutDownHelper(m)
}

// Draw renders the memo contents
func (m *TMemo) Draw() {
	// Get colors from theme
	normalColor := GetThemeColor(ThemeMemoNormal)
	selectedColor := GetThemeColor(ThemeMemoSelected)
	
	// Calculate visible range
	size := m.bounds.Size()
	startY := m.Delta.Y
	endY := startY + size.Y
	if endY > len(m.lines) {
		endY = len(m.lines)
	}
	
	// Draw each visible line
	for y := 0; y < size.Y; y++ {
		lineIdx := startY + y
		
		// Create draw buffer for this line
		buf := NewTDrawBuffer(size.X)
		
		if lineIdx < len(m.lines) {
			// Get the line text
			line := m.lines[lineIdx]
			
			// Handle horizontal scrolling
			startX := m.Delta.X
			visibleText := ""
			if startX < len(line) {
				endX := startX + size.X
				if endX > len(line) {
					endX = len(line)
				}
				visibleText = line[startX:endX]
			}
			
			// Fill the buffer with the line text
			for x, ch := range visibleText {
				// Check if this character is selected
				color := normalColor
				if m.isSelected(startX+x, lineIdx) {
					color = selectedColor
				}
				buf.MoveChar(x, ch, color, 1)
			}
			
			// Fill rest of line with spaces
			if len(visibleText) < size.X {
				buf.MoveChar(len(visibleText), ' ', normalColor, size.X-len(visibleText))
			}
		} else {
			// Empty line (beyond text)
			buf.MoveChar(0, ' ', normalColor, size.X)
		}
		
		// Write the buffer to screen
		m.writeLine(0, y, size.X, 1, buf)
	}
	
	// Update cursor position
	m.SetCursor(m.cursorX-m.Delta.X, m.cursorY-m.Delta.Y)
	
	// Update indicator if present
	if m.indicator != nil {
		m.indicator.SetValue(TPoint{X: m.cursorX + 1, Y: m.cursorY + 1}) // 1-based for display
	}
}

// writeLine writes a draw buffer to the view
func (m *TMemo) writeLine(x, y, width, height int, buf *TDrawBuffer) {
	data := buf.GetData()
	for i := 0; i < width && i < len(data); i++ {
		m.WriteChar(x+i, y, data[i].Ch, data[i].Attr)
	}
}

// HandleEvent handles input events
func (m *TMemo) HandleEvent(event *TEvent) bool {
	handled := m.TScroller.HandleEvent(event)
	if handled {
		return true
	}
	
	switch event.What {
	case EvKeyDown:
		return m.handleKey(event)
	case EvMouseDown:
		return m.handleMouse(event)
	case EvCommand:
		return m.handleCommand(event)
	}
	
	return false
}

// handleKey processes keyboard input
func (m *TMemo) handleKey(event *TEvent) bool {
	key := event.KeyDown
	handled := true
	
	switch key.KeyCode {
	case KbLeft:
		m.moveCursor(-1, 0)
	case KbRight:
		m.moveCursor(1, 0)
	case KbUp:
		m.moveCursor(0, -1)
	case KbDown:
		m.moveCursor(0, 1)
	case KbHome:
		m.cursorX = 0
		m.makeCursorVisible()
	case KbEnd:
		if m.cursorY < len(m.lines) {
			m.cursorX = len(m.lines[m.cursorY])
			m.makeCursorVisible()
		}
	case KbPgUp:
		m.moveCursor(0, -m.bounds.Size().Y)
	case KbPgDn:
		m.moveCursor(0, m.bounds.Size().Y)
	case KbBackSpace:
		m.backspace()
	case KbDel:
		m.deleteChar()
	case KbEnter:
		m.insertNewLine()
	default:
		// Check for printable character
		if key.CharCode >= 32 && key.CharCode < 127 {
			m.insertChar(rune(key.CharCode))
		} else {
			handled = false
		}
	}
	
	if handled {
		ClearEvent(event)
		DrawView(m)
		return true
	}
	return false
}

// handleMouse processes mouse events
func (m *TMemo) handleMouse(event *TEvent) bool {
	mouse := MakeLocal(event.Mouse.Where, m.origin)
	
	size := m.bounds.Size()
	if mouse.X >= 0 && mouse.X < size.X && mouse.Y >= 0 && mouse.Y < size.Y {
		// Click inside memo
		newY := m.Delta.Y + mouse.Y
		newX := m.Delta.X + mouse.X
		
		// Constrain to valid positions
		if newY >= len(m.lines) {
			newY = len(m.lines) - 1
		}
		if newY < 0 {
			newY = 0
		}
		
		if newY < len(m.lines) {
			if newX > len(m.lines[newY]) {
				newX = len(m.lines[newY])
			}
			if newX < 0 {
				newX = 0
			}
			
			m.cursorY = newY
			m.cursorX = newX
			DrawView(m)
			ClearEvent(event)
			return true
		}
	}
	return false
}

// handleCommand processes commands
func (m *TMemo) handleCommand(event *TEvent) bool {
	switch event.Message.Command {
	case CmCut:
		m.cut()
		ClearEvent(event)
		return true
	case CmCopy:
		m.copy()
		ClearEvent(event)
		return true
	case CmPaste:
		m.paste()
		ClearEvent(event)
		return true
	case CmClear:
		m.clear()
		ClearEvent(event)
		return true
	}
	return false
}

// moveCursor moves the cursor by the specified delta
func (m *TMemo) moveCursor(dx, dy int) {
	m.cursorY += dy
	if m.cursorY < 0 {
		m.cursorY = 0
	}
	if m.cursorY >= len(m.lines) {
		m.cursorY = len(m.lines) - 1
	}
	
	m.cursorX += dx
	if m.cursorX < 0 {
		if m.cursorY > 0 {
			// Move to end of previous line
			m.cursorY--
			m.cursorX = len(m.lines[m.cursorY])
		} else {
			m.cursorX = 0
		}
	} else if m.cursorY < len(m.lines) && m.cursorX > len(m.lines[m.cursorY]) {
		if m.cursorY < len(m.lines)-1 {
			// Move to start of next line
			m.cursorY++
			m.cursorX = 0
		} else {
			m.cursorX = len(m.lines[m.cursorY])
		}
	}
	
	m.makeCursorVisible()
}

// makeCursorVisible ensures the cursor is in the visible area
func (m *TMemo) makeCursorVisible() {
	// Horizontal scrolling
	size := m.bounds.Size()
	if m.cursorX < m.Delta.X {
		m.ScrollTo(m.cursorX, m.Delta.Y)
	} else if m.cursorX >= m.Delta.X+size.X {
		m.ScrollTo(m.cursorX-size.X+1, m.Delta.Y)
	}
	
	// Vertical scrolling
	if m.cursorY < m.Delta.Y {
		m.ScrollTo(m.Delta.X, m.cursorY)
	} else if m.cursorY >= m.Delta.Y+size.Y {
		m.ScrollTo(m.Delta.X, m.cursorY-size.Y+1)
	}
	
	// Update cursor position
	m.SetCursor(m.cursorX-m.Delta.X, m.cursorY-m.Delta.Y)
}

// insertChar inserts a character at the cursor position
func (m *TMemo) insertChar(ch rune) {
	if m.cursorY >= len(m.lines) {
		return
	}
	
	line := m.lines[m.cursorY]
	
	// Check max length
	if m.maxLength > 0 && m.getTextLength() >= m.maxLength {
		return
	}
	
	// Insert character
	newLine := line[:m.cursorX] + string(ch) + line[m.cursorX:]
	m.lines[m.cursorY] = newLine
	m.cursorX++
	m.modified = true
	m.makeCursorVisible()
}

// insertNewLine inserts a line break at the cursor position
func (m *TMemo) insertNewLine() {
	if m.cursorY >= len(m.lines) {
		return
	}
	
	line := m.lines[m.cursorY]
	
	// Split the current line
	leftPart := line[:m.cursorX]
	rightPart := line[m.cursorX:]
	
	// Update current line and insert new line
	m.lines[m.cursorY] = leftPart
	newLines := make([]string, 0, len(m.lines)+1)
	newLines = append(newLines, m.lines[:m.cursorY+1]...)
	newLines = append(newLines, rightPart)
	newLines = append(newLines, m.lines[m.cursorY+1:]...)
	m.lines = newLines
	
	// Move cursor to start of new line
	m.cursorY++
	m.cursorX = 0
	m.modified = true
	
	// Update scroll limits
	m.SetLimit(m.getMaxLineLength(), len(m.lines))
	m.makeCursorVisible()
}

// backspace deletes the character before the cursor
func (m *TMemo) backspace() {
	if m.cursorX == 0 && m.cursorY == 0 {
		return // Nothing to delete
	}
	
	if m.cursorX == 0 {
		// Join with previous line
		if m.cursorY > 0 {
			prevLine := m.lines[m.cursorY-1]
			currLine := m.lines[m.cursorY]
			m.lines[m.cursorY-1] = prevLine + currLine
			
			// Remove current line
			m.lines = append(m.lines[:m.cursorY], m.lines[m.cursorY+1:]...)
			
			m.cursorY--
			m.cursorX = len(prevLine)
			m.modified = true
			
			// Update scroll limits
			m.SetLimit(m.getMaxLineLength(), len(m.lines))
		}
	} else {
		// Delete character in current line
		line := m.lines[m.cursorY]
		m.lines[m.cursorY] = line[:m.cursorX-1] + line[m.cursorX:]
		m.cursorX--
		m.modified = true
	}
	
	m.makeCursorVisible()
}

// deleteChar deletes the character at the cursor
func (m *TMemo) deleteChar() {
	if m.cursorY >= len(m.lines) {
		return
	}
	
	line := m.lines[m.cursorY]
	
	if m.cursorX < len(line) {
		// Delete character in current line
		m.lines[m.cursorY] = line[:m.cursorX] + line[m.cursorX+1:]
		m.modified = true
	} else if m.cursorY < len(m.lines)-1 {
		// Join with next line
		nextLine := m.lines[m.cursorY+1]
		m.lines[m.cursorY] = line + nextLine
		
		// Remove next line
		m.lines = append(m.lines[:m.cursorY+1], m.lines[m.cursorY+2:]...)
		m.modified = true
		
		// Update scroll limits
		m.SetLimit(m.getMaxLineLength(), len(m.lines))
	}
}

// clear clears all text
func (m *TMemo) clear() {
	m.lines = []string{""}
	m.cursorX = 0
	m.cursorY = 0
	m.modified = true
	m.SetLimit(0, 1)
	DrawView(m)
}

// cut cuts selected text to clipboard (simplified - just deletes for now)
func (m *TMemo) cut() {
	// TODO: Implement clipboard support
	m.deleteSelection()
}

// copy copies selected text to clipboard
func (m *TMemo) copy() {
	// TODO: Implement clipboard support
}

// paste pastes from clipboard
func (m *TMemo) paste() {
	// TODO: Implement clipboard support
}

// deleteSelection deletes the currently selected text
func (m *TMemo) deleteSelection() {
	// TODO: Implement selection support
}

// isSelected checks if a position is within the selection
func (m *TMemo) isSelected(x, y int) bool {
	// TODO: Implement selection support
	return false
}

// getTextLength returns the total length of the text
func (m *TMemo) getTextLength() int {
	total := 0
	for i, line := range m.lines {
		total += len(line)
		if i < len(m.lines)-1 {
			total++ // Count newline
		}
	}
	return total
}

// getMaxLineLength returns the length of the longest line
func (m *TMemo) getMaxLineLength() int {
	maxLen := 0
	for _, line := range m.lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	return maxLen
}

// GetText returns the text as a single string
func (m *TMemo) GetText() string {
	return strings.Join(m.lines, "\n")
}

// SetText sets the text content
func (m *TMemo) SetText(text string) {
	m.lines = strings.Split(text, "\n")
	if len(m.lines) == 0 {
		m.lines = []string{""}
	}
	
	// Reset cursor
	m.cursorX = 0
	m.cursorY = 0
	m.modified = false
	
	// Update scroll limits
	m.SetLimit(m.getMaxLineLength(), len(m.lines))
	DrawView(m)
}

// IsModified returns true if the text has been modified
func (m *TMemo) IsModified() bool {
	return m.modified
}

// SetModified sets the modified flag
func (m *TMemo) SetModified(modified bool) {
	m.modified = modified
}