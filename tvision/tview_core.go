package tvision

import (
	"github.com/gdamore/tcell/v2"
)

// TViewCore is the idiomatic Go base struct for all view components
// It uses value embedding instead of pointer embedding and has no Self pointer
type TViewCore struct {
	// Geometry
	bounds   TRect  // View bounds relative to owner
	origin   TPoint // Top-left corner for drawing
	size     TPoint // Cached size for quick access
	cursor   TPoint // Cursor position within view
	
	// Behavior flags
	growMode  GrowModeFlags  // How view resizes with owner (Gf* constants)
	dragMode  DragModeFlags  // How view can be dragged (Dm* constants)
	helpCtx   HelpCtx        // Context-sensitive help ID
	state     StateFlags     // Current state flags (Sf* constants)
	options   OptionFlags    // View options (Of* constants)
	eventMask EventMask      // Which events this view wants
	
	// Hierarchy (using interfaces, not concrete types)
	owner TGroup // Parent container
	next  TView  // Next sibling in Z-order (linked list)
	prev  TView  // Previous sibling in Z-order (linked list)
	
	// Drag state (only used during drag operations)
	dragState *DragState
}

// DragState is now defined in tdrag.go

// NewTViewCore creates a new TViewCore with the given bounds
func NewTViewCore(bounds TRect) TViewCore {
	return TViewCore{
		bounds:    bounds,
		origin:    bounds.A,
		size:      bounds.Size(),
		state:     SfVisible | SfCursorVis,
		eventMask: 0xFFFF,
	}
}

// Draw renders the view to the screen buffer
func (v *TViewCore) Draw() {
	// Base implementation - derived types override
}

// DrawView is now a helper function - see DrawView(v TView) below

// HandleEvent processes an event, returns true if handled
func (v *TViewCore) HandleEvent(event *TEvent) bool {
	// Base implementation - derived types override
	return false
}

// GetBounds returns the view's bounds
func (v *TViewCore) GetBounds() TRect {
	return v.bounds
}

// SetBounds sets the view's bounds and updates related fields
func (v *TViewCore) SetBounds(bounds TRect) {
	v.bounds = bounds
	v.origin = bounds.A
	v.size = bounds.Size()
	v.ChangeBounds(bounds)
}

// ChangeBounds is called when bounds change (for derived types to override)
func (v *TViewCore) ChangeBounds(bounds TRect) {
	// Base implementation - derived types override
}

// CalcBoundsRect calculates new bounds based on delta
func (v *TViewCore) CalcBoundsRect(bounds TRect, delta TPoint) TRect {
	newBounds := bounds
	
	// Apply grow mode logic
	if v.growMode&GfGrowHiX != 0 {
		newBounds.B.X += delta.X
	}
	if v.growMode&GfGrowHiY != 0 {
		newBounds.B.Y += delta.Y
	}
	if v.growMode&GfGrowLoX != 0 {
		newBounds.A.X += delta.X
	}
	if v.growMode&GfGrowLoY != 0 {
		newBounds.A.Y += delta.Y
	}
	
	return newBounds
}


// GetState checks if the given state flags are set
func (v *TViewCore) GetState(flags StateFlags) bool {
	return v.state&flags == flags
}

// SetState modifies state flags
func (v *TViewCore) SetState(flags StateFlags, enable bool) {
	if enable {
		v.state |= flags
	} else {
		v.state &^= flags
	}
	
	// Handle state change side effects
	if flags&SfVisible != 0 {
		DrawView(v)
	}
	if flags&SfFocused != 0 && enable {
		v.ResetCursor()
	}
}

// GetOwner returns the owner group
func (v *TViewCore) GetOwner() TGroup {
	return v.owner
}

// SetOwner sets the owner group
func (v *TViewCore) SetOwner(owner TGroup) {
	v.owner = owner
}

// Additional methods to satisfy existing TView interface
func (v *TViewCore) GetExtent() TRect {
	return TRect{A: TPoint{0, 0}, B: v.size}
}

func (v *TViewCore) GetClipRect() TRect {
	return v.bounds
}

func (v *TViewCore) GetOrigin() TPoint {
	return v.origin
}

func (v *TViewCore) SizeLimits() (min, max TPoint) {
	// Default: can be any size from 0,0 to maxInt,maxInt
	min.X, min.Y = 0, 0
	max.X, max.Y = MaxViewWidth, MaxViewHeight
	return
}

func (v *TViewCore) CalcBounds(bounds *TRect, delta TPoint) {
	*bounds = v.CalcBoundsRect(*bounds, delta)
}

func (v *TViewCore) GrowTo(x, y int) {
	bounds := v.bounds
	bounds.B.X = bounds.A.X + x
	bounds.B.Y = bounds.A.Y + y
	v.SetBounds(bounds)
}

func (v *TViewCore) MoveTo(x, y int) {
	size := v.bounds.Size()
	v.SetBounds(TRect{
		A: TPoint{X: x, Y: y},
		B: TPoint{X: x + size.X, Y: y + size.Y},
	})
}

// MakeGlobal converts local coordinates to global screen coordinates
// by walking up the owner chain and adding each parent's origin
func (v *TViewCore) MakeGlobal(local TPoint) TPoint {
	global := TPoint{X: v.origin.X + local.X, Y: v.origin.Y + local.Y}
	
	// Add each parent's origin
	cur := v.owner
	for cur != nil {
		global.X += cur.GetOrigin().X
		global.Y += cur.GetOrigin().Y
		cur = cur.GetOwner()
	}
	
	return global
}

// MakeLocal converts global coordinates to local coordinates
func (v *TViewCore) MakeLocal(global TPoint) TPoint {
	// First, walk up to get our global origin
	globalOrigin := v.origin
	cur := v.owner
	for cur != nil {
		globalOrigin.X += cur.GetOrigin().X
		globalOrigin.Y += cur.GetOrigin().Y
		cur = cur.GetOwner()
	}
	
	// Then subtract from the input point
	return global.Sub(globalOrigin)
}

func (v *TViewCore) Exposed() bool {
	return v.GetState(SfExposed)
}

func (v *TViewCore) Focus() bool {
	if v.owner != nil && v.GetState(SfCursorVis|SfVisible) {
		// v.owner.SetCurrent(v) // Will implement when we have proper TGroup
	}
	return v.GetState(SfFocused)
}

func (v *TViewCore) Select(mode SelectMode) {
	if mode == SelectEnable {
		v.SetState(SfSelected, true)
	} else {
		v.SetState(SfSelected, false)
	}
}

func (v *TViewCore) GetEvent(event *TEvent) {
	// Not implemented in core
}

func (v *TViewCore) PutEvent(event *TEvent) {
	// Forward event to owner for routing
	if v.owner != nil {
		LogDebug("TViewCore.PutEvent: Forwarding event (What=%d) to owner %T", event.What, v.owner)
		v.owner.PutEvent(event)
	} else {
		LogDebug("TViewCore.PutEvent: No owner to forward event to (What=%d)", event.What)
	}
}

// Valid checks if a command is valid for this view
func (v *TViewCore) Valid(command CommandCode) bool {
	return true // Default: all commands valid
}

// ResetCursor resets the cursor position
func (v *TViewCore) ResetCursor() {
	if v.GetState(SfFocused) {
		// SetCursorPos would be called here if we had screen access
		// For now, just update the cursor position
		_ = v.cursor.Add(v.origin)
	}
}

// Show makes the view visible
func (v *TViewCore) Show() {
	v.SetState(SfVisible, true)
}

// Hide makes the view invisible
func (v *TViewCore) Hide() {
	v.SetState(SfVisible, false)
}

// Enable enables the view
func (v *TViewCore) Enable() {
	v.SetState(SfCursorVis, true)
}

// Disable disables the view
func (v *TViewCore) Disable() {
	v.SetState(SfCursorVis, false)
}

// GetCursor returns the cursor position
func (v *TViewCore) GetCursor() TPoint {
	return v.cursor
}

// SetCursor sets the cursor position
func (v *TViewCore) SetCursor(x, y int) {
	v.cursor.X = x
	v.cursor.Y = y
	if v.GetState(SfFocused) {
		v.ResetCursor()
	}
}

// BlockCursor hides the cursor
func (v *TViewCore) BlockCursor() {
	v.SetState(SfCursorIns, true)
}

// NormalCursor shows the cursor
func (v *TViewCore) NormalCursor() {
	v.SetState(SfCursorIns, false)
}

// WriteBuf writes a draw buffer at the specified position
func (v *TViewCore) WriteBuf(x, y, w, h int, buf *TDrawBuffer) {
	if buf == nil {
		return
	}
	LogDebug("WriteBuf: view at (%d,%d), writing at offset (%d,%d) size (%d,%d)", 
		v.origin.X, v.origin.Y, x, y, w, h)
	data := buf.GetData()
	for row := 0; row < h; row++ {
		for col := 0; col < w && col < len(data); col++ {
			idx := row*w + col
			if idx < len(data) {
				v.WriteChar(x+col, y+row, data[idx].Ch, data[idx].Attr)
			}
		}
	}
}

// WriteChar writes a single character with attributes at the specified position
func (v *TViewCore) WriteChar(x, y int, ch rune, attr TColorAttr) {
	// Convert to global coordinates
	globalPos := v.MakeGlobal(TPoint{X: x, Y: y})
	
	// Get screen from program context
	prog := GetProgram(v)  // Will panic if no program found

	if prog.screen != nil {
		screen := prog.screen

		// Debug frame drawing - check for any box drawing characters
		if ch == '┌' || ch == '─' || ch == '│' || ch == '┐' || ch == '└' || ch == '┘' {
			LogDebug("TViewCore.WriteChar: Writing box char '%c' at local (%d,%d) -> global (%d,%d) view origin (%d,%d)",
				ch, x, y, globalPos.X, globalPos.Y, v.origin.X, v.origin.Y)
		}
		// Convert TColorAttr to tcell style
		style := tcell.StyleDefault
		
		// Apply foreground color
		if fg := attr.Foreground.AsTcell(); fg != tcell.ColorDefault {
			style = style.Foreground(fg)
		}
		
		// Apply background color
		if bg := attr.Background.AsTcell(); bg != tcell.ColorDefault {
			style = style.Background(bg)
		}
		
		// Apply style attributes
		if attr.Style&StyleBold != 0 {
			style = style.Bold(true)
		}
		if attr.Style&StyleBlink != 0 {
			style = style.Blink(true)
		}
		if attr.Style&StyleReverse != 0 {
			style = style.Reverse(true)
		}
		if attr.Style&StyleUnderline != 0 {
			style = style.Underline(true)
		}
		if attr.Style&StyleItalic != 0 {
			style = style.Italic(true)
		}
		
		// Set the cell with the converted style
		screen.PutChar(globalPos.X, globalPos.Y, ch, attr)
	}
}

// MouseEvent waits for a mouse event matching the given mask
func (v *TViewCore) MouseEvent(event *TEvent, mask uint16) bool {
	for {
		v.GetEvent(event)
		if (event.What & (mask | EvMouseUp)) != 0 {
			break
		}
	}
	return event.What != EvMouseUp
}

// ReadScreenCell reads a character and attribute from the screen at the given position
func (v *TViewCore) ReadScreenCell(x, y int) (rune, TColorAttr) {
	// Convert to global coordinates
	globalPos := v.MakeGlobal(TPoint{X: x, Y: y})

	// Read from screen via program context
	prog := GetProgram(v)
	if prog != nil && prog.screen != nil {
		// prog.screen is now *TScreen directly - no type assertion needed
		return prog.screen.GetCell(globalPos.X, globalPos.Y)
	}
	return ' ', TColorAttr{}
}

// ShutDown performs cleanup when the view is destroyed
func (v *TViewCore) ShutDown() {
	// Set state to not visible
	v.SetState(SfVisible, false)
	// Clear owner reference
	v.owner = nil
}

// PutInFrontOf moves this view in front of the target view
func (v *TViewCore) PutInFrontOf(target TView) {
	if v.owner == nil || target == nil {
		return
	}
	
	// Get the target's owner - need to check if it's the same as ours
	targetCore, ok := target.(*TViewCore)
	if !ok {
		return
	}
	
	if targetCore.owner != v.owner {
		return
	}
	
	// If we're already in front of target, nothing to do
	if v.next == target {
		return
	}
	
	// The owner will handle the actual reordering
	if v.owner != nil {
		v.owner.Remove(v)
		v.owner.InsertBefore(v, target)
	}
}

// Locate moves and resizes the view to the specified bounds with size limits enforcement
func (v *TViewCore) Locate(bounds TRect) {
	// Get size limits
	minSize, maxSize := v.SizeLimits()
	
	// Calculate the requested size
	width := bounds.B.X - bounds.A.X
	height := bounds.B.Y - bounds.A.Y
	
	// Clamp size to limits
	if width < minSize.X {
		width = minSize.X
	}
	if width > maxSize.X {
		width = maxSize.X
	}
	if height < minSize.Y {
		height = minSize.Y
	}
	if height > maxSize.Y {
		height = maxSize.Y
	}
	
	// Set the new bounds
	v.bounds = TRect{
		A: bounds.A,
		B: TPoint{
			X: bounds.A.X + width,
			Y: bounds.A.Y + height,
		},
	}
	
	// Update related fields
	v.origin = v.bounds.A
	v.size = v.bounds.Size()
	
	// Notify of bounds change
	v.ChangeBounds(v.bounds)
	
	// Draw if visible
	if v.GetState(SfVisible) {
		DrawView(v)
	}
}

// GetOptions returns the view's options
func (v *TViewCore) GetOptions() uint16 {
	return uint16(v.options)
}

// NextView returns the next view in the owner's list
func (v *TViewCore) NextView() TView {
	return v.next
}

// PrevView returns the previous view in the owner's list
func (v *TViewCore) PrevView() TView {
	return v.prev
}

// SetNext sets the next view in the linked list
func (v *TViewCore) SetNext(next TView) {
	v.next = next
}

// SetPrev sets the previous view in the linked list
func (v *TViewCore) SetPrev(prev TView) {
	v.prev = prev
}

// DragView starts a drag operation (matches C++ TView::dragView)
// Instead of blocking with local event loops, it uses the capture stack
func (v *TViewCore) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	LogDebug("TViewCore.DragView: Starting drag with mode %d, limits (%d,%d)-(%d,%d)", 
		mode, limits.A.X, limits.A.Y, limits.B.X, limits.B.Y)
	
	// Set dragging state
	v.SetState(SfDragging, true)
	
	// Initialize drag state
	v.dragState = &DragState{
		mode:        mode,
		limits:      limits,
		minSize:     minSize,
		maxSize:     maxSize,
		startBounds: v.GetBounds(),
	}
	
	// Calculate offset based on drag mode and event type
	if event.What == EvMouseDown {
		if mode & DmDragMove != 0 {
			// For move, offset is the distance from mouse to view origin
			v.dragState.offset = TPoint{
				X: v.origin.X - event.Mouse.Where.X,
				Y: v.origin.Y - event.Mouse.Where.Y,
			}
		} else if mode & DmDragGrow != 0 {
			// For grow, offset is the distance from mouse to bottom-right corner
			v.dragState.offset = TPoint{
				X: v.size.X - event.Mouse.Where.X,
				Y: v.size.Y - event.Mouse.Where.Y,
			}
		} else if mode & DmDragGrowLeft != 0 {
			// For grow-left, special handling for bottom-left corner resize
			s := v.origin
			s.Y += v.size.Y
			v.dragState.offset = TPoint{
				X: s.X - event.Mouse.Where.X,
				Y: s.Y - event.Mouse.Where.Y,
			}
		}
	}
	
	// Push onto capture stack instead of entering local event loop
	prog := GetProgram(v)
	if prog != nil {
		LogDebug("TViewCore.DragView: Pushing view onto capture stack")
		prog.PushCapture(v)
	}

	// Force immediate redraw to show drag state
	deskTop := GetDeskTop(v)
	if prog != nil && deskTop != nil {
		LogDebug("TViewCore.DragView: Forcing desktop redraw after setting SfDragging")
		DrawView(deskTop)
	}
}

// HandleDragEvent processes events during drag (called while on capture stack)
func (v *TViewCore) HandleDragEvent(event *TEvent) bool {
	if v.dragState == nil {
		return false
	}
	
	switch event.What {
	case EvMouseMove:
		// Update position/size based on drag mode
		v.updateDragPosition(event.Mouse.Where)
		ClearEvent(event)
		return true
		
	case EvMouseUp:
		// End drag on mouse release
		LogDebug("TViewCore.HandleDragEvent: Mouse up, ending drag")
		v.endDrag(true)
		ClearEvent(event)
		return true
		
	case EvKeyDown:
		switch event.KeyDown.KeyCode {
		case KbEsc:
			// Cancel drag, restore original bounds
			LogDebug("TViewCore.HandleDragEvent: ESC pressed, canceling drag")
			v.endDrag(false)
			ClearEvent(event)
			return true
		case KbEnter:
			// Confirm drag
			LogDebug("TViewCore.HandleDragEvent: Enter pressed, confirming drag")
			v.endDrag(true)
			ClearEvent(event)
			return true
		case KbLeft, KbRight, KbUp, KbDown,
		     KbCtrlLeft, KbCtrlRight, KbCtrlUp, KbCtrlDown,
		     KbHome, KbEnd, KbPgUp, KbPgDn:
			// Handle keyboard dragging (like C++)
			v.handleDragKeyboard(event.KeyDown.KeyCode, event.KeyDown.ControlKeyState)
			ClearEvent(event)
			return true
		}
	}
	return false
}

// updateDragPosition updates the view position during mouse drag
func (v *TViewCore) updateDragPosition(mousePos TPoint) {
	if v.dragState == nil {
		return
	}
	
	mode := v.dragState.mode
	limits := v.dragState.limits
	minSize := v.dragState.minSize
	maxSize := v.dragState.maxSize
	
	if mode & DmDragMove != 0 {
		// Move mode - update origin based on mouse position
		newOrigin := TPoint{
			X: mousePos.X + v.dragState.offset.X,
			Y: mousePos.Y + v.dragState.offset.Y,
		}
		v.moveGrow(newOrigin, v.size, limits, minSize, maxSize, mode)
	} else if mode & DmDragGrow != 0 {
		// Grow mode - update size based on mouse position
		newSize := TPoint{
			X: mousePos.X + v.dragState.offset.X,
			Y: mousePos.Y + v.dragState.offset.Y,
		}
		v.moveGrow(v.origin, newSize, limits, minSize, maxSize, mode)
	} else if mode & DmDragGrowLeft != 0 {
		// Grow left mode - resize from bottom-left corner
		bounds := v.GetBounds()
		bounds.A.X = min(max(mousePos.X, bounds.B.X - maxSize.X), bounds.B.X - minSize.X)
		bounds.B.Y = mousePos.Y
		newOrigin := bounds.A
		newSize := TPoint{X: bounds.B.X - bounds.A.X, Y: bounds.B.Y - bounds.A.Y}
		v.moveGrow(newOrigin, newSize, limits, minSize, maxSize, mode)
	}
}

// handleDragKeyboard handles keyboard input during drag
func (v *TViewCore) handleDragKeyboard(keyCode uint32, ctrlState uint16) {
	if v.dragState == nil {
		return
	}
	
	p := v.origin
	s := v.size
	
	// Movement deltas (matching C++)
	var delta TPoint
	switch keyCode {
	case KbLeft:
		delta = TPoint{X: -1, Y: 0}
	case KbRight:
		delta = TPoint{X: 1, Y: 0}
	case KbUp:
		delta = TPoint{X: 0, Y: -1}
	case KbDown:
		delta = TPoint{X: 0, Y: 1}
	case KbCtrlLeft:
		delta = TPoint{X: -8, Y: 0}
	case KbCtrlRight:
		delta = TPoint{X: 8, Y: 0}
	case KbCtrlUp:
		delta = TPoint{X: 0, Y: -4}
	case KbCtrlDown:
		delta = TPoint{X: 0, Y: 4}
	case KbHome:
		p.X = v.dragState.limits.A.X
	case KbEnd:
		p.X = v.dragState.limits.B.X - s.X
	case KbPgUp:
		p.Y = v.dragState.limits.A.Y
	case KbPgDn:
		p.Y = v.dragState.limits.B.Y - s.Y
	}
	
	// Apply delta based on mode
	if delta.X != 0 || delta.Y != 0 {
		if v.dragState.mode & DmDragMove != 0 {
			p.X += delta.X
			p.Y += delta.Y
		}
		if v.dragState.mode & DmDragGrow != 0 {
			s.X += delta.X
			s.Y += delta.Y
		}
	}
	
	v.moveGrow(p, s, v.dragState.limits, v.dragState.minSize, v.dragState.maxSize, v.dragState.mode)
}

// moveGrow updates the view's position and size within constraints
func (v *TViewCore) moveGrow(p, s TPoint, limits TRect, minSize, maxSize TPoint, mode byte) {
	// Enforce size constraints
	s.X = max(minSize.X, min(maxSize.X, s.X))
	s.Y = max(minSize.Y, min(maxSize.Y, s.Y))
	
	// Enforce position limits
	p.X = max(limits.A.X, min(limits.B.X - s.X, p.X))
	p.Y = max(limits.A.Y, min(limits.B.Y - s.Y, p.Y))
	
	// Create new bounds
	newBounds := TRect{
		A: p,
		B: TPoint{X: p.X + s.X, Y: p.Y + s.Y},
	}
	
	// Apply the new bounds
	v.Locate(newBounds)
}

// endDrag ends the drag operation
func (v *TViewCore) endDrag(accept bool) {
	if v.dragState == nil {
		return
	}
	
	// If canceled, restore original bounds
	if !accept {
		v.Locate(v.dragState.startBounds)
	}
	
	// Clear dragging state
	v.SetState(SfDragging, false)
	v.dragState = nil
	
	// Pop from capture stack
	prog := GetProgram(v)
	if prog != nil {
		LogDebug("TViewCore.endDrag: Popping from capture stack")
		prog.PopCapture()

		// Force desktop redraw after clearing SfDragging
		deskTop := GetDeskTop(v)
		if deskTop != nil {
			LogDebug("TViewCore.endDrag: Forcing desktop redraw after clearing SfDragging")
			DrawView(deskTop)
		}
	}
}

// GetDragMode returns the view's drag mode
func (v *TViewCore) GetDragMode() byte {
	return byte(v.dragMode)
}

// DrawView is a helper function that draws a view if it's exposed and connected to a program
// This matches the C++ TView::drawView() behavior but works correctly with Go interfaces
// IMPORTANT: Always use this function instead of calling Draw() directly on views
func DrawView(v TView) {
	if v == nil {
		return
	}

	// Skip if not exposed
	if !v.GetState(SfExposed) {
		LogDebug("DrawView: Skipping %T - not exposed (SfExposed=false)", v)
		return
	}

	// Skip if not connected to a program (avoids drawing during construction)
	if !IsInsertedInProgram(v) {
		LogDebug("DrawView: Skipping %T - not connected to program yet", v)
		return
	}

	LogDebug("DrawView: Drawing %T (SfExposed=true)", v)
	v.Draw()  // Interface dispatch ensures correct Draw() is called
	// TODO: Add drawCursor equivalent if needed
}