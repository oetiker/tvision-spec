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
	LogDebug("NewTWindow: Creating window with bounds=%v, title=%s", bounds, title)
	groupCore := NewTGroupCore(bounds)
	LogDebug("NewTWindow: NewTGroupCore returned size=%v", groupCore.size)
	w := &TWindow{
		TGroupCore: groupCore,
		Flags:      WfMove | WfGrow | WfClose | WfZoom,
		Number:     number,
		Title:      title,
		Palette:    WpBlueWindow,
	}
	LogDebug("NewTWindow: After struct creation, w.size=%v", w.size)
	
	w.state |= SfShadow | SfVisible
	w.options |= OfSelectable | OfTopSelect
	w.growMode = GfGrowAll | GfGrowRel
	
	// No Self pointer needed!
	
	// Create and insert frame
	w.Frame = NewTFrame(w.GetExtent())
	w.Insert(w.Frame)
	// Owner is already correctly set by InsertView - don't override it!
	
	return w
}

func (w *TWindow) GetTitle() string {
	return w.Title
}

func (w *TWindow) SetTitle(title string) {
	w.Title = title
	// DrawView will check for nil and if connected to program before drawing
	w.Frame.DrawView() // Redraw frame to show new title
}

// SizeLimits overrides the base implementation to enforce minimum window size
func (w *TWindow) sizeLimitsHelper() (TPoint, TPoint) {
	min, max := w.TGroupCore.sizeLimitsHelper()
	// Enforce minimum window size like C++ TWindow
	min = MinWinSize
	LogDebug("TWindow.SizeLimits: Returning min=%dx%d, max=%dx%d", min.X, min.Y, max.X, max.Y)
	return min, max
}

// calcBoundsHelper overrides to apply minimum window size constraints
func (w *TWindow) calcBoundsHelper(actual TView, bounds *TRect, delta TPoint) {
	LogDebug("TWindow.calcBoundsHelper: Called with bounds %v, delta %v", *bounds, delta)
	// First apply the standard grow mode logic
	newBounds := w.GetBounds()

	// Get the old owner size (before resize)
	oldOwnerSize := TPoint{X: 0, Y: 0}
	owner := w.GetOwner()
	if owner != nil {
		ownerBounds := owner.GetBounds()
		ownerSize := ownerBounds.Size()
		oldOwnerSize.X = ownerSize.X - delta.X
		oldOwnerSize.Y = ownerSize.Y - delta.Y
	}

	// Apply grow mode logic based on flags
	if w.growMode&GfGrowLoX != 0 {
		newBounds.A.X = w.grow(newBounds.A.X, oldOwnerSize.X, delta.X)
	}
	if w.growMode&GfGrowHiX != 0 {
		newBounds.B.X = w.grow(newBounds.B.X, oldOwnerSize.X, delta.X)
	}
	if w.growMode&GfGrowLoY != 0 {
		newBounds.A.Y = w.grow(newBounds.A.Y, oldOwnerSize.Y, delta.Y)
	}
	if w.growMode&GfGrowHiY != 0 {
		newBounds.B.Y = w.grow(newBounds.B.Y, oldOwnerSize.Y, delta.Y)
	}

	// Apply TWindow's size limits using polymorphic call
	minLim, maxLim := actual.SizeLimits()
	w.fitToLimits(&newBounds.A.X, &newBounds.B.X, minLim.X, maxLim.X, &w.resizeBalance.X)
	w.fitToLimits(&newBounds.A.Y, &newBounds.B.Y, minLim.Y, maxLim.Y, &w.resizeBalance.Y)

	// If the window is at minimum size and would extend beyond the owner,
	// adjust its position to keep it within bounds
	if owner != nil {
		ownerBounds := owner.GetBounds()
		ownerSize := ownerBounds.Size()

		// Check if window extends beyond right edge
		if newBounds.B.X > ownerSize.X {
			shift := newBounds.B.X - ownerSize.X
			newBounds.A.X -= shift
			newBounds.B.X -= shift
			// But don't go past the left edge
			if newBounds.A.X < 0 {
				newBounds.A.X = 0
				newBounds.B.X = minLim.X // Use minimum width
			}
		}

		// Check if window extends beyond bottom edge
		if newBounds.B.Y > ownerSize.Y {
			shift := newBounds.B.Y - ownerSize.Y
			newBounds.A.Y -= shift
			newBounds.B.Y -= shift
			// But don't go past the top edge
			if newBounds.A.Y < 0 {
				newBounds.A.Y = 0
				newBounds.B.Y = minLim.Y // Use minimum height
			}
		}
	}

	LogDebug("TWindow.CalcBounds: Returning bounds %v (size %dx%d)", newBounds,
		newBounds.B.X-newBounds.A.X, newBounds.B.Y-newBounds.A.Y)
	*bounds = newBounds
}

// grow applies the grow logic from C++ TurboVision (need this since it's not exported from TViewCore)
func (w *TWindow) grow(pos int, oldSize int, delta int) int {
	if w.growMode&GfGrowRel != 0 {
		// Proportional scaling when GfGrowRel is set
		newSize := oldSize + delta
		if oldSize != 0 {
			// Scale proportionally, with rounding
			return (pos*newSize + (oldSize >> 1)) / oldSize
		}
	}
	// Absolute movement when GfGrowRel is not set
	return pos + delta
}

// fitToLimits adjusts bounds to fit within size limits (need this since it's not exported from TViewCore)
func (w *TWindow) fitToLimits(a, b *int, min, max int, balance *int) {
	*b = *a + balancedRange(*b-*a, min, max, balance)
}

// SetBounds sets the window bounds and updates the frame
func (w *TWindow) SetBounds(bounds TRect) {
	LogDebug("TWindow.SetBounds: Called with bounds (%d,%d)-(%d,%d)",
		bounds.A.X, bounds.A.Y, bounds.B.X, bounds.B.Y)

	// Call parent implementation first to update size
	w.TGroupCore.SetBounds(bounds)

	// Update frame to match new window size
	w.updateFrameBounds()
}


// locateHelper moves and resizes the window to the specified bounds
func (w *TWindow) locateHelper(actual TView, bounds TRect) {
	LogDebug("TWindow.locateHelper: ENTRY with bounds %v, current w.bounds=%v", bounds, w.bounds)

	// Call immediate parent (TGroupCore), which delegates to TViewCore
	w.TGroupCore.locateHelper(actual, bounds)

	// Update frame to match new window size
	LogDebug("TWindow.locateHelper: About to call updateFrameBounds(), w.bounds=%v", w.bounds)
	w.updateFrameBounds()
	LogDebug("TWindow.locateHelper: EXIT after updateFrameBounds()")
}

// updateFrameBounds updates the frame to match the window size
func (w *TWindow) updateFrameBounds() {
	// The frame should fill the entire window extent (0,0 to size.X,size.Y)
	if w.Frame != nil {
		// Frame bounds are relative to window, so always starts at (0,0)
		frameBounds := TRect{
			A: TPoint{X: 0, Y: 0},
			B: TPoint{X: w.size.X, Y: w.size.Y},
		}
		w.Frame.SetBounds(frameBounds)
		LogDebug("TWindow.updateFrameBounds: Updated frame bounds to (%d,%d)-(%d,%d) for window size (%d,%d)",
			frameBounds.A.X, frameBounds.A.Y, frameBounds.B.X, frameBounds.B.Y, w.size.X, w.size.Y)
	}
}

// dragViewHelper overrides to ensure the drag handler gets *TWindow, not *TViewCore
func (w *TWindow) dragViewHelper(actual TView, event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	LogDebug("TWindow.DragView: Starting drag with mode %d, passing *TWindow to handler", mode)

	// Set dragging state
	w.SetState(SfDragging, true)

	// Initialize drag state (this is on the embedded TViewCore)
	w.dragState = &DragState{
		mode:        mode,
		limits:      limits,
		minSize:     minSize,
		maxSize:     maxSize,
		startBounds: w.GetBounds(),
	}

	// Calculate offset for mouse drag
	if event.What == EvMouseDown || event.What == EvMouseMove {
		w.dragState.startPoint = event.Mouse.Where
		w.dragState.offset = TPoint{
			X: event.Mouse.Where.X - w.bounds.A.X,
			Y: event.Mouse.Where.Y - w.bounds.A.Y,
		}
	}

	// Push drag handler - passing w (*TWindow) not v (*TViewCore)!
	prog := GetProgram(w)
	if prog != nil {
		LogDebug("TWindow.DragView: Creating drag handler with *TWindow")
		dragHandler := NewTDragCaptureHandler(w, mode, event.Mouse.Where)
		dragHandler.SetLimits(limits)
		dragHandler.SetMinSize(minSize)
		dragHandler.SetMaxSize(maxSize)
		prog.PushCaptureHandler(dragHandler)
	}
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

		// Matches C++: if (size != maxSize) zoom else restore
		// C++ does NOT check if zoomRect is empty before restoring
		if isZoomed {
			// Currently zoomed - restore to saved bounds
			LogDebug("TWindow.Zoom: Restoring to saved bounds %v", w.ZoomRect)
			w.Locate(w.ZoomRect)
		} else {
			// Not zoomed - maximize (save current bounds first)
			w.ZoomRect = w.bounds
			
			// Create maximized bounds (0,0 to maxSize)
			zoomBounds := TRect{
				A: TPoint{X: 0, Y: 0},
				B: TPoint{X: maxSize.X, Y: maxSize.Y},
			}
			
			LogDebug("TWindow.Zoom: Saving current bounds %v and zooming to %v", w.bounds, zoomBounds)
			w.Locate(zoomBounds)
		}

		// Note: Locate() now automatically clears old window position via DrawUnderRect
		// (matches C++ TView::locate behavior)

		// Ensure minimum size is respected
		LogDebug("TWindow.Zoom: After Locate, w.size=%v, minSize=%v", w.size, minSize)
		if w.size.X < minSize.X || w.size.Y < minSize.Y {
			newBounds := w.bounds
			if w.size.X < minSize.X {
				newBounds.B.X = newBounds.A.X + minSize.X
			}
			if w.size.Y < minSize.Y {
				newBounds.B.Y = newBounds.A.Y + minSize.Y
			}
			LogDebug("TWindow.Zoom: Size below minimum, calling Locate(%v)", newBounds)
			w.Locate(newBounds)
		}
	}
}

func (w *TWindow) handleEventGroupHelper(actual TView, event *TEvent) bool {
	// Call TGroup's handleEvent FIRST (like C++ does)
	// This gives child controls (buttons, inputs) first chance at the event
	if event.What == EvKeyDown {
		LogDebug("TWindow.handleEventGroupHelper: About to call handleEventGroupHelper for EvKeyDown")
	}
	result := w.TGroupCore.handleEventGroupHelper(actual.(TGroup), event)
	if event.What == EvKeyDown {
		LogDebug("TWindow.handleEventGroupHelper: handleEventGroupHelper returned %v for EvKeyDown", result)
	}
	if result {
		return true
	}

	// Handle mouse activation AFTER children have had their chance
	// This is needed because TGroupCore.HandleEvent doesn't call TViewCore.HandleEvent
	if event.What == EvMouseDown {
		// Check if click is within this window's bounds
		local := w.MakeLocal(event.Mouse.Where)
		LogDebug("TWindow.HandleEvent: Window %d '%s' received mouse down at global(%d,%d), local(%d,%d)",
			w.Number, w.Title, event.Mouse.Where.X, event.Mouse.Where.Y, local.X, local.Y)

		if w.GetExtent().Contains(local) {
			LogDebug("TWindow.HandleEvent: Click is within window bounds")
			// Match C++ behavior EXACTLY: only process if NOT selected and IS selectable
			// C++ code: if(!(state & (sfSelected | sfDisabled)) && (options & ofSelectable))
			if !w.GetState(SfSelected|SfDisabled) && (w.options&OfSelectable) != 0 {
				LogDebug("TWindow.HandleEvent: Window not selected/disabled and is selectable, calling Focus()")
				// Focus this window (which will bring it to front via Select)
				if w.Focus() {
					LogDebug("TWindow.HandleEvent: Focus() returned true")
					// We successfully focused, consume the event unless OfFirstClick is set
					if (w.options&OfFirstClick) == 0 {
						LogDebug("TWindow.HandleEvent: Consuming event (OfFirstClick not set)")
						ClearEvent(event)
						return true
					}
				} else {
					LogDebug("TWindow.HandleEvent: Focus() returned false")
				}
			} else {
				LogDebug("TWindow.HandleEvent: Window already selected or disabled (selected=%v, disabled=%v, selectable=%v)",
					w.GetState(SfSelected), w.GetState(SfDisabled), (w.options&OfSelectable) != 0)
			}
		} else {
			LogDebug("TWindow.HandleEvent: Click is outside window bounds")
		}
	}
	
	// FINALLY: Handle our own keyboard events
	// Handle keyboard events
	if event.What == EvKeyDown {
		LogDebug("TWindow '%s' received EvKeyDown: KeyCode=%v", w.Title, event.KeyDown.KeyCode)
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
		// NOTE: In C++ TurboVision, only TDialog converts Enter to CmDefault
		// TWindow does NOT handle Enter key specially - it's passed to focused control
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
							ownerView.DrawView()
							// Screen will be flushed automatically in event loop
						}
					}
				}
				return true
			}
		case CmZoom:
			LogDebug("TWindow.handleEventGroupHelper: Received CmZoom command, event.What=%d, WfZoom flag=%v", event.What, (w.Flags & WfZoom) != 0)
			if (w.Flags & WfZoom) != 0 {
				LogDebug("TWindow.handleEventGroupHelper: Clearing event and calling Zoom()")
				event.Clear()
				LogDebug("TWindow.handleEventGroupHelper: After Clear(), event.What=%d", event.What)
				w.Zoom()
				return true  // Return true to indicate event was handled
			}
		}
	}

	// Handle broadcast events
	if event.What == EvBroadcast {
		switch event.Message.Command {
		case CmSelectWindowNum:
			// Check if this window's number matches and it's selectable
			LogDebug("TWindow.HandleEvent: CmSelectWindowNum - InfoInt=%d, w.Number=%d, selectable=%t", event.Message.InfoInt, w.Number, (w.options&OfSelectable) != 0)
			if event.Message.InfoInt == w.Number && (w.options&OfSelectable) != 0 {
				LogDebug("TWindow.HandleEvent: Received CmSelectWindowNum for window %d, calling Select", w.Number)
				w.Select(SelectEnable)
				ClearEvent(event)
				return true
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


// selectHelper implements TView interface for windows
// Windows with OfTopSelect will be brought to front
func (w *TWindow) selectGroupHelper(actual TView, mode SelectMode) {
	w.selectWithHierarchy(actual, mode)
}

// setStateHelper handles window state changes, including SfActive propagation

func (w *TWindow) setStateGroupHelper(actual TView, aState StateFlags, enable bool) {
	LogDebug("TWindow.setStateGroupHelper: Window %d, state=0x%04X, enable=%v", w.Number, aState, enable)
	// Call base group SetState first
	w.TGroupCore.setStateGroupHelper(actual.(TGroup), aState, enable)

	// Handle window-specific state logic
	if (aState & SfSelected) != 0 {
		LogDebug("TWindow.SetState: Handling SfSelected change, enable=%v", enable)
		// When window becomes selected, also set SfActive
		// Avoid recursion by only setting if not already in correct state
		if enable != w.GetState(SfActive) {
			w.TGroupCore.setStateGroupHelper(actual.(TGroup), SfActive, enable)
		}
		// Update frame's active state to match window
		if w.Frame != nil {
			LogDebug("TWindow.SetState: Updating frame active state to %v", enable)
			w.Frame.SetState(SfActive, enable)
		}
		// Note: We do NOT call MakeFirst() here because:
		// 1. selectWithHierarchy already handles MakeFirst for OfTopSelect views
		// 2. Calling MakeFirst here would create infinite recursion when
		//    putInFrontOfHelper restores the selected state
	}
}


func (w *TWindow) drawGroupHelper(actual TView) {
	// Draw shadow if enabled
	if w.GetState(SfShadow) && w.GetState(SfVisible) {
		w.DrawShadow()
	}

	// Draw child views (including frame)
	w.TGroupCore.drawHelper(actual.(TGroup))
}

func (w *TWindow) DrawShadow() {
	// Get shadow color using parent-query approach
	shadowColor := GetShadowColorForView(w, ThemeWindowShadow)

	// Get window bounds
	bounds := w.GetBounds()
	size := bounds.Size()

	// Draw right edge shadow (vertical line)
	// Starts at Y=ShadowSize.Y (skips top-right corner)
	// Extends down the full height of the view
	if ShadowSize.X > 0 {
		buf := NewTDrawBuffer(ShadowSize.X)
		for y := ShadowSize.Y; y < size.Y; y++ {
			// Read existing cells and preserve characters
			for x := 0; x < ShadowSize.X; x++ {
				ch, _ := w.ReadScreenCell(size.X+x, y)
				buf.MoveChar(x, ch, shadowColor, 1)
			}
			w.WriteBuf(size.X, y, ShadowSize.X, 1, buf)
		}
	}

	// Draw bottom edge shadow (horizontal line)
	// Starts at X=ShadowSize.X (skips bottom-left corner)
	// Extends across the full width plus shadow width
	if ShadowSize.Y > 0 {
		width := size.X + ShadowSize.X - ShadowSize.X
		buf := NewTDrawBuffer(width)
		for y := 0; y < ShadowSize.Y; y++ {
			// Read existing cells and preserve characters
			for x := 0; x < width; x++ {
				ch, _ := w.ReadScreenCell(ShadowSize.X+x, size.Y+y)
				buf.MoveChar(x, ch, shadowColor, 1)
			}
			w.WriteBuf(ShadowSize.X, size.Y+y, width, 1, buf)
		}
	}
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
	w.Insert(sb)
	
	// If keyboard handling requested, add post-process option
	if options&SbHandleKeyboard != 0 {
		sb.options |= OfPostProcess
	}
	
	return sb
}





