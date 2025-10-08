package tvision

import "fmt"

// TGroupCore is the idiomatic Go base struct for container components
// It embeds TViewCore by value and manages child views using a linked list
type TGroupCore struct {
	TViewCore // Value embedding, not pointer

	// Child management using linked list for O(1) Z-order operations
	// Note: Only 'last' is stored, 'first' is calculated as last->next (matches C++)
	last    TView // Last child (front of Z-order)
	current TView // Currently focused child

	// Event processing
	phase  EventPhase // Current event processing phase
	buffer []rune     // Drawing buffer for optimization

	// Layout management
	clip     TRect       // Clipping rectangle for drawing (matches C++ TGroup::clip)
	EndState CommandCode // Command that ended modal state (CmOK, CmCancel, etc.)
	lockFlag uint8       // Lock counter for batch operations (prevents redraws)
	removing bool        // Flag to prevent recursive removes

	// Buffer for off-screen composition (used when OfBuffered is set)
	// This matches C++ TGroup::buffer functionality for modal dialogs
	screenBuffer []TScreenCell
}

// EventPhase represents the phase of event processing
type EventPhase uint8

const (
	PhaseNone EventPhase = iota
	PhaseFocusing
	PhasePositional
)

// Boilerplate templates for types that embed TGroupCore
// These templates are used by gen_boilerplate_auto.go to generate interface methods
// Note: TGroupCore types inherit all TViewCore templates plus these overrides/additions
//

// boilerplate:Remove
// func (receiver *Type) Remove(view TView) {
//     receiver.removeHelper(receiver, view)
// }
//
// boilerplate:Insert
// func (receiver *Type) Insert(view TView) {
//     receiver.insertHelper(receiver, view)
// }
//
// boilerplate:InsertBefore
// func (receiver *Type) InsertBefore(view, before TView) {
//     receiver.insertBeforeHelper(receiver, view, before)
// }
//
// boilerplate:Unlock
// func (receiver *Type) Unlock() {
//     receiver.unlockHelper(receiver)
// }
//
// boilerplate:ExecView
// func (receiver *Type) ExecView(view TView) <-chan CommandCode {
//     return receiver.execViewHelper(receiver, view)
// }
//
// boilerplate:DrawSubViews
// func (receiver *Type) DrawSubViews(start, end TView) {
//     receiver.drawSubViewsHelper(receiver, start, end)
// }
//
// boilerplate:Redraw
// func (receiver *Type) Redraw() {
//     receiver.redrawHelper(receiver)
// }
//
// boilerplate:ResetCurrent
// func (receiver *Type) ResetCurrent() {
//     receiver.resetCurrentHelper(receiver)
// }
//
// boilerplate:Select
// func (receiver *Type) Select(mode SelectMode) {
//     receiver.selectWithHierarchy(receiver, mode)
// }

// NewTGroupCore creates a new TGroupCore with the given bounds
func NewTGroupCore(bounds TRect) TGroupCore {
	viewCore := NewTViewCore(bounds)
	g := TGroupCore{
		TViewCore: viewCore,
		last:      nil,
		phase:     PhaseNone,
		clip:      viewCore.GetExtent(), // Matches C++ TGroup::TGroup line 32: clip = getExtent()
	}
	// Matches C++ TGroup::TGroup line 31: options |= ofSelectable | ofBuffered
	g.options |= OfSelectable | OfBuffered
	return g
}

// Select is NOT implemented by TGroupCore - each group type must implement it
// This ensures types like TWindow, TDialog pass the correct view to helpers

// ChangeBounds updates the group's bounds and resizes all children
// Matches C++ TGroup::changeBounds (tgroup.cpp:78-98)
func (g *TGroupCore) changeBoundsHelper(bounds TRect) {
	LogDebug("TGroupCore.changeBoundsHelper: Called for TGroupCore at %p, current size=%v, new bounds=%v",
		g, g.size, bounds)

	// Calculate size delta BEFORE calling setBounds
	// Matches C++: d.x = (bounds.b.x - bounds.a.x) - size.x
	delta := TPoint{
		X: bounds.Size().X - g.size.X,
		Y: bounds.Size().Y - g.size.Y,
	}

	LogDebug("TGroupCore.changeBoundsHelper: Size delta=%v", delta)

	if delta.X == 0 && delta.Y == 0 {
		// No size change - just update bounds and redraw
		// Matches C++: setBounds(bounds); drawView();
		LogDebug("TGroupCore.changeBoundsHelper: No size change, just updating position")
		g.SetBounds(bounds)
		// DrawView will be called by generated public method
		return
	}

	// Size changed - update bounds and resize all children
	// Matches C++: setBounds(bounds); clip = getExtent(); getBuffer(); lock(); forEach(doCalcChange, &d); unlock();
	LogDebug("TGroupCore.changeBoundsHelper: Size changed, resizing children")
	g.SetBounds(bounds)
	g.clip = g.GetExtent()
	// Note: C++ calls getBuffer() here to allocate screen buffer
	// Go port handles buffering differently via terminal abstraction
	g.Lock()
	current := g.First() // Calculate first from last->next (matches C++)
	childNum := 0
	for current != nil {
		// Calculate new bounds for this child based on its grow mode
		childBounds := current.GetBounds()
		LogDebug("TGroupCore.changeBoundsHelper: Child %d (%T) old bounds=%v", childNum, current, childBounds)
		current.CalcBounds(&childBounds, delta)
		LogDebug("TGroupCore.changeBoundsHelper: Child %d (%T) new bounds=%v (after CalcBounds)", childNum, current, childBounds)
		// Update the child's bounds
		current.ChangeBounds(childBounds)
		current = current.NextView()
		childNum++
	}
	// Unlock: decrement lock flag
	// Note: We can't call g.Unlock() here because it needs polymorphic dispatch
	// The generated ChangeBounds() method will call DrawView() after this returns
	if g.lockFlag > 0 {
		g.lockFlag--
	}
	LogDebug("TGroupCore.changeBoundsHelper: Done resizing children")
}

// insertCore performs the actual insertion logic without setting owner
// This is used by InsertView helper which sets the proper owner
func (g *TGroupCore) insertCore(view TView) {
	// Matches C++ TGroup::insertView (when Target == null)
	// Maintains circular singly linked list
	LogDebug("insertCore: Adding view %T to TGroupCore at %p, current last=%T", view, g, g.last)

	if g.last == nil {
		// Empty list: create initial self-reference circle
		// C++: p->next = p; last = p;
		view.SetNext(view)
		g.last = view
	} else {
		// Insert at end (becomes new last)
		// C++: p->next = last->next;  // p points to first
		//      last->next = p;        // last points to p
		//      last = p;              // p becomes new last

		view.SetNext(g.last.GetNext()) // New view points to first (last->next)
		g.last.SetNext(view)           // Old last points to new view
		g.last = view                  // New view becomes the last
	}

	// Note: Owner is NOT set here - that's handled by InsertView

	// Don't automatically select/focus/draw views during insertCore
	// The C++ insertBefore() calls hide() then show() which triggers resetCurrent()
	// This is handled in insertBeforeHelper, not here in insertCore
}

// removeHelper is an internal helper for types implementing Remove
// The actual parameter should be the concrete type (TWindow, TDialog, etc.)
// NOTE: There is deliberately NO Remove method on TGroupCore to force all embedders
// to implement it and pass the actual type to this helper
func (g *TGroupCore) removeHelper(actual TGroup, view TView) {
	if view == nil {
		LogDebug("TGroupCore.removeHelper: Called with nil view")
		return
	}

	// Prevent recursive removes
	if g.removing {
		LogDebug("TGroupCore.removeHelper: Preventing recursive remove")
		return
	}
	g.removing = true
	defer func() { g.removing = false }()
	// Note: We can't reliably check ownership because the owner is set to the
	// containing interface (e.g., *TApplication) while g is the embedded TGroupCore.
	// Just verify the view is actually in our list by checking if it has proper links
	if view.GetOwner() == nil {
		LogDebug("TGroupCore.Remove: View has no owner")
		return
	}

	// Additional safety: verify this view is actually in our list
	found := false
	for v := g.First(); v != nil; v = v.NextView() {
		if v == view {
			found = true
			break
		}
	}
	if !found {
		LogDebug("TGroupCore.Remove: View %T not found in this group's children", view)
		return
	}

	LogDebug("TGroupCore.Remove: Removing view %T from group", view)

	// If removing current, need to update current
	// But only if this is a permanent removal, not a temporary one for reordering
	wasCurrent := g.current == view
	if wasCurrent {
		LogDebug("TGroupCore.removeHelper: Current is being removed")
		// Temporarily clear current to avoid issues during removal
		g.current = nil
	}

	// Update circular singly-linked list pointers
	// Matches C++ TGroup::removeView exactly
	if g.last != nil {
		// Find predecessor by traversing the circular list
		// CRITICAL: Must traverse the circular list manually, NOT use PrevView()
		// PrevView() returns nil for first view (line 976 in tview_core.go), but we need
		// the actual predecessor to update the circular list properly!
		// This matches C++ prev() behavior which always returns the predecessor.
		prev := view
		for prev.GetNext() != view {
			prev = prev.GetNext()
			if prev == nil {
				// Safety: broken list
				LogDebug("removeHelper: ERROR - encountered nil during prev traversal")
				return
			}
		}

		// CRITICAL: Use GetNext() not NextView() - we need the raw circular pointer!
		// C++ uses p->next directly (line 30, 32), not nextView() method
		// NextView() returns nil for last view, breaking the circular list logic
		next := view.GetNext()

		if prev != nil {
			// C++: s->next = p->next;
			prev.SetNext(next)
		} else {
			LogDebug("removeHelper: WARNING - prev is nil for view %T, this shouldn't happen in a circular list", view)
		}

		// C++: if (p == last) last = (p == p->next) ? 0 : s;
		if g.last == view {
			if view == next {
				// Only child - list becomes empty
				g.last = nil
			} else {
				// Predecessor becomes new last
				g.last = prev
			}
		}
	}

	// Clear view's pointer
	view.SetNext(nil)
	view.SetOwner(nil)
	view.SetState(SfFocused, false)

	// Redraw area where view was (DrawView will check if connected to program)
	if actual.GetState(SfVisible) {
		actual.DrawView()
	}
}

// insertBeforeHelper is an internal helper for types implementing InsertBefore
// The actual parameter should be the concrete type (TWindow, TDialog, etc.)
// NOTE: There is deliberately NO InsertBefore method on TGroupCore to force all embedders
// to implement it and pass the actual type to this helper
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// - "first" = first window inserted (bottom of stack, drawn first, behind all others)
// - "last" = last window inserted (top of stack, drawn last, covers all earlier windows)
// - New windows get inserted on top of each other (become the new "last")
// - Drawing order: first → last (bottom to top of window stack)
//
// When before == nil: Insert at END of list (make view the new "last" = topmost window)
// When before != nil: Insert before the specified view in the Z-order
func (g *TGroupCore) insertBeforeHelper(actual TGroup, view, before TView) {
	LogDebug("insertBeforeHelper: Called with view=%T, before=%T", view, before)
	if view == nil {
		return
	}

	// Save state and hide the view (matching C++ tgroup.cpp:400)
	// This ensures show() logic fires and calls resetCurrent()
	wasVisible := view.GetState(SfVisible)
	wasActive := view.GetState(SfActive)
	view.Hide()

	// Handle inserting at end (nil target = make it topmost/last)
	if before == nil {
		LogDebug("insertBeforeHelper: Inserting %T at end (topmost position)", view)
		// Just use insertCore which handles circular list correctly
		g.insertCore(view)
		view.SetOwner(actual)

		// Restore visibility state by calling show() (matching C++ tgroup.cpp:402-403)
		// This triggers resetCurrent() if the view is selectable
		if wasVisible {
			view.Show()
		}

		// Restore active state if it was set
		if wasActive {
			view.SetState(SfActive, true)
		}
		return
	}

	// Validate that 'before' belongs to this group
	if before.GetOwner() != actual {
		LogDebug("insertBeforeHelper: 'before' view %T does not belong to this group, aborting", before)
		return
	}

	// Insert view before 'before' in the circular singly-linked list
	// Find predecessor by traversing the list using GetNext() which maintains the circle
	var prev TView = g.last // Start from last
	LogDebug("insertBeforeHelper: Finding predecessor, starting from last=%T, looking for before=%T", g.last, before)
	if prev != nil {
		LogDebug("insertBeforeHelper: last.GetNext()=%T", prev.GetNext())
		// Traverse the circular list to find the predecessor
		for prev.GetNext() != before {
			prev = prev.GetNext()
			LogDebug("insertBeforeHelper: Traversing, prev=%T, prev.GetNext()=%T", prev, prev.GetNext())
			if prev == g.last {
				// We've gone full circle without finding 'before'
				LogDebug("insertBeforeHelper: 'before' view %T not found in list", before)
				return
			}
		}
	}

	if prev == nil {
		LogDebug("insertBeforeHelper: Failed to find predecessor for %T", before)
		return
	}

	LogDebug("insertBeforeHelper: Found predecessor=%T for before=%T", prev, before)
	LogDebug("insertBeforeHelper: Setting view.next=%T, prev.next=%T", before, view)
	view.SetNext(before)
	prev.SetNext(view)
	LogDebug("insertBeforeHelper: After linking, view.GetNext()=%T, prev.GetNext()=%T", view.GetNext(), prev.GetNext())

	// IMPORTANT: Do NOT update 'last' when inserting before an existing view!
	// C++ only updates 'last' when Target==0 (inserting at very end, nil)
	// When inserting before first(), 'last' stays pointing to the oldest view (bottom/back)
	// The newly inserted view goes between 'last' and 'first()', becoming the NEW first() (top/front)
	// Example: Background alone, insert Window before first():
	//   Before: last=Background, first()=Background
	//   After:  last=Background (unchanged), first()=last.next=Window (NEW top!)
	//   Result: Window is on TOP, Background stays at BOTTOM ✓

	// Note: We don't need to update g.first - it's calculated from last->next
	// The circular list is now: ... -> prev -> view -> before -> ...

	// Set owner to actual group
	view.SetOwner(actual)

	LogDebug("insertBeforeHelper: Successfully inserted %T before %T", view, before)

	// Restore visibility state by calling show() (matching C++ tgroup.cpp:402-403)
	// This triggers resetCurrent() if the view is selectable
	if wasVisible {
		view.Show()
	}

	// Restore active state if it was set
	if wasActive {
		view.SetState(SfActive, true)
	}
}

// forEachChild is an internal helper that properly iterates the circular list
func (g *TGroupCore) forEachChild(fn func(TView)) {
	// Match C++ TGroup::forEach behavior exactly:
	// - Iterate from first to last (inclusive)
	// - Pre-capture next pointer before calling function
	// - This makes iteration safe against insertions/removals

	if g.last == nil {
		return
	}

	// Start from first (which is last->next in circular list)
	temp := g.First()
	if temp == nil {
		return
	}

	// C++ captures termination point to handle insertions
	term := g.last

	// C++ style: capture next BEFORE calling function
	for {
		next := temp.GetNext() // Capture next before callback
		fn(temp)
		if temp == term {
			break // Stop after processing original last
		}
		temp = next
	}
}

// ForEach iterates over all child views
func (g *TGroupCore) ForEach(fn func(TView)) {
	g.forEachChild(fn)
}

// IndexOf returns the index of a child view, or -1 if not found
func (g *TGroupCore) IndexOf(view TView) int {
	i := 0
	found := -1
	g.forEachChild(func(v TView) {
		if v == view {
			found = i
		}
		i++
	})
	return found
}

// At returns the child at the given index, or nil if out of bounds
func (g *TGroupCore) At(index int) TView {
	if index < 0 {
		return nil
	}
	i := 0
	var result TView
	g.forEachChild(func(v TView) {
		if i == index {
			result = v
		}
		i++
	})
	return result
}

// Count returns the number of children
func (g *TGroupCore) Count() int {
	count := 0
	g.forEachChild(func(v TView) {
		count++
	})
	return count
}

// First returns the first child inserted (bottom of window stack, drawn first, behind all others)
// In DOS/TurboVision semantics: "first" = first window inserted = bottom of Z-order
// Matches C++ TGroup::first(): returns last->next (or nil if no children)
func (g *TGroupCore) First() TView {
	if g.last == nil {
		return nil
	}
	return g.last.GetNext()
}

// Last returns the last child inserted (top of window stack, drawn last, covers all earlier windows)
// In DOS/TurboVision semantics: "last" = last window inserted = top of Z-order
func (g *TGroupCore) Last() TView {
	return g.last
}

// GetCurrent returns the currently focused child
func (g *TGroupCore) GetCurrent() TView {
	return g.current
}

// GetBuffer returns the group's screen buffer for off-screen composition
// Returns nil if the group doesn't have the OfBuffered option set
func (g *TGroupCore) GetBuffer() []TScreenCell {
	// Check if group has OfBuffered option
	if (g.options & OfBuffered) == 0 {
		return nil
	}

	// Calculate required buffer size based on current bounds
	size := g.bounds.Size()
	requiredSize := size.X * size.Y

	// Allocate or reallocate buffer if size changed
	if g.screenBuffer == nil || len(g.screenBuffer) != requiredSize {
		if g.screenBuffer == nil {
			LogDebug("GetBuffer: Allocating buffer for group, bounds=%v, size=%v", g.bounds, size)
		} else {
			LogDebug("GetBuffer: Reallocating buffer for group, old size=%d, new size=%d (bounds=%v)",
				len(g.screenBuffer), requiredSize, g.bounds)
		}

		if requiredSize > 0 {
			// Allocate new buffer
			g.screenBuffer = make([]TScreenCell, requiredSize)
			LogDebug("GetBuffer: Allocated buffer of size %d", len(g.screenBuffer))
		} else {
			g.screenBuffer = nil
		}
	}

	return g.screenBuffer
}

// SetCurrent sets the currently focused child
func (g *TGroupCore) SetCurrent(view TView) {
	LogDebug("SetCurrent: Called with view=%T (ptr=%p), current=%T (ptr=%p)", view, view, g.current, g.current)
	if view == g.current {
		LogDebug("SetCurrent: View %T (ptr=%p) is already current", view, view)
		// Even if it's already current, make sure it's selected if selectable
		// This fixes the issue where a window can be current but not selected
		if view != nil && (view.GetOptions()&OfSelectable) != 0 && !view.GetState(SfSelected) {
			LogDebug("SetCurrent: Current view is not selected, selecting it now")
			view.SetState(SfSelected, true)
		}
		return
	}

	// Unfocus old current
	if g.current != nil {
		LogDebug("SetCurrent: Deselecting old current %T (ptr=%p)", g.current, g.current)
		g.current.SetState(SfFocused, false)
		// For selectable views (like windows), also deselect the old current
		// This ensures only one window is selected at a time
		if (g.current.GetOptions() & OfSelectable) != 0 {
			LogDebug("SetCurrent: Old current is selectable, removing SfSelected")
			g.current.SetState(SfSelected, false)
		}
	} else {
		LogDebug("SetCurrent: No old current to deselect")
	}

	// Set new current
	g.current = view
	LogDebug("SetCurrent: New current set to %T (ptr=%p)", view, view)

	// Focus new current if we have focus
	if view != nil && g.GetState(SfFocused) {
		LogDebug("SetCurrent: Group has focus, focusing new current")
		view.SetState(SfFocused, true)
	}

	// For selectable views (like windows), also select the new current
	// This ensures the new window becomes active and shows double-line frame
	if view != nil && (view.GetOptions()&OfSelectable) != 0 {
		LogDebug("SetCurrent: New current is selectable, setting SfSelected")
		view.SetState(SfSelected, true)
	}
}

// SelectNext focuses the next selectable child
func (g *TGroupCore) SelectNext() {
	first := g.First() // Calculate from last->next
	if first == nil {
		return
	}

	// Start from current or first
	start := g.current
	if start == nil {
		start = first
	} else {
		start = start.NextView()
		if start == nil {
			start = first // Wrap around
		}
	}

	// Look for next selectable view
	// C++ checks: (sfVisible && !sfDisabled) && ofSelectable
	for view := start; view != nil; view = view.NextView() {
		if view.GetState(SfVisible) && !view.GetState(SfDisabled) &&
			(view.GetOptions()&OfSelectable) != 0 {
			g.SetCurrent(view)
			return
		}
	}

	// Wrap around and check from beginning
	for view := first; view != start; view = view.NextView() {
		if view != nil && view.GetState(SfVisible) && !view.GetState(SfDisabled) &&
			(view.GetOptions()&OfSelectable) != 0 {
			g.SetCurrent(view)
			return
		}
	}
}

// SelectPrev focuses the previous selectable child
func (g *TGroupCore) SelectPrev() {
	if g.First() == nil {
		return
	}

	// Start from current or last
	start := g.current
	if start == nil {
		start = g.last
	} else {
		start = start.PrevView()
		if start == nil {
			start = g.last // Wrap around
		}
	}

	// Look for previous selectable view
	// Need to handle circular list properly - iterate until we come back to start
	// C++ checks: (sfVisible && !sfDisabled) && ofSelectable
	if start != nil {
		view := start
		for {
			if view.GetState(SfVisible) && !view.GetState(SfDisabled) &&
				(view.GetOptions()&OfSelectable) != 0 {
				g.SetCurrent(view)
				return
			}
			view = view.PrevView()
			if view == start {
				// We've checked all views
				break
			}
		}
	}
}

// handleEventHelper routes events to children for group types
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) handleEventHelper(actual TView, event *TEvent) bool {
	// Matches C++ TGroup::handleEvent behavior:
	// 1. Route focusedEvents (keyboard & command) to current child
	// 2. Route positional events (mouse) to child under mouse
	// 3. Route broadcast events to all children

	// Handle focusedEvents (EvKeyboard | EvCommand) - route to current (focused) child
	// WHY: This is how commands from status line reach the active window
	// Matches C++: if (event.what & focusedEvents) { phase=phFocused; doHandleEvent(current); }
	if event.What&FocusedEvents != 0 {
		// Handle special navigation keys first (Tab/Shift-Tab)
		if event.What == EvKeyDown {
			if event.KeyDown.KeyCode == KbTab {
				g.SelectNext()
				return true
			} else if event.KeyDown.KeyCode == KbShiftTab {
				g.SelectPrev()
				return true
			}
		}

		// Route to current (focused) child
		// This is the critical path for EvCommand events (like CmZoom) to reach active window
		if g.current != nil && g.current.GetState(SfVisible) {
			return g.current.HandleEvent(event)
		}
		return false
	}

	// Handle positional events (mouse) - route to child under mouse
	// Matches C++: if (event.what & positionalEvents) { doHandleEvent(firstThat(hasMouse)); }
	if event.What == EvMouseDown || event.What == EvMouseUp {
		// Convert mouse coordinates to local coordinates relative to this group
		localMouse := g.MakeLocal(event.Mouse.Where)

		// Find TOPMOST view containing mouse (last is topmost in z-order)
		// We only have forward pointers, so collect all views and reverse
		var views []TView
		for child := g.First(); child != nil; child = child.NextView() {
			views = append(views, child)
		}

		// Iterate in reverse order (topmost first)
		for i := len(views) - 1; i >= 0; i-- {
			child := views[i]
			if child.GetState(SfVisible) {
				bounds := child.GetBounds()
				if bounds.Contains(localMouse) {
					// Child handles selection/activation itself
					if child.HandleEvent(event) {
						return true
					}
					// Allow clicks to pass through if child doesn't handle
				}
			}
		}
		return false
	}

	// Handle broadcast events - send to all children
	// Matches C++: forEach(doHandleEvent, &hs)
	if event.What == EvBroadcast {
		// Broadcast events should be sent to all child views
		LogDebug("TGroupCore.handleEventHelper: Broadcasting event (Command=%v) to all children", event.Message.Command)
		handled := false
		for child := g.First(); child != nil; child = child.NextView() {
			if child.HandleEvent(event) {
				handled = true
				// Don't break - broadcasts should go to all children
			}
		}
		return handled
	}

	return false
}

// drawHelper renders the group and its children for group types
// The actual parameter must be the concrete group type for proper behavior
// This matches C++ TGroup::draw() behavior exactly
func (g *TGroupCore) drawHelper(actual TGroup) {
	LogDebug("TGroupCore.drawHelper: Drawing group %T with %d children, first=%T, last=%T",
		actual, g.Count(), g.First(), g.last)

	// Match C++ TGroup::draw() logic exactly
	buffer := actual.GetBuffer()

	if buffer == nil {
		// Try to allocate buffer (C++ lines 130-139)
		// For now, we don't auto-allocate buffers like C++ does
		// TDeskTop allocates its own buffer in NewTDeskTop
	}

	if buffer != nil {
		// Has buffer: draw children into buffer then flush it (C++ lines 140-141)
		LogDebug("TGroupCore.drawHelper: Group has buffer, drawing children into it")

		// Debug: Print the order of windows if this is a TDeskTop
		if _, isDesktop := actual.(*TDeskTop); isDesktop && g.First() != nil {
			var order []string
			g.forEachChild(func(child TView) {
				if window, ok := child.(*TWindow); ok {
					order = append(order, fmt.Sprintf("Window%d", window.Number))
				}
			})
			LogDebug("TGroupCore.drawHelper: Window drawing order (bottom to top): %v", order)
		}

		// Draw all children (they will write to our buffer)
		g.lockFlag++
		g.redrawHelper(actual) // Calls drawSubViewsHelper
		g.lockFlag--

		// Flush buffer using WriteBuf (C++ line 141)
		size := actual.GetBounds().Size()
		LogDebug("TGroupCore.drawHelper: Flushing buffer for %T, size=%v", actual, size)

		// Process row by row to match C++ writeBuf behavior
		for y := 0; y < size.Y; y++ {
			// Create a TDrawBuffer for this row
			db := NewTDrawBuffer(size.X)
			for x := 0; x < size.X; x++ {
				idx := y*size.X + x
				if idx < len(buffer) {
					db.MoveChar(x, buffer[idx].Ch, buffer[idx].Attr, 1)
				}
			}

			// Use writeBufHelper directly since we're in TGroupCore
			g.writeBufHelper(actual, 0, y, size.X, 1, db)
		}
		LogDebug("TGroupCore.drawHelper: Finished flushing buffer for %T", actual)
	} else {
		// No buffer: draw children directly with clipping (C++ lines 142-147)
		LogDebug("TGroupCore.drawHelper: Group has no buffer, drawing children directly")

		// Save current clip, set to our clip rect
		oldClip := g.clip
		g.clip = actual.GetClipRect()

		// Draw all children directly (they will write through us to parent)
		g.redrawHelper(actual) // Calls drawSubViewsHelper

		// Restore clip
		g.clip = actual.GetExtent()
		_ = oldClip // We don't actually use nested clips in Go version yet
	}
}

// drawSubViewsHelper draws child views from start to end (exclusive) for group types
// This is crucial for partial redraws when views overlap
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) drawSubViewsHelper(actual TGroup, start, end TView) {
	for view := start; view != end; view = view.NextView() {
		if view == nil {
			break
		}
		view.DrawView()
	}
}

// redrawHelper redraws all child views (calls drawSubViewsHelper from first to nil) for group types
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) redrawHelper(actual TGroup) {
	g.drawSubViewsHelper(actual, g.First(), nil)
}

// setStateHelper handles state changes for groups
// When a group becomes exposed, all its children should also become exposed
func (g *TGroupCore) setStateHelper(actual TGroup, flags StateFlags, enable bool) {
	LogDebug("TGroupCore.setStateHelper: Called for %T with flags=%d, enable=%v", actual, flags, enable)

	// First update our own state using the base view helper
	g.TViewCore.setStateHelper(actual, flags, enable)

	// If we're becoming exposed, expose all children
	LogDebug("TGroupCore.setStateHelper: Checking exposure: flags=%d, SfExposed=%d, flags&SfExposed=%d, enable=%v",
		flags, SfExposed, flags&SfExposed, enable)
	if (flags&SfExposed) != 0 && enable {
		LogDebug("TGroupCore.setStateHelper: Group is becoming exposed, exposing children")
		// Expose all child views using proper circular list iteration
		g.forEachChild(func(child TView) {
			LogDebug("TGroupCore.setStateHelper: Exposing child %T", child)
			child.SetState(SfExposed, true)
		})
	}

	// C++ TGroup::setState propagates focus to current child
	// This creates the focus chain: when a group gets focus, its current child gets focus too
	if (flags&SfFocused) != 0 && g.current != nil {
		LogDebug("TGroupCore.setStateHelper: Propagating SfFocused to current child %T, enable=%v", g.current, enable)
		g.current.SetState(SfFocused, enable)
	}
}

// NOTE: SetState must be implemented by concrete types (TWindow, TDesktop, etc.)
// to pass the correct receiver to setStateHelper

// NOTE: Select must be implemented by concrete types

// NOTE: Focus must be implemented by concrete types

// NOTE: Locate must be implemented by concrete types

// NOTE: DragView must be implemented by concrete types

// NOTE: Show must be implemented by concrete types

// NOTE: Hide must be implemented by concrete types

// NOTE: BlockCursor must be implemented by concrete types

// NOTE: NormalCursor must be implemented by concrete types

// NOTE: ShutDown must be implemented by concrete types

// FindByPoint returns the child view at the given point
func (g *TGroupCore) FindByPoint(p TPoint) TView {
	// Search from last (front) to first (back) for proper Z-order
	for child := g.last; child != nil; child = child.PrevView() {
		if child.GetState(SfVisible) {
			bounds := child.GetBounds()
			if bounds.Contains(p) {
				// If child is a group, recurse
				if group, ok := child.(TGroup); ok {
					// Convert point to child's coordinate system
					childPoint := p.Sub(bounds.A)
					if found := group.FindByPoint(childPoint); found != nil {
						return found
					}
				}
				return child
			}
		}
	}
	return nil
}

// Lock prevents the group from being redrawn during batch operations.
// Multiple calls to Lock can be nested; the group will only redraw
// when all locks are released via Unlock.
func (g *TGroupCore) Lock() {
	// Increment lock counter (works even from 0 since we have buffer)
	g.lockFlag++
}

// IsLocked returns true if the group is currently locked
func (g *TGroupCore) IsLocked() bool {
	return g.lockFlag != 0
}

// unlockHelper is an internal helper for types implementing Unlock
// The actual parameter should be the concrete type (TWindow, TDialog, etc.)
// NOTE: There is deliberately NO Unlock method on TGroupCore to force all embedders
// to implement it and pass the actual type to this helper
func (g *TGroupCore) unlockHelper(actual TGroup) {
	if g.lockFlag > 0 {
		g.lockFlag--
		if g.lockFlag == 0 {
			actual.DrawView()
		}
	}
}

// getGroupCore returns the TGroupCore for internal use
func (g *TGroupCore) getGroupCore() *TGroupCore {
	return g
}

// InsertView inserts a view into a group with proper owner setting
// This ensures the owner is set to the actual group interface (TProgram, TWindow, etc.),
// not the embedded TGroupCore, fixing the event routing chain.
//
// IMPORTANT WINDOW STACKING SEMANTICS (DOS/TurboVision):
// New views are inserted at the END of the list, becoming the "last" (topmost window)!
// - Views are added on TOP of existing windows (covering them)
// - "first" = first window inserted = bottom of stack (drawn first, behind all others)
// - "last" = last window inserted = top of stack (drawn last, covers all earlier windows)
// - Drawing order: first → last (bottom to top of window stack)
//
// Example: InsertView(desktop, windowA), then InsertView(desktop, windowB)
//
//	Results in: windowA at bottom, windowB on top (covering windowA)
//
// This follows the same pattern as DrawView for proper interface dispatch.
// insertHelper adds a view to a group with proper owner setting
// Matches C++ TGroup::insert() behavior which calls insertBefore(p, first())
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) insertHelper(actual TGroup, view TView) {
	if actual == nil {
		panic("insertHelper called with nil group")
	}
	if view == nil {
		panic("insertHelper called with nil view")
	}

	// C++ TGroup::insert() simply calls: insertBefore(p, first())
	// This inserts BEFORE first, which keeps the first view as last (e.g., Background stays at top in Desktop)
	// This is critical for tvwrite L20 traversal - it starts from last and checks siblings in front
	// IMPORTANT: Must pass First(), not nil! nil would insert at end and update last pointer

	// Note: We don't need to set owner or update cache here, insertBeforeHelper does it
	firstView := actual.First()
	LogDebug("insertHelper: Inserting %T before First()=%T, last=%T", view, firstView, g.last)
	g.insertBeforeHelper(actual, view, firstView)

	LogDebug("insertHelper: After insert, last=%T, First()=%T", g.last, actual.First())
	LogDebug("Insert: Inserted %T into %T via insertBeforeHelper", view, actual)
}

// execViewHelper executes a view modally using the capture stack, returning a result channel.
// This is the idiomatic Go version of C++ TGroup::execView(), using channels for async results.
//
// The view is made modal and inserted if needed. A modal capture handler manages the
// modal state and provides the result channel. This works for any modal view (dialogs,
// menus, file dialogs, etc.) that needs to return a command code.
//
// The actual parameter must be the concrete group type for proper behavior (passed via boilerplate).
func (g *TGroupCore) execViewHelper(actual TGroup, view TView) <-chan CommandCode {
	if actual == nil {
		panic("execViewHelper called with nil group")
	}
	if view == nil {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	LogDebug("TGroupCore.execViewHelper: Starting with view %T", view)

	// Get the program for capture stack access
	prog := GetProgram(actual)
	if prog == nil {
		LogDebug("TGroupCore.execViewHelper: No program found, returning CmCancel")
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// Check if view provides a custom capture handler
	if handlerProvider, ok := view.(interface {
		CreateCaptureHandler(TGroup) TCaptureHandler
	}); ok {
		LogDebug("TGroupCore.execViewHelper: View provides custom capture handler")
		// View provides its own handler (e.g., menus with complex navigation)
		handler := handlerProvider.CreateCaptureHandler(actual)
		prog.PushCaptureHandler(handler)

		// Try to get result channel if handler provides it
		if resultProvider, ok := handler.(interface{ GetResult() <-chan CommandCode }); ok {
			return resultProvider.GetResult()
		}

		// Handler doesn't provide channel, return cancel immediately
		LogDebug("TGroupCore.execViewHelper: Custom handler doesn't provide result channel")
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// Use generic modal handler for standard modal views
	LogDebug("TGroupCore.execViewHelper: Using generic modal handler")

	// Check if view provides validation
	var validator func(CommandCode) bool
	if validatable, ok := view.(interface{ Valid(uint16) bool }); ok {
		validator = func(cmd CommandCode) bool {
			return validatable.Valid(uint16(cmd))
		}
		LogDebug("TGroupCore.execViewHelper: View provides Valid() method")
	}

	// Create generic modal handler
	handler := NewTModalCaptureHandlerCore(actual, view, validator)

	// Push to capture stack (OnPush will set up modal state)
	prog.PushCaptureHandler(&handler)

	LogDebug("TGroupCore.execViewHelper: Modal handler pushed, returning result channel")

	// Return result channel (caller awaits: result := <-ExecView())
	return handler.GetResult()
}

// SizeLimits returns the minimum and maximum size for views in a group
// For groups, the maximum is constrained by the owner's size
func (g *TGroupCore) sizeLimitsHelper() (min, max TPoint) {
	// Start with default view limits
	min, max = g.TViewCore.sizeLimitsHelper()

	// If we have an owner, constrain max to owner's size
	if g.owner != nil {
		ownerSize := g.owner.GetBounds().Size()
		if ownerSize.X < max.X {
			max.X = ownerSize.X
		}
		if ownerSize.Y < max.Y {
			max.Y = ownerSize.Y
		}
	}

	return min, max
}

// resetCurrentHelper finds the first visible, selectable view and makes it current
// Matches C++ TGroup::resetCurrent() behavior
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) resetCurrentHelper(actual TGroup) {
	LogDebug("TGroupCore.resetCurrentHelper: Called for %T", actual)
	if match := g.firstMatch(SfVisible, OfSelectable); match != nil {
		LogDebug("TGroupCore.resetCurrentHelper: Found selectable view %T, setting as current", match)
		g.SetCurrent(match)
	} else {
		LogDebug("TGroupCore.resetCurrentHelper: No selectable view found")
	}
}

// firstMatch finds the first view with matching state and options
// Matches C++ TGroup::firstMatch() behavior
// IMPORTANT: C++ starts from 'last' (most recently inserted), not 'first'!
// This ensures newly inserted windows become current via resetCurrent()
func (g *TGroupCore) firstMatch(state StateFlags, options OptionFlags) TView {
	if g.last == nil {
		return nil
	}

	// Start from last (most recently inserted) to match C++ behavior
	// This is critical: when a new window is inserted, it becomes 'last',
	// and resetCurrent() should find it, not an older window
	current := g.last
	for {
		if current.GetState(state) &&
			(current.GetOptions()&uint16(options)) == uint16(options) {
			LogDebug("TGroupCore.firstMatch: Found match %T with state=%v, options=%v",
				current, current.GetState(state), current.GetOptions())
			return current
		}
		current = current.GetNext() // Use GetNext to maintain circular list
		if current == g.last {
			// Completed circle without finding a match
			break
		}
	}
	return nil
}

// GetClip returns the current clipping rectangle
// Implements TGroup interface, matches C++ TGroup::clip field access
func (g *TGroupCore) GetClip() TRect {
	return g.clip
}

// SetClip sets the clipping rectangle
// Implements TGroup interface, matches C++ TGroup::clip field assignment
func (g *TGroupCore) SetClip(rect TRect) {
	g.clip = rect
}

// NOTE: TGroupCore deliberately does NOT implement TGroup interface
// Types that embed TGroupCore must implement Remove, InsertBefore, and Unlock
