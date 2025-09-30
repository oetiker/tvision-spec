package tvision

import "unsafe"

// TRadioButton represents a radio button control
type TRadioButton struct {
	TViewCore  // Value embedding, no pointer
	Value bool   // Whether this button is selected
	Text  string // Label text
	Group int    // Radio button group ID
}

// NewTRadioButton creates a new radio button
func NewTRadioButton(bounds TRect, text string, group int) *TRadioButton {
	rb := &TRadioButton{
		TViewCore: NewTViewCore(bounds),
		Value:     false,
		Text:      text,
		Group:     group,
	}
	
	// Set view options
	rb.options |= OfSelectable | OfFirstClick
	rb.eventMask = EvMouseDown | EvKeyDown | EvBroadcast
	// No Self pointer needed!
	
	return rb
}

// Interface methods that delegate to helpers but are required for TView compliance

// Select implements TView interface
func (rb *TRadioButton) Select(mode SelectMode) {
	rb.selectBasic(rb, mode)
}

// SetState implements TView interface
func (rb *TRadioButton) SetState(flags StateFlags, enable bool) {
	rb.setStateViewHelper(rb, flags, enable)
}

// Focus implements TView interface
func (rb *TRadioButton) Focus() bool {
	return rb.focusHelper(rb)
}

// Locate implements TView interface
func (rb *TRadioButton) Locate(bounds TRect) {
	rb.locateHelper(rb, bounds)
}

// DragView implements TView interface
func (rb *TRadioButton) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	rb.dragViewHelper(rb, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (rb *TRadioButton) Show() {
	rb.showHelper(rb)
}

// Hide implements TView interface
func (rb *TRadioButton) Hide() {
	rb.hideHelper(rb)
}

// BlockCursor implements TView interface
func (rb *TRadioButton) BlockCursor() {
	rb.blockCursorHelper(rb)
}

// NormalCursor implements TView interface
func (rb *TRadioButton) NormalCursor() {
	rb.normalCursorHelper(rb)
}

// ShutDown implements TView interface
func (rb *TRadioButton) ShutDown() {
	rb.shutDownHelper(rb)
}


// MakeFirst implements TView interface
func (rb *TRadioButton) MakeFirst() {
	rb.makeFirstHelper(rb)
}

// PutInFrontOf implements TView interface
func (rb *TRadioButton) PutInFrontOf(target TView) {
	rb.putInFrontOfHelper(rb, target)
}

// Draw renders the radio button
func (rb *TRadioButton) Draw() {
	// Create draw buffer
	size := rb.bounds.Size()
	buf := NewTDrawBuffer(size.X)
	
	// Get color from theme based on state
	var color TColorAttr
	if rb.GetState(SfDisabled) {
		color = GetThemeColor(ThemeRadioDisabled)
	} else if rb.GetState(SfFocused) {
		color = GetThemeColor(ThemeRadioFocused)
	} else {
		color = GetThemeColor(ThemeRadioNormal)
	}
	
	// Fill with spaces
	buf.MoveChar(0, ' ', color, size.X)
	
	// Build radio button string
	var selChar rune
	if rb.Value {
		selChar = '*' // Selected
	} else {
		selChar = ' ' // Not selected
	}
	
	// Draw radio button icon
	buf.MoveStr(0, "( ) ", color)
	buf.PutChar(1, selChar)
	
	// Draw label with hotkey support
	hotkeyColor := GetThemeColor(ThemeRadioButtonHotkey)
	buf.MoveCStr(4, rb.Text, color, hotkeyColor)
	
	// Write the buffer
	rb.WriteBuf(0, 0, size.X, 1, buf)
	
	// Set cursor position if focused
	if rb.GetState(SfFocused) {
		rb.SetCursor(1, 0)
	}
}

// HandleEvent processes radio button events
func (rb *TRadioButton) HandleEvent(event *TEvent) bool {
	
	switch event.What {
	case EvMouseDown:
		// Check if mouse click is within radio button bounds
		mouse := MakeLocal(event.Mouse.Where, rb.origin)
		size := rb.bounds.Size()
		bounds := NewTRect(0, 0, size.X, size.Y)
		if bounds.Contains(mouse) && !rb.Value && !rb.GetState(SfDisabled) {
			rb.SelectRadio()
			ClearEvent(event)
			return true
		}
		
	case EvKeyDown:
		// Handle space key to select
		if event.KeyDown.CharCode == ' ' && !rb.Value && !rb.GetState(SfDisabled) {
			rb.SelectRadio()
			ClearEvent(event)
			return true
		}
		
	case EvBroadcast:
		// Handle radio button selection in the same group
		if event.Message.Command == CmRadioButtonSelected {
			// Check if this is from another radio button in the same group
			if other, ok := event.Message.InfoPtr.(*TRadioButton); ok {
				if other != rb && other.Group == rb.Group && rb.Value {
					// Deselect this button if another in the group was selected
					rb.Value = false
					rb.DrawView()
					return true
				}
			}
		}
	}
	return false
}

// SelectRadio selects this radio button and deselects others in the group
func (rb *TRadioButton) SelectRadio() {
	if !rb.Value {
		rb.Value = true
		rb.DrawView()
		
		// Notify other radio buttons in the group
		rb.notifySelection()
	}
}


// Deselect deselects this radio button
func (rb *TRadioButton) Deselect() {
	if rb.Value {
		rb.Value = false
		rb.DrawView()
	}
}

// IsSelected returns true if the radio button is selected
func (rb *TRadioButton) IsSelected() bool {
	return rb.Value
}

// GetData retrieves the radio button state
func (rb *TRadioButton) GetData(rec interface{}) {
	if p, ok := rec.(*bool); ok {
		*p = rb.Value
	}
}

// SetData sets the radio button state
func (rb *TRadioButton) SetData(rec interface{}) {
	if p, ok := rec.(*bool); ok {
		value := *p
		if value != rb.Value {
			if value {
				rb.SelectRadio()
			} else {
				rb.Deselect()
			}
		}
	}
}

// GetValue returns the radio button state directly
func (rb *TRadioButton) GetValue() bool {
	return rb.Value
}

// SetValue sets the radio button state directly
func (rb *TRadioButton) SetValue(value bool) {
	if value != rb.Value {
		if value {
			rb.SelectRadio()
		} else {
			rb.Deselect()
		}
	}
}



// notifySelection sends a notification when the radio button is selected
func (rb *TRadioButton) notifySelection() {
	// Send broadcast message about selection
	if rb.GetOwner() != nil {
		// First notify about this specific selection
		message := MessageEvent{
			Command: CmRadioButtonSelected,
			InfoPtr: rb,
		}
		ev := TEvent{
			What:    EvBroadcast,
			Message: message,
		}
		
		// Broadcast to all siblings in the owner
		if rb.GetOwner() != nil {
			// Send to all views in the group
			rb.GetOwner().HandleEvent(&ev)
		}
	}
}

// TRadioButtons represents a group of radio buttons
type TRadioButtons struct {
	TGroupCore // Value embedding, no pointer
	Buttons    []*TRadioButton
	Selected   int // Index of selected button
}

// NewTRadioButtons creates a new radio button group
func NewTRadioButtons(bounds TRect, items []string) *TRadioButtons {
	rg := &TRadioButtons{
		TGroupCore: NewTGroupCore(bounds),
		Buttons:    make([]*TRadioButton, 0),
		Selected:   -1,
	}
	
	// Create radio buttons for each item
	groupID := int(uintptr(unsafe.Pointer(rg))) // Use pointer as unique group ID
	for i, text := range items {
		rbBounds := NewTRect(0, i, bounds.B.X-bounds.A.X, i+1)
		rb := NewTRadioButton(rbBounds, text, groupID)
		rg.Buttons = append(rg.Buttons, rb)
		rg.Insert(rb)
		
		// Select first item by default
		if i == 0 {
			rb.SelectRadio()
			rg.Selected = 0
		}
	}
	
	// Set view options
	rg.options |= OfSelectable
	rg.eventMask = EvKeyDown | EvBroadcast
	
	return rg
}

// Interface methods that delegate to helpers but are required for TView/TGroup compliance

// Select implements TView interface
func (rg *TRadioButtons) Select(mode SelectMode) {
	rg.selectWithHierarchy(rg, mode)
}

// SetState implements TView interface
func (rg *TRadioButtons) SetState(flags StateFlags, enable bool) {
	rg.setStateGroupHelper(rg, flags, enable)
}

// Focus implements TView interface
func (rg *TRadioButtons) Focus() bool {
	return rg.focusHelper(rg)
}

// Locate implements TView interface
func (rg *TRadioButtons) Locate(bounds TRect) {
	rg.locateHelper(rg, bounds)
}

// DragView implements TView interface
func (rg *TRadioButtons) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	rg.dragViewHelper(rg, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (rg *TRadioButtons) Show() {
	rg.showHelper(rg)
}

// Hide implements TView interface
func (rg *TRadioButtons) Hide() {
	rg.hideHelper(rg)
}

// BlockCursor implements TView interface
func (rg *TRadioButtons) BlockCursor() {
	rg.blockCursorHelper(rg)
}

// NormalCursor implements TView interface
func (rg *TRadioButtons) NormalCursor() {
	rg.normalCursorHelper(rg)
}

// ResetCursor implements TView interface
func (rg *TRadioButtons) ResetCursor() {
	rg.TGroupCore.ResetCursor()
}

// ShutDown implements TView interface
func (rg *TRadioButtons) ShutDown() {
	rg.shutDownHelper(rg)
}


// MakeFirst implements TView interface
func (rg *TRadioButtons) MakeFirst() {
	rg.makeFirstHelper(rg)
}

// PutInFrontOf implements TView interface
func (rg *TRadioButtons) PutInFrontOf(target TView) {
	rg.putInFrontOfHelper(rg, target)
}

// Insert implements TGroup interface
func (rg *TRadioButtons) Insert(view TView) {
	rg.insertHelper(rg, view)
}

// Remove implements TGroup interface
func (rg *TRadioButtons) Remove(view TView) {
	rg.removeHelper(rg, view)
}

// InsertBefore implements TGroup interface
func (rg *TRadioButtons) InsertBefore(view, before TView) {
	rg.insertBeforeHelper(rg, view, before)
}

// Unlock implements TGroup interface
func (rg *TRadioButtons) Unlock() {
	rg.unlockHelper(rg)
}

// Draw implements TView interface
func (rg *TRadioButtons) Draw() {
	rg.drawHelper(rg)
}

// DrawSubViews implements TGroup interface
func (rg *TRadioButtons) DrawSubViews(start, end TView) {
	rg.drawSubViewsHelper(rg, start, end)
}

// Redraw implements TGroup interface
func (rg *TRadioButtons) Redraw() {
	rg.redrawHelper(rg)
}

// ResetCurrent implements TGroup interface
func (rg *TRadioButtons) ResetCurrent() {
	rg.resetCurrentHelper(rg)
}

// HandleEvent processes radio button group events
func (rg *TRadioButtons) handleEventGroupHelper(actual TView, event *TEvent) bool {
	// Handle keyboard navigation
	if event.What == EvKeyDown && rg.GetState(SfFocused) {
		handled := false
		
		switch event.KeyDown.KeyCode {
		case KbUp:
			if rg.Selected > 0 {
				rg.SelectButton(rg.Selected - 1)
				handled = true
			}
			
		case KbDown:
			if rg.Selected < len(rg.Buttons)-1 {
				rg.SelectButton(rg.Selected + 1)
				handled = true
			}
			
		case KbHome:
			if len(rg.Buttons) > 0 {
				rg.SelectButton(0)
				handled = true
			}
			
		case KbEnd:
			if len(rg.Buttons) > 0 {
				rg.SelectButton(len(rg.Buttons) - 1)
				handled = true
			}
		}
		
		if handled {
			ClearEvent(event)
			return true
		}
	}
	
	// Handle radio button selection notification
	if event.What == EvBroadcast && event.Message.Command == CmRadioButtonSelected {
		if rb, ok := event.Message.InfoPtr.(*TRadioButton); ok {
			// Find which button was selected
			for i, button := range rg.Buttons {
				if button == rb {
					rg.Selected = i
					break
				}
			}
		}
	}
	
	// Pass to group core handler
	return rg.TGroupCore.handleEventGroupHelper(actual.(TGroup), event)
}

// SelectButton selects a button by index
func (rg *TRadioButtons) SelectButton(index int) {
	if index >= 0 && index < len(rg.Buttons) {
		rg.Buttons[index].SelectRadio()
		rg.Selected = index
	}
}

// GetSelection returns the index of the selected button
func (rg *TRadioButtons) GetSelection() int {
	return rg.Selected
}

// SetSelection sets the selected button by index
func (rg *TRadioButtons) SetSelection(index int) {
	rg.SelectButton(index)
}

// GetData retrieves the selected button index
func (rg *TRadioButtons) GetData(rec interface{}) {
	if p, ok := rec.(*int); ok {
		*p = rg.Selected
	}
}

// SetData sets the selected button by index
func (rg *TRadioButtons) SetData(rec interface{}) {
	if p, ok := rec.(*int); ok {
		rg.SelectButton(*p)
	}
}