package tvision

// TScroller is the base class for scrollable views
type TScroller struct {
	TViewCore  // Value embedding, no pointer
	HScrollBar *TScrollBar // Horizontal scroll bar
	VScrollBar *TScrollBar // Vertical scroll bar
	Delta      TPoint      // Current scroll position
	Limit      TPoint      // Scroll limits
	DrawLock   uint8       // Lock counter for drawing
	DrawFlag   bool        // Flag to indicate drawing needed
}

// NewTScroller creates a new scroller
func NewTScroller(bounds TRect, aHScrollBar, aVScrollBar *TScrollBar) *TScroller {
	s := &TScroller{
		TViewCore:  NewTViewCore(bounds),
		HScrollBar: aHScrollBar,
		VScrollBar: aVScrollBar,
		Delta:      TPoint{X: 0, Y: 0},
		Limit:      TPoint{X: 0, Y: 0},
		DrawLock:   0,
		DrawFlag:   false,
	}
	
	// Set options for scrolling
	s.options |= OfSelectable
	s.eventMask = EvKeyDown | EvBroadcast
	
	// Connect scroll bars to this scroller
	size := s.bounds.Size()
	if s.HScrollBar != nil {
		s.HScrollBar.SetParams(s.Delta.X, 0, s.Limit.X-size.X, size.X-1, 1)
	}
	if s.VScrollBar != nil {
		s.VScrollBar.SetParams(s.Delta.Y, 0, s.Limit.Y-size.Y, size.Y-1, 1)
	}
	
	// No Self pointer needed!
	
	return s
}

// shutDownHelper implements TView interface
func (s *TScroller) shutDownViewHelper(actual TView) {
	s.HScrollBar = nil
	s.VScrollBar = nil
	s.TViewCore.shutDownHelper(actual)
}

// ScrollTo scrolls to the specified position
func (s *TScroller) ScrollTo(x, y int) {
	// Constrain scroll position to limits
	size := s.bounds.Size()
	if x < 0 {
		x = 0
	} else if x > s.Limit.X-size.X {
		x = s.Limit.X - size.X
		if x < 0 {
			x = 0
		}
	}
	
	if y < 0 {
		y = 0
	} else if y > s.Limit.Y-size.Y {
		y = s.Limit.Y - size.Y
		if y < 0 {
			y = 0
		}
	}
	
	// Check if position changed
	if x != s.Delta.X || y != s.Delta.Y {
		s.Delta.X = x
		s.Delta.Y = y

		// Increment lock to prevent recursive updates
		s.DrawLock++

		// Update scroll bar positions
		if s.HScrollBar != nil {
			s.HScrollBar.SetValue(x)
		}
		if s.VScrollBar != nil {
			s.VScrollBar.SetValue(y)
		}

		// Decrement lock and check if drawing needed
		s.DrawLock--

		// Handle drawing based on lock state
		if s.DrawLock != 0 {
			s.DrawFlag = true
		} else {
			s.DrawView()
		}
	}
}

// SetLimit sets the scroll limits
func (s *TScroller) SetLimit(x, y int) {
	s.Limit.X = x
	s.Limit.Y = y
	
	// Ensure delta is within limits
	deltaX := s.Delta.X
	deltaY := s.Delta.Y
	
	size := s.bounds.Size()
	if deltaX > x-size.X {
		deltaX = x - size.X
		if deltaX < 0 {
			deltaX = 0
		}
	}
	
	if deltaY > y-size.Y {
		deltaY = y - size.Y
		if deltaY < 0 {
			deltaY = 0
		}
	}
	
	// Update scroll bars
	if s.HScrollBar != nil {
		s.HScrollBar.SetParams(deltaX, 0, x-size.X, size.X-1, 1)
	}
	if s.VScrollBar != nil {
		s.VScrollBar.SetParams(deltaY, 0, y-size.Y, size.Y-1, 1)
	}
	
	// Scroll to adjusted position if needed
	s.ScrollTo(deltaX, deltaY)
}

// handleEventViewHelper processes scroller events
func (s *TScroller) handleEventViewHelper(actual TView, event *TEvent) bool {
	// Base handler not needed for view core
	
	switch event.What {
	case EvBroadcast:
		// Handle scroll bar changes (matching C++ pattern)
		if event.Message.Command == CmScrollBarChanged {
			if event.Message.InfoPtr == s.HScrollBar || event.Message.InfoPtr == s.VScrollBar {
				// Use ScrollDraw helper to pull values from scrollbars
				ScrollDraw(s)
				ClearEvent(event)
				return true
			}
		}
		
	case EvKeyDown:
		// Handle keyboard scrolling
		deltaX := s.Delta.X
		deltaY := s.Delta.Y
		
		size := s.bounds.Size()
		switch event.KeyDown.KeyCode {
		case KbLeft:
			if deltaX > 0 {
				deltaX--
			}
		case KbRight:
			if deltaX < s.Limit.X-size.X {
				deltaX++
			}
		case KbUp:
			if deltaY > 0 {
				deltaY--
			}
		case KbDown:
			if deltaY < s.Limit.Y-size.Y {
				deltaY++
			}
		case KbPgUp:
			deltaY -= size.Y - 1
			if deltaY < 0 {
				deltaY = 0
			}
		case KbPgDn:
			deltaY += size.Y - 1
			if deltaY > s.Limit.Y-size.Y {
				deltaY = s.Limit.Y - size.Y
				if deltaY < 0 {
					deltaY = 0
				}
			}
		case KbHome:
			deltaX = 0
			deltaY = 0
		case KbEnd:
			deltaX = s.Limit.X - size.X
			deltaY = s.Limit.Y - size.Y
			if deltaX < 0 {
				deltaX = 0
			}
			if deltaY < 0 {
				deltaY = 0
			}
		default:
			return false // Don't clear event if not handled
		}
		
		s.ScrollTo(deltaX, deltaY)
		ClearEvent(event)
		return true
	}
	
	return false
}

// ScrollDraw synchronizes with scrollbars and updates the display
// This is the Go idiomatic equivalent of C++ scrollDraw that pulls values from scrollbars
func ScrollDraw(s *TScroller) {
	// Pull values from scrollbars (matching C++ behavior)
	newDelta := TPoint{X: 0, Y: 0}

	if s.HScrollBar != nil {
		newDelta.X = s.HScrollBar.Value
	}
	if s.VScrollBar != nil {
		newDelta.Y = s.VScrollBar.Value
	}

	// Check if position changed
	if newDelta.X != s.Delta.X || newDelta.Y != s.Delta.Y {
		// Update cursor position (adjust by delta change)
		s.cursor.X += s.Delta.X - newDelta.X
		s.cursor.Y += s.Delta.Y - newDelta.Y

		// Update delta
		s.Delta = newDelta

		// Handle drawing based on lock state
		if s.DrawLock != 0 {
			s.DrawFlag = true
		} else {
			s.DrawView()
		}
	}
}

// CheckDraw checks if drawing is needed and performs it if the lock is released
// This is the Go idiomatic equivalent of C++ checkDraw
func CheckDraw(s *TScroller) {
	if s.DrawLock == 0 && s.DrawFlag {
		s.DrawFlag = false
		s.DrawView()
	}
}

// ScrollDraw draws the scrollable content (override in derived classes)
func (s *TScroller) ScrollDraw() {
	// Base implementation does nothing
	// Derived classes should override to draw their content
}

// drawHelper renders the scroller
func (s *TScroller) drawHelper(actual TView) {
	s.ScrollDraw()
}

// ChangeBounds handles bounds changes
func (s *TScroller) changeBoundsHelper(bounds TRect) {
	s.SetBounds(bounds)
	s.DrawLock++
	
	// Update scroll bars for new size
	if s.HScrollBar != nil {
		s.HScrollBar.SetParams(s.Delta.X, 0, s.Limit.X-s.size.X, s.size.X-1, 1)
	}
	if s.VScrollBar != nil {
		s.VScrollBar.SetParams(s.Delta.Y, 0, s.Limit.Y-s.size.Y, s.size.Y-1, 1)
	}
	
	s.DrawLock--
	s.CheckDraw()
}

// CheckDraw checks if drawing is needed
func (s *TScroller) CheckDraw() {
	if s.DrawLock == 0 && s.DrawFlag {
		s.DrawFlag = false
		s.DrawView()
	}
}

// setStateHelper handles state changes
// setStateHelper implements TView interface
func (s *TScroller) setStateViewHelper(actual TView, flags StateFlags, enable bool) {
	s.TViewCore.setStateViewHelper(actual, flags, enable)

	if flags == SfActive || flags == SfSelected {
		if s.HScrollBar != nil {
			if enable {
				s.ShowScrollBar(s.HScrollBar)
			} else {
				s.HideScrollBar(s.HScrollBar)
			}
		}
		if s.VScrollBar != nil {
			if enable {
				s.ShowScrollBar(s.VScrollBar)
			} else {
				s.HideScrollBar(s.VScrollBar)
			}
		}
	}
}

// ShowScrollBar shows a scroll bar
func (s *TScroller) ShowScrollBar(sb *TScrollBar) {
	if sb != nil && !sb.GetState(SfVisible) {
		sb.SetState(SfVisible, true)
	}
}

// HideScrollBar hides a scroll bar
func (s *TScroller) HideScrollBar(sb *TScrollBar) {
	if sb != nil && sb.GetState(SfVisible) {
		sb.SetState(SfVisible, false)
	}
}

