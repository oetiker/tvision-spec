package tvision

// TStaticText represents a static text label that displays non-interactive text
type TStaticText struct {
	TViewCore  // Value embedding, no pointer
	Text string // The text to display
}

// NewTStaticText creates a new static text view
func NewTStaticText(bounds TRect, text string) *TStaticText {
	st := &TStaticText{
		TViewCore: NewTViewCore(bounds),
		Text:      text,
	}
	
	// Static text is not selectable but visible
	st.state |= SfVisible
	st.options = 0
	st.eventMask = 0
	// No Self pointer needed!
	
	return st
}

// Select implements TView interface
func (s *TStaticText) Select(mode SelectMode) {
	s.selectBasic(s, mode)
}

// SetState implements TView interface
func (st *TStaticText) SetState(flags StateFlags, enable bool) {
	st.setStateHelper(st, flags, enable)
}

// Focus implements TView interface
func (st *TStaticText) Focus() bool {
	return st.focusHelper(st)
}

// Locate implements TView interface
func (st *TStaticText) Locate(bounds TRect) {
	st.locateHelper(st, bounds)
}

// DragView implements TView interface
func (st *TStaticText) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	st.dragViewHelper(st, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (st *TStaticText) Show() {
	st.showHelper(st)
}

// Hide implements TView interface
func (st *TStaticText) Hide() {
	st.hideHelper(st)
}

// BlockCursor implements TView interface
func (st *TStaticText) BlockCursor() {
	st.blockCursorHelper(st)
}

// NormalCursor implements TView interface
func (st *TStaticText) NormalCursor() {
	st.normalCursorHelper(st)
}

// ShutDown implements TView interface
func (st *TStaticText) ShutDown() {
	st.shutDownHelper(st)
}

// Draw renders the static text
func (st *TStaticText) Draw() {
	// Get the theme color
	color := GetThemeColor(ThemeStaticText)
	
	// Draw the text, wrapping to multiple lines if needed
	size := st.bounds.Size()
	lines := st.wrapText(st.Text, size.X)
	for i, line := range lines {
		if i >= size.Y {
			break // Don't draw beyond bounds
		}
		
		// Pad the line to the view width
		paddedLine := line
		if len(paddedLine) < size.X {
			for len(paddedLine) < size.X {
				paddedLine += " "
			}
		} else if len(paddedLine) > size.X {
			paddedLine = paddedLine[:size.X]
		}
		
		// Write the line using TDrawBuffer for proper UTF-8 handling
		// TStaticText uses MoveStr (no hotkey processing) - only TLabel uses MoveCStr
		buf := NewTDrawBuffer(size.X)
		buf.MoveStr(0, paddedLine, color)
		st.WriteBuf(0, i, size.X, 1, buf)
	}
}

// GetText returns the static text
func (st *TStaticText) GetText() string {
	return st.Text
}

// SetText updates the text and redraws
func (st *TStaticText) SetText(text string) {
	st.Text = text
	DrawView(st)
}

// wrapText wraps text to fit within the given width
func (st *TStaticText) wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{}
	}
	
	var lines []string
	words := st.splitWords(text)
	
	var currentLine string
	for _, word := range words {
		// Handle newlines in the word
		if word == "\n" {
			lines = append(lines, currentLine)
			currentLine = ""
			continue
		}
		
		// Check if word fits on current line
		if len(currentLine) == 0 {
			currentLine = word
		} else if len(currentLine)+1+len(word) <= width {
			currentLine += " " + word
		} else {
			// Word doesn't fit, start new line
			lines = append(lines, currentLine)
			currentLine = word
		}
	}
	
	// Add remaining text
	if len(currentLine) > 0 {
		lines = append(lines, currentLine)
	}
	
	return lines
}

// splitWords splits text into words, preserving newlines
func (st *TStaticText) splitWords(text string) []string {
	var words []string
	var current string
	
	for _, ch := range text {
		if ch == '\n' {
			if len(current) > 0 {
				words = append(words, current)
				current = ""
			}
			words = append(words, "\n")
		} else if ch == ' ' || ch == '\t' {
			if len(current) > 0 {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	
	if len(current) > 0 {
		words = append(words, current)
	}
	
	return words
}

// TParamText represents text that can have parameters formatted into it
type TParamText struct {
	TStaticText  // Value embedding
	Format string      // Format string
	Params []interface{} // Parameters to format
}

// NewTParamText creates a new parameterized text view
func NewTParamText(bounds TRect) *TParamText {
	pt := &TParamText{
		TStaticText: *NewTStaticText(bounds, ""),
		Format:      "",
		Params:      nil,
	}
	// No Self pointer needed!
	
	return pt
}

// Select implements TView interface
func (pt *TParamText) Select(mode SelectMode) {
	pt.selectBasic(pt, mode)
}

// SetState implements TView interface
func (pt *TParamText) SetState(flags StateFlags, enable bool) {
	pt.setStateHelper(pt, flags, enable)
}

// Focus implements TView interface
func (pt *TParamText) Focus() bool {
	return pt.focusHelper(pt)
}

// Locate implements TView interface
func (pt *TParamText) Locate(bounds TRect) {
	pt.locateHelper(pt, bounds)
}

// DragView implements TView interface
func (pt *TParamText) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	pt.dragViewHelper(pt, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (pt *TParamText) Show() {
	pt.showHelper(pt)
}

// Hide implements TView interface
func (pt *TParamText) Hide() {
	pt.hideHelper(pt)
}

// BlockCursor implements TView interface
func (pt *TParamText) BlockCursor() {
	pt.blockCursorHelper(pt)
}

// NormalCursor implements TView interface
func (pt *TParamText) NormalCursor() {
	pt.normalCursorHelper(pt)
}

// ShutDown implements TView interface
func (pt *TParamText) ShutDown() {
	pt.shutDownHelper(pt)
}

// SetFormat sets the format string and parameters
func (pt *TParamText) SetFormat(format string, params ...interface{}) {
	pt.Format = format
	pt.Params = params
	pt.updateText()
}

// updateText updates the displayed text from the format and parameters
func (pt *TParamText) updateText() {
	if len(pt.Format) > 0 {
		// Simple format replacement - just replace %s, %d, etc.
		text := pt.Format
		// For simplicity, we'll just convert all params to strings
		for _, param := range pt.Params {
			// Find first % and replace
			for i := 0; i < len(text)-1; i++ {
				if text[i] == '%' {
					// Simple replacement
					var replacement string
					switch v := param.(type) {
					case string:
						replacement = v
					case int:
						replacement = string(rune(v))
					default:
						replacement = ""
					}
					text = text[:i] + replacement + text[i+2:]
					break
				}
			}
		}
		pt.Text = text
	}
}

// GetText returns the formatted text
func (pt *TParamText) GetText() string {
	pt.updateText()
	return pt.Text
}