package tvision

import "sync"

// History storage
var (
	historyMutex sync.RWMutex
	historyData  = make(map[uint16][]string)
	historyMax   = 100 // Maximum items per history
)

// THistory represents a history dropdown button for input lines
type THistory struct {
	TViewCore  // Value embedding, no pointer
	Link      *TInputLine // Linked input line
	HistoryID uint16      // History list ID
}

// NewTHistory creates a new history button
func NewTHistory(bounds TRect, link *TInputLine, historyID uint16) *THistory {
	h := &THistory{
		TViewCore: NewTViewCore(bounds),
		Link:      link,
		HistoryID: historyID,
	}
	
	// History button is selectable
	h.options |= OfSelectable | OfFirstClick
	h.eventMask = EvMouseDown | EvKeyDown | EvBroadcast
	
	return h
}

// Select implements TView interface
func (h *THistory) Select(mode SelectMode) {
	h.selectBasic(h, mode)
}

// SetState implements TView interface
func (h *THistory) SetState(flags StateFlags, enable bool) {
	h.setStateHelper(h, flags, enable)
}

// Focus implements TView interface
func (h *THistory) Focus() bool {
	return h.focusHelper(h)
}

// Locate implements TView interface
func (h *THistory) Locate(bounds TRect) {
	h.locateHelper(h, bounds)
}

// DragView implements TView interface
func (h *THistory) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	h.dragViewHelper(h, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (h *THistory) Show() {
	h.showHelper(h)
}

// Hide implements TView interface
func (h *THistory) Hide() {
	h.hideHelper(h)
}

// BlockCursor implements TView interface
func (h *THistory) BlockCursor() {
	h.blockCursorHelper(h)
}

// NormalCursor implements TView interface
func (h *THistory) NormalCursor() {
	h.normalCursorHelper(h)
}

// ShutDown implements TView interface
func (h *THistory) ShutDown() {
	h.shutDownHelper(h)
}

// Draw renders the history button (down arrow icon)
func (h *THistory) Draw() {
	// Get color based on state
	// var color byte = 0x17 // Default history arrow color
	// if h.GetState(SfFocused) {
	// 	color = 0x1F // Focused color
	// }
	
	// Draw the dropdown arrow
	// In full implementation, would use WriteChar
	// For now, just a placeholder
}

// HandleEvent processes history events
func (h *THistory) HandleEvent(event *TEvent) bool {
	// Base handler not needed for view core
	
	switch event.What {
	case EvMouseDown:
		// Check if mouse click is on the button
		mouse := MakeLocal(event.Mouse.Where, h.origin)
		size := h.bounds.Size()
		bounds := NewTRect(0, 0, size.X, size.Y)
		if bounds.Contains(mouse) {
			h.ShowHistoryWindow()
			ClearEvent(event)
			return true
		}
		
	case EvKeyDown:
		// Handle keyboard activation
		if event.KeyDown.KeyCode == KbDown ||
			event.KeyDown.CharCode == ' ' {
			h.ShowHistoryWindow()
			ClearEvent(event)
			return true
		}
		
	case EvBroadcast:
		// Handle history recording
		if event.Message.Command == CmRecordHistory {
			h.RecordHistory(h.Link.Data)
			return true
		}
	}
	
	return false
}

// ShowHistoryWindow displays the history selection window
func (h *THistory) ShowHistoryWindow() {
	if h.Link == nil {
		return
	}
	
	// Get history list
	list := h.GetHistoryList()
	if len(list) == 0 {
		return // No history to show
	}
	
	// Create history window
	r := h.Link.GetBounds()
	r.A.Y = r.B.Y
	r.B.Y = r.A.Y + 10 // Show up to 10 items
	if r.B.Y-r.A.Y > len(list) {
		r.B.Y = r.A.Y + len(list)
	}
	
	// histWindow := NewTHistoryWindow(r, h.HistoryID)
	_ = r // Suppress unused variable warning
	
	// Execute the window modally
	if h.owner != nil {
		// Note: In full implementation, this would show a modal window
		// For now, just select the first item
		if len(list) > 0 {
			h.Link.Data = list[0]
			DrawView(h.Link)
		}
	}
}

// RecordHistory adds an item to the history
func (h *THistory) RecordHistory(text string) {
	if text == "" {
		return
	}
	
	historyMutex.Lock()
	defer historyMutex.Unlock()
	
	list := historyData[h.HistoryID]
	
	// Remove duplicate if exists
	for i, item := range list {
		if item == text {
			list = append(list[:i], list[i+1:]...)
			break
		}
	}
	
	// Add to front
	list = append([]string{text}, list...)
	
	// Limit size
	if len(list) > historyMax {
		list = list[:historyMax]
	}
	
	historyData[h.HistoryID] = list
}

// GetHistoryList returns the history list
func (h *THistory) GetHistoryList() []string {
	historyMutex.RLock()
	defer historyMutex.RUnlock()
	
	list := historyData[h.HistoryID]
	result := make([]string, len(list))
	copy(result, list)
	return result
}

// THistoryViewer displays a list of history items
type THistoryViewer struct {
	TListViewer  // Value embedding, no pointer
	HistoryID uint16
}

// NewTHistoryViewer creates a new history viewer
func NewTHistoryViewer(bounds TRect, hScrollBar, vScrollBar *TScrollBar, historyID uint16) *THistoryViewer {
	hv := &THistoryViewer{
		TListViewer: *NewTListViewer(bounds, 1, hScrollBar, vScrollBar),
		HistoryID:   historyID,
	}
	
	// Load history items
	hv.LoadHistory()
	
	// No Self pointer needed!
	
	return hv
}

// Select implements TView interface
func (hv *THistoryViewer) Select(mode SelectMode) {
	hv.selectBasic(hv, mode)
}

// SetState implements TView interface
func (hv *THistoryViewer) SetState(flags StateFlags, enable bool) {
	hv.setStateHelper(hv, flags, enable)
}

// Focus implements TView interface
func (hv *THistoryViewer) Focus() bool {
	return hv.focusHelper(hv)
}

// Locate implements TView interface
func (hv *THistoryViewer) Locate(bounds TRect) {
	hv.locateHelper(hv, bounds)
}

// DragView implements TView interface
func (hv *THistoryViewer) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	hv.dragViewHelper(hv, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (hv *THistoryViewer) Show() {
	hv.showHelper(hv)
}

// Hide implements TView interface
func (hv *THistoryViewer) Hide() {
	hv.hideHelper(hv)
}

// BlockCursor implements TView interface
func (hv *THistoryViewer) BlockCursor() {
	hv.blockCursorHelper(hv)
}

// NormalCursor implements TView interface
func (hv *THistoryViewer) NormalCursor() {
	hv.normalCursorHelper(hv)
}

// ShutDown implements TView interface
func (hv *THistoryViewer) ShutDown() {
	hv.shutDownHelper(hv)
}

// LoadHistory loads the history list
func (hv *THistoryViewer) LoadHistory() {
	historyMutex.RLock()
	defer historyMutex.RUnlock()
	
	list := historyData[hv.HistoryID]
	hv.SetRange(len(list))
}

// GetText returns the text for a history item
func (hv *THistoryViewer) GetText(dest []byte, item int, maxLen int) {
	historyMutex.RLock()
	defer historyMutex.RUnlock()
	
	list := historyData[hv.HistoryID]
	if item >= 0 && item < len(list) {
		text := list[item]
		copy(dest, []byte(text))
	}
}

// HandleEvent processes history viewer events
func (hv *THistoryViewer) HandleEvent(event *TEvent) bool {
	handled := hv.TListViewer.HandleEvent(event)
	if handled {
		return true
	}
	
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbEnter {
		// End modal with selection
		// In full implementation, would call EndModal
		// hv.EndModal(CmOK)
		ClearEvent(event)
		return true
	}
	
	return false
}

// THistoryWindow is a window for selecting history items
type THistoryWindow struct {
	TWindow  // Value embedding, no pointer
	Viewer *THistoryViewer
}

// NewTHistoryWindow creates a new history window
func NewTHistoryWindow(bounds TRect, historyID uint16) *THistoryWindow {
	hw := &THistoryWindow{
		TWindow: *NewTWindow(bounds, "", 0),
	}
	
	// Remove title bar and resize corner
	hw.Flags = 0
	
	// Create viewer that fills the window
	r := hw.GetExtent()
	r.Grow(-1, -1) // Leave space for frame
	hw.Viewer = NewTHistoryViewer(r, nil, nil, historyID)
	InsertView(hw, hw.Viewer)
	
	// No Self pointer needed!
	
	return hw
}

// Select implements TView interface
func (hw *THistoryWindow) Select(mode SelectMode) {
	hw.selectWithHierarchy(hw, mode)
}

// GetSelection returns the selected history item
func (hw *THistoryWindow) GetSelection() string {
	if hw.Viewer == nil {
		return ""
	}
	
	historyMutex.RLock()
	defer historyMutex.RUnlock()
	
	list := historyData[hw.Viewer.HistoryID]
	if hw.Viewer.Focused >= 0 && hw.Viewer.Focused < len(list) {
		return list[hw.Viewer.Focused]
	}
	
	return ""
}

// HandleEvent processes history window events
func (hw *THistoryWindow) HandleEvent(event *TEvent) bool {
	handled := hw.TWindow.HandleEvent(event)
	if handled {
		return true
	}
	
	// Handle double-click selection
	// Note: DoubleClick detection would be implemented in full version
	// if event.What == EvMouseDown && event.Mouse.DoubleClick {
	// 	hw.EndModal(CmOK)
	// 	ClearEvent(event)
	// 	return true
	// }
	
	return false
}


// AddToHistory is a global function to add an item to a history list
func AddToHistory(historyID uint16, text string) {
	if text == "" {
		return
	}
	
	historyMutex.Lock()
	defer historyMutex.Unlock()
	
	list := historyData[historyID]
	
	// Remove duplicate if exists
	for i, item := range list {
		if item == text {
			list = append(list[:i], list[i+1:]...)
			break
		}
	}
	
	// Add to front
	list = append([]string{text}, list...)
	
	// Limit size
	if len(list) > historyMax {
		list = list[:historyMax]
	}
	
	historyData[historyID] = list
}

// GetHistory returns a copy of the history list
func GetHistory(historyID uint16) []string {
	historyMutex.RLock()
	defer historyMutex.RUnlock()
	
	list := historyData[historyID]
	result := make([]string, len(list))
	copy(result, list)
	return result
}

// ClearHistory clears a history list
func ClearHistory(historyID uint16) {
	historyMutex.Lock()
	defer historyMutex.Unlock()
	
	delete(historyData, historyID)
}

// SetHistoryMax sets the maximum number of history items
func SetHistoryMax(max int) {
	if max > 0 {
		historyMax = max
		
		// Trim existing lists if needed
		historyMutex.Lock()
		defer historyMutex.Unlock()
		
		for id, list := range historyData {
			if len(list) > historyMax {
				historyData[id] = list[:historyMax]
			}
		}
	}
}