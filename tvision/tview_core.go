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

	// Resize balance tracking (for recovering original sizes)
	resizeBalance TPoint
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
	// Base implementation - just update the bounds directly without calling SetBounds
	// to avoid infinite recursion
	v.bounds = bounds
	v.origin = bounds.A
	v.size = bounds.Size()
}


// grow applies the grow logic from C++ TurboVision
// When GfGrowRel is set, it scales proportionally
func (v *TViewCore) grow(pos int, oldSize int, delta int) int {
	if v.growMode&GfGrowRel != 0 {
		// Proportional scaling when GfGrowRel is set
		// Formula from C++: i = (i * s + ((s - d) >> 1)) / (s - d)
		// where s = new size, d = delta, s - d = old size
		newSize := oldSize + delta
		if oldSize != 0 {
			// Scale proportionally, with rounding
			return (pos*newSize + (oldSize >> 1)) / oldSize
		}
	}
	// Absolute movement when GfGrowRel is not set
	return pos + delta
}

// SizeLimits returns the minimum and maximum size for this view
// Base implementation from C++ TView::sizeLimits
func (v *TViewCore) SizeLimits() (TPoint, TPoint) {
	min := TPoint{X: 0, Y: 0}
	max := TPoint{X: 32767, Y: 32767} // INT_MAX equivalent

	if v.growMode&GfFixed == 0 && v.owner != nil {
		// If not fixed and has owner, max is owner's size
		ownerBounds := v.owner.GetBounds()
		max = ownerBounds.Size()
	}

	return min, max
}

// rangeClamp clamps a value to the given range (equivalent to C++ range function)
func rangeClamp(val, min, max int) int {
	if min > max {
		min = max
	}
	if val < min {
		return min
	} else if val > max {
		return max
	} else {
		return val
	}
}

// balancedRange fits a value into a range but keeps track of remainders
// to allow views to recover their original sizes (from C++ TurboVision)
func balancedRange(val, min, max int, balance *int) int {
	if min > max {
		max = min
	}
	if val < min {
		*balance += val - min
		return min
	} else if val > max {
		*balance += val - max
		return max
	} else {
		// Apply balance back when possible using range function like C++
		offset := rangeClamp(val + *balance, min, max) - val
		*balance -= offset
		return val + offset
	}
}

// fitToLimits adjusts bounds to fit within size limits (from C++ TurboVision)
func (v *TViewCore) fitToLimits(a, b *int, min, max int, balance *int) {
	*b = *a + balancedRange(*b - *a, min, max, balance)
}


// GetState checks if the given state flags are set
func (v *TViewCore) GetState(flags StateFlags) bool {
	return v.state&flags == flags
}

// SetState modifies state flags
// setStateHelper is an internal helper for types implementing SetState
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) setStateHelper(actual TView, flags StateFlags, enable bool) {
	if enable {
		v.state |= flags
	} else {
		v.state &^= flags
	}

	// Handle state change side effects with the actual view
	if flags&SfVisible != 0 {
		DrawView(actual)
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
	// Start with our bounds in local coordinates (extent)
	clip := v.GetExtent()

	// If we have an owner, intersect with owner's clip rect
	if v.owner != nil {
		// Get owner's clip rect and convert to our coordinate system
		ownerClip := v.owner.GetClipRect()
		// Owner's clip is in owner's coordinates, we need it in our parent's coordinates
		// then adjusted for our origin
		ownerClip.Move(-v.origin.X, -v.origin.Y)
		clip.Intersect(ownerClip)
	}

	return clip
}

func (v *TViewCore) GetOrigin() TPoint {
	return v.origin
}


func (v *TViewCore) CalcBounds(bounds *TRect, delta TPoint) {
	// Base implementation - no size limits for basic views
	newBounds := v.GetBounds()

	// Get the old owner size (before resize)
	oldOwnerSize := TPoint{X: 0, Y: 0}
	if v.owner != nil {
		ownerBounds := v.owner.GetBounds()
		ownerSize := ownerBounds.Size()
		oldOwnerSize.X = ownerSize.X - delta.X
		oldOwnerSize.Y = ownerSize.Y - delta.Y
	}

	// Apply grow mode logic based on flags
	if v.growMode&GfGrowLoX != 0 {
		newBounds.A.X = v.grow(newBounds.A.X, oldOwnerSize.X, delta.X)
	}
	if v.growMode&GfGrowHiX != 0 {
		newBounds.B.X = v.grow(newBounds.B.X, oldOwnerSize.X, delta.X)
	}
	if v.growMode&GfGrowLoY != 0 {
		newBounds.A.Y = v.grow(newBounds.A.Y, oldOwnerSize.Y, delta.Y)
	}
	if v.growMode&GfGrowHiY != 0 {
		newBounds.B.Y = v.grow(newBounds.B.Y, oldOwnerSize.Y, delta.Y)
	}

	// Base views have no size limits - derived types can override to add them
	*bounds = newBounds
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

// focusHelper is an internal helper for types implementing Focus
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) focusHelper(actual TView) bool {
	LogDebug("TViewCore.focusHelper: Called with actual=%T", actual)
	if v.owner != nil && v.GetState(SfCursorVis|SfVisible) {
		LogDebug("TViewCore.focusHelper: Owner exists and view is visible/enabled")
		if group, ok := v.owner.(TGroup); ok {
			LogDebug("TViewCore.focusHelper: Owner is a TGroup, calling SetCurrent")
			group.SetCurrent(actual)  // Pass the actual view, not embedded core
			if (v.options & OfSelectable) != 0 {
				LogDebug("TViewCore.focusHelper: View is selectable, calling Select")
				actual.Select(SelectEnable)
			}
		} else {
			LogDebug("TViewCore.focusHelper: Owner is not a TGroup: %T", v.owner)
		}
	} else {
		LogDebug("TViewCore.focusHelper: No owner or view not visible/enabled (owner=%v, visible=%v, enabled=%v)",
			v.owner != nil, v.GetState(SfVisible), v.GetState(SfCursorVis))
	}
	result := v.GetState(SfFocused)
	LogDebug("TViewCore.focusHelper: Returning %v", result)
	return result
}

// Select is NOT implemented by TViewCore - each type must implement it
// This forces types to explicitly handle selection and pass the correct view

// selectBasic provides basic selection state management
// This is an internal helper used by types implementing Select()
// The actual parameter must be the concrete view type for proper DrawView behavior
func (v *TViewCore) selectBasic(actual TView, mode SelectMode) {
	if mode == SelectEnable {
		actual.SetState(SfSelected, true)
	} else {
		actual.SetState(SfSelected, false)
	}
}

// selectWithHierarchy provides selection with view hierarchy management
// This is an internal helper used by types that need MakeFirst or SetCurrent
func (v *TViewCore) selectWithHierarchy(actual TView, mode SelectMode) {
	if mode == SelectEnable && (v.options&OfSelectable) != 0 && v.owner != nil {
		if (v.options & OfTopSelect) != 0 {
			// For views with OfTopSelect, bring to front AND set as current
			// This ensures proper window activation state management
			MakeFirst(actual)
			// Also call SetCurrent to properly deactivate the previous window
			if group, ok := v.owner.(interface{ SetCurrent(TView) }); ok {
				group.SetCurrent(actual)
			}
		} else {
			// Use the owner's SetCurrent method with the actual view
			if group, ok := v.owner.(interface{ SetCurrent(TView) }); ok {
				group.SetCurrent(actual)
			}
		}
	}
	v.selectBasic(actual, mode)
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

// blockCursorHelper is an internal helper for types implementing BlockCursor
func (v *TViewCore) blockCursorHelper(actual TView) {
	// Set the cursor insert state
	actual.SetState(SfCursorIns, true)
}

// normalCursorHelper is an internal helper for types implementing NormalCursor
func (v *TViewCore) normalCursorHelper(actual TView) {
	// Clear the cursor insert state
	actual.SetState(SfCursorIns, false)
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
	// Check if position is within clip rect
	clipRect := v.GetClipRect()
	localPos := TPoint{X: x, Y: y}
	if !clipRect.Contains(localPos) {
		// Position is outside clip rect, don't draw
		return
	}

	// Convert to global coordinates
	globalPos := v.MakeGlobal(localPos)

	// Get screen by walking owner chain
	var screen *TScreen
	current := v.owner
	for current != nil {
		if app, ok := current.(*TApplication); ok && app.screen != nil {
			screen = app.screen
			break
		}
		if prog, ok := current.(*TProgram); ok && prog.screen != nil {
			screen = prog.screen
			break
		}
		current = current.GetOwner()
	}

	if screen != nil {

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

	// Get screen by walking owner chain
	current := v.owner
	for current != nil {
		if app, ok := current.(*TApplication); ok && app.screen != nil {
			return app.screen.GetCell(globalPos.X, globalPos.Y)
		}
		if prog, ok := current.(*TProgram); ok && prog.screen != nil {
			return prog.screen.GetCell(globalPos.X, globalPos.Y)
		}
		current = current.GetOwner()
	}
	return ' ', TColorAttr{}
}

// shutDownHelper is an internal helper for types implementing ShutDown
func (v *TViewCore) shutDownHelper(actual TView) {
	// Set state to not visible
	actual.SetState(SfVisible, false)
	// Clear owner reference
	v.owner = nil
}

// showHelper is an internal helper for types implementing Show
func (v *TViewCore) showHelper(actual TView) {
	actual.SetState(SfVisible, true)
}

// hideHelper is an internal helper for types implementing Hide
func (v *TViewCore) hideHelper(actual TView) {
	actual.SetState(SfVisible, false)
}


// Locate moves and resizes the view to the specified bounds with size limits enforcement
// locateHelper is an internal helper for types implementing Locate
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) locateHelper(actual TView, bounds TRect) {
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

	// Draw if visible - using actual view
	if v.GetState(SfVisible) {
		DrawView(actual)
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
// dragViewHelper is an internal helper for types implementing DragView
// It takes the actual view as a parameter to avoid the embedding problem
func (v *TViewCore) dragViewHelper(actual TView, event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	LogDebug("TViewCore.dragViewHelper: Starting drag with mode %d, limits (%d,%d)-(%d,%d), actual type=%T",
		mode, limits.A.X, limits.A.Y, limits.B.X, limits.B.Y, actual)

	// Set dragging state using the actual view
	actual.SetState(SfDragging, true)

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

	// Push onto capture stack using the actual view
	prog := GetProgram(actual)
	if prog != nil {
		LogDebug("TViewCore.dragViewHelper: Creating and pushing drag capture handler")
		dragHandler := NewTDragCaptureHandler(actual, mode, event.Mouse.Where)
		LogDebug("TViewCore.dragViewHelper: Created handler of type %T", dragHandler)
		prog.PushCaptureHandler(dragHandler)
		LogDebug("TViewCore.dragViewHelper: Handler pushed to capture stack")
	}

	// Force immediate redraw to show drag state
	deskTop := GetDeskTop(actual)
	if prog != nil && deskTop != nil {
		LogDebug("TViewCore.dragViewHelper: Forcing desktop redraw after setting SfDragging")
		DrawView(deskTop)
	}
}



// GetDragMode returns the view's drag mode
func (v *TViewCore) GetDragMode() byte {
	return byte(v.dragMode)
}

// CalcBounds is a helper function that ensures polymorphic CalcBounds calls work correctly
// Similar to DrawView, this ensures the correct CalcBounds implementation is called
func CalcBounds(v TView, bounds *TRect, delta TPoint) {
	if v == nil || bounds == nil {
		return
	}
	// Interface dispatch ensures correct CalcBounds() is called
	v.CalcBounds(bounds, delta)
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

// MakeFirst moves a view to be first in the owner's view list
// Equivalent to C++ TView::makeFirst()
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// Despite its confusing name, MakeFirst brings the window to the TOP of the window stack!
// - In C++ TurboVision's circular list, makeFirst() makes a window the topmost
// - This is used when windows with ofTopSelect are clicked - they come to the front
// - The name is misleading but the behavior is: bring window to front/top
//
// Example: If you have windows A, B, C stacked (C on top), calling MakeFirst(A)
//          results in A coming to the top: B, C (bottom), A (top)
func MakeFirst(v TView) {
	if v == nil || v.GetOwner() == nil {
		return
	}

	// Bring to TOP by using PutInFrontOf with nil (end of list)
	PutInFrontOf(v, nil)
}

// PutInFrontOf moves a view in front of the target view in the drawing order
// Equivalent to C++ TView::putInFrontOf()
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// This function positions a view "in front of" another in the DRAWING ORDER, not Z-order!
// - If target == nil: Move view to END of list (become "last" = topmost window)
// - If target == First(): Move view to beginning (become "first" = bottom window)
// - Otherwise: Position view before target in the drawing order
//
// Drawing order goes: first → last (bottom to top of window stack)
// So "in front of" in drawing order means "drawn before" = "behind in Z-order"
//
// Examples:
// - PutInFrontOf(window, nil) → window becomes topmost (last in list, drawn last, covers all)
// - PutInFrontOf(window, group.First()) → window goes to bottom (first in list, drawn first)
// - PutInFrontOf(A, B) → A is positioned to be drawn just before B
func PutInFrontOf(v TView, target TView) {
	if v == nil || v.GetOwner() == nil || target == v || target == v.NextView() {
		return
	}

	// Check if target is nil (move to end) or has same owner
	if target != nil && target.GetOwner() != v.GetOwner() {
		return
	}

	// Get the group for manipulation
	group, ok := v.GetOwner().(TGroup)
	if !ok {
		return
	}

	// Following C++ logic: handle visible vs non-visible differently
	if v.GetState(SfVisible) {
		// For visible views, need to handle redraw carefully
		// The C++ code does complex redraw optimization here
		// For now, simplified approach: move without hiding
		LogDebug("PutInFrontOf: Moving visible view %T in front of %T", v, target)

		group.Remove(v)
		group.InsertBefore(v, target)

		// Make sure it remains visible
		v.SetState(SfVisible, true)

		// If selectable, might need to reset cursor
		if v.GetOptions()&OfSelectable != 0 {
			group.ResetCursor()
		}

		// Redraw the group
		if group.GetState(SfVisible) {
			DrawView(group)
		}
	} else {
		// For non-visible views, just reorder
		group.Remove(v)
		group.InsertBefore(v, target)
	}
}