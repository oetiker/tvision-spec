package tvision

// TSItem represents a string item for cluster controls
type TSItem struct {
	Value string
	Next  *TSItem
}

// NewTSItem creates a new string item
func NewTSItem(value string, next *TSItem) *TSItem {
	return &TSItem{
		Value: value,
		Next:  next,
	}
}

// TCluster is the abstract base class for clustered controls like
// radio buttons and check boxes
type TCluster struct {
	TViewCore  // Value embedding, no pointer
	Value      uint32   // Bit field of selected items
	Sel        int      // Currently focused item
	Strings    []string // Item labels
	EnableMask uint32   // Mask of enabled items
}

// NewTCluster creates a new cluster control
func NewTCluster(bounds TRect, strings *TSItem) *TCluster {
	c := &TCluster{
		TViewCore:  NewTViewCore(bounds),
		Value:      0,
		Sel:        0,
		EnableMask: 0xFFFFFFFF, // All items enabled by default
	}
	
	// Convert TSItem linked list to string slice
	c.Strings = make([]string, 0)
	for item := strings; item != nil; item = item.Next {
		c.Strings = append(c.Strings, item.Value)
	}
	
	// Set up cluster options
	c.options |= OfSelectable | OfFirstClick
	c.eventMask = EvMouseDown | EvKeyDown | EvBroadcast
	
	return c
}

// Select implements TView interface
func (c *TCluster) Select(mode SelectMode) {
	c.selectBasic(c, mode)
}

// Focus implements TView interface
func (c *TCluster) Focus() bool {
	return c.focusHelper(c)
}

// Locate implements TView interface
func (c *TCluster) Locate(bounds TRect) {
	c.locateHelper(c, bounds)
}

// DragView implements TView interface
func (c *TCluster) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	c.dragViewHelper(c, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (c *TCluster) Show() {
	c.showHelper(c)
}

// Hide implements TView interface
func (c *TCluster) Hide() {
	c.hideHelper(c)
}

// BlockCursor implements TView interface
func (c *TCluster) BlockCursor() {
	c.blockCursorHelper(c)
}

// NormalCursor implements TView interface
func (c *TCluster) NormalCursor() {
	c.normalCursorHelper(c)
}

// ShutDown implements TView interface
func (c *TCluster) ShutDown() {
	c.shutDownHelper(c)
}

// DataSize returns the size of the cluster's data
func (c *TCluster) DataSize() uint16 {
	return 4 // uint32 value
}

// DrawBox draws a box (checkbox or radio button) at the given position
func (c *TCluster) DrawBox(icon string, marker byte) {
	// This is called by derived classes to draw their specific box types
	// icon is something like "[ ] " for unchecked or "[X] " for checked
	// Note: These would write using the view's drawing methods in full implementation
	// For now, this is a placeholder that derived classes will override
}

// DrawMultiBox draws a multi-state box at the given position
func (c *TCluster) DrawMultiBox(icon string, markers string) {
	// Similar to DrawBox but for multi-state controls
	// The specific marker is selected from the markers string
	index := int(c.MultiMark(c.Sel))
	if index >= len(markers) {
		index = 0
	}
	// Note: These would write using the view's drawing methods in full implementation
	// For now, this is a placeholder that derived classes will override
}

// GetData retrieves the cluster's value
func (c *TCluster) GetData(rec interface{}) {
	switch v := rec.(type) {
	case *uint32:
		*v = c.Value
	case *uint16:
		*v = uint16(c.Value)
	case *uint8:
		*v = uint8(c.Value)
	}
}

// GetHelpCtx returns the help context
func (c *TCluster) GetHelpCtx() uint16 {
	// Base implementation returns 0
	// Derived classes can override to provide context-specific help
	return 0
}


// HandleEvent processes cluster events
func (c *TCluster) HandleEvent(event *TEvent) bool {
	// TViewCore doesn't need base handler
	if event.What == EvNothing {
		return false
	}
	
	switch event.What {
	case EvMouseDown:
		local := MakeLocal(event.Mouse.Where, c.origin)
		i := c.FindSel(local)
		if i != -1 && c.ButtonState(i) {
			c.Sel = i
			DrawView(c)
			c.Press(i)
			ClearEvent(event)
			return true
		}
		
	case EvKeyDown:
		s := c.Sel
		switch event.KeyDown.KeyCode {
		case KbUp:
			if c.GetState(SfFocused) {
				i := s
				for {
					i--
					if i < 0 {
						i = len(c.Strings) - 1
					}
					if c.ButtonState(i) {
						c.MoveSel(i, s)
						ClearEvent(event)
						return true
					}
					if i == s {
						return false
					}
				}
			}
			
		case KbDown:
			if c.GetState(SfFocused) {
				i := s
				for {
					i++
					if i >= len(c.Strings) {
						i = 0
					}
					if c.ButtonState(i) {
						c.MoveSel(i, s)
						ClearEvent(event)
						return true
					}
					if i == s {
						return false
					}
				}
			}
			
		case KbHome:
			if c.GetState(SfFocused) {
				for i := 0; i < len(c.Strings); i++ {
					if c.ButtonState(i) {
						c.MoveSel(i, s)
						ClearEvent(event)
						return true
					}
				}
			}
			
		case KbEnd:
			if c.GetState(SfFocused) {
				for i := len(c.Strings) - 1; i >= 0; i-- {
					if c.ButtonState(i) {
						c.MoveSel(i, s)
						ClearEvent(event)
						return true
					}
				}
			}
			
		default:
			// Check for hotkeys (Alt+letter)
			// Note: Alt key handling would be implemented with proper keyboard constants
			if false { // Placeholder for Alt key detection
				ch := event.KeyDown.CharCode
				for i, str := range c.Strings {
					hotkey := c.FindHotkey(str)
					if hotkey != 0 && ch < 256 && c.HotkeyMatch(byte(ch), hotkey) && c.ButtonState(i) {
						c.MoveSel(i, s)
						c.Press(i)
						ClearEvent(event)
						break
					}
				}
			} else if event.KeyDown.CharCode == ' ' && c.GetState(SfFocused) {
				// Space key presses current item
				c.Press(c.Sel)
				ClearEvent(event)
				return true
			}
		}
	}
	return false
}

// Mark returns whether an item is marked (checked)
func (c *TCluster) Mark(item int) bool {
	return (c.Value & (1 << uint(item))) != 0
}

// MultiMark returns the state of a multi-state item
func (c *TCluster) MultiMark(item int) byte {
	// Override in derived classes for multi-state support
	if c.Mark(item) {
		return 1
	}
	return 0
}

// MoveSel moves selection to a new item
func (c *TCluster) MoveSel(i, s int) {
	if i != s {
		c.Sel = i
		DrawView(c)
	}
}

// Press handles pressing an item (override in derived classes)
func (c *TCluster) Press(item int) {
	c.Value = c.Value ^ (1 << uint(item))
	DrawView(c)
}

// SetData sets the cluster's value
func (c *TCluster) SetData(rec interface{}) {
	switch v := rec.(type) {
	case *uint32:
		c.Value = *v
	case *uint16:
		c.Value = uint32(*v)
	case *uint8:
		c.Value = uint32(*v)
	}
	DrawView(c)
}

// SetState handles state changes
func (c *TCluster) SetState(aState uint16, enable bool) {
	// Update state in TViewCore
	if enable {
		c.state |= aState
	} else {
		c.state &^= aState
	}
	if aState == SfFocused {
		DrawView(c)
	}
}

// ButtonState returns whether a button at index i is enabled
func (c *TCluster) ButtonState(item int) bool {
	if item < 0 || item >= 32 {
		return false
	}
	return (c.EnableMask & (1 << uint(item))) != 0
}

// FindSel finds which item contains the given point
func (c *TCluster) FindSel(p TPoint) int {
	size := c.bounds.Size()
	if p.X < 0 || p.X >= size.X {
		return -1
	}
	if p.Y >= 0 && p.Y < len(c.Strings) {
		return p.Y
	}
	return -1
}

// FindHotkey extracts the hotkey from a string (marked with ~)
func (c *TCluster) FindHotkey(s string) rune {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '~' {
			return rune(s[i+1])
		}
	}
	return 0
}

// HotkeyMatch checks if a character matches a hotkey (case-insensitive)
func (c *TCluster) HotkeyMatch(ch byte, hotkey rune) bool {
	// Convert to lowercase for comparison
	if ch >= 'A' && ch <= 'Z' {
		ch = ch - 'A' + 'a'
	}
	hk := byte(hotkey)
	if hk >= 'A' && hk <= 'Z' {
		hk = hk - 'A' + 'a'
	}
	return ch == hk
}

// Row returns the row for an item index (for multi-column layouts)
func (c *TCluster) Row(item int) int {
	// Override in derived classes for multi-column support
	return item
}

// Column returns the column for an item index (for multi-column layouts)  
func (c *TCluster) Column(item int) int {
	// Override in derived classes for multi-column support
	return 0
}