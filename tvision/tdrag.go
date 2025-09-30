package tvision

// TDragCaptureHandler handles drag operations with highest priority
// This replaces the local event loop in C++ drag operations
type TDragCaptureHandler struct {
	TCaptureHandlerCore
	
	// Drag state
	view        TView          // View being dragged
	startPoint  TPoint         // Initial mouse position
	startBounds TRect          // Original view bounds
	offset      TPoint         // Offset from view origin to mouse
	
	// Drag constraints
	limits      TRect          // Drag limits
	minSize     TPoint         // Minimum size for resize
	maxSize     TPoint         // Maximum size for resize
	
	// Operation type
	dragMode    byte           // DmDragMove, DmDragGrow, etc.
	
	// Visual feedback
	showOutline bool           // Show outline during drag
}

// NewTDragCaptureHandler creates a new drag capture handler
func NewTDragCaptureHandler(view TView, mode byte, startPoint TPoint) *TDragCaptureHandler {
	bounds := view.GetBounds()

	return &TDragCaptureHandler{
		TCaptureHandlerCore: NewTCaptureHandlerCore(view),
		view:               view,
		dragMode:           mode,
		startPoint:         startPoint,
		startBounds:        bounds,
		offset:             TPoint{X: startPoint.X - bounds.A.X, Y: startPoint.Y - bounds.A.Y},
		showOutline:        true,
		minSize:            TPoint{X: 5, Y: 3}, // Default minimum size
	}
}

// HandleEvent processes drag events
func (h *TDragCaptureHandler) HandleEvent(event *TEvent) bool {
	LogDebug("TDragCaptureHandler.HandleEvent: Received event What=%d, Buttons=%d", event.What, event.Mouse.Buttons)
	switch event.What {
	case EvMouseMove:
		h.handleMouseMove(event)
		return true

	case EvMouseUp:
		LogDebug("TDragCaptureHandler.HandleEvent: Got MouseUp, buttons=%d", event.Mouse.Buttons)
		// End drag on mouse release
		// MouseUp means button was released, regardless of the Buttons field value
		LogDebug("TDragCaptureHandler.HandleEvent: Mouse released, ending drag")
		h.endDrag(event.Mouse.Where, false)
		return true
		
	case EvKeyDown:
		// ESC cancels drag
		if event.KeyDown.KeyCode == KbEsc {
			h.endDrag(h.startPoint, true) // Cancel - restore original position
			return true
		}
	}
	
	// Drag captures all events while active
	return true
}

// handleMouseMove updates drag position/size
func (h *TDragCaptureHandler) handleMouseMove(event *TEvent) {
	newPos := event.Mouse.Where
	// Use bitwise operations with the classic TVision drag mode constants
	if h.dragMode&DmDragMove != 0 {
		LogDebug("TDragCaptureHandler: Moving view to (%d,%d)", newPos.X, newPos.Y)
		h.moveView(newPos)
	} else if h.dragMode&(DmDragGrow|DmDragGrowLeft) != 0 {
		// For grow/resize operations, determine which edges to resize
		resizeLeft := h.dragMode&DmDragGrowLeft != 0
		resizeRight := !resizeLeft  // If resizing from left, don't resize right edge
		LogDebug("TDragCaptureHandler: Resizing view, mouse at (%d,%d), resizeLeft=%v", newPos.X, newPos.Y, resizeLeft)
		h.resizeView(newPos, true, resizeRight, false, resizeLeft)
	}
	
	// Update visual feedback
	if h.showOutline {
		h.drawOutline()
	}
}

// moveView moves the view to a new position
func (h *TDragCaptureHandler) moveView(mousePos TPoint) {
	// Calculate new position based on mouse and offset
	newX := mousePos.X - h.offset.X
	newY := mousePos.Y - h.offset.Y
	
	// Apply limits if set
	if h.limits.A.X != 0 || h.limits.A.Y != 0 || h.limits.B.X != 0 || h.limits.B.Y != 0 {
		if newX < h.limits.A.X {
			newX = h.limits.A.X
		}
		if newY < h.limits.A.Y {
			newY = h.limits.A.Y
		}
		
		width := h.startBounds.B.X - h.startBounds.A.X
		height := h.startBounds.B.Y - h.startBounds.A.Y
		
		if newX+width > h.limits.B.X {
			newX = h.limits.B.X - width
		}
		if newY+height > h.limits.B.Y {
			newY = h.limits.B.Y - height
		}
	}
	
	// Update view position
	if h.view != nil {
		newBounds := TRect{
			A: TPoint{X: newX, Y: newY},
			B: TPoint{
				X: newX + (h.startBounds.B.X - h.startBounds.A.X),
				Y: newY + (h.startBounds.B.Y - h.startBounds.A.Y),
			},
		}
		h.view.SetBounds(newBounds)

		// Force redraw to show new position immediately
		deskTop := GetDeskTop(h.view)
		if deskTop != nil {
			deskTop.DrawView()
		}
	}
}

// resizeView resizes the view based on drag mode
func (h *TDragCaptureHandler) resizeView(mousePos TPoint, resizeBottom, resizeRight, resizeTop, resizeLeft bool) {
	oldBounds := h.view.GetBounds()
	newBounds := oldBounds

	LogDebug("TDragCaptureHandler.resizeView: Old bounds=(%d,%d)-(%d,%d), mouse at (%d,%d)",
		oldBounds.A.X, oldBounds.A.Y, oldBounds.B.X, oldBounds.B.Y, mousePos.X, mousePos.Y)

	// Convert global mouse position to parent-relative coordinates
	// The view's bounds are relative to its owner
	localMouse := mousePos
	if owner := h.view.GetOwner(); owner != nil {
		localMouse = owner.MakeLocal(mousePos)
	}

	if resizeRight {
		newBounds.B.X = localMouse.X
	}
	if resizeBottom {
		newBounds.B.Y = localMouse.Y
	}
	if resizeLeft {
		newBounds.A.X = localMouse.X
	}
	if resizeTop {
		newBounds.A.Y = localMouse.Y
	}
	
	// Apply minimum size constraints
	width := newBounds.B.X - newBounds.A.X
	height := newBounds.B.Y - newBounds.A.Y
	
	if width < h.minSize.X {
		if resizeLeft {
			newBounds.A.X = newBounds.B.X - h.minSize.X
		} else {
			newBounds.B.X = newBounds.A.X + h.minSize.X
		}
	}
	
	if height < h.minSize.Y {
		if resizeTop {
			newBounds.A.Y = newBounds.B.Y - h.minSize.Y
		} else {
			newBounds.B.Y = newBounds.A.Y + h.minSize.Y
		}
	}
	
	// Apply maximum size constraints
	if h.maxSize.X > 0 && width > h.maxSize.X {
		if resizeLeft {
			newBounds.A.X = newBounds.B.X - h.maxSize.X
		} else {
			newBounds.B.X = newBounds.A.X + h.maxSize.X
		}
	}
	
	if h.maxSize.Y > 0 && height > h.maxSize.Y {
		if resizeTop {
			newBounds.A.Y = newBounds.B.Y - h.maxSize.Y
		} else {
			newBounds.B.Y = newBounds.A.Y + h.maxSize.Y
		}
	}
	
	// Update view bounds
	if h.view != nil {
		LogDebug("TDragCaptureHandler.resizeView: Setting new bounds=(%d,%d)-(%d,%d)",
			newBounds.A.X, newBounds.A.Y, newBounds.B.X, newBounds.B.Y)

		h.view.SetBounds(newBounds)

		// Verify the bounds were actually set
		actualBounds := h.view.GetBounds()
		LogDebug("TDragCaptureHandler.resizeView: After SetBounds, actual bounds=(%d,%d)-(%d,%d)",
			actualBounds.A.X, actualBounds.A.Y, actualBounds.B.X, actualBounds.B.Y)

		// Force redraw of entire desktop to clear any trails when shrinking
		deskTop := GetDeskTop(h.view)
		if deskTop != nil {
			deskTop.DrawView()
		}
	}
}

// endDrag completes or cancels the drag operation
func (h *TDragCaptureHandler) endDrag(finalPos TPoint, cancelled bool) {
	LogDebug("TDragCaptureHandler.endDrag: Ending drag, cancelled=%v, finalPos=(%d,%d)", cancelled, finalPos.X, finalPos.Y)
	if cancelled {
		// Restore original bounds
		if h.view != nil {
			h.view.SetBounds(h.startBounds)
		}
	}

	// Clear dragging state from the view
	if h.view != nil {
		h.view.SetState(SfDragging, false)
	}

	// Clear outline if shown
	if h.showOutline {
		h.clearOutline()
	}

	// Pop from capture stack
	if h.stack != nil {
		h.stack.Pop()
	}

	// Force redraw to update visual state
	if h.view != nil && IsInsertedInProgram(h.view) {
		desktop := GetDeskTop(h.view)
		if desktop != nil {
			desktop.DrawView()
		}
	}
}

// drawOutline draws visual feedback during drag
func (h *TDragCaptureHandler) drawOutline() {
	// This would draw an outline rectangle
	// Implementation depends on drawing system
}

// clearOutline removes visual feedback
func (h *TDragCaptureHandler) clearOutline() {
	// This would clear the outline rectangle
	// Implementation depends on drawing system
}

// SetLimits sets the drag limits
func (h *TDragCaptureHandler) SetLimits(limits TRect) {
	h.limits = limits
}

// SetMinSize sets the minimum size for resize operations
func (h *TDragCaptureHandler) SetMinSize(minSize TPoint) {
	h.minSize = minSize
}

// SetMaxSize sets the maximum size for resize operations
func (h *TDragCaptureHandler) SetMaxSize(maxSize TPoint) {
	h.maxSize = maxSize
}

// SetShowOutline enables/disables outline feedback
func (h *TDragCaptureHandler) SetShowOutline(show bool) {
	h.showOutline = show
}

// OnPush is called when drag handler is pushed to stack
func (h *TDragCaptureHandler) OnPush(stack *TCaptureStack) {
	h.stack = stack
	
	// Start visual feedback
	if h.showOutline {
		h.drawOutline()
	}
}

// OnPop is called when drag handler is popped from stack
func (h *TDragCaptureHandler) OnPop(stack *TCaptureStack) {
	// Ensure outline is cleared
	if h.showOutline {
		h.clearOutline()
	}
	
	h.stack = nil
}

// DragState holds state information for drag operations
type DragState struct {
	mode        byte     // Drag mode (DmDragMove, DmDragGrow, etc.)
	limits      TRect    // Drag limits
	minSize     TPoint   // Minimum size constraints  
	maxSize     TPoint   // Maximum size constraints
	startBounds TRect    // Original bounds before drag
	startPoint  TPoint   // Initial mouse position
	offset      TPoint   // Offset from view origin to mouse
}

// NewDragState creates a new drag state
func NewDragState(view TView, startPoint TPoint, mode byte) *DragState {
	bounds := view.GetBounds()
	return &DragState{
		mode:        mode,
		startBounds: bounds,
		startPoint:  startPoint,
		offset:      TPoint{X: startPoint.X - bounds.A.X, Y: startPoint.Y - bounds.A.Y},
	}
}