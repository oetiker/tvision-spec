package tvision

import (
	"unicode"
	"unicode/utf8"
)

// Input line mode constants
const (
	IlMaxBytes uint16 = 0 // Limit by byte count
	IlMaxWidth uint16 = 1 // Limit by display width
	IlMaxChars uint16 = 2 // Limit by character count
)

// TInputLine represents a single-line text input control
type TInputLine struct {
	TViewCore  // Value embedding, no pointer
	Data      string   // Current text content
	MaxLen    int      // Maximum length in bytes
	MaxWidth  int      // Maximum display width
	MaxChars  int      // Maximum character count
	CurPos    int      // Current cursor position (byte offset)
	FirstPos  int      // First visible position (display width)
	SelStart  int      // Selection start (byte offset)
	SelEnd    int      // Selection end (byte offset)
	Anchor    int      // Selection anchor for mouse/keyboard selection
	OldData   string   // Previous data for validation
	OldCurPos int      // Previous cursor position
	OldSelStart int    // Previous selection start
	OldSelEnd   int    // Previous selection end
	OldFirstPos int    // Previous first position
	Validator interface{} // Optional validator (not implemented yet)
}

// NewTInputLine creates a new input line control
func NewTInputLine(bounds TRect, maxLen int) *TInputLine {
	return NewTInputLineWithMode(bounds, maxLen, IlMaxBytes)
}

// NewTInputLineWithMode creates a new input line with specified limit mode
func NewTInputLineWithMode(bounds TRect, limit int, limitMode uint16) *TInputLine {
	il := &TInputLine{
		TViewCore: NewTViewCore(bounds),
		Data:      "",
		CurPos:    0,
		FirstPos:  0,
		SelStart:  0,
		SelEnd:    0,
		Anchor:    0,
	}
	
	// Set limits based on mode
	switch limitMode {
	case IlMaxBytes:
		il.MaxLen = min(max(limit-1, 0), 65535)
		il.MaxWidth = 65535
		il.MaxChars = 65535
	case IlMaxWidth:
		il.MaxLen = 255
		il.MaxWidth = limit
		il.MaxChars = 65535
	case IlMaxChars:
		il.MaxLen = 255
		il.MaxWidth = 65535
		il.MaxChars = limit
	}
	
	// Set view state and options
	il.state |= SfCursorVis
	il.options |= OfSelectable | OfFirstClick
	il.eventMask = EvMouseDown | EvKeyDown | EvCommand | EvBroadcast
	// No Self pointer needed!
	
	return il
}

// Select implements TView interface
func (il *TInputLine) Select(mode SelectMode) {
	il.selectBasic(il, mode)
}

// SetState implements TView interface
func (il *TInputLine) SetState(flags StateFlags, enable bool) {
	il.setStateHelper(il, flags, enable)

	if flags == SfSelected || (flags == SfActive && il.GetState(SfSelected)) {
		il.SelectAll(enable)
	}
}

// Focus implements TView interface
func (il *TInputLine) Focus() bool {
	return il.focusHelper(il)
}

// Locate implements TView interface
func (il *TInputLine) Locate(bounds TRect) {
	il.locateHelper(il, bounds)
}

// DragView implements TView interface
func (il *TInputLine) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	il.dragViewHelper(il, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (il *TInputLine) Show() {
	il.showHelper(il)
}

// Hide implements TView interface
func (il *TInputLine) Hide() {
	il.hideHelper(il)
}

// BlockCursor implements TView interface
func (il *TInputLine) BlockCursor() {
	il.blockCursorHelper(il)
}

// NormalCursor implements TView interface
func (il *TInputLine) NormalCursor() {
	il.normalCursorHelper(il)
}

// ShutDown implements TView interface
func (il *TInputLine) ShutDown() {
	il.shutDownHelper(il)
}

// Draw renders the input line
func (il *TInputLine) Draw() {
	// Create draw buffer
	size := il.bounds.Size()
	buf := NewTDrawBuffer(size.X)
	
	// Get color from theme based on state
	var color TColorAttr
	if il.GetState(SfDisabled) {
		color = GetThemeColor(ThemeInputDisabled)
	} else if il.GetState(SfFocused) {
		color = GetThemeColor(ThemeInputFocused)
	} else {
		color = GetThemeColor(ThemeInputNormal)
	}
	
	// Fill with spaces
	buf.MoveChar(0, ' ', color, size.X)
	
	// Calculate visible text
	if size.X > 1 && len(il.Data) > 0 {
		// Get the visible portion of text
		visibleText := il.getVisibleText()
		
		// Determine where to place text (leave room for arrows)
		startX := 0
		endX := size.X
		
		if il.canScroll(-1) {
			startX = 1 // Reserve space for left arrow
			buf.MoveChar(0, '<', color, 1)
		}
		if il.canScroll(1) {
			endX = size.X - 1 // Reserve space for right arrow
			buf.MoveChar(size.X-1, '>', color, 1)
		}
		
		// Write visible text
		if endX > startX {
			// Truncate if needed
			runes := []rune(visibleText)
			maxLen := endX - startX
			if len(runes) > maxLen {
				visibleText = string(runes[:maxLen])
			}
			buf.MoveStr(startX, visibleText, color)
		}
	}
	
	// Write the buffer
	il.WriteBuf(0, 0, size.X, 1, buf)
	
	// Handle selection highlighting
	if il.GetState(SfSelected) && il.SelStart < il.SelEnd {
		// Calculate visible selection range
		selStartPos := il.displayedPos(il.SelStart) - il.FirstPos
		selEndPos := il.displayedPos(il.SelEnd) - il.FirstPos
		
		selStartPos = max(0, selStartPos)
		selEndPos = min(size.X-1, selEndPos)
		
		// Highlight selected region
		if selStartPos < selEndPos {
			// For now, we can't highlight with different colors without color support
			// This would need platform-specific implementation
		}
	}
	
	// Set cursor position
	cursorX := il.displayedPos(il.CurPos) - il.FirstPos
	if il.canScroll(-1) {
		cursorX++ // Adjust for left arrow
	}
	cursorX = max(0, min(cursorX, size.X-1))
	il.SetCursor(cursorX, 0)
}

// HandleEvent processes input line events
func (il *TInputLine) HandleEvent(event *TEvent) bool {
	// Save state for validation
	oldState := il.GetState(SfSelected)
	
	// Base class handling not needed for input line
	
	if il.GetState(SfSelected) {
		switch event.What {
		case EvMouseDown:
			il.handleMouseDown(event)
			
		case EvKeyDown:
			il.handleKeyDown(event)
			
		case EvCommand:
			il.handleCommand(event)
		}
	}
	
	// Update commands if selection state changed
	if oldState != il.GetState(SfSelected) && il.GetState(SfSelected) {
		il.updateCommands()
	}
	
	return false
}

// handleMouseDown processes mouse events
func (il *TInputLine) handleMouseDown(event *TEvent) {
	mouse := MakeLocal(event.Mouse.Where, il.origin)
	
	// Check for double-click
	if event.Mouse.EventFlags&MeDoubleClick != 0 {
		il.SelectAll(true)
		ClearEvent(event)
		return
	}
	
	// Start selection
	il.Anchor = il.mousePos(mouse)
	il.CurPos = il.Anchor
	il.SelStart = 0
	il.SelEnd = 0
	
	// Track mouse movement for selection
	for {
		mouse = MakeLocal(event.Mouse.Where, il.origin)
		
		// Check for scrolling
		delta := il.mouseDelta(mouse)
		if delta != 0 && il.canScroll(delta) {
			il.FirstPos += delta * il.displayWidth(1)
		}
		
		// Update cursor and selection
		newPos := il.mousePos(mouse)
		if newPos != il.CurPos {
			il.CurPos = newPos
			il.adjustSelectBlock()
			DrawView(il)
		}
		
		// For now, just handle single click
		// Full tracking would require proper event loop
		break
	}
	
	ClearEvent(event)
}

// handleKeyDown processes keyboard input
func (il *TInputLine) handleKeyDown(event *TEvent) {
	il.saveState()
	
	// Check for shift key for extending selection
	extendBlock := false
	if event.KeyDown.ControlKeyState&KbShift != 0 {
		// Check if this is a movement key
		switch event.KeyDown.KeyCode {
		case KbLeft, KbRight, KbHome, KbEnd, KbCtrlLeft, KbCtrlRight:
			extendBlock = true
			if il.SelStart == il.SelEnd {
				il.Anchor = il.CurPos
			} else if il.CurPos == il.SelEnd {
				il.Anchor = il.SelStart
			} else {
				il.Anchor = il.SelEnd
			}
		}
	}
	
	switch event.KeyDown.KeyCode {
	case KbLeft:
		if il.CurPos > 0 {
			il.CurPos = il.prevChar(il.CurPos)
		}
		
	case KbRight:
		if il.CurPos < len(il.Data) {
			il.CurPos = il.nextChar(il.CurPos)
		}
		
	case KbCtrlLeft:
		il.CurPos = il.prevWord(il.CurPos)
		
	case KbCtrlRight:
		il.CurPos = il.nextWord(il.CurPos)
		
	case KbHome:
		il.CurPos = 0
		
	case KbEnd:
		il.CurPos = len(il.Data)
		
	case KbBack:
		if il.SelStart == il.SelEnd {
			// Delete character before cursor
			if il.CurPos > 0 {
				prevPos := il.prevChar(il.CurPos)
				il.SelStart = prevPos
				il.SelEnd = il.CurPos
			}
		}
		il.deleteSelect()
		
	case KbCtrlBack, KbAltBack:
		if il.SelStart == il.SelEnd {
			// Delete word before cursor
			il.SelStart = il.prevWord(il.CurPos)
			il.SelEnd = il.CurPos
		}
		il.deleteSelect()
		
	case KbDel:
		if il.SelStart == il.SelEnd {
			// Delete character at cursor
			il.deleteCurrent()
		} else {
			il.deleteSelect()
		}
		
	case KbCtrlDel:
		if il.SelStart == il.SelEnd {
			// Delete word at cursor
			il.SelStart = il.CurPos
			il.SelEnd = il.nextWord(il.CurPos)
		}
		il.deleteSelect()
		
	case KbIns:
		// Toggle insert/overwrite mode
		if il.GetState(SfCursorIns) {
			il.SetState(SfCursorIns, false)
		} else {
			il.SetState(SfCursorIns, true)
		}
		
	case KbCtrlY:
		// Clear line
		il.Data = ""
		il.CurPos = 0
		il.SelStart = 0
		il.SelEnd = 0
		
	default:
		// Handle character input
		if event.KeyDown.CharCode != 0 && event.KeyDown.CharCode >= 32 {
			// Delete selection first
			il.deleteSelect()
			
			// In overwrite mode, delete current character
			if il.GetState(SfCursorIns) && il.CurPos < len(il.Data) {
				il.deleteCurrent()
			}
			
			// Insert character
			ch := string(rune(event.KeyDown.CharCode))
			if il.canInsertText(ch) {
				il.insertText(ch)
			}
		} else {
			// Unhandled key
			return
		}
	}
	
	// Adjust selection if extending
	if extendBlock {
		il.adjustSelectBlock()
	} else {
		il.SelStart = 0
		il.SelEnd = 0
	}
	
	// Adjust view to show cursor
	il.adjustView()
	DrawView(il)
	il.updateCommands()
	ClearEvent(event)
}

// handleCommand processes command events
func (il *TInputLine) handleCommand(event *TEvent) {
	switch event.Message.Command {
	case CmCut:
		if il.SelStart < il.SelEnd {
			// In a real implementation, this would copy to clipboard
			il.saveState()
			il.deleteSelect()
			il.SelStart = 0
			il.SelEnd = 0
			DrawView(il)
			il.updateCommands()
			ClearEvent(event)
			return
		}
		
	case CmCopy:
		if il.SelStart < il.SelEnd {
			// In a real implementation, this would copy to clipboard
			ClearEvent(event)
			return
		}
		
	case CmPaste:
		// In a real implementation, this would paste from clipboard
		// For now, just clear the event
		ClearEvent(event)
		return
		
	case CmClear:
		if il.SelStart < il.SelEnd {
			il.saveState()
			il.deleteSelect()
			il.SelStart = 0
			il.SelEnd = 0
			DrawView(il)
			il.updateCommands()
			ClearEvent(event)
			return
		}
	}
}

// SelectAll selects all text or clears selection
func (il *TInputLine) SelectAll(enable bool) {
	il.SelStart = 0
	if enable {
		il.CurPos = len(il.Data)
		il.SelEnd = il.CurPos
	} else {
		il.CurPos = 0
		il.SelEnd = 0
	}
	il.adjustView()
	DrawView(il)
	il.updateCommands()
}


// GetData returns the current text data (implements TView interface)
func (il *TInputLine) GetData(rec interface{}) {
	if s, ok := rec.(*string); ok && s != nil {
		*s = il.Data
	}
}

// SetData sets the text data (implements TView interface)
func (il *TInputLine) SetData(rec interface{}) {
	if s, ok := rec.(string); ok {
		// Truncate to max length
		if len(s) > il.MaxLen {
			// Find valid UTF-8 boundary
			s = s[:il.MaxLen]
			for len(s) > 0 && !utf8.ValidString(s) {
				s = s[:len(s)-1]
			}
		}
		
		il.Data = s
		il.SelectAll(true)
	}
}

// GetText returns the text directly (convenience method)
func (il *TInputLine) GetText() string {
	return il.Data
}

// SetText sets the text directly (convenience method)
func (il *TInputLine) SetText(text string) {
	// Truncate to max length
	if len(text) > il.MaxLen {
		// Find valid UTF-8 boundary
		text = text[:il.MaxLen]
		for len(text) > 0 && !utf8.ValidString(text) {
			text = text[:len(text)-1]
		}
	}
	
	il.Data = text
	il.SelectAll(true)
}


// Valid validates the input line state
func (il *TInputLine) Valid(command uint16) bool {
	if il.Validator != nil {
		// Validator logic would go here
		return true
	}
	return il.TViewCore.Valid(command)
}

// Helper methods

// canScroll checks if scrolling is possible in the given direction
func (il *TInputLine) canScroll(delta int) bool {
	if delta < 0 {
		return il.FirstPos > 0
	} else if delta > 0 {
		totalWidth := il.displayWidth(len(il.Data))
		size := il.bounds.Size()
		return totalWidth-il.FirstPos+2 > size.X
	}
	return false
}

// getVisibleText returns the portion of text visible in the input line
func (il *TInputLine) getVisibleText() string {
	if len(il.Data) == 0 {
		return ""
	}
	
	// Find byte positions for visible range
	startByte := 0
	endByte := len(il.Data)
	currentWidth := 0
	
	// Find start byte
	for i, r := range il.Data {
		width := il.runeWidth(r)
		if currentWidth >= il.FirstPos {
			startByte = i
			break
		}
		currentWidth += width
	}
	
	// Find end byte
	size := il.bounds.Size()
	currentWidth = 0
	maxWidth := size.X - 1
	if il.canScroll(-1) {
		maxWidth-- // Account for left arrow
	}
	if il.canScroll(1) {
		maxWidth-- // Account for right arrow
	}
	
	for i := startByte; i < len(il.Data); {
		r, size := utf8.DecodeRuneInString(il.Data[i:])
		width := il.runeWidth(r)
		if currentWidth+width > maxWidth {
			endByte = i
			break
		}
		currentWidth += width
		i += size
	}
	
	return il.Data[startByte:endByte]
}

// displayedPos returns the display position (width) of a byte position
func (il *TInputLine) displayedPos(pos int) int {
	if pos <= 0 {
		return 0
	}
	if pos >= len(il.Data) {
		return il.displayWidth(len(il.Data))
	}
	return il.displayWidth(pos)
}

// displayWidth calculates display width up to byte position
func (il *TInputLine) displayWidth(bytePos int) int {
	if bytePos <= 0 {
		return 0
	}
	if bytePos > len(il.Data) {
		bytePos = len(il.Data)
	}
	
	width := 0
	for _, r := range il.Data[:bytePos] {
		width += il.runeWidth(r)
	}
	return width
}

// runeWidth returns the display width of a rune
func (il *TInputLine) runeWidth(r rune) int {
	if r == '\t' {
		return 1 // Tabs are shown as single space
	}
	if r < 32 {
		return 0 // Control characters don't display
	}
	// In a real implementation, this would handle wide characters
	return 1
}

// mousePos converts mouse position to byte position in text
func (il *TInputLine) mousePos(mouse TPoint) int {
	// Calculate target display position
	targetPos := mouse.X - 1 + il.FirstPos
	if targetPos <= 0 {
		return 0
	}
	
	// Find byte position for display position
	currentWidth := 0
	for i, r := range il.Data {
		width := il.runeWidth(r)
		if currentWidth >= targetPos {
			return i
		}
		currentWidth += width
	}
	
	return len(il.Data)
}

// mouseDelta returns scroll delta based on mouse position
func (il *TInputLine) mouseDelta(mouse TPoint) int {
	if mouse.X <= 0 {
		return -1
	} else if mouse.X >= il.bounds.Size().X-1 {
		return 1
	}
	return 0
}

// prevChar returns the byte position of the previous character
func (il *TInputLine) prevChar(pos int) int {
	if pos <= 0 {
		return 0
	}
	
	// Move back to previous UTF-8 character
	pos--
	for pos > 0 && !utf8.RuneStart(il.Data[pos]) {
		pos--
	}
	return pos
}

// nextChar returns the byte position of the next character
func (il *TInputLine) nextChar(pos int) int {
	if pos >= len(il.Data) {
		return len(il.Data)
	}
	
	// Move to next UTF-8 character
	_, size := utf8.DecodeRuneInString(il.Data[pos:])
	return pos + size
}

// prevWord finds the previous word boundary
func (il *TInputLine) prevWord(pos int) int {
	if pos <= 0 {
		return 0
	}
	
	// Move back one character first
	pos = il.prevChar(pos)
	
	// Skip spaces before current position
	for pos > 0 && pos < len(il.Data) {
		r, _ := utf8.DecodeRuneInString(il.Data[pos:])
		if !unicode.IsSpace(r) {
			break
		}
		pos = il.prevChar(pos)
	}
	
	// Skip the word
	for pos > 0 && pos < len(il.Data) {
		r, _ := utf8.DecodeRuneInString(il.Data[pos:])
		if unicode.IsSpace(r) {
			// We've found a space, move forward to the start of the word
			pos = il.nextChar(pos)
			break
		}
		pos = il.prevChar(pos)
	}
	
	return pos
}

// nextWord finds the next word boundary
func (il *TInputLine) nextWord(pos int) int {
	if pos >= len(il.Data) {
		return len(il.Data)
	}
	
	// Skip current word
	for pos < len(il.Data) {
		r, size := utf8.DecodeRuneInString(il.Data[pos:])
		if unicode.IsSpace(r) {
			break
		}
		pos += size
	}
	
	// Skip spaces
	for pos < len(il.Data) {
		r, size := utf8.DecodeRuneInString(il.Data[pos:])
		if !unicode.IsSpace(r) {
			break
		}
		pos += size
	}
	
	return pos
}

// deleteSelect deletes the selected text
func (il *TInputLine) deleteSelect() {
	if il.SelStart < il.SelEnd {
		il.Data = il.Data[:il.SelStart] + il.Data[il.SelEnd:]
		il.CurPos = il.SelStart
		il.SelStart = 0
		il.SelEnd = 0
	}
}

// deleteCurrent deletes the character at cursor
func (il *TInputLine) deleteCurrent() {
	if il.CurPos < len(il.Data) {
		nextPos := il.nextChar(il.CurPos)
		il.Data = il.Data[:il.CurPos] + il.Data[nextPos:]
	}
}

// insertText inserts text at cursor position
func (il *TInputLine) insertText(text string) {
	il.Data = il.Data[:il.CurPos] + text + il.Data[il.CurPos:]
	il.CurPos += len(text)
}

// canInsertText checks if text can be inserted
func (il *TInputLine) canInsertText(text string) bool {
	newLen := len(il.Data) + len(text)
	if newLen > il.MaxLen {
		return false
	}
	
	// Check width constraint
	if il.MaxWidth < 65535 {
		newWidth := il.displayWidth(len(il.Data)) + il.displayWidth(len(text))
		if newWidth > il.MaxWidth {
			return false
		}
	}
	
	// Check character count constraint
	if il.MaxChars < 65535 {
		charCount := utf8.RuneCountInString(il.Data) + utf8.RuneCountInString(text)
		if charCount > il.MaxChars {
			return false
		}
	}
	
	return true
}

// adjustSelectBlock adjusts selection based on anchor and cursor
func (il *TInputLine) adjustSelectBlock() {
	if il.CurPos < il.Anchor {
		il.SelStart = il.CurPos
		il.SelEnd = il.Anchor
	} else {
		il.SelStart = il.Anchor
		il.SelEnd = il.CurPos
	}
}

// adjustView adjusts the first visible position to show cursor
func (il *TInputLine) adjustView() {
	curWidth := il.displayedPos(il.CurPos)
	
	// Adjust if cursor is before visible area
	if il.FirstPos > curWidth {
		il.FirstPos = curWidth
	}
	
	// Adjust if cursor is after visible area
	size := il.bounds.Size()
	visibleWidth := size.X - 2 // Leave room for arrows
	if il.FirstPos < curWidth-visibleWidth+1 {
		il.FirstPos = curWidth - visibleWidth + 1
	}
	
	// Ensure FirstPos is not negative
	if il.FirstPos < 0 {
		il.FirstPos = 0
	}
}

// saveState saves the current state for undo
func (il *TInputLine) saveState() {
	il.OldData = il.Data
	il.OldCurPos = il.CurPos
	il.OldSelStart = il.SelStart
	il.OldSelEnd = il.SelEnd
	il.OldFirstPos = il.FirstPos
}

// restoreState restores the saved state
func (il *TInputLine) restoreState() {
	il.Data = il.OldData
	il.CurPos = il.OldCurPos
	il.SelStart = il.OldSelStart
	il.SelEnd = il.OldSelEnd
	il.FirstPos = il.OldFirstPos
}

// updateCommands updates command availability
func (il *TInputLine) updateCommands() {
	if il.owner == nil {
		return
	}
	
	// Enable/disable cut and copy based on selection
	hasSelection := il.SelStart < il.SelEnd
	
	setCmdState := func(cmd uint16, enable bool) {
		if enable {
			// Would enable command in real implementation
		} else {
			// Would disable command in real implementation
		}
	}
	
	setCmdState(CmCut, hasSelection)
	setCmdState(CmCopy, hasSelection)
	setCmdState(CmPaste, true) // Always enabled
	setCmdState(CmClear, hasSelection)
}

// Helper functions

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}