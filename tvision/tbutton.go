package tvision

import (
	"time"
)

// Button flags and constants
const (
	AnimationDurationMs = 100 // Button press animation duration in milliseconds
)

// TButton represents a push button control
type TButton struct {
	TViewCore  // Value embedding, no pointer
	Title      string
	Command    uint16
	Flags      uint16
	AmDefault  bool
	animationTimer TTimerId
	isTracking bool  // Track mouse down state
	UseScreenSampling bool  // EXPERIMENTAL: If true, use screen-sampling for shadows; if false, use parent query method
	                        // NOTE: Screen sampling has drawing order issues - background may not be ready when sampled
	                        // This remains as an experiment for future improvement
}

// NewTButton creates a new button
func NewTButton(bounds TRect, title string, command uint16, flags uint16) *TButton {
	b := &TButton{
		TViewCore: NewTViewCore(bounds),
		Title:     title,
		Command:   command,
		Flags:     flags,
		AmDefault: (flags & BfDefault) != 0,
		animationTimer: -1,
	}
	// No Self pointer needed!
	
	// Button options
	b.options |= OfSelectable | OfFirstClick | OfPreProcess | OfPostProcess
	
	// If default button, set focus
	if b.AmDefault {
		b.options |= OfCenterX
	}
	
	return b
}

// Draw renders the button
func (b *TButton) Draw() {
	// Draw in pressed state if currently tracking mouse
	b.DrawState(b.isTracking)
}

// DrawState draws the button in pressed or normal state
func (b *TButton) DrawState(down bool) {
	
	// Calculate button dimensions
	size := b.bounds.Size()
	s := size.X - 1
	T := size.Y/2 - 1
	
	// Get colors from theme following C++ logic with proper SfActive handling
	var cButton, cShadow TColorAttr
	if b.GetState(SfDisabled) {
		cButton = GetThemeColor(ThemeButtonDisabled)
	} else {
		cButton = GetThemeColor(ThemeButtonNormal)
		// Only show focus/selection colors if in active window (SfActive set)
		if b.GetState(SfActive) {
			if down || b.GetState(SfSelected) {
				cButton = GetThemeColor(ThemeButtonSelected)
			} else if b.AmDefault {
				cButton = GetThemeColor(ThemeButtonFocused)
			}
		}
	}
	// Get shadow color using the selected method
	if b.UseScreenSampling {
		// Screen-sampling approach: shadow foreground from theme, background will be sampled per-pixel
		cShadow = GetThemeColor(ThemeButtonShadow)
	} else {
		// Parent query approach: get parent's background color statically
		baseShadow := GetThemeColor(ThemeButtonShadow)
		
		// Try to get parent's background color
		var parentBg TColorDesired
		
		// Walk up the owner chain to find the actual container (window/dialog)
		// since buttons are often in a TGroupCore which doesn't draw itself
		owner := b.owner
		for owner != nil {
			// Check if we found an actual window or dialog
			switch owner.(type) {
			case *TWindow:
				// Windows don't have their own background - they show the frame's background
				if owner.GetState(SfActive) {
					parentBg = GetThemeColor(ThemeWindowFrameActive).Background
				} else {
					parentBg = GetThemeColor(ThemeWindowFrame).Background
				}
				owner = nil // Found it, stop walking
			case *TDialog:
				// Dialogs have their own background
				parentBg = GetThemeColor(ThemeDialogBackground).Background
				owner = nil // Found it, stop walking
			default:
				// Unknown type - check if it's modal (likely a dialog)
				if owner.GetState(SfModal) {
					parentBg = GetThemeColor(ThemeDialogBackground).Background
				} else {
					// Assume it's window-like
					if owner.GetState(SfActive) {
						parentBg = GetThemeColor(ThemeWindowFrameActive).Background
					} else {
						parentBg = GetThemeColor(ThemeWindowFrame).Background
					}
				}
				owner = nil // Stop walking
			}
		}
		
		// If we didn't find anything, default to dialog background
		if parentBg == (TColorDesired{}) {
			parentBg = GetThemeColor(ThemeDialogBackground).Background
		}
		
		// Create shadow color with theme's foreground but parent's background
		cShadow = NewColorAttr(
			baseShadow.Foreground, // Use shadow foreground from theme
			parentBg,              // Use parent's background
			baseShadow.Style,      // Preserve any style attributes
		)
	}
	
	// Draw button body (all lines except the bottom shadow line)
	var ch rune = ' '
	for y := 0; y <= size.Y-2; y++ {
		buf := NewTDrawBuffer(size.X)
		buf.MoveChar(0, ' ', cButton, size.X)
		
		var i int
		
		// Handle shadow drawing based on sampling method
		if b.UseScreenSampling {
			// Screen-sampling: we'll draw shadows after writing the buffer
			// For now, just mark shadow positions but don't set shadow color yet
			buf.PutAttribute(0, cButton, 1) // Left edge uses button color initially
			
			if down {
				// When pressed, add shadow on position 1 too (indent effect) 
				buf.PutAttribute(1, cButton, 1) // Will be updated after sampling
				ch = ' '
				i = 2
			} else {
				// Normal state - shadow on right edge
				buf.PutAttribute(s, cButton, 1) // Will be updated after sampling
				if !ShowMarkers {
					// Draw shadow characters on right edge using Unicode
					if y == 0 {
						buf.PutChar(s, Shadows[0]) // ▄ lower half block
					} else {
						buf.PutChar(s, Shadows[1]) // █ full block
					}
					ch = Shadows[2] // ▀ upper half block for bottom shadow
				} else {
					ch = ' '
				}
				i = 1
			}
		} else {
			// Parent query method: use pre-calculated shadow color
			buf.PutAttribute(0, cShadow, 1) // Left edge always has shadow attribute
			
			if down {
				// When pressed, add shadow on position 1 too (indent effect)
				buf.PutAttribute(1, cShadow, 1)
				ch = ' '
				i = 2
			} else {
				// Normal state - shadow on right edge
				buf.PutAttribute(s, cShadow, 1)
				if !ShowMarkers {
					// Draw shadow characters on right edge using Unicode
					if y == 0 {
						buf.PutChar(s, Shadows[0]) // ▄ lower half block
					} else {
						buf.PutChar(s, Shadows[1]) // █ full block
					}
					ch = Shadows[2] // ▀ upper half block for bottom shadow
				} else {
					ch = ' '
				}
				i = 1
			}
		}
		
		// Draw title on middle line
		if y == T && b.Title != "" {
			b.drawTitle(buf, s, i, cButton, down)
			
			// In monochrome mode, add special markers
			if ShowMarkers && !down {
				var scOff int
				if b.GetState(SfSelected) {
					scOff = 0  // [ ] for selected
				} else if b.AmDefault {
					scOff = 2  // < > for default
				} else {
					scOff = 4  // spaces for normal
				}
				buf.PutChar(1, SpecialChars[scOff])
				buf.PutChar(s-1, SpecialChars[scOff+1])
			}
		}
		
		b.WriteBuf(0, y, size.X, 1, buf)
	}
	
	// Draw bottom shadow line
	if b.UseScreenSampling {
		// Screen-sampling approach: sample background for each shadow cell
		shadowBuf := NewTDrawBuffer(size.X)
		
		// First 2 positions are spaces - sample from the background behind them
		for x := 0; x < 2 && x < size.X; x++ {
			// Sample from the line above to get the underlying background
			sampledChar, sampledAttr := b.ReadScreenCell(x, size.Y-2)
			
			// EXPERIMENTAL: Screen sampling - has drawing order issues
			// The background may not be ready when we try to sample it
			_ = sampledChar // Avoid unused variable
			
			shadowColor := NewColorAttr(
				cShadow.Foreground,     // Use theme shadow foreground
				sampledAttr.Background, // Use sampled background
				cShadow.Style,
			)
			shadowBuf.MoveChar(x, ' ', shadowColor, 1)
		}
		
		// Rest is the shadow character with sampled backgrounds
		for x := 2; x < s+1 && x < size.X; x++ {
			// Sample from the line above to get the underlying background
			_, sampledAttr := b.ReadScreenCell(x, size.Y-2)
			shadowColor := NewColorAttr(
				cShadow.Foreground,     // Use theme shadow foreground
				sampledAttr.Background, // Use sampled background
				cShadow.Style,
			)
			shadowBuf.MoveChar(x, ch, shadowColor, 1)
		}
		
		b.WriteBuf(0, size.Y-1, size.X, 1, shadowBuf)
		
		// Now go back and fix the right-edge shadows on each line
		if !down {
			for y := 0; y <= size.Y-2; y++ {
				// Sample from the position to the left of where the shadow will be
				_, sampledAttr := b.ReadScreenCell(s-1, y)
				shadowColor := NewColorAttr(
					cShadow.Foreground,     // Use theme shadow foreground
					sampledAttr.Background, // Use sampled background
					cShadow.Style,
				)
				
				// Get the current shadow character for this line
				var shadowChar rune
				if !ShowMarkers {
					if y == 0 {
						shadowChar = Shadows[0] // ▄ lower half block
					} else {
						shadowChar = Shadows[1] // █ full block
					}
				} else {
					shadowChar = ' '
				}
				
				// Write the shadow character with sampled background
				singleBuf := NewTDrawBuffer(1)
				singleBuf.MoveChar(0, shadowChar, shadowColor, 1)
				b.WriteBuf(s, y, 1, 1, singleBuf)
			}
		} else {
			// For pressed state, fix left edge shadows
			for y := 0; y <= size.Y-2; y++ {
				// Sample and fix position 0 (left edge) - sample from behind the button
				if y > 0 {
					_, sampledAttr := b.ReadScreenCell(0, y-1)
					shadowColor := NewColorAttr(
						cShadow.Foreground,
						sampledAttr.Background,
						cShadow.Style,
					)
					singleBuf := NewTDrawBuffer(1)
					singleBuf.MoveChar(0, ' ', shadowColor, 1)
					b.WriteBuf(0, y, 1, 1, singleBuf)
				}
				
				// Sample and fix position 1 if size allows
				if size.X > 1 && y > 0 {
					_, sampledAttr := b.ReadScreenCell(1, y-1)
					shadowColor := NewColorAttr(
						cShadow.Foreground,
						sampledAttr.Background,
						cShadow.Style,
					)
					singleBuf := NewTDrawBuffer(1)
					singleBuf.MoveChar(0, ' ', shadowColor, 1)
					b.WriteBuf(1, y, 1, 1, singleBuf)
				}
			}
		}
	} else {
		// Parent query method: use pre-calculated shadow color
		shadowBuf := NewTDrawBuffer(size.X)
		shadowBuf.MoveChar(0, ' ', cShadow, 2) // First 2 positions are spaces
		shadowBuf.MoveChar(2, ch, cShadow, s-1) // Rest is the shadow character
		b.WriteBuf(0, size.Y-1, size.X, 1, shadowBuf)
	}
}

// SetShadowDrawingMethod configures how shadows are drawn
// If screenSampling is true, shadows will sample the screen background dynamically
// If false, shadows will use the parent container's background color
func (b *TButton) SetShadowDrawingMethod(screenSampling bool) {
	b.UseScreenSampling = screenSampling
	// Redraw if the button is visible
	if b.GetState(SfVisible) {
		DrawView(b)
	}
}

// GetShadowDrawingMethod returns the current shadow drawing method
func (b *TButton) GetShadowDrawingMethod() bool {
	return b.UseScreenSampling
}

// drawTitle draws the button title in the buffer
func (b *TButton) drawTitle(buf *TDrawBuffer, s, i int, cButton TColorAttr, down bool) {
	if b.Title == "" {
		return
	}
	
	titleLen := len([]rune(b.Title))
	
	// Calculate position
	x := (s - titleLen) / 2
	if x < i {
		x = i
	}
	
	// Adjust for button press
	if down {
		x++
	}
	
	// Write the title with hotkey support (~ marks the hotkey)
	// Use theme colors for button hotkey
	cHotkey := GetThemeColor(ThemeButtonHotkey)
	buf.MoveCStr(x, b.Title, cButton, cHotkey)
}


// Select implements TView interface
func (b *TButton) Select(mode SelectMode) {
	b.selectBasic(b, mode)
}

// Focus implements TView interface
func (b *TButton) Focus() bool {
	return b.focusHelper(b)
}

// Locate implements TView interface
func (b *TButton) Locate(bounds TRect) {
	b.locateHelper(b, bounds)
}

// DragView implements TView interface
func (b *TButton) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	b.dragViewHelper(b, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (b *TButton) Show() {
	b.showHelper(b)
}

// Hide implements TView interface
func (b *TButton) Hide() {
	b.hideHelper(b)
}

// BlockCursor implements TView interface
func (b *TButton) BlockCursor() {
	b.blockCursorHelper(b)
}

// NormalCursor implements TView interface
func (b *TButton) NormalCursor() {
	b.normalCursorHelper(b)
}

// ShutDown implements TView interface
func (b *TButton) ShutDown() {
	// Clean up animation timer
	if b.animationTimer != -1 {
		if prog := GetProgram(b); prog != nil {
			prog.KillTimer(b.animationTimer)
		}
		b.animationTimer = -1
	}

	// Call base shutdown
	b.shutDownHelper(b)
}

// HandleEvent handles button events

func (b *TButton) HandleEvent(event *TEvent) bool {
	// Get active rectangle for mouse handling
	rect := b.getActiveRect()
	
	// Debug: log all meaningful events
	if event.What != EvNothing {
		LogDebug("TButton '%s': HandleEvent %v", b.Title, event.What)
	}
	
	switch event.What {
	case EvMouseDown:
		// Check if mouse is in button area
		mouse := b.MakeLocal(event.Mouse.Where)
		if !b.GetState(SfDisabled) && rect.Contains(mouse) {
			// Handle focus grabbing like C++ version
			if (b.Flags & BfGrabFocus) != 0 {
				// If button has BfGrabFocus flag, it should grab focus when clicked
				// This matches C++ TView::handleEvent behavior for selectable views
				if !b.GetState(SfSelected) && (b.options & OfSelectable) != 0 {
					b.Focus()
				}
			}

			// Use capture handler for mouse tracking (Go idiomatic approach)
			// Increment rect to match C++ clickRect.b.x++ logic
			clickRect := rect
			clickRect.B.X++

			// Create and push capture handler
			handler := NewTButtonCaptureHandler(b)
			handler.clickRect = clickRect
			handler.isPressed = true // Start with button pressed
			b.DrawState(true) // Show button as pressed

			// Push to capture stack
			if prog := GetProgram(b); prog != nil && prog.captureStack != nil {
				prog.captureStack.Push(handler)
			}

			ClearEvent(event)
			return true
		}
		
	case EvMouseMove:
		// Mouse move during button tracking is handled by TButtonCaptureHandler
		// This case is for mouse moves when not tracking

	case EvMouseUp:
		// Mouse up during button tracking is handled by TButtonCaptureHandler
		// This case is for mouse up events when not tracking
		// Clear any stale tracking state
		if b.isTracking {
			b.isTracking = false
			b.DrawState(false) // Show normal state
		}
		
	case EvKeyDown:
		// Check for hotkey
		c := HotKey(b.Title)
		if !b.GetState(SfDisabled) {
			shouldActivate := false
			
			// Check for Enter key when focused
			if b.GetState(SfFocused) && event.KeyDown.KeyCode == KbEnter {
				shouldActivate = true
			}
			// Check for space bar when focused
			if b.GetState(SfFocused) && event.KeyDown.CharCode == ' ' {
				shouldActivate = true
			}
			// Check for Alt+hotkey combination (like C++ version)
			if c != 0 && event.KeyDown.KeyCode == GetAltCode(c) {
				shouldActivate = true
			}
			// Also check for direct hotkey press in post-process phase
			// (when the button's owner is in post-process phase)
			if b.owner != nil && c != 0 && event.KeyDown.CharCode < 256 &&
			   uint16(UpCase(byte(event.KeyDown.CharCode))) == c {
				// TODO: Check if owner is in post-process phase
				// For now, allow direct character match
				shouldActivate = true
			}
			
			if shouldActivate {
				// Show pressed state animation with visual feedback
				b.DrawState(true)
				// Screen will be flushed automatically in event loop
				
				// Brief delay to show the pressed state (simulates animation timer)
				// This matches the C++ AnimationDurationMs constant
				time.Sleep(time.Duration(AnimationDurationMs) * time.Millisecond)
				
				// Return to normal state and execute command
				b.DrawState(false)
				// Screen will be flushed automatically in event loop
				b.Press()
				ClearEvent(event)
				return true
			}
		}
		// Let other keys pass through to base handler for focus management, etc.
		
	case EvBroadcast:
		switch event.Message.Command {
		case CmDefault:
			// Handle default button (Enter key on dialog/window)
			if b.AmDefault && !b.GetState(SfDisabled) {
				// Show pressed state animation with visual feedback
				b.DrawState(true)
				// Screen will be flushed automatically in event loop
				
				// Brief delay to show the pressed state
				time.Sleep(time.Duration(AnimationDurationMs) * time.Millisecond)
				
				// Return to normal state and execute command
				b.DrawState(false)
				// Screen will be flushed automatically in event loop
				b.Press()
				ClearEvent(event)
				return true
			}
			
		case CmGrabDefault, CmReleaseDefault:
			// Handle default button changes
			if b.Flags&BfDefault != 0 {
				b.AmDefault = event.Message.Command == CmGrabDefault
				DrawView(b)
			}
			
		case CmTimerExpired:
			// TODO: Handle animation timer expiration when timer system is complete
			// if b.animationTimer != -1 && event.Message.InfoPtr != nil {
			//     b.animationTimer = -1
			//     b.DrawState(false)
			//     b.Press()
			//     ClearEvent(event)
			//     return true
			// }
		}
	}
	
	// Event not handled
	return false
}

// Press handles button press action
func (b *TButton) Press() {
	// Send the button's command
	message := MessageEvent{
		Command: b.Command,
		InfoPtr: b,
	}
	
	// Broadcast or put event based on flags
	if b.Flags&BfBroadcast != 0 {
		message.Command = CmRecordHistory
		// Would broadcast the event in full implementation
		if b.owner != nil {
			ev := TEvent{
				What:    EvBroadcast,
				Message: message,
			}
			b.owner.HandleEvent(&ev)
		}
		
		message.Command = b.Command
		ev := TEvent{
			What:    EvBroadcast,
			Message: message,
		}
		// Broadcast to all
		if prog := GetProgram(b); prog != nil {
			prog.HandleEvent(&ev)
		}
	} else {
		ev := TEvent{
			What:    EvCommand,
			Message: message,
		}
		b.PutEvent(&ev)
	}
}

// SetState handles state changes
func (b *TButton) SetState(state StateFlags, enable bool) {
	b.setStateHelper(b, state, enable)
	
	if state == SfSelected || state == SfActive || state == SfFocused {
		DrawView(b)
	}
	
	// Handle default button state
	if state == SfFocused && enable {
		b.MakeDefault(enable)
	}
}

// MakeDefault sets or clears default button status
func (b *TButton) MakeDefault(enable bool) {
	if b.Flags&BfDefault == 0 {
		return
	}
	
	var command uint16
	if enable {
		command = CmGrabDefault
	} else {
		command = CmReleaseDefault
	}
	
	// Notify about default button change
	message := MessageEvent{
		Command: command,
	}
	ev := TEvent{
		What:    EvBroadcast,
		Message: message,
	}
	
	if b.owner != nil {
		b.owner.HandleEvent(&ev)
	}
}

// getActiveRect returns the active area of the button
func (b *TButton) getActiveRect() TRect {
	size := b.bounds.Size()
	rect := NewTRect(0, 0, size.X, size.Y)
	
	// Don't adjust for shadow - the entire button area should be clickable
	// Shadow is just visual, not part of the active area calculation
	
	return rect
}

// Valid checks if the button can respond to a command
func (b *TButton) Valid(command uint16) bool {
	if command == CmReleasedFocus {
		return true
	}
	return b.TViewCore.Valid(command)
}


// TButtonCaptureHandler handles mouse tracking for button press/release
// This replaces the C++ blocking mouse tracking pattern with Go's event-driven approach
type TButtonCaptureHandler struct {
	*TBaseCaptureHandler
	button       *TButton
	isPressed    bool    // Whether button is currently shown as pressed
	clickRect    TRect   // Area where mouse up will trigger button
}

// NewTButtonCaptureHandler creates a capture handler for button mouse tracking
func NewTButtonCaptureHandler(button *TButton) *TButtonCaptureHandler {
	return &TButtonCaptureHandler{
		TBaseCaptureHandler: NewTBaseCaptureHandler(button),
		button:              button,
		isPressed:           false,
	}
}

// HandleEvent processes mouse events during button tracking
func (h *TButtonCaptureHandler) HandleEvent(event *TEvent) bool {
	switch event.What {
	case EvMouseMove:
		// Check if mouse is still over button
		mouse := h.button.MakeLocal(event.Mouse.Where)
		insideButton := h.clickRect.Contains(mouse)

		// Update pressed state if it changed
		if h.isPressed != insideButton {
			h.isPressed = insideButton
			h.button.DrawState(h.isPressed)
		}
		return true

	case EvMouseUp:
		// End tracking
		if h.isPressed {
			// Mouse was released over button, execute command
			h.button.Press()
			h.button.DrawState(false) // Return to normal state
		}

		// Remove from capture stack
		if prog := GetProgram(h.button); prog != nil && prog.captureStack != nil {
			prog.captureStack.Pop()
		}
		return true

	case EvKeyDown:
		// ESC cancels button press
		if event.KeyDown.KeyCode == KbEsc {
			h.button.DrawState(false) // Return to normal state
			// Remove from capture stack
			if prog := GetProgram(h.button); prog != nil && prog.captureStack != nil {
				prog.captureStack.Pop()
			}
			return true
		}
	}

	return false
}