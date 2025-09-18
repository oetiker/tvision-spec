package tvision

// TListBoxRec represents the data record for TListBox
type TListBoxRec struct {
	Items     *TCollection
	Selection int
}

// TListBox represents a scrollable list control
type TListBox struct {
	TListViewer  // Value embedding, no pointer
	Items *TCollection // Collection of list items
}

// NewTListBox creates a new list box
func NewTListBox(bounds TRect, numCols int, scrollBar *TScrollBar) *TListBox {
	lb := &TListBox{
		TListViewer: *NewTListViewer(bounds, numCols, nil, scrollBar),
		Items:       NewTCollection(0, 5),
	}
	
	// Set initial range
	lb.SetRange(0)
	
	// No Self pointer needed!
	
	return lb
}

// NewTListBoxWithItems creates a new list box with initial items
func NewTListBoxWithItems(bounds TRect, numCols int, scrollBar *TScrollBar, items []string) *TListBox {
	lb := NewTListBox(bounds, numCols, scrollBar)
	
	// Add initial items
	for _, item := range items {
		lb.Items.Insert(item)
	}
	
	// Update range
	lb.SetRange(lb.Items.GetCount())
	
	// No Self pointer needed!
	
	return lb
}

// Select implements TView interface
func (lb *TListBox) Select(mode SelectMode) {
	lb.selectBasic(lb, mode)
}

// SetState implements TView interface
func (lb *TListBox) SetState(flags StateFlags, enable bool) {
	lb.setStateHelper(lb, flags, enable)
}

// Focus implements TView interface
func (lb *TListBox) Focus() bool {
	return lb.focusHelper(lb)
}

// Locate implements TView interface
func (lb *TListBox) Locate(bounds TRect) {
	lb.locateHelper(lb, bounds)
}

// DragView implements TView interface
func (lb *TListBox) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	lb.dragViewHelper(lb, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (lb *TListBox) Show() {
	lb.showHelper(lb)
}

// Hide implements TView interface
func (lb *TListBox) Hide() {
	lb.hideHelper(lb)
}

// BlockCursor implements TView interface
func (lb *TListBox) BlockCursor() {
	lb.blockCursorHelper(lb)
}

// NormalCursor implements TView interface
func (lb *TListBox) NormalCursor() {
	lb.normalCursorHelper(lb)
}

// ShutDown implements TView interface
func (lb *TListBox) ShutDown() {
	lb.shutDownHelper(lb)
}

// GetText retrieves the text for a list item
func (lb *TListBox) GetText(dest []byte, item int, maxLen int) {
	text := ""
	
	if item >= 0 && item < lb.Items.GetCount() {
		itemData := lb.Items.At(item)
		
		// Handle string items
		if s, ok := itemData.(string); ok {
			text = s
		} else if itemData != nil {
			// Try to convert to string representation
			// In a full implementation, this could use fmt.Sprintf
			text = "Item"
		}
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

// Draw renders the list box with proper text from items
func (lb *TListBox) Draw() {
	numItems := lb.Range
	
	// Calculate visible items
	size := lb.bounds.Size()
	visibleRows := size.Y
	
	// Draw each visible row
	for y := 0; y < visibleRows; y++ {
		// Calculate item index for this row
		item := lb.TopItem + y
		
		if item < numItems {
			// Get text for this item using our GetText
			text := make([]byte, size.X)
			lb.GetText(text, item, size.X)
			
			// Determine color based on focus/selection using theme colors
			var attr TColorAttr
			if item == lb.Focused && lb.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListSelectedFocused)
			} else if lb.IsSelected(item) {
				attr = GetThemeColor(ThemeListSelected)
			} else if lb.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListFocused)
			} else {
				attr = GetThemeColor(ThemeListNormal)
			}
			
			// Create draw buffer
			buf := NewTDrawBuffer(size.X)
			for i := 0; i < size.X; i++ {
				buf.MoveChar(i, rune(text[i]), attr, 1)
			}
			
			lb.WriteBuf(0, y, size.X, 1, buf)
		} else {
			// Clear empty rows
			attr := GetThemeColor(ThemeListNormal)
			buf := NewTDrawBuffer(size.X)
			buf.MoveChar(0, ' ', attr, size.X)
			lb.WriteBuf(0, y, size.X, 1, buf)
		}
	}
	
	// Update cursor position if visible
	if lb.GetState(SfFocused) && lb.Focused >= lb.TopItem && lb.Focused < lb.TopItem+visibleRows {
		lb.SetCursor(0, lb.Focused-lb.TopItem)
		// ShowCursor() - cursor visibility handled by view state
	} else {
		// HideCursor() - cursor visibility handled by view state
	}
}

// NewList replaces the entire list with a new collection
func (lb *TListBox) NewList(aList *TCollection) {
	if aList != lb.Items {
		// Replace the collection
		lb.Items = aList
		
		// Update range and reset selection
		if aList != nil {
			lb.SetRange(aList.GetCount())
		} else {
			lb.SetRange(0)
		}
		
		// Reset to first item
		if lb.Range > 0 {
			lb.FocusItem(0)
		}
	}
}

// List returns the current collection
func (lb *TListBox) List() *TCollection {
	return lb.Items
}

// DataSize returns the size of data for GetData/SetData
func (lb *TListBox) DataSize() uint16 {
	// Size of TListBoxRec
	return uint16(0) // In Go, we don't need fixed size
}

// GetData retrieves the list box data
func (lb *TListBox) GetData(rec interface{}) {
	if r, ok := rec.(*TListBoxRec); ok && r != nil {
		r.Items = lb.Items
		r.Selection = lb.Focused
	}
}

// SetData sets the list box data
func (lb *TListBox) SetData(rec interface{}) {
	if r, ok := rec.(*TListBoxRec); ok && r != nil {
		lb.NewList(r.Items)
		if r.Selection >= 0 && r.Selection < lb.Range {
			lb.FocusItem(r.Selection)
		}
	}
}

// InsertItem adds a new item to the list
func (lb *TListBox) InsertItem(item interface{}) int {
	index := lb.Items.Insert(item)
	lb.SetRange(lb.Items.GetCount())
	return index
}

// InsertItemAt inserts an item at a specific position
func (lb *TListBox) InsertItemAt(index int, item interface{}) {
	lb.Items.AtInsert(index, item)
	lb.SetRange(lb.Items.GetCount())
	
	// Adjust focus if needed
	if lb.Focused >= index {
		lb.FocusItem(lb.Focused + 1)
	}
}

// RemoveItem removes an item from the list
func (lb *TListBox) RemoveItem(item interface{}) {
	index := lb.Items.IndexOf(item)
	if index >= 0 {
		lb.RemoveItemAt(index)
	}
}

// RemoveItemAt removes the item at a specific index
func (lb *TListBox) RemoveItemAt(index int) {
	if index >= 0 && index < lb.Items.GetCount() {
		// Save original focus before SetRange modifies it
		oldFocused := lb.Focused
		
		lb.Items.AtRemove(index)
		lb.SetRange(lb.Items.GetCount())
		
		// Adjust focus based on the original focused item
		if lb.Items.GetCount() == 0 {
			lb.Focused = 0
		} else if index < oldFocused {
			// Item was removed before focused item, adjust focus backward
			lb.FocusItem(oldFocused - 1)
		} else if index == oldFocused {
			// Focused item was removed, SetRange already handled it
			// Keep the focus where SetRange put it
		} else {
			// Item was removed after focused item, restore original focus
			lb.FocusItem(oldFocused)
		}
	}
}

// ClearItems removes all items from the list
func (lb *TListBox) ClearItems() {
	lb.Items.RemoveAll()
	lb.SetRange(0)
	lb.Focused = 0
	lb.TopItem = 0
	DrawView(lb)
}

// GetFocusedItem returns the currently focused item
func (lb *TListBox) GetFocusedItem() interface{} {
	if lb.Focused >= 0 && lb.Focused < lb.Items.GetCount() {
		return lb.Items.At(lb.Focused)
	}
	return nil
}

// GetFocusedIndex returns the index of the focused item
func (lb *TListBox) GetFocusedIndex() int {
	return lb.Focused
}

// SetFocusedIndex sets the focused item by index
func (lb *TListBox) SetFocusedIndex(index int) {
	lb.FocusItem(index)
}

// GetItemAt returns the item at the specified index
func (lb *TListBox) GetItemAt(index int) interface{} {
	return lb.Items.At(index)
}

// GetItemCount returns the number of items in the list
func (lb *TListBox) GetItemCount() int {
	return lb.Items.GetCount()
}

// SetItems replaces all items with a new set
func (lb *TListBox) SetItems(items []string) {
	lb.ClearItems()
	for _, item := range items {
		lb.Items.Insert(item)
	}
	lb.SetRange(lb.Items.GetCount())
	if lb.Range > 0 {
		lb.FocusItem(0)
	}
}

// GetItems returns all items as a string slice
func (lb *TListBox) GetItems() []string {
	result := make([]string, lb.Items.GetCount())
	for i := 0; i < lb.Items.GetCount(); i++ {
		if s, ok := lb.Items.At(i).(string); ok {
			result[i] = s
		}
	}
	return result
}

// HandleEvent processes list box specific events
func (lb *TListBox) HandleEvent(event *TEvent) bool {
	// Let TListViewer handle most events
	handled := lb.TListViewer.HandleEvent(event)
	if handled {
		return true
	}
	
	// Handle list box specific commands
	switch event.What {
	case EvCommand:
		switch event.Message.Command {
		case CmOK:
			// List box was selected (Enter pressed or double-clicked)
			// The owner should handle this
			return false
		}
	}
	
	return false
}

// Search searches for an item containing the given text
func (lb *TListBox) Search(searchText string) int {
	for i := 0; i < lb.Items.GetCount(); i++ {
		if s, ok := lb.Items.At(i).(string); ok {
			// Simple substring search
			if contains(s, searchText) {
				return i
			}
		}
	}
	return -1
}

// SearchAndFocus searches for an item and focuses it if found
func (lb *TListBox) SearchAndFocus(searchText string) bool {
	index := lb.Search(searchText)
	if index >= 0 {
		lb.FocusItem(index)
		return true
	}
	return false
}

// contains checks if s contains substr (case-insensitive)
func contains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(substr) > len(s) {
		return false
	}
	
	// Convert to uppercase for case-insensitive comparison
	sUpper := toUpper(s)
	substrUpper := toUpper(substr)
	
	// Simple substring search
	for i := 0; i <= len(sUpper)-len(substrUpper); i++ {
		match := true
		for j := 0; j < len(substrUpper); j++ {
			if sUpper[i+j] != substrUpper[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// toUpper converts a string to uppercase
func toUpper(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			result[i] = c - 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

// Valid validates the list box state
func (lb *TListBox) Valid(command uint16) bool {
	// List boxes are always valid
	return lb.TListViewer.Valid(command)
}