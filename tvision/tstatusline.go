package tvision

// TStatusItem represents a status line item
type TStatusItem struct {
	Text    string
	KeyCode uint32  // Changed to uint32 for new key encoding
	Command uint16
	Next    *TStatusItem
}

// NewTStatusItem creates a new status item
func NewTStatusItem(text string, keyCode uint32, command uint16, next *TStatusItem) *TStatusItem {
	return &TStatusItem{
		Text:    text,
		KeyCode: keyCode,
		Command: command,
		Next:    next,
	}
}

// TStatusDef represents status line definition for a range of help contexts
type TStatusDef struct {
	Min   uint16        // Minimum help context
	Max   uint16        // Maximum help context
	Items *TStatusItem  // List of status items
	Next  *TStatusDef   // Next definition
}

// NewTStatusDef creates a new status definition
func NewTStatusDef(min, max uint16, items *TStatusItem, next *TStatusDef) *TStatusDef {
	return &TStatusDef{
		Min:   min,
		Max:   max,
		Items: items,
		Next:  next,
	}
}

// TStatusLine represents the status line at the bottom of the screen
type TStatusLine struct {
	TViewCore  // Value embedding, no pointer
	Defs    *TStatusDef   // Status definitions
	Items   *TStatusItem  // Current items being displayed
}

// NewTStatusLine creates a new status line
func NewTStatusLine(bounds TRect, defs *TStatusDef) *TStatusLine {
	s := &TStatusLine{
		TViewCore: NewTViewCore(bounds),
		Defs:      defs,
	}
	s.options = 0
	s.eventMask = EvMouseDown | EvMouseUp | EvKeyDown | EvBroadcast
	s.growMode = GfGrowLoY | GfGrowHiX | GfGrowHiY
	// No Self pointer needed!
	
	s.findItems() // Initialize with appropriate items
	return s
}

// Select implements TView interface
func (s *TStatusLine) Select(mode SelectMode) {
	s.selectBasic(s, mode)
}

// SetState implements TView interface
func (s *TStatusLine) SetState(flags StateFlags, enable bool) {
	s.setStateViewHelper(s, flags, enable)
}

// Focus implements TView interface
func (s *TStatusLine) Focus() bool {
	return s.focusHelper(s)
}

// Locate implements TView interface
func (s *TStatusLine) Locate(bounds TRect) {
	s.locateHelper(s, bounds)
}

// DragView implements TView interface
func (s *TStatusLine) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	s.dragViewHelper(s, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (s *TStatusLine) Show() {
	s.showHelper(s)
}

// Hide implements TView interface
func (s *TStatusLine) Hide() {
	s.hideHelper(s)
}

// BlockCursor implements TView interface
func (s *TStatusLine) BlockCursor() {
	s.blockCursorHelper(s)
}

// NormalCursor implements TView interface
func (s *TStatusLine) NormalCursor() {
	s.normalCursorHelper(s)
}

// ShutDown implements TView interface
func (s *TStatusLine) ShutDown() {
	s.shutDownHelper(s)
}


// MakeFirst implements TView interface
func (s *TStatusLine) MakeFirst() {
	s.makeFirstHelper(s)
}

// PutInFrontOf implements TView interface
func (s *TStatusLine) PutInFrontOf(target TView) {
	s.putInFrontOfHelper(s, target)
}

// findItems finds the appropriate status items for the current help context
func (s *TStatusLine) findItems() {
	// Get the current help context from the focused view
	helpCtx := s.getHelpCtx()
	
	// Find the matching status definition
	for def := s.Defs; def != nil; def = def.Next {
		if helpCtx >= def.Min && helpCtx <= def.Max {
			s.Items = def.Items
			return
		}
	}
	
	// No matching definition found
	s.Items = nil
}

// getHelpCtx gets the help context from the focused view
func (s *TStatusLine) getHelpCtx() uint16 {
	// This would normally get the help context from the focused view
	// For now, return a default value
	return HcNoContext
}

// Hint returns the hint text for a given help context
func (s *TStatusLine) Hint(helpCtx uint16) string {
	// This would return hint text for the given help context
	// For now, return empty string
	return ""
}

// Draw draws the status line
func (s *TStatusLine) Draw() {
	LogDebug("TStatusLine.Draw: Drawing status line at (%d,%d) size (%d,%d)", 
		s.origin.X, s.origin.Y, s.size.X, s.size.Y)
	// Create buffer for entire status line
	buf := NewTDrawBuffer(s.size.X)
	normalColor := GetThemeColor(ThemeStatusNormal)
	keyColor := GetThemeColor(ThemeStatusKey)
	buf.MoveChar(0, ' ', normalColor, s.size.X)
	
	// Draw status items (matching C++ implementation)
	x := 0
	for item := s.Items; item != nil; item = item.Next {
		// Skip items with no text and no key code
		if item.Text == "" && item.KeyCode == 0 {
			continue
		}
		
		// Determine what text to show
		text := item.Text
		if text == "" && item.KeyCode != 0 {
			// Item has no text but has a key code - show the key name
			// For standalone keys, we don't use ~ markers, just show in key color
			text = formatKeyCode(item.KeyCode)
			displayLen := len(text)
			if x + displayLen + 2 < s.size.X {
				buf.MoveChar(x, ' ', normalColor, 1)
				x++
				buf.MoveStr(x, text, keyColor)
				x += displayLen
				buf.MoveChar(x, ' ', normalColor, 1)
				x++
			}
		} else {
			// Text with possible ~ markers for hotkeys
			// Calculate the display length (without ~ markers)
			displayLen := getDisplayLength(text)
			if x + displayLen + 2 < s.size.X {
				// Add space before item
				buf.MoveChar(x, ' ', normalColor, 1)
				x++
				
				// Use MoveCStr to handle ~ markers for hotkeys
				// Pass both normal and hotkey colors
				buf.MoveCStr(x, text, normalColor, keyColor)
				x += displayLen
				
				// Add space after item
				if x < s.size.X {
					buf.MoveChar(x, ' ', normalColor, 1)
					x++
				}
			}
		}
	}
	
	// Write the entire buffer at once
	s.WriteBuf(0, 0, s.size.X, 1, buf)
}

// getDisplayLength returns the display length of a string, excluding ~ markers
func getDisplayLength(text string) int {
	length := 0
	for _, ch := range text {
		if ch != '~' {
			length++
		}
	}
	return length
}

// formatKeyCode formats a key code for display
func formatKeyCode(keyCode uint32) string {
	// Handle special function keys first
	switch keyCode {
	case KbF1:
		return "F1"
	case KbF2:
		return "F2"
	case KbF3:
		return "F3"
	case KbF4:
		return "F4"
	case KbF5:
		return "F5"
	case KbF6:
		return "F6"
	case KbF7:
		return "F7"
	case KbF8:
		return "F8"
	case KbF9:
		return "F9"
	case KbF10:
		return "F10"
	case KbAltF3:
		return "Alt-F3"
	case KbCtrlF5:
		return "Ctrl-F5"
	case KbEsc:
		return "Esc"
	case KbEnter:
		return "Enter"
	case KbAltX:
		return "Alt-X"
	default:
		// Check for Ctrl combinations
		if (keyCode & 0xFF00) == 0x0000 && keyCode <= 26 {
			// Ctrl+letter combinations (Ctrl+A=1, Ctrl+B=2, etc.)
			return "Ctrl-" + string(rune('A'+keyCode-1))
		}
		// Check for Alt combinations
		if (keyCode & 0xFF00) == 0x2D00 {
			// Alt+letter combinations
			ch := byte(keyCode & 0xFF)
			if ch >= 'A' && ch <= 'Z' {
				return "Alt-" + string(ch)
			} else if ch >= 'a' && ch <= 'z' {
				return "Alt-" + string(ch-32) // Convert to uppercase
			}
		}
		return ""
	}
}

// HandleEvent handles status line events
func (s *TStatusLine) HandleEvent(event *TEvent) bool {
	switch event.What {
	case EvMouseDown:
		// Just consume the mouse down event if it's on the status line
		// We'll handle the actual click on mouse up to avoid conflicts with menus
		local := MakeLocal(event.Mouse.Where, s.origin)
		if local.Y == 0 && local.X >= 0 && local.X < s.size.X {
			ClearEvent(event) // Consume the event but don't act on it yet
		}
		
	case EvMouseUp:
		// Check if click is on status line (convert to local coordinates)
		local := MakeLocal(event.Mouse.Where, s.origin)
		LogDebug("StatusLine mouse up: global=(%d,%d) local=(%d,%d) origin=(%d,%d) size=(%d,%d)", 
			event.Mouse.Where.X, event.Mouse.Where.Y, local.X, local.Y, s.origin.X, s.origin.Y, s.size.X, s.size.Y)
		if local.Y == 0 && local.X >= 0 && local.X < s.size.X {
			// Find which item was clicked
			x := 1
			for item := s.Items; item != nil; item = item.Next {
				// Use the same text processing logic as in Draw()
				text := item.Text
				var displayLen int
				
				if text == "" && item.KeyCode != 0 {
					// Item has no text but has a key code - show the key name
					text = formatKeyCode(item.KeyCode)
					displayLen = len(text)
				} else {
					// Text with possible ~ markers for hotkeys
					displayLen = getDisplayLength(text)
				}
				LogDebug("StatusLine: Checking item '%s' at x=%d-%d (clicked at %d), command=%d, displayLen=%d", 
					text, x, x+displayLen-1, local.X, item.Command, displayLen)
				
				if local.X >= x && local.X < x+displayLen {
					// Item clicked - generate command (matching C++ implementation)
					if item.Command != 0 {
						LogDebug("StatusLine: Clicked item with command %d", item.Command)
						
						// Simple broadcast like C++ original - let normal event handling route it
						var cmd TEvent
						cmd.What = EvCommand
						cmd.Message.Command = item.Command
						s.PutEvent(&cmd)
					}
					ClearEvent(event)
					return true
				}
				x += displayLen + 2
			}
		}
		
	case EvKeyDown:
		LogDebug("StatusLine.HandleEvent: Got KeyDown, KeyCode=%d (F10=%d)", event.KeyDown.KeyCode, KbF10)
		// Check for function key shortcuts
		for item := s.Items; item != nil; item = item.Next {
			LogDebug("StatusLine: Checking item with KeyCode=%d against event KeyCode=%d", item.KeyCode, event.KeyDown.KeyCode)
			if item.KeyCode == event.KeyDown.KeyCode {
				if item.Command != 0 {
					LogDebug("StatusLine: Matched! Generating command %d, owner=%T", item.Command, s.owner)
					var cmd TEvent
					cmd.What = EvCommand
					cmd.Message.Command = item.Command
					s.PutEvent(&cmd)
				}
				ClearEvent(event)
				return true
			}
		}
		
	case EvBroadcast:
		// Handle broadcast events (like help context changes)
		if event.Message.Command == CmHelp {
			s.findItems()
			s.DrawView()
			return true
		}
	}
	
	return false
}

// Update updates the status line display
func (s *TStatusLine) Update() {
	s.findItems()
	s.DrawView()
}

// itemMouseIsIn finds which status item the mouse is over
func (s *TStatusLine) itemMouseIsIn(p TPoint) *TStatusItem {
	if p.Y != 0 {
		return nil
	}
	
	x := 1
	for item := s.Items; item != nil; item = item.Next {
		// Use the same text processing logic as in Draw()
		text := item.Text
		var displayLen int
		
		if text == "" && item.KeyCode != 0 {
			// Item has no text but has a key code - show the key name
			text = formatKeyCode(item.KeyCode)
			displayLen = len(text)
		} else {
			// Text with possible ~ markers for hotkeys
			displayLen = getDisplayLength(text)
		}
		
		if p.X >= x && p.X < x+displayLen {
			return item
		}
		x += displayLen + 2
	}
	
	return nil
}

// Helper functions for status line construction

// StatusItemChain creates a chain of status items
func StatusItemChain(items ...*TStatusItem) *TStatusItem {
	if len(items) == 0 {
		return nil
	}
	
	for i := 0; i < len(items)-1; i++ {
		items[i].Next = items[i+1]
	}
	
	return items[0]
}

// StatusDefChain creates a chain of status definitions
func StatusDefChain(defs ...*TStatusDef) *TStatusDef {
	if len(defs) == 0 {
		return nil
	}
	
	for i := 0; i < len(defs)-1; i++ {
		defs[i].Next = defs[i+1]
	}
	
	return defs[0]
}