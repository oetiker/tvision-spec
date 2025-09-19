package tvision

// Check box state constants
const (
	CbUnchecked = 0
	CbChecked   = 1
	CbPartial   = 2 // For tri-state checkboxes
)

// TCheckBox represents a checkbox control
type TCheckBox struct {
	TViewCore  // Value embedding, no pointer
	Value    int    // Current state (CbUnchecked, CbChecked, CbPartial)
	Text     string // Label text
	TriState bool   // Whether this is a tri-state checkbox
}

// NewTCheckBox creates a new checkbox
func NewTCheckBox(bounds TRect, text string) *TCheckBox {
	cb := &TCheckBox{
		TViewCore: NewTViewCore(bounds),
		Value:     CbUnchecked,
		Text:      text,
		TriState:  false,
	}
	
	// Set view options
	cb.options |= OfSelectable | OfFirstClick
	cb.eventMask = EvMouseDown | EvKeyDown | EvBroadcast
	// No Self pointer needed!
	
	return cb
}

// NewTCheckBoxTriState creates a new tri-state checkbox
func NewTCheckBoxTriState(bounds TRect, text string) *TCheckBox {
	cb := NewTCheckBox(bounds, text)
	cb.TriState = true
	
	return cb
}

// Draw renders the checkbox
func (cb *TCheckBox) Draw() {
	// Create draw buffer
	size := cb.bounds.Size()
	buf := NewTDrawBuffer(size.X)
	
	// Get color from theme based on state
	var color TColorAttr
	if cb.GetState(SfDisabled) {
		color = GetThemeColor(ThemeCheckboxDisabled)
	} else if cb.GetState(SfFocused) {
		color = GetThemeColor(ThemeCheckboxFocused)
	} else {
		color = GetThemeColor(ThemeCheckboxNormal)
	}
	
	// Fill with spaces
	buf.MoveChar(0, ' ', color, size.X)
	
	// Build checkbox string
	var checkChar rune
	switch cb.Value {
	case CbChecked:
		checkChar = 'X'
	case CbPartial:
		checkChar = '-'
	default:
		checkChar = ' '
	}
	
	// Draw checkbox icon
	buf.MoveStr(0, "[ ] ", color)
	buf.PutChar(1, checkChar)
	
	// Draw label with hotkey support
	hotkeyColor := GetThemeColor(ThemeCheckboxHotkey)
	buf.MoveCStr(4, cb.Text, color, hotkeyColor)
	
	// Write the buffer
	cb.WriteBuf(0, 0, size.X, 1, buf)
	
	// Set cursor position if focused
	if cb.GetState(SfFocused) {
		cb.SetCursor(1, 0)
	}
}

// Select implements TView interface
func (cb *TCheckBox) Select(mode SelectMode) {
	cb.selectBasic(cb, mode)
}

// Focus implements TView interface
func (cb *TCheckBox) Focus() bool {
	return cb.focusHelper(cb)
}

// Locate implements TView interface
func (cb *TCheckBox) Locate(bounds TRect) {
	cb.locateHelper(cb, bounds)
}

// DragView implements TView interface
func (cb *TCheckBox) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	cb.dragViewHelper(cb, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (cb *TCheckBox) Show() {
	cb.showHelper(cb)
}

// Hide implements TView interface
func (cb *TCheckBox) Hide() {
	cb.hideHelper(cb)
}

// BlockCursor implements TView interface
func (cb *TCheckBox) BlockCursor() {
	cb.blockCursorHelper(cb)
}

// NormalCursor implements TView interface
func (cb *TCheckBox) NormalCursor() {
	cb.normalCursorHelper(cb)
}

// ShutDown implements TView interface
func (cb *TCheckBox) ShutDown() {
	cb.shutDownHelper(cb)
}

// HandleEvent processes checkbox events
func (cb *TCheckBox) HandleEvent(event *TEvent) bool {
	// Don't process input events if disabled
	if cb.GetState(SfDisabled) {
		return false
	}

	switch event.What {
	case EvMouseDown:
		// Check if mouse click is within checkbox bounds
		mouse := MakeLocal(event.Mouse.Where, cb.origin)
		size := cb.bounds.Size()
		bounds := NewTRect(0, 0, size.X, size.Y)
		if bounds.Contains(mouse) {
			// If not focused, focus first but don't toggle
			if !cb.GetState(SfFocused) && (cb.options&OfSelectable) != 0 {
				cb.Focus()
				ClearEvent(event)
				return true
			}

			// If already focused, toggle the checkbox
			cb.Toggle()
			DrawView(cb)
			ClearEvent(event)
			return true
		}

	case EvKeyDown:
		// Handle space key to toggle
		if event.KeyDown.CharCode == ' ' {
			cb.Toggle()
			DrawView(cb)
			ClearEvent(event)
			return true
		}
	}
	return false
}

// Toggle changes the checkbox state
func (cb *TCheckBox) Toggle() {
	if cb.TriState {
		// Cycle through three states
		switch cb.Value {
		case CbUnchecked:
			cb.Value = CbChecked
		case CbChecked:
			cb.Value = CbPartial
		case CbPartial:
			cb.Value = CbUnchecked
		}
	} else {
		// Toggle between two states
		if cb.Value == CbUnchecked {
			cb.Value = CbChecked
		} else {
			cb.Value = CbUnchecked
		}
	}
	
	// Send state change notification
	cb.notifyChange()
}

// Check sets the checkbox to checked state
func (cb *TCheckBox) Check() {
	if cb.Value != CbChecked {
		cb.Value = CbChecked
		cb.notifyChange()
		DrawView(cb)
	}
}

// Uncheck sets the checkbox to unchecked state
func (cb *TCheckBox) Uncheck() {
	if cb.Value != CbUnchecked {
		cb.Value = CbUnchecked
		cb.notifyChange()
		DrawView(cb)
	}
}

// SetPartial sets the checkbox to partial state (tri-state only)
func (cb *TCheckBox) SetPartial() {
	if cb.TriState && cb.Value != CbPartial {
		cb.Value = CbPartial
		cb.notifyChange()
		DrawView(cb)
	}
}

// IsChecked returns true if the checkbox is checked
func (cb *TCheckBox) IsChecked() bool {
	return cb.Value == CbChecked
}

// IsPartial returns true if the checkbox is in partial state
func (cb *TCheckBox) IsPartial() bool {
	return cb.Value == CbPartial
}

// GetData retrieves the checkbox state
func (cb *TCheckBox) GetData(rec interface{}) {
	if p, ok := rec.(*int); ok {
		*p = cb.Value
	}
}

// SetData sets the checkbox state
func (cb *TCheckBox) SetData(rec interface{}) {
	if p, ok := rec.(*int); ok {
		value := *p
		if value >= CbUnchecked && value <= CbPartial {
			if !cb.TriState && value == CbPartial {
				value = CbChecked // Convert partial to checked for non-tri-state
			}
			if cb.Value != value {
				cb.Value = value
				cb.notifyChange()
				DrawView(cb)
			}
		}
	}
}

// GetValue returns the checkbox state directly
func (cb *TCheckBox) GetValue() int {
	return cb.Value
}

// SetValue sets the checkbox state directly
func (cb *TCheckBox) SetValue(value int) {
	if value >= CbUnchecked && value <= CbPartial {
		if !cb.TriState && value == CbPartial {
			value = CbChecked
		}
		if cb.Value != value {
			cb.Value = value
			cb.notifyChange()
			DrawView(cb)
		}
	}
}


// SetState handles state changes
func (cb *TCheckBox) SetState(aState uint16, enable bool) {
	// Update state in TViewCore
	if enable {
		cb.state |= aState
	} else {
		cb.state &^= aState
	}
	if aState == SfFocused {
		DrawView(cb)
	}
}

// notifyChange sends a notification when the checkbox state changes
func (cb *TCheckBox) notifyChange() {
	// Send broadcast message about state change
	if cb.owner != nil {
		message := MessageEvent{
			Command: CmCheckBoxChanged,
			InfoPtr: cb,
		}
		ev := TEvent{
			What:    EvBroadcast,
			Message: message,
		}
		cb.owner.HandleEvent(&ev)
	}
}