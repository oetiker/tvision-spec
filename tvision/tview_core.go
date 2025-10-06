package tvision

import (
	"fmt"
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
	next  TView  // Next sibling in Z-order (singly linked circular list, like C++)

	// Drag state (only used during drag operations)
	dragState *DragState

	// Resize balance tracking (for recovering original sizes)
	resizeBalance TPoint
}

// DragState is now defined in tdrag.go

// Boilerplate templates for types that embed TViewCore
// These templates are used by gen_boilerplate_auto.go to generate interface methods
//
// boilerplate:DrawView
// func (receiver *Type) DrawView() {
//     receiver.drawViewHelper(receiver)
// }
//
// boilerplate:DrawUnderRect
// func (receiver *Type) DrawUnderRect(rect TRect, lastView TView) {
//     receiver.drawUnderRectHelper(receiver, rect, lastView)
// }
//
// boilerplate:NextView
// func (receiver *Type) NextView() TView {
//     return receiver.nextViewHelper(receiver)
// }
//
// boilerplate:PrevView
// func (receiver *Type) PrevView() TView {
//     return receiver.prevViewHelper(receiver)
// }
//
// boilerplate:Focus
// func (receiver *Type) Focus() bool {
//     return receiver.focusHelper(receiver)
// }
//
// boilerplate:SetState
// func (receiver *Type) SetState(flags StateFlags, enable bool) {
//     receiver.setStateViewHelper(receiver, flags, enable)
// }
//
// boilerplate:Locate
// func (receiver *Type) Locate(bounds TRect) {
//     receiver.locateHelper(receiver, bounds)
// }
//
// boilerplate:MoveTo
// func (receiver *Type) MoveTo(x, y int) {
//     receiver.moveToHelper(receiver, x, y)
// }
//
// boilerplate:GrowTo
// func (receiver *Type) GrowTo(x, y int) {
//     receiver.growToHelper(receiver, x, y)
// }
//
// boilerplate:DragView
// func (receiver *Type) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
//     receiver.dragViewHelper(receiver, event, mode, limits, minSize, maxSize)
// }
//
// boilerplate:Show
// func (receiver *Type) Show() {
//     receiver.showHelper(receiver)
// }
//
// boilerplate:Hide
// func (receiver *Type) Hide() {
//     receiver.hideHelper(receiver)
// }
//
// boilerplate:BlockCursor
// func (receiver *Type) BlockCursor() {
//     receiver.blockCursorHelper(receiver)
// }
//
// boilerplate:NormalCursor
// func (receiver *Type) NormalCursor() {
//     receiver.normalCursorHelper(receiver)
// }
//
// boilerplate:WriteBuf
// func (receiver *Type) WriteBuf(x, y, width, height int, buf *TDrawBuffer) {
//     receiver.writeBufHelper(receiver, x, y, width, height, buf)
// }
//
// boilerplate:WriteChar
// func (receiver *Type) WriteChar(x, y int, ch rune, attr TColorAttr) {
//     receiver.writeCharHelper(receiver, x, y, ch, attr)
// }
//
// boilerplate:ShutDown
// func (receiver *Type) ShutDown() {
//     receiver.shutDownHelper(receiver)
// }
//
// boilerplate:MakeFirst
// func (receiver *Type) MakeFirst() {
//     receiver.makeFirstHelper(receiver)
// }
//
// boilerplate:PutInFrontOf
// func (receiver *Type) PutInFrontOf(target TView) {
//     receiver.putInFrontOfHelper(receiver, target)
// }
//
// boilerplate:Select
// func (receiver *Type) Select(mode SelectMode) {
//     receiver.selectBasic(receiver, mode)
// }
//
// boilerplate:Draw
// func (receiver *Type) Draw() {
//     receiver.drawHelper(receiver)
// }
//
// boilerplate:HandleEvent
// func (receiver *Type) HandleEvent(event *TEvent) bool {
//     return receiver.handleEventViewHelper(receiver, event)
// }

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

// drawHelper renders the view to the screen buffer
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) drawHelper(actual TView) {
	// Default implementation fills view with spaces using a default color
	// This matches the C++ TView::draw() behavior which fills with getColor(1)

	size := v.bounds.Size()
	if size.X <= 0 || size.Y <= 0 {
		return // Nothing to draw
	}

	// Use dialog background as the default view background color
	// This provides a reasonable default for views that don't specify their own colors
	color := GetThemeColor(ThemeDialogBackground)

	// Create a draw buffer and fill it with spaces
	buf := NewTDrawBuffer(size.X)
	buf.MoveChar(0, ' ', color, size.X)

	// Write the buffer to fill each row of the view
	for row := 0; row < size.Y; row++ {
		v.WriteBuf(0, row, size.X, 1, buf)
	}
}

// DrawView is now a helper function - see DrawView(v TView) below

// handleEventHelper processes an event, returns true if handled
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) handleEventViewHelper(actual TView, event *TEvent) bool {
	// Base implementation - derived types override
	return false
}

// GetBounds returns the view's bounds
func (v *TViewCore) GetBounds() TRect {
	return v.bounds
}

// SetBounds sets the view's bounds (just updates fields, doesn't redraw)
// Matches C++ TView::setBounds
func (v *TViewCore) SetBounds(bounds TRect) {
	LogDebug("TViewCore.SetBounds: old bounds=%v size=%v, new bounds=%v new size=%v",
		v.bounds, v.size, bounds, bounds.Size())
	v.bounds = bounds
	v.origin = bounds.A
	v.size = bounds.Size()
}

// ChangeBounds is called when bounds change (for derived types to override)
// Matches C++ TView::changeBounds - calls setBounds then drawView
// boilerplate:ChangeBounds
// func (receiver *Type) ChangeBounds(bounds TRect) {
//     receiver.changeBoundsHelper(bounds)
//     receiver.DrawView()
// }
func (v *TViewCore) changeBoundsHelper(bounds TRect) {
	LogDebug("TViewCore.changeBoundsHelper: Called, current bounds=%v, new bounds=%v", v.bounds, bounds)
	// Base implementation matches C++ TView::changeBounds
	v.SetBounds(bounds)
	// Note: DrawView() is called by the generated public method (see boilerplate template)
}

// grow applies the grow logic from C++ TurboVision (tview.cpp:123-132)
// Matches C++: static inline void grow( TView *p, int s, int d, int &i )
// where s = new owner size (after resize), d = delta
func (v *TViewCore) grow(pos int, newSize int, delta int) int {
	if v.growMode&GfGrowRel != 0 {
		// Proportional scaling when GfGrowRel is set
		// C++ formula: i = (i * s + ((s - d) >> 1)) / (s - d)
		// where s = new size, d = delta, s - d = old size
		oldSize := newSize - delta
		if oldSize != 0 {
			// Scale proportionally, with rounding
			return (pos*newSize + (oldSize >> 1)) / oldSize
		}
	}
	// Absolute movement when GfGrowRel is not set
	// C++: i += d
	return pos + delta
}

// SizeLimits returns the minimum and maximum size for this view
// Base implementation from C++ TView::sizeLimits
// boilerplate:SizeLimits
// func (receiver *Type) SizeLimits() (TPoint, TPoint) {
//     return receiver.sizeLimitsHelper()
// }
func (v *TViewCore) sizeLimitsHelper() (TPoint, TPoint) {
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
// setStateViewHelper is an internal helper for single views (no children) implementing SetState
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
func (v *TViewCore) setStateViewHelper(actual TView, flags StateFlags, enable bool) {
	LogDebug("TViewCore.setStateViewHelper: Called for %T with flags=%d, enable=%v", actual, flags, enable)

	if enable {
		v.state |= flags
	} else {
		v.state &^= flags
	}

	// Handle state change side effects with the actual view
	// Match C++ TView::setState behavior
	if v.owner == nil {
		return
	}

	switch flags {
	case SfVisible:
		// C++ line 789-790: If owner is exposed, propagate exposure to child
		if v.owner.GetState(SfExposed) {
			actual.SetState(SfExposed, enable)
		}
		// C++ calls drawShow/drawHide on sfVisible changes
		// Matches C++ lines 791-796
		if enable {
			v.drawShow(actual, nil)
		} else {
			v.drawHide(actual, nil)
		}
		// Reset current if view is selectable
		if (v.options & OfSelectable) != 0 {
			v.owner.ResetCurrent()
		}
	case SfShadow:
		// C++ redraws area under view when shadow flag changes
		v.drawUnderView(actual, true, nil)
	case SfFocused:
		if enable {
			v.ResetCursor()
		}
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


// boilerplate:CalcBounds
// func (receiver *Type) CalcBounds(bounds *TRect, delta TPoint) {
//     receiver.calcBoundsHelper(receiver, bounds, delta)
// }
func (v *TViewCore) calcBoundsHelper(actual TView, bounds *TRect, delta TPoint) {
	// Base implementation - matches C++ TView::calcBounds() from tview.cpp:129-148
	newBounds := v.GetBounds()

	// Get the NEW owner size (after resize) - matches C++ tview.cpp:138,147
	// C++: short s = owner->size.x (this is the NEW size after resize)
	newOwnerSize := TPoint{X: 0, Y: 0}
	if v.owner != nil {
		ownerBounds := v.owner.GetBounds()
		newOwnerSize = ownerBounds.Size()
	}

	// Apply grow mode logic based on flags
	// C++ passes s (new size) and d (delta) to grow()
	if v.growMode&GfGrowLoX != 0 {
		newBounds.A.X = v.grow(newBounds.A.X, newOwnerSize.X, delta.X)
	}
	if v.growMode&GfGrowHiX != 0 {
		newBounds.B.X = v.grow(newBounds.B.X, newOwnerSize.X, delta.X)
	}
	if v.growMode&GfGrowLoY != 0 {
		newBounds.A.Y = v.grow(newBounds.A.Y, newOwnerSize.Y, delta.Y)
	}
	if v.growMode&GfGrowHiY != 0 {
		newBounds.B.Y = v.grow(newBounds.B.Y, newOwnerSize.Y, delta.Y)
	}

	// Apply size limits - matches C++ tview.cpp:145-148
	// C++: TPoint minLim, maxLim;
	//      sizeLimits(minLim, maxLim);
	//      fitToLimits(bounds.a.x, bounds.b.x, minLim.x, maxLim.x, resizeBalance.x);
	//      fitToLimits(bounds.a.y, bounds.b.y, minLim.y, maxLim.y, resizeBalance.y);
	minSize, maxSize := actual.SizeLimits()
	v.fitToLimits(&newBounds.A.X, &newBounds.B.X, minSize.X, maxSize.X, &v.resizeBalance.X)
	v.fitToLimits(&newBounds.A.Y, &newBounds.B.Y, minSize.Y, maxSize.Y, &v.resizeBalance.Y)

	*bounds = newBounds
}

// moveToHelper is an internal helper for types implementing MoveTo
// Matches C++ TView::moveTo (calls locate)
func (v *TViewCore) moveToHelper(actual TView, x, y int) {
	size := v.bounds.Size()
	actual.Locate(TRect{
		A: TPoint{X: x, Y: y},
		B: TPoint{X: x + size.X, Y: y + size.Y},
	})
}

// growToHelper is an internal helper for types implementing GrowTo
// Matches C++ TView::growTo (calls locate)
func (v *TViewCore) growToHelper(actual TView, x, y int) {
	bounds := v.bounds
	bounds.B.X = bounds.A.X + x
	bounds.B.Y = bounds.A.Y + y
	actual.Locate(bounds)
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
	LogDebug("selectWithHierarchy: Called for %T with mode=%d, owner=%T", actual, mode, v.owner)

	// Set the selection state first to prevent recursion issues
	// when MakeFirst removes and re-inserts the view
	v.selectBasic(actual, mode)

	if mode == SelectEnable && (v.options&OfSelectable) != 0 && v.owner != nil {
		if (v.options & OfTopSelect) != 0 {
			LogDebug("selectWithHierarchy: View has OfTopSelect, calling MakeFirst and SetCurrent")
			// For views with OfTopSelect, bring to front AND set as current
			// This ensures proper window activation state management
			actual.MakeFirst()
			// After MakeFirst, re-check if we still have an owner
			// (MakeFirst temporarily removes and re-inserts the view)
			if v.owner != nil {
				// Also call SetCurrent to properly deactivate the previous window
				if group, ok := v.owner.(interface{ SetCurrent(TView) }); ok {
					LogDebug("selectWithHierarchy: Calling SetCurrent on owner %T", v.owner)
					group.SetCurrent(actual)
				}
			} else {
				LogDebug("selectWithHierarchy: Owner became nil after MakeFirst, skipping SetCurrent")
			}
		} else {
			// Use the owner's SetCurrent method with the actual view
			if group, ok := v.owner.(interface{ SetCurrent(TView) }); ok {
				LogDebug("selectWithHierarchy: Calling SetCurrent on owner %T", v.owner)
				group.SetCurrent(actual)
			}
		}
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

// DrawCursor updates the cursor position if the view is focused
// Matches C++ TView::drawCursor (tview.cpp:368-372)
// This is a non-virtual service method (NOT part of customization API)
func (v *TViewCore) DrawCursor() {
	if v.GetState(SfFocused) {
		v.ResetCursor()
	}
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
// Note: This is called by concrete types, not directly on TViewCore
// The concrete type should pass itself as the actual view
func (v *TViewCore) WriteBuf(x, y, w, h int, buf *TDrawBuffer) {
	// This shouldn't be called directly - concrete types should call writeBufHelper
	// For backwards compatibility, we'll do direct writes without shadow support
	if buf == nil {
		return
	}
	LogDebug("WriteBuf: WARNING - called directly on TViewCore, shadows disabled")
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

// writeBufHelper is the internal helper that handles shadow-aware writing
func (v *TViewCore) writeBufHelper(actual TView, x, y, w, h int, buf *TDrawBuffer) {
	if buf == nil {
		return
	}
	LogDebug("WriteBuf: view at (%d,%d), writing at offset (%d,%d) size (%d,%d)",
		v.origin.X, v.origin.Y, x, y, w, h)

	// Use the new write path with shadow/occlusion detection
	// Process row by row
	data := buf.GetData()
	for row := 0; row < h; row++ {
		if row*w >= len(data) {
			break
		}

		// Create a temporary buffer for this row
		rowBuf := NewTDrawBuffer(w)
		rowData := rowBuf.GetData()
		for col := 0; col < w && col < len(rowData); col++ {
			idx := row*w + col
			if idx < len(data) {
				rowData[col] = data[idx]
			}
		}

		// Write the row through the new TVWrite system
		// This will handle shadows and occlusion
		WriteView(x, y+row, w, rowBuf, actual)
	}
}

// WriteChar writes a single character with attributes at the specified position
// Note: Concrete types should call writeCharHelper to get shadow support
func (v *TViewCore) WriteChar(x, y int, ch rune, attr TColorAttr) {
	// This is the fallback that doesn't support shadows
	// Concrete types will override this to call writeCharHelper
	v.writeCharDirect(x, y, ch, attr)
}

// writeCharHelper uses the TVWrite system for shadow/occlusion support
func (v *TViewCore) writeCharHelper(actual TView, x, y int, ch rune, attr TColorAttr) {
	// Create a single-cell buffer and write through TVWrite system
	buf := NewTDrawBuffer(1)
	buf.GetData()[0] = TScreenCell{Ch: ch, Attr: attr}

	// Use WriteView directly to avoid recursion
	// This goes through the TVWrite system for shadow/occlusion checking
	WriteView(x, y, 1, buf, actual)
}

// writeCharDirect writes directly without shadow checking (old behavior)
func (v *TViewCore) writeCharDirect(x, y int, ch rune, attr TColorAttr) {
	// OLD CODE - bypassed shadow system:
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

	// If this view is selectable and now visible, reset current in owner
	// This matches C++ behavior where TView::show() calls owner->resetCurrent()
	if (v.options & OfSelectable) != 0 && v.owner != nil {
		LogDebug("showHelper: View %T is selectable, calling ResetCurrent on owner %T", actual, v.owner)
		v.owner.ResetCurrent()
	}
}

// hideHelper is an internal helper for types implementing Hide
func (v *TViewCore) hideHelper(actual TView) {
	actual.SetState(SfVisible, false)
}


// Locate moves and resizes the view to the specified bounds with size limits enforcement
// locateHelper is an internal helper for types implementing Locate
// The actual parameter should be the concrete type (TWindow, TButton, etc.)
// Matches C++ TView::locate (tview.cpp:583-603)
func (v *TViewCore) locateHelper(actual TView, bounds TRect) {
	// Get size limits
	minSize, maxSize := actual.SizeLimits()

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

	// Save old bounds BEFORE changing
	// Matches C++: TRect r = getBounds();
	oldBounds := v.bounds
	LogDebug("locateHelper: %T old bounds=%v, requested bounds=%v", actual, oldBounds, bounds)

	// Set the new bounds
	// Matches C++: (done inside changeBounds via setBounds)
	newBounds := TRect{
		A: bounds.A,
		B: TPoint{
			X: bounds.A.X + width,
			Y: bounds.A.Y + height,
		},
	}

	// Check if bounds actually changed
	// Matches C++: if( bounds != r )
	if newBounds.Equals(oldBounds) {
		LogDebug("locateHelper: %T bounds unchanged, returning", actual)
		return
	}

	LogDebug("locateHelper: %T new bounds=%v (after size limits)", actual, newBounds)

	// Notify of bounds change and redraw at new position
	// Matches C++: changeBounds( bounds );
	// NOTE: Do NOT update v.bounds/v.size here - ChangeBounds will do it via SetBounds
	// This ensures changeBoundsHelper can calculate the correct delta (new size - OLD size)
	LogDebug("locateHelper: %T calling ChangeBounds(%v)", actual, newBounds)
	actual.ChangeBounds(newBounds)

	// Clear the old area by redrawing background/other views
	// Matches C++: if( owner != 0 && (state & sfVisible) != 0 ) { drawUnderRect( r, 0 ); }
	if v.owner != nil && v.GetState(SfVisible) {
		clearRect := oldBounds

		// Only union with new bounds if we have a shadow
		// Matches C++: if( (state & sfShadow) != 0 ) r.Union(bounds);
		if v.GetState(SfShadow) {
			clearRect.Union(newBounds)
			clearRect.B.X += ShadowSize.X
			clearRect.B.Y += ShadowSize.Y
		}

		// Redraw background/other views in the old area to clear it
		LogDebug("locateHelper: %T calling DrawUnderRect to clear old area %v", actual, clearRect)
		actual.DrawUnderRect(clearRect, nil)
	} else {
		LogDebug("locateHelper: %T NOT calling DrawUnderRect (owner=%v, visible=%v)",
			actual, v.owner != nil, v.GetState(SfVisible))
	}
}

// GetOptions returns the view's options
func (v *TViewCore) GetOptions() uint16 {
	return uint16(v.options)
}

// GetNext returns the raw next pointer in the circular list
// This maintains the circular structure, unlike NextView() which breaks it for iteration
func (v *TViewCore) GetNext() TView {
	return v.next
}

// nextViewHelper provides C++ compatible iteration for concrete types
// This helper must be called by concrete types with the actual view as parameter
// Matches C++ TView::nextView() from tview.cpp:656-662
func (v *TViewCore) nextViewHelper(actual TView) TView {
	// C++ implementation:
	// if( this == owner->last )
	//     return 0;
	// else
	//     return next;

	// Debug: log each call to help diagnose infinite loops
	var ownerLast interface{}
	if v.owner != nil {
		ownerLast = v.owner.Last()
	}
	LogDebug("nextViewHelper: called for %T (actual=%p), owner=%T, owner.Last()=%T, v.next=%T",
		actual, actual, v.owner, ownerLast, v.next)

	// Returns nil when this is the last view in the owner's list
	// This breaks the circular list for iteration purposes
	if v.owner != nil && actual == v.owner.Last() {
		LogDebug("nextViewHelper: returning nil because actual == owner.Last()")
		return nil
	}

	// Additional safety check: if next points to self, break the loop
	// This can happen when a view is alone in its container
	if v.next == actual {
		LogDebug("nextViewHelper: returning nil because v.next == actual (self-reference)")
		return nil
	}

	LogDebug("nextViewHelper: returning v.next = %T", v.next)
	return v.next
}

// prev returns the previous view in the circular list (always returns a valid view)
// This is an internal method that maintains the circular list structure
// Matches C++ TView::prev() from tview.cpp:669-675
func (v *TViewCore) prev(actual TView) TView {
	// C++ implementation:
	// TView* res = this;
	// while( res->next != this )
	//     res = res->next;
	// return res;

	// Start at actual and traverse forward until we find the node whose next points to actual
	res := actual
	for res.GetNext() != actual {
		res = res.GetNext()
		if res == nil {
			// Safety check - broken list (GetNext should never return nil in a circular list)
			return nil
		}
	}
	return res
}

// prevViewHelper provides the PrevView logic for concrete types
// Matches C++ TView::prevView() from tview.cpp:677-683
func (v *TViewCore) prevViewHelper(actual TView) TView {
	// C++ implementation:
	// if( this == owner->first() )
	//     return 0;
	// else
	//     return prev();

	if v.owner != nil && actual == v.owner.First() {
		return nil
	}
	// Use the internal prev() method to find predecessor in circular list
	return v.prev(actual)
}


// SetNext sets the next view in the linked list
func (v *TViewCore) SetNext(next TView) {
	v.next = next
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
		deskTop.DrawView()
	}
}



// GetDragMode returns the view's drag mode
func (v *TViewCore) GetDragMode() byte {
	return byte(v.dragMode)
}


// drawViewHelper is a helper method that draws a view if it's exposed and connected to a program
// This matches the C++ TView::drawView() behavior but works correctly with Go interfaces
// The actual parameter must be the concrete view type for proper Draw() behavior
func (v *TViewCore) drawViewHelper(actual TView) {
	if actual == nil {
		return
	}

	// Skip if not exposed
	if !actual.GetState(SfExposed) {
		LogDebug("DrawView: Skipping %T - not exposed (SfExposed=false)", actual)
		return
	}

	// Skip if not connected to a program (avoids drawing during construction)
	if !IsInsertedInProgram(actual) {
		LogDebug("DrawView: Skipping %T - not connected to program yet", actual)
		return
	}

	LogDebug("DrawView: Drawing %T at (%d,%d) size (%d,%d) (SfExposed=true, SfVisible=%v)",
		actual, actual.GetOrigin().X, actual.GetOrigin().Y,
		actual.GetBounds().Size().X, actual.GetBounds().Size().Y,
		actual.GetState(SfVisible))

	// Matches C++ TView::drawView (tview.cpp:409-416)
	actual.Draw()        // Interface dispatch ensures correct Draw() is called
	actual.DrawCursor()  // Update cursor position if focused
}

// drawUnderRectHelper redraws the area under this view within the specified rectangle
// Matches C++ TView::drawUnderRect (tview.cpp:387-392)
// This is used to clear old window positions when a view moves
func (v *TViewCore) drawUnderRectHelper(actual TView, rect TRect, lastView TView) {
	LogDebug("drawUnderRectHelper: Called for %T, rect=%v, lastView=%T", actual, rect, lastView)

	if v.owner == nil {
		LogDebug("drawUnderRectHelper: No owner, returning")
		return
	}

	// Owner must be a TGroup to have clip and DrawSubViews
	ownerGroup, ok := v.owner.(TGroup)
	if !ok {
		LogDebug("drawUnderRectHelper: Owner %T is not a TGroup, returning", v.owner)
		return
	}

	// Save owner's clip region
	// Matches C++: (implicit - save old clip)
	oldClip := ownerGroup.GetClip()
	LogDebug("drawUnderRectHelper: Old clip=%v", oldClip)

	// Intersect with specified rectangle
	// Matches C++: owner->clip.intersect(r)
	newClip := oldClip
	newClip.Intersect(rect)
	ownerGroup.SetClip(newClip)
	LogDebug("drawUnderRectHelper: New clip=%v (after intersect with rect)", newClip)

	// Redraw views AFTER this one in the clipped area to clear the old position
	// Matches C++: owner->drawSubViews(nextView(), lastView)
	// Note: Use GetNext() not NextView() - GetNext() returns the raw circular pointer
	// When this window is last/topmost, GetNext() wraps to first view (background)
	// This allows DrawSubViews to redraw background and other windows behind this one
	nextView := actual.GetNext()
	LogDebug("drawUnderRectHelper: Will redraw from nextView=%T to lastView=%T", nextView, lastView)
	ownerGroup.DrawSubViews(nextView, lastView)

	// Restore original clip
	// Matches C++: owner->clip = owner->getExtent()
	ownerGroup.SetClip(oldClip)
	LogDebug("drawUnderRectHelper: Restored clip to %v", oldClip)
}

// drawShow implements the two-phase update when a view is shown
// Phase 1: Draw the view itself (receives shadows from views in front)
// Phase 2: Update views behind (apply our shadow to them)
// Matches C++ TView::drawShow (tview.cpp:380-390)
func (v *TViewCore) drawShow(actual TView, lastView TView) {
	LogDebug("drawShow: Called for %T, lastView=%T", actual, lastView)

	// Phase 1: Draw the view itself
	// Matches C++: drawView()
	actual.DrawView()

	// Phase 2: If we cast a shadow, update views behind us
	// Matches C++: if( (state & sfShadow) != 0 ) drawUnderView( True, lastView );
	if actual.GetState(SfShadow) {
		LogDebug("drawShow: Calling drawUnderView for shadowed view %T", actual)
		v.drawUnderView(actual, true, lastView)
	}
}

// drawHide redraws the area previously occupied by this view
// Matches C++ TView::drawHide (tview.cpp:374-378)
func (v *TViewCore) drawHide(actual TView, lastView TView) {
	LogDebug("drawHide: Called for %T, lastView=%T", actual, lastView)

	// Matches C++: drawCursor()
	actual.DrawCursor()

	// Matches C++: drawUnderView(Boolean(state & sfShadow), lastView)
	v.drawUnderView(actual, actual.GetState(SfShadow), lastView)
}

// drawUnderView redraws the area under this view, optionally including shadow area
// Matches C++ TView::drawUnderView (tview.cpp:399-407)
func (v *TViewCore) drawUnderView(actual TView, doShadow bool, lastView TView) {
	LogDebug("drawUnderView: Called for %T, doShadow=%v, lastView=%T", actual, doShadow, lastView)

	// Get view's bounds
	r := actual.GetBounds()

	// If including shadow, extend bounds by shadow size
	// Matches C++ lines 397-398: if (doShadow != False) r.b += shadowSize;
	if doShadow {
		r.B.X += ShadowSize.X
		r.B.Y += ShadowSize.Y
	}

	// Redraw the area under the view
	// Matches C++: drawUnderRect( r, lastView );
	v.drawUnderRectHelper(actual, r, lastView)
}

// makeFirstHelper moves a view to be first in the owner's view list
// Equivalent to C++ TView::makeFirst()
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// Despite its confusing name, MakeFirst brings the window to the TOP of the window stack!
// - In C++ TurboVision, makeFirst() calls putInFrontOf(owner->first())
// - Due to how insertView works (Target = Target->prev()), this actually makes it the new last (top)
// - This is used when windows with ofTopSelect are clicked - they come to the front
// - The name is misleading but the behavior is: bring window to front/top
//
// Example: If you have windows A, B, C stacked (C on top), calling MakeFirst(A)
//          results in A coming to the top: B, C, A (top)
func (v *TViewCore) makeFirstHelper(actual TView) {
	// Try to get window number for better debugging
	windowInfo := ""
	if w, ok := actual.(*TWindow); ok {
		windowInfo = fmt.Sprintf(" (Window %d '%s')", w.Number, w.Title)
	}
	LogDebug("makeFirstHelper: Called for %T%s", actual, windowInfo)
	if actual == nil || actual.GetOwner() == nil {
		LogDebug("makeFirstHelper: View or owner is nil, returning")
		return
	}

	// Match C++ behavior: putInFrontOf(owner->first())
	// This will make the window the new last (topmost) due to how insertBefore works
	if group, ok := actual.GetOwner().(TGroup); ok {
		first := group.First()
		LogDebug("makeFirstHelper: Calling PutInFrontOf with first=%T", first)
		actual.PutInFrontOf(first)
	} else {
		LogDebug("makeFirstHelper: Owner is not a TGroup")
	}
}


// putInFrontOfHelper moves a view in front of the target view in the drawing order
// Equivalent to C++ TView::putInFrontOf()
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// This function matches the C++ behavior where:
// - If target == nil: Move view to END of list (become "last" = topmost window)
// - If target == First(): Due to C++ insertView doing Target=Target->prev(),
//   this actually makes the view the new last (topmost)!
// - Otherwise: Position view before target in the drawing order
//
// Drawing order goes: first → last (bottom to top of window stack)
//
// Examples:
// - PutInFrontOf(window, nil) → window becomes topmost (last in list, drawn last, covers all)
// - PutInFrontOf(window, group.First()) → window becomes topmost (due to circular list mechanics)
// - PutInFrontOf(A, B) → A is positioned to be drawn just before B
func (v *TViewCore) putInFrontOfHelper(actual TView, target TView) {
	LogDebug("putInFrontOfHelper: Called with actual=%T, target=%T", actual, target)
	if actual == nil || actual.GetOwner() == nil || target == actual {
		LogDebug("putInFrontOfHelper: Early return - invalid parameters")
		return
	}

	// Skip if we're already in front of target (no change needed)
	// "In front of" means we come before target in the list (actual.next == target)
	if target != nil && actual.NextView() == target {
		LogDebug("putInFrontOfHelper: View %T is already in front of target %T (actual.next=%T), no change needed",
			actual, target, actual.NextView())
		return
	}

	// Check if target is nil (move to end) or has same owner
	if target != nil && target.GetOwner() != actual.GetOwner() {
		LogDebug("putInFrontOfHelper: Target has different owner, returning")
		return
	}

	// Get the group for manipulation
	group, ok := actual.GetOwner().(TGroup)
	if !ok {
		LogDebug("putInFrontOfHelper: Owner is not a TGroup")
		return
	}

	// Special handling to match C++ behavior:
	// In C++ insertView, when target != nil, it does Target = Target->prev()
	// So putInFrontOf(first()) actually puts it after last (becomes new last/top)
	first := group.First()
	LogDebug("putInFrontOfHelper: group.First() = %T, actual=%T", first, actual)
	if target != nil && target == first {
		LogDebug("putInFrontOfHelper: Target is first, changing to nil to put at end (top)")
		// Match C++ behavior: putting in front of first makes it the new last (top)
		target = nil  // This will make it go to the end (top)
	}

	// Following C++ logic: handle visible vs non-visible differently
	if actual.GetState(SfVisible) {
		// For visible views, need to handle redraw carefully
		// The C++ code does complex redraw optimization here
		// For now, simplified approach: move without hiding
		LogDebug("PutInFrontOf: Moving visible view %T in front of %T", actual, target)

		// Check if this view is current before removing
		// We'll need to restore it as current after re-insertion
		wasCurrent := group.GetCurrent() == actual
		wasSelected := actual.GetState(SfSelected)

		group.Remove(actual)
		group.InsertBefore(actual, target)

		// Make sure it remains visible
		actual.SetState(SfVisible, true)

		// Restore current and selected state if it had them
		// This prevents losing selection during window reordering
		if wasCurrent {
			group.SetCurrent(actual)
		}
		// Only restore selected state if it's not already set
		// (it may have been set by SetCurrent above)
		if wasSelected && !actual.GetState(SfSelected) {
			actual.SetState(SfSelected, true)
		}

		// If selectable, might need to reset cursor
		if actual.GetOptions()&OfSelectable != 0 {
			group.ResetCursor()
		}

		// Redraw the group
		if group.GetState(SfVisible) {
			group.DrawView()
		}
	} else {
		// For non-visible views, just reorder
		group.Remove(actual)
		group.InsertBefore(actual, target)
	}
}

