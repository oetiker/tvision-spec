package tvision

// TLabel represents a label that can be associated with another control
// and supports hotkeys (using ~ to mark the hotkey character)
type TLabel struct {
	*TStaticText
	Link  TView  // The linked control
	Light bool   // Whether the label is highlighted
	Hotkey rune  // The hotkey character
}

// NewTLabel creates a new label with a linked control
func NewTLabel(bounds TRect, text string, link TView) *TLabel {
	l := &TLabel{
		TStaticText: NewTStaticText(bounds, text),
		Link:        link,
		Light:       false,
	}
	
	// Labels can receive keyboard events for hotkeys
	l.eventMask = EvKeyDown | EvBroadcast
	
	// Extract hotkey from text (marked with ~)
	l.Hotkey = l.extractHotkey()
	
	// No Self pointer needed!
	
	return l
}

// Select implements TView interface
func (l *TLabel) Select(mode SelectMode) {
	l.selectBasic(l, mode)
}

// Draw renders the label with hotkey highlighting
func (l *TLabel) Draw() {
	size := l.bounds.Size()
	// Get theme colors
	var normalColor, hotkeyColor TColorAttr
	if l.Light {
		normalColor = GetThemeColor(ThemeLabelHighlight)
		hotkeyColor = GetThemeColor(ThemeLabelShortcut)
	} else {
		normalColor = GetThemeColor(ThemeLabelNormal)
		hotkeyColor = GetThemeColor(ThemeLabelShortcut)
	}
	
	// Fill position 0 with space (C++ tlabel.cpp:62 - moveChar(0, ' ', color, size.x))
	l.WriteChar(0, 0, ' ', normalColor)

	// Draw the text starting at position 1 (C++ tlabel.cpp:64 - moveCStr(1, text, color))
	text := l.Text
	x := 1  // Start at position 1, not 0
	hotkeyFound := false

	for i := 0; i < len(text); i++ {
		if text[i] == '~' && i+1 < len(text) && !hotkeyFound {
			// This is the hotkey marker
			i++ // Skip the ~
			if x < size.X {
				// Draw the hotkey character with special color
				l.WriteChar(x, 0, rune(text[i]), hotkeyColor)
				x++
			}
			hotkeyFound = true
		} else if text[i] != '~' {
			// Normal character
			if x < size.X {
				l.WriteChar(x, 0, rune(text[i]), normalColor)
				x++
			}
		}
	}

	// Fill remaining space
	for ; x < size.X; x++ {
		l.WriteChar(x, 0, ' ', normalColor)
	}
}

// HandleEvent processes label events
func (l *TLabel) HandleEvent(event *TEvent) bool {
	if l.TStaticText.HandleEvent(event) {
		return true
	}
	
	switch event.What {
	case EvKeyDown:
		// Check for Alt+hotkey
		// Note: Alt key handling would be implemented with proper keyboard constants
		if false && l.Hotkey != 0 {
			// Check if the character matches our hotkey (case-insensitive)
			ch := event.KeyDown.CharCode
			if ch < 256 {  // Only process ASCII characters
				chByte := byte(ch)
				if chByte >= 'A' && chByte <= 'Z' {
					chByte = chByte - 'A' + 'a' // Convert to lowercase
				}
				hk := byte(l.Hotkey)
				if hk >= 'A' && hk <= 'Z' {
					hk = hk - 'A' + 'a' // Convert to lowercase
				}
				
				if chByte == hk {
					l.focusLink()
					ClearEvent(event)
				}
			}
		}
		
	case EvBroadcast:
		// Handle color commands
		if event.Message.Command == CmOK && l.Link != nil { // Placeholder for proper focus command
			if event.Message.InfoPtr == l.Link {
				l.Light = true
				l.DrawView()
			}
		} else if event.Message.Command == CmCancel && l.Link != nil { // Placeholder for proper release focus command
			if event.Message.InfoPtr == l.Link {
				l.Light = false
				l.DrawView()
			}
		}
	}
	return false
}

// focusLink gives focus to the linked control
func (l *TLabel) focusLink() {
	if l.Link != nil {
		// Check if link is visible and active
		state := l.Link.GetState(SfVisible | SfActive)
		if state {
			l.Link.Select(SelectEnable)
		}
	}
}

// extractHotkey finds and returns the hotkey character from the text
func (l *TLabel) extractHotkey() rune {
	text := l.Text
	for i := 0; i < len(text)-1; i++ {
		if text[i] == '~' {
			return rune(text[i+1])
		}
	}
	return 0
}


// ShutDown handles cleanup
func (l *TLabel) ShutDown() {
	l.Link = nil
	l.TStaticText.ShutDown()
}