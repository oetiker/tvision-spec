package tvision

import "unicode"

// TListViewer represents a base class for list viewing controls
type TListViewer struct {
	TViewCore  // Value embedding, no pointer
	HScrollBar *TScrollBar // Horizontal scroll bar
	VScrollBar *TScrollBar // Vertical scroll bar
	NumCols    int         // Number of columns
	TopItem    int         // Index of top visible item
	Focused    int         // Index of focused item
	Range      int         // Total number of items
}

// NewTListViewer creates a new list viewer
func NewTListViewer(bounds TRect, numCols int, hScrollBar, vScrollBar *TScrollBar) *TListViewer {
	lv := &TListViewer{
		TViewCore:  NewTViewCore(bounds),
		HScrollBar: hScrollBar,
		VScrollBar: vScrollBar,
		NumCols:    numCols,
		TopItem:    0,
		Focused:    0,
		Range:      0,
	}
	
	// Set options
	lv.options |= OfFirstClick | OfSelectable
	lv.eventMask = EvMouseDown | EvKeyDown | EvCommand | EvBroadcast
	// No Self pointer needed!
	
	// Connect scroll bars
	if hScrollBar != nil {
		hScrollBar.SetParams(0, 0, 0, numCols-1, 1)
	}
	if vScrollBar != nil {
		vScrollBar.SetParams(0, 0, 0, lv.bounds.Size().Y-1, 1)
	}
	
	return lv
}

// Select implements TView interface
func (lv *TListViewer) Select(mode SelectMode) {
	lv.selectBasic(lv, mode)
}

// Focus implements TView interface
func (lv *TListViewer) Focus() bool {
	return lv.focusHelper(lv)
}

// Locate implements TView interface
func (lv *TListViewer) Locate(bounds TRect) {
	lv.locateHelper(lv, bounds)
}

// DragView implements TView interface
func (lv *TListViewer) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	lv.dragViewHelper(lv, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (lv *TListViewer) Show() {
	lv.showHelper(lv)
}

// Hide implements TView interface
func (lv *TListViewer) Hide() {
	lv.hideHelper(lv)
}

// BlockCursor implements TView interface
func (lv *TListViewer) BlockCursor() {
	lv.blockCursorHelper(lv)
}

// NormalCursor implements TView interface
func (lv *TListViewer) NormalCursor() {
	lv.normalCursorHelper(lv)
}

// SetRange sets the total number of items
func (lv *TListViewer) SetRange(newRange int) {
	lv.Range = newRange
	
	// Adjust focused item if needed
	if lv.Focused >= newRange {
		if newRange > 0 {
			lv.Focused = newRange - 1
		} else {
			lv.Focused = 0
		}
	}
	
	// Update scroll bars
	lv.updateScrollBars()
	
	// Redraw
	DrawView(lv)
}

// Draw renders the list viewer
func (lv *TListViewer) Draw() {
	numItems := lv.Range
	
	// Calculate visible items
	visibleRows := lv.size.Y
	visibleCols := lv.NumCols
	if visibleCols > lv.size.X {
		visibleCols = lv.size.X / lv.NumCols
		if visibleCols < 1 {
			visibleCols = 1
		}
	}
	
	// Draw each visible row
	for y := 0; y < visibleRows; y++ {
		// Calculate item index for this row
		item := lv.TopItem + y
		
		if item < numItems {
			// Get text for this item
			text := make([]byte, lv.size.X)
			lv.GetText(text, item, lv.size.X)
			
			// Determine color based on focus/selection using theme colors
			var attr TColorAttr
			if item == lv.Focused && lv.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListSelectedFocused)
			} else if lv.IsSelected(item) {
				attr = GetThemeColor(ThemeListSelected)
			} else if lv.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListFocused)
			} else {
				attr = GetThemeColor(ThemeListNormal)
			}
			
			// Create draw buffer
			buf := NewTDrawBuffer(lv.size.X)
			for i := 0; i < lv.size.X; i++ {
				buf.MoveChar(i, rune(text[i]), attr, 1)
			}
			
			lv.WriteBuf(0, y, lv.size.X, 1, buf)
		} else {
			// Clear empty rows
			attr := GetThemeColor(ThemeListNormal)
			buf := NewTDrawBuffer(lv.size.X)
			buf.MoveChar(0, ' ', attr, lv.size.X)
			lv.WriteBuf(0, y, lv.size.X, 1, buf)
		}
	}
	
	// Update cursor position if visible
	if lv.GetState(SfFocused) && lv.Focused >= lv.TopItem && lv.Focused < lv.TopItem+visibleRows {
		lv.SetCursor(0, lv.Focused-lv.TopItem)
		// ShowCursor() - cursor visibility handled by view state
	} else {
		// HideCursor() - cursor visibility handled by view state
	}
}

// GetText retrieves the text for a list item (to be overridden)
func (lv *TListViewer) GetText(dest []byte, item int, maxLen int) {
	// Default implementation - shows item number
	text := ""
	if item < lv.Range {
		// Format as "Item %d"
		text = "Item " + formatInt(item)
	}
	
	// Copy to destination buffer
	for i := 0; i < maxLen; i++ {
		if i < len(text) {
			dest[i] = text[i]
		} else {
			dest[i] = ' '
		}
	}
}

// IsSelected checks if an item is selected (to be overridden)
func (lv *TListViewer) IsSelected(item int) bool {
	return item == lv.Focused
}

// SelectItem selects an item
func (lv *TListViewer) SelectItem(item int) {
	if item < 0 {
		item = 0
	}
	if item >= lv.Range {
		item = lv.Range - 1
	}
	
	if item != lv.Focused {
		lv.Focused = item
		lv.FocusItem(item)
	}
}

// FocusItem focuses on an item
func (lv *TListViewer) FocusItem(item int) {
	if item < 0 {
		item = 0
	}
	if item >= lv.Range {
		if lv.Range > 0 {
			item = lv.Range - 1
		} else {
			item = 0
		}
	}
	
	oldTopItem := lv.TopItem
	lv.Focused = item
	
	// Adjust top item to ensure focused item is visible
	visibleRows := lv.size.Y
	
	if item < lv.TopItem {
		// Item is above visible area
		lv.TopItem = item
	} else if item >= lv.TopItem+visibleRows {
		// Item is below visible area
		lv.TopItem = item - visibleRows + 1
	}
	
	LogDebug("TListViewer.FocusItem: item=%d, oldTopItem=%d, newTopItem=%d, visibleRows=%d", 
		item, oldTopItem, lv.TopItem, visibleRows)
	
	// Update scroll bars
	lv.updateScrollBars()
	
	// Redraw
	DrawView(lv)
}

// FocusItemNum focuses on an item by number (same as FocusItem)
func (lv *TListViewer) FocusItemNum(item int) {
	lv.FocusItem(item)
}

// HandleEvent processes list viewer events
func (lv *TListViewer) HandleEvent(event *TEvent) bool {
	// Save old focused item
	oldFocused := lv.Focused
	
	switch event.What {
	case EvMouseDown:
		return lv.handleMouseDown(event)
		
	case EvKeyDown:
		return lv.handleKeyDown(event)
		
	case EvBroadcast:
		if event.Message.Command == CmScrollBarChanged {
			return lv.handleScrollBarChanged(event)
		}
	}
	
	// Base handler not needed for view core
	
	// If focused item changed, notify
	if oldFocused != lv.Focused {
		lv.FocusItem(lv.Focused)
	}
	
	return false
}

// handleMouseDown processes mouse events
func (lv *TListViewer) handleMouseDown(event *TEvent) bool {
	mouse := MakeLocal(event.Mouse.Where, lv.origin)
	
	// Check if click is within bounds
	if mouse.X >= 0 && mouse.X < lv.size.X && mouse.Y >= 0 && mouse.Y < lv.size.Y {
		// Calculate which item was clicked
		item := lv.TopItem + mouse.Y
		
		if item < lv.Range {
			// Double-click selects and executes
			if event.Mouse.EventFlags&MeDoubleClick != 0 {
				lv.SelectItem(item)
				// Send default command
				msg := MessageEvent{
					Command: CmOK,
					InfoPtr: lv,
				}
				ev := TEvent{
					What:    EvCommand,
					Message: msg,
				}
				lv.PutEvent(&ev)
			} else {
				// Single click just focuses
				lv.FocusItem(item)
			}
			
			ClearEvent(event)
			return true
		}
	}
	return false
}

// handleKeyDown processes keyboard events
func (lv *TListViewer) handleKeyDown(event *TEvent) bool {
	visibleRows := lv.bounds.Size().Y
	handled := false
	
	LogDebug("TListViewer.handleKeyDown: KeyCode=%d, Focused=%d, Range=%d, TopItem=%d", 
		event.KeyDown.KeyCode, lv.Focused, lv.Range, lv.TopItem)
	
	switch event.KeyDown.KeyCode {
	case KbUp:
		if lv.Focused > 0 {
			lv.FocusItem(lv.Focused - 1)
			handled = true
		}
		
	case KbDown:
		if lv.Focused < lv.Range-1 {
			lv.FocusItem(lv.Focused + 1)
			handled = true
		}
		
	case KbPgUp:
		if lv.Focused > 0 {
			newFocus := lv.Focused - visibleRows
			if newFocus < 0 {
				newFocus = 0
			}
			lv.FocusItem(newFocus)
			handled = true
		}
		
	case KbPgDn:
		if lv.Focused < lv.Range-1 {
			newFocus := lv.Focused + visibleRows
			if newFocus >= lv.Range {
				newFocus = lv.Range - 1
			}
			lv.FocusItem(newFocus)
			handled = true
		}
		
	case KbHome:
		if lv.Range > 0 {
			lv.FocusItem(0)
			handled = true
		}
		
	case KbEnd:
		if lv.Range > 0 {
			lv.FocusItem(lv.Range - 1)
			handled = true
		}
		
	case KbEnter:
		// Enter selects the focused item
		if lv.Range > 0 {
			lv.SelectItem(lv.Focused)
			// Send OK command
			msg := MessageEvent{
				Command: CmOK,
				InfoPtr: lv,
			}
			ev := TEvent{
				What:    EvCommand,
				Message: msg,
			}
			lv.PutEvent(&ev)
			handled = true
		}
		
	default:
		// Handle character search
		if event.KeyDown.CharCode >= 32 {
			// Search for item starting with this character
			ch := unicode.ToUpper(rune(event.KeyDown.CharCode))
			lv.handleCharSearch(ch)
			handled = true
		}
	}
	
	if handled {
		ClearEvent(event)
		return true
	}
	return false
}

// handleCharSearch searches for an item starting with the given character
func (lv *TListViewer) handleCharSearch(ch rune) {
	// Search forward from current position
	start := lv.Focused + 1
	if start >= lv.Range {
		start = 0
	}
	
	// Search from start to end
	for i := start; i < lv.Range; i++ {
		text := make([]byte, 1)
		lv.GetText(text, i, 1)
		if len(text) > 0 && unicode.ToUpper(rune(text[0])) == ch {
			lv.FocusItem(i)
			return
		}
	}
	
	// Wrap around and search from beginning
	for i := 0; i < start && i < lv.Range; i++ {
		text := make([]byte, 1)
		lv.GetText(text, i, 1)
		if len(text) > 0 && unicode.ToUpper(rune(text[0])) == ch {
			lv.FocusItem(i)
			return
		}
	}
}

// handleScrollBarChanged handles scroll bar change events
func (lv *TListViewer) handleScrollBarChanged(event *TEvent) bool {
	sb, ok := event.Message.InfoPtr.(*TScrollBar)
	if !ok {
		return false
	}
	
	if sb == lv.VScrollBar {
		// Vertical scroll bar changed
		lv.TopItem = sb.Value
		DrawView(lv)
		ClearEvent(event)
		return true
	} else if sb == lv.HScrollBar {
		// Horizontal scroll bar changed (for multi-column lists)
		// Not fully implemented yet
		DrawView(lv)
		ClearEvent(event)
		return true
	}
	return false
}

// updateScrollBars updates the scroll bar parameters
func (lv *TListViewer) updateScrollBars() {
	if lv.VScrollBar != nil {
		// Set vertical scroll bar range
		max := lv.Range - lv.bounds.Size().Y
		if max < 0 {
			max = 0
		}
		lv.VScrollBar.SetParams(lv.TopItem, 0, max, lv.bounds.Size().Y-1, 1)
	}
	
	if lv.HScrollBar != nil {
		// Set horizontal scroll bar range (for multi-column lists)
		// Not fully implemented yet
	}
}

// SetState handles state changes
// SetState implements TView interface
func (lv *TListViewer) SetState(flags StateFlags, enable bool) {
	lv.setStateHelper(lv, flags, enable)
}

// ChangeBounds handles bounds changes
func (lv *TListViewer) ChangeBounds(bounds TRect) {
	lv.TViewCore.ChangeBounds(bounds)
	
	// Adjust top item if needed
	visibleRows := lv.bounds.Size().Y
	if lv.TopItem+visibleRows > lv.Range && lv.Range > visibleRows {
		lv.TopItem = lv.Range - visibleRows
		if lv.TopItem < 0 {
			lv.TopItem = 0
		}
	}
	
	// Update scroll bars
	lv.updateScrollBars()
}

// ShutDown performs cleanup
// ShutDown implements TView interface
func (lv *TListViewer) ShutDown() {
	lv.HScrollBar = nil
	lv.VScrollBar = nil
	lv.shutDownHelper(lv)
}

// Helper function to format integers
func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	
	var result []byte
	negative := n < 0
	if negative {
		n = -n
	}
	
	for n > 0 {
		result = append([]byte{byte('0' + n%10)}, result...)
		n /= 10
	}
	
	if negative {
		result = append([]byte{'-'}, result...)
	}
	
	return string(result)
}