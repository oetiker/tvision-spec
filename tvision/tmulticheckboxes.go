package tvision

// TMultiCheckBoxes represents a group of checkboxes where multiple items can be selected
// Unlike TCheckBoxes which uses bit flags, TMultiCheckBoxes supports more items
type TMultiCheckBoxes struct {
	*TCluster
	states []bool // Individual state for each checkbox
}

// NewTMultiCheckBoxes creates a new multi-checkbox group
func NewTMultiCheckBoxes(bounds TRect, items *TSItem) *TMultiCheckBoxes {
	m := &TMultiCheckBoxes{
		TCluster: NewTCluster(bounds, items),
	}

	// Count items and initialize states
	count := 0
	for item := items; item != nil; item = item.Next {
		count++
	}
	m.states = make([]bool, count)

	// No Self pointer needed!
	return m
}

// Draw renders the multi-checkboxes
func (m *TMultiCheckBoxes) drawHelper(actual TView) {
	m.drawMultiBox(" [ ] ", "X")
}

// drawMultiBox draws the checkboxes with custom markers
func (m *TMultiCheckBoxes) drawMultiBox(box, marker string) {
	normalColor := GetThemeColor(ThemeMultiCheckNormal)
	selectedColor := GetThemeColor(ThemeMultiCheckSelected)
	disabledColor := GetThemeColor(ThemeMultiCheckDisabled)

	for i := 0; i < len(m.Strings) && i < m.size.Y; i++ {
		buf := NewTDrawBuffer(m.size.X)

		// Determine color
		color := normalColor
		if i == m.Sel { // Sel is the currently focused item
			color = selectedColor
		}
		if !m.GetState(SfActive) {
			color = disabledColor
		}

		// Build the checkbox string
		checkStr := box
		if m.states[i] {
			// Replace the space in box with the marker
			checkRunes := []rune(box)
			markerRunes := []rune(marker)
			if len(checkRunes) > 2 && len(markerRunes) > 0 {
				checkRunes[2] = markerRunes[0]
			}
			checkStr = string(checkRunes)
		}

		// Move checkbox and label to buffer
		buf.MoveStr(0, checkStr, color)
		hotkeyColor := GetThemeColor(ThemeCheckboxHotkey)
		buf.MoveCStr(len(checkStr), m.Strings[i], color, hotkeyColor)

		// Fill the rest with spaces
		itemLen := len(checkStr) + len(m.Strings[i])
		if itemLen < m.size.X {
			buf.MoveChar(itemLen, ' ', color, m.size.X-itemLen)
		}

		// Write the buffer to screen
		m.writeLine(0, i, m.size.X, 1, buf)
	}
}

// writeLine writes a draw buffer to the view
func (m *TMultiCheckBoxes) writeLine(x, y, width, height int, buf *TDrawBuffer) {
	data := buf.GetData()
	for i := 0; i < width && i < len(data); i++ {
		m.WriteChar(x+i, y, data[i].Ch, data[i].Attr)
	}
}

// HandleEvent handles events for multi-checkboxes
func (m *TMultiCheckBoxes) handleEventHelper(actual TView, event *TEvent) bool {
	if m.TCluster.HandleEvent(event) {
		return true
	}

	if event.What == EvKeyDown {
		switch event.KeyDown.KeyCode {
		case KbSpace:
			// Toggle the current checkbox
			if m.Sel >= 0 && m.Sel < len(m.states) {
				m.states[m.Sel] = !m.states[m.Sel]
				m.DrawView()
				ClearEvent(event)
				return true
			}
		}
	} else if event.What == EvMouseDown {
		// Handle mouse clicks
		mouse := m.MakeLocal(event.Mouse.Where)
		if mouse.X >= 0 && mouse.X < m.size.X && mouse.Y >= 0 && mouse.Y < len(m.states) {
			// Click on a checkbox
			m.Sel = mouse.Y
			m.states[mouse.Y] = !m.states[mouse.Y]
			m.DrawView()
			ClearEvent(event)
			return true
		}
	}
	return false
}

// Press toggles a specific checkbox
func (m *TMultiCheckBoxes) Press(item int) {
	if item >= 0 && item < len(m.states) {
		m.Sel = item
		m.states[item] = !m.states[item]
	}
}

// GetData returns the states of all checkboxes
func (m *TMultiCheckBoxes) GetData(rec interface{}) {
	if states, ok := rec.(*[]bool); ok && states != nil {
		*states = make([]bool, len(m.states))
		copy(*states, m.states)
	}
}

// SetData sets the states of all checkboxes
func (m *TMultiCheckBoxes) SetData(rec interface{}) {
	if states, ok := rec.([]bool); ok {
		for i := 0; i < len(states) && i < len(m.states); i++ {
			m.states[i] = states[i]
		}
		m.DrawView()
	}
}

// DataSize returns the size of the data
func (m *TMultiCheckBoxes) DataSize() uint16 {
	return uint16(len(m.states))
}

// SetCheckState sets a specific checkbox state
func (m *TMultiCheckBoxes) SetCheckState(index int, state bool) {
	if index >= 0 && index < len(m.states) {
		m.states[index] = state
		m.DrawView()
	}
}

// GetState returns a specific checkbox state
func (m *TMultiCheckBoxes) GetCheckState(index int) bool {
	if index >= 0 && index < len(m.states) {
		return m.states[index]
	}
	return false
}

// GetCheckedItems returns indices of all checked items
func (m *TMultiCheckBoxes) GetCheckedItems() []int {
	var checked []int
	for i, state := range m.states {
		if state {
			checked = append(checked, i)
		}
	}
	return checked
}

// SelectAll checks all checkboxes
func (m *TMultiCheckBoxes) SelectAll() {
	for i := range m.states {
		m.states[i] = true
	}
	m.DrawView()
}

// DeselectAll unchecks all checkboxes
func (m *TMultiCheckBoxes) DeselectAll() {
	for i := range m.states {
		m.states[i] = false
	}
	m.DrawView()
}
