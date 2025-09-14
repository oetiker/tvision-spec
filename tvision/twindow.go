package tvision

// Window flags

// Window numbers

// ScrollBar constants

// Minimum window size
var MinWinSize = TPoint{X: 16, Y: 6}

// Window palette entries

// TWindow represents a framed window with title
type TWindow struct {
	TGroupCore  // Value embedding, no pointer
	Flags      uint8
	ZoomRect   TRect
	Number     int
	Palette    int
	Frame      *TFrame
	Title      string
}

func NewTWindow(bounds TRect, title string, number int) *TWindow {
	w := &TWindow{
		TGroupCore: NewTGroupCore(bounds),
		Flags:      WfMove | WfGrow | WfClose | WfZoom,
		Number:     number,
		Title:      title,
		Palette:    WpBlueWindow,
	}
	
	w.state |= SfShadow | SfVisible
	w.options |= OfSelectable | OfTopSelect
	w.growMode = GfGrowAll | GfGrowRel
	
	// No Self pointer needed!
	
	// Create and insert frame
	w.Frame = NewTFrame(w.GetExtent())
	InsertView(w, w.Frame)
	// Owner is already correctly set by InsertView - don't override it!
	
	return w
}

func (w *TWindow) GetTitle() string {
	return w.Title
}

func (w *TWindow) SetTitle(title string) {
	w.Title = title
	// DrawView will check for nil and if connected to program before drawing
	DrawView(w.Frame) // Redraw frame to show new title
}

func (w *TWindow) Close() {
	if w.Valid(CmClose) {
		event := NewCommandEvent(CmClose)
		w.PutEvent(&event)
	}
}

func (w *TWindow) Zoom() {
	LogDebug("TWindow.Zoom: Called, WfZoom flag=%v", (w.Flags & WfZoom) != 0)
	if (w.Flags & WfZoom) != 0 {
		// Get size limits
		minSize, maxSize := w.SizeLimits()
		
		// Check if we need to restore or maximize
		// We're zoomed if our size equals maxSize (matching C++ logic)
		currentSize := TPoint{X: w.bounds.B.X - w.bounds.A.X, Y: w.bounds.B.Y - w.bounds.A.Y}
		isZoomed := currentSize.Equals(maxSize)
		
		LogDebug("TWindow.Zoom: Current size=%v, max size=%v, isZoomed=%v, saved ZoomRect=%v",
			currentSize, maxSize, isZoomed, w.ZoomRect)
		
		if isZoomed && !w.ZoomRect.IsEmpty() {
			// Currently zoomed and we have saved bounds - restore them
			LogDebug("TWindow.Zoom: Restoring to saved bounds %v", w.ZoomRect)
			w.Locate(w.ZoomRect)
		} else {
			// Not zoomed or no saved bounds - maximize
			// Save current bounds before zooming
			w.ZoomRect = w.bounds
			
			// Create maximized bounds (0,0 to maxSize)
			zoomBounds := TRect{
				A: TPoint{X: 0, Y: 0},
				B: TPoint{X: maxSize.X, Y: maxSize.Y},
			}
			
			LogDebug("TWindow.Zoom: Saving current bounds %v and zooming to %v", w.bounds, zoomBounds)
			w.Locate(zoomBounds)
		}
		
		// Force a full desktop redraw after zoom/unzoom to clear any artifacts
		if w.owner != nil {
			if ownerView, ok := w.owner.(TView); ok {
				DrawView(ownerView)
				// Screen will be flushed automatically in event loop
			}
		}
		
		// Ensure minimum size is respected
		if w.size.X < minSize.X || w.size.Y < minSize.Y {
			newBounds := w.bounds
			if w.size.X < minSize.X {
				newBounds.B.X = newBounds.A.X + minSize.X
			}
			if w.size.Y < minSize.Y {
				newBounds.B.Y = newBounds.A.Y + minSize.Y
			}
			w.Locate(newBounds)
		}
	}
}

func (w *TWindow) HandleEvent(event *TEvent) bool {
	// Handle mouse activation BEFORE routing to children
	// This is needed because TGroupCore.HandleEvent doesn't call TViewCore.HandleEvent
	if event.What == EvMouseDown {
		// Check if click is within this window's bounds
		local := w.MakeLocal(event.Mouse.Where)
		LogDebug("TWindow.HandleEvent: Window %d received mouse down at global(%d,%d), local(%d,%d)",
			w.Number, event.Mouse.Where.X, event.Mouse.Where.Y, local.X, local.Y)
		
		if w.GetExtent().Contains(local) {
			LogDebug("TWindow.HandleEvent: Click is within window bounds")
			// If not selected and is selectable, activate this window
			if !w.GetState(SfSelected) && (w.options&OfSelectable) != 0 {
				LogDebug("TWindow.HandleEvent: Window not selected, calling Focus()")
				// Focus this window (which will bring it to front via Select)
				if w.Focus() {
					LogDebug("TWindow.HandleEvent: Focus() returned true, consuming event")
					// We successfully focused, consume the event unless OfFirstClick is set
					if (w.options&OfFirstClick) == 0 {
						ClearEvent(event)
						return true
					}
				} else {
					LogDebug("TWindow.HandleEvent: Focus() returned false")
				}
			} else {
				LogDebug("TWindow.HandleEvent: Window already selected or not selectable (selected=%v, selectable=%v)",
					w.GetState(SfSelected), (w.options&OfSelectable) != 0)
			}
		} else {
			LogDebug("TWindow.HandleEvent: Click is outside window bounds")
		}
	}
	
	// THEN: Let TGroupCore handle the event (route to children)
	// This matches the C++ pattern where TWindow::handleEvent calls TGroup::handleEvent
	if w.TGroupCore.HandleEvent(event) {
		return true
	}
	
	// FINALLY: Handle our own keyboard events
	// Handle keyboard events
	if event.What == EvKeyDown {
		switch event.KeyDown.KeyCode {
		case KbTab:
			// Forward navigation to next control
			w.SelectNext()
			event.Clear()
			return true
		case KbShiftTab:
			// Backward navigation to previous control
			w.SelectPrev()
			event.Clear()
			return true
		}
	}
	
	// Handle commands
	if event.What == EvCommand {
		switch event.Message.Command {
		case CmResize:
			// Handle keyboard-based resize/move (Ctrl+F5)
			LogDebug("TWindow.HandleEvent: Received CmResize command, flags=0x%04X", w.Flags)
			if (w.Flags & (WfMove | WfGrow)) != 0 {
				event.Clear()
				
				// Get limits from owner
				limits := w.owner.GetExtent()
				
				// Get size constraints
				min, max := w.SizeLimits()
				
				// Start keyboard drag (matches C++ structure)
				dragEvent := &TEvent{
					What: EvKeyDown,
					KeyDown: KeyDownEvent{
						KeyCode: 0, // Will be handled by keyboard drag loop
					},
				}
				
				// Call DragView (inherited from TViewCore via TGroupCore)
				w.DragView(dragEvent, w.dragMode | (w.Flags & (WfMove | WfGrow)), 
				          limits, min, max)
				return true
			}
		case CmClose:
			if (w.Flags & WfClose) != 0 {
				event.Clear()
				if w.Valid(CmClose) {
					w.Hide()
					// Remove from owner and redraw
					if w.owner != nil {
						// Save owner before Remove (which sets owner to nil)
						owner := w.owner
						owner.Remove(w)
						// Force desktop redraw to clear the window area
						if ownerView, ok := owner.(TView); ok {
							DrawView(ownerView)
							// Screen will be flushed automatically in event loop
						}
					}
				}
				return true
			}
		case CmZoom:
			LogDebug("TWindow.HandleEvent: Received CmZoom command, WfZoom flag=%v", (w.Flags & WfZoom) != 0)
			if (w.Flags & WfZoom) != 0 {
				event.Clear()
				w.Zoom()
			}
		}
	}
	
	return false
}

func (w *TWindow) Valid(command uint16) bool {
	if command == CmClose {
		return true
	}
	return w.TGroupCore.Valid(command)
}

func (w *TWindow) SizeLimits() (min, max TPoint) {
	// Get base limits from TGroupCore (uses owner's size)
	min, max = w.TGroupCore.SizeLimits()
	
	// Override minimum with window minimum
	min = MinWinSize
	
	return min, max
}

// SetState handles window state changes, including SfActive propagation
func (w *TWindow) SetState(aState uint16, enable bool) {
	// Call base group SetState first
	w.TGroupCore.SetState(aState, enable)
	
	// Handle window-specific state logic
	if (aState & SfSelected) != 0 {
		// When window becomes selected, also set SfActive
		// Avoid recursion by only setting if not already in correct state
		if enable != w.GetState(SfActive) {
			w.TGroupCore.SetState(SfActive, enable)
		}
		// Update frame's active state to match window
		if w.Frame != nil {
			w.Frame.SetState(SfActive, enable)
		}
		// When window becomes selected, move it to front
		if enable && w.owner != nil {
			w.owner.MoveToFront(w)
		}
	}
}


func (w *TWindow) Draw() {
	// Draw shadow if enabled
	if w.GetState(SfShadow) && w.GetState(SfVisible) {
		w.DrawShadow()
	}
	
	// Draw child views (including frame)
	w.TGroupCore.Draw()
}

func (w *TWindow) DrawShadow() {
	// In a real implementation, would draw shadow using platform
	// For now, this is a placeholder
}

// StandardScrollBar creates and inserts a standard scroll bar
func (w *TWindow) StandardScrollBar(options uint16) *TScrollBar {
	r := w.GetExtent()
	
	if options&SbVertical != 0 {
		// Vertical scrollbar: right edge, below title, above bottom
		r = NewTRect(r.B.X-1, r.A.Y+1, r.B.X, r.B.Y-1)
	} else {
		// Horizontal scrollbar: bottom edge, skip corners
		r = NewTRect(r.A.X+2, r.B.Y-1, r.B.X-2, r.B.Y)
	}
	
	sb := NewTScrollBar(r)
	InsertView(w, sb)
	
	// If keyboard handling requested, add post-process option
	if options&SbHandleKeyboard != 0 {
		sb.options |= OfPostProcess
	}
	
	return sb
}