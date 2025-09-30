package tvision

import "fmt"

// TGroupCore is the idiomatic Go base struct for container components
// It embeds TViewCore by value and manages child views using a linked list
type TGroupCore struct {
	TViewCore // Value embedding, not pointer
	
	// Child management using linked list for O(1) Z-order operations
	first   TView // First child (back of Z-order)
	last    TView // Last child (front of Z-order)
	current TView // Currently focused child
	
	// Event processing
	phase  EventPhase // Current event processing phase
	buffer []rune     // Drawing buffer for optimization
	
	// Layout management
	EndState CommandCode // Command that ended modal state (CmOK, CmCancel, etc.)
	lockFlag uint8       // Lock counter for batch operations (prevents redraws)
	removing bool        // Flag to prevent recursive removes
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
// boilerplate:SetState
// func (receiver *Type) SetState(flags StateFlags, enable bool) {
//     receiver.setStateGroupHelper(receiver, flags, enable)
// }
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
// boilerplate:Draw
// func (receiver *Type) Draw() {
//     receiver.drawHelper(receiver)
// }
//
// boilerplate:Select
// func (receiver *Type) Select(mode SelectMode) {
//     receiver.selectWithHierarchy(receiver, mode)
// }
//
// boilerplate:HandleEvent
// func (receiver *Type) HandleEvent(event *TEvent) bool {
//     return receiver.handleEventGroupHelper(receiver, event)
// }

// NewTGroupCore creates a new TGroupCore with the given bounds
func NewTGroupCore(bounds TRect) TGroupCore {
	return TGroupCore{
		TViewCore: NewTViewCore(bounds),
		first:     nil,
		last:      nil,
		phase:     PhaseNone,
	}
}

// Select is NOT implemented by TGroupCore - each group type must implement it
// This ensures types like TWindow, TDialog pass the correct view to helpers

// ChangeBounds updates the group's bounds and resizes all children
func (g *TGroupCore) ChangeBounds(bounds TRect) {
	// Calculate size delta for child resizing
	oldSize := g.size

	// Update our own bounds first
	g.TViewCore.ChangeBounds(bounds)

	// Calculate the size change
	delta := TPoint{
		X: g.size.X - oldSize.X,
		Y: g.size.Y - oldSize.Y,
	}

	// Update all children's bounds based on their grow modes
	if delta.X != 0 || delta.Y != 0 {
		current := g.first
		for current != nil {
			// Calculate new bounds for this child based on its grow mode
			childBounds := current.GetBounds()
			// Use the CalcBounds helper to ensure polymorphism works
			CalcBounds(current, &childBounds, delta)

			// Update the child's bounds
			current.ChangeBounds(childBounds)

			current = current.NextView()
		}
	}
}

// insertCore performs the actual insertion logic without setting owner
// This is used by InsertView helper which sets the proper owner
func (g *TGroupCore) insertCore(view TView) {
	// Matches C++ TGroup::insertView (when Target == null)
	// Maintains circular singly linked list
	LogDebug("insertCore: Adding view %T to TGroupCore at %p, current last=%T", view, g, g.last)

	if g.last == nil {
		// Empty list: create initial self-reference circle
		// C++: p->next = p;
		view.SetNext(view)
		g.last = view
		// Note: we don't maintain a separate 'first' pointer in C++
		g.first = view  // But we keep it for compatibility
	} else {
		// Insert at end (becomes new last)
		// C++: p->next = last->next;  // p points to first
		//      last->next = p;        // last points to p
		//      last = p;              // p becomes new last

		// Get the current first before modifying pointers
		if g.first == nil {
			g.first = g.last.GetNext() // Get first from circular list
		}

		view.SetNext(g.first)            // New view points to first
		g.last.SetNext(view)             // Old last points to new view
		g.last = view                     // New view becomes the last
		// g.first doesn't change - it's still the first in drawing order
	}
	
	// Note: Owner is NOT set here - that's handled by InsertView
	
	// If parent is exposed, expose the child
	if g.GetState(SfExposed) {
		LogDebug("insertCore: Parent is exposed, exposing newly inserted view %T", view)
		view.SetState(SfExposed, true)
	}

	// Don't automatically focus views during insertion - this is handled by resetCurrent
	// when the view becomes visible (matching C++ behavior)

	// For views with OfTopSelect, select them after insertion
	// This needs to happen AFTER the view is fully inserted to avoid recursion
	// Note: Unlike the incorrect previous implementation, we do NOT automatically
	// select views with OfTopSelect during insertion. The C++ version doesn't do this.
	// Selection should only happen when explicitly called by application code.
	// This prevents infinite loops when selectWithHierarchy calls MakeFirst which
	// removes and re-inserts the view.

	// Only auto-select the first selectable view inserted when there's no current
	// This matches C++ behavior - subsequent windows don't auto-select
	if view.GetState(SfVisible) && (view.GetOptions()&uint16(OfSelectable)) != 0 && g.current == nil {
		// Set this view as current if it's the first selectable one
		g.current = view
		if g.GetState(SfFocused) {
			view.SetState(SfFocused, true)
		}
		// Only the first window should be auto-selected
		view.SetState(SfSelected, true)
	}

	// Redraw if the newly inserted view is exposed and visible
	// (Don't draw if not exposed, as DrawView will skip it anyway)
	if view.GetState(SfExposed) && view.GetState(SfVisible) {
		view.DrawView()
	}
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
	for v := g.first; v != nil; v = v.NextView() {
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
	if g.last == view && view.NextView() == view {
		// Only child - list becomes empty
		g.last = nil
		g.first = nil
	} else {
		// Remove from circular singly-linked list
		// Find predecessor by traversing the list
		prev := view.PrevView() // This traverses the entire list
		next := view.NextView()

		if prev != nil {
			prev.SetNext(next)
		} else {
			LogDebug("removeHelper: WARNING - prev is nil for view %T, this shouldn't happen in a circular list", view)
		}

		// Update last pointer if we're removing the last element
		if g.last == view {
			g.last = prev
		}
		// Update first pointer if we're removing the first element
		if g.first == view {
			g.first = next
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

	// Handle inserting at end (nil target = make it topmost/last)
	if before == nil {
		LogDebug("insertBeforeHelper: Inserting %T at end (topmost position)", view)
		// Just use insertCore which handles circular list correctly
		g.insertCore(view)
		view.SetOwner(actual)

		// Redraw
		if g.GetState(SfVisible) {
			view.DrawView()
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
	if prev != nil {
		// Traverse the circular list to find the predecessor
		for prev.GetNext() != before {
			prev = prev.GetNext()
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

	view.SetNext(before)
	prev.SetNext(view)

	// If 'before' was the first element, update g.first
	if g.first == before {
		g.first = view
	}

	// Set owner to actual group
	view.SetOwner(actual)

	LogDebug("insertBeforeHelper: Successfully inserted %T before %T", view, before)

	// Redraw
	if g.GetState(SfVisible) {
		view.DrawView()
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
	temp := g.first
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
func (g *TGroupCore) First() TView {
	return g.first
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

// SetCurrent sets the currently focused child
func (g *TGroupCore) SetCurrent(view TView) {
	LogDebug("SetCurrent: Called with view=%T (ptr=%p), current=%T (ptr=%p)", view, view, g.current, g.current)
	if view == g.current {
		LogDebug("SetCurrent: View %T (ptr=%p) is already current", view, view)
		// Even if it's already current, make sure it's selected if selectable
		// This fixes the issue where a window can be current but not selected
		if view != nil && (view.GetOptions() & OfSelectable) != 0 && !view.GetState(SfSelected) {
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
	if view != nil && (view.GetOptions() & OfSelectable) != 0 {
		LogDebug("SetCurrent: New current is selectable, setting SfSelected")
		view.SetState(SfSelected, true)
	}
}

// SelectNext focuses the next selectable child
func (g *TGroupCore) SelectNext() {
	if g.first == nil {
		return
	}

	// Start from current or first
	start := g.current
	if start == nil {
		start = g.first
	} else {
		start = start.NextView()
		if start == nil {
			start = g.first // Wrap around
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
	for view := g.first; view != start; view = view.NextView() {
		if view != nil && view.GetState(SfVisible) && !view.GetState(SfDisabled) &&
			(view.GetOptions()&OfSelectable) != 0 {
			g.SetCurrent(view)
			return
		}
	}
}

// SelectPrev focuses the previous selectable child
func (g *TGroupCore) SelectPrev() {
	if g.first == nil {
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

// handleEventGroupHelper routes events to children for group types
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) handleEventGroupHelper(actual TGroup, event *TEvent) bool {
	// Phase-based event processing

	// Phase 1: Focused phase - give focused child first chance
	if g.phase == PhaseFocusing {
		// Route to current child if it exists and is visible
		// Don't check SfCursorVis - buttons and other controls need events too!
		if event.What == EvKeyDown {
			LogDebug("TGroupCore.handleEventHelper: PhaseFocusing for %T, EvKeyDown, current=%T (ptr=%p), visible=%v",
				actual, g.current, g.current, g.current != nil && g.current.GetState(SfVisible))
		}
		if g.current != nil && g.current.GetState(SfVisible) {
			if event.What == EvKeyDown {
				LogDebug("TGroupCore.handleEventHelper: Calling HandleEvent on current %T (ptr=%p)", g.current, g.current)
				// Check if it's really a button
				if btn, ok := g.current.(*TButton); ok {
					LogDebug("  It IS a TButton: title='%s', focused=%v", btn.Title, btn.GetState(SfFocused))
				}
			}
			handled := g.current.HandleEvent(event)
			if event.What == EvKeyDown {
				LogDebug("TGroupCore.handleEventHelper: %T.HandleEvent returned %v", g.current, handled)
			}
			if handled {
				return true
			}
		}
		return false
	}

	// Phase 2: Positional phase - for mouse events
	if g.phase == PhasePositional && (event.What == EvMouseDown || event.What == EvMouseUp) {
		// Find child under mouse position (traverse from last/front to first/back)
		// Convert mouse coordinates to local coordinates relative to this group
		localMouse := g.MakeLocal(event.Mouse.Where)
		for child := g.last; child != nil; child = child.PrevView() {
			// Check if child is visible (not SfCursorVis - buttons need mouse events!)
			if child.GetState(SfVisible) {
				bounds := child.GetBounds()
				if bounds.Contains(localMouse) {
					if child.HandleEvent(event) {
						return true
					}
				}
			}
		}
	}

	// Default handling
	switch event.What {
	case EvKeyDown:
		// Tab/Shift-Tab for navigation
		if event.KeyDown.KeyCode == KbTab {
			g.SelectNext()
			return true
		} else if event.KeyDown.KeyCode == KbShiftTab {
			g.SelectPrev()
			return true
		}

		// Give focused child a chance
		if g.current != nil {
			return g.current.HandleEvent(event)
		}

	case EvMouseDown, EvMouseUp:
		// Click to focus - matches C++ TGroup::handleEvent which uses firstThat(hasMouse)
		// C++ iterates FORWARD through list (first to last) using do-while loop
		// Convert mouse coordinates to local coordinates relative to this group
		localMouse := g.MakeLocal(event.Mouse.Where)
		LogDebug("TGroupCore.handleEventHelper: Mouse event at global(%d,%d), local(%d,%d)",
			event.Mouse.Where.X, event.Mouse.Where.Y, localMouse.X, localMouse.Y)

		// We need to find the TOPMOST view containing the mouse
		// Since last is topmost, we should check from last backward to first
		// But we only have forward pointers, so collect all views and reverse
		var views []TView
		for child := g.first; child != nil; child = child.NextView() {
			views = append(views, child)
		}
		// Now iterate in reverse order (topmost first)
		for i := len(views) - 1; i >= 0; i-- {
			child := views[i]
			bounds := child.GetBounds()
			LogDebug("TGroupCore.handleEventHelper: Checking child %T at bounds (%d,%d)-(%d,%d)",
				child, bounds.A.X, bounds.A.Y, bounds.B.X, bounds.B.Y)
			if bounds.Contains(localMouse) {
				LogDebug("TGroupCore.handleEventHelper: Mouse is within bounds of %T", child)
				// Only set as current if the child is selectable
				// If clicking on a non-selectable child, deselect the current
				if (child.GetOptions() & uint16(OfSelectable)) != 0 {
					if child != g.current {
						LogDebug("TGroupCore.handleEventHelper: Setting current to selectable child %T", child)
						g.SetCurrent(child)
					}
				} else {
					// Clicking on non-selectable child (like desktop background)
					// should NOT deselect the current window - just pass the event
					LogDebug("TGroupCore.handleEventHelper: Clicking non-selectable child %T, current remains %T", child, g.current)
				}
				LogDebug("TGroupCore.handleEventHelper: Passing event to child %T", child)
				// Only return if the child actually handled the event
				// This allows clicks to pass through to lower windows if the top window doesn't handle them
				if child.HandleEvent(event) {
					LogDebug("TGroupCore.handleEventHelper: Child %T handled the event", child)
					return true
				}
				LogDebug("TGroupCore.handleEventHelper: Child %T did not handle the event, continuing to next child", child)
			}
		}
		LogDebug("TGroupCore.handleEventHelper: No child found at mouse position")

	case EvBroadcast:
		// Broadcast events should be sent to all child views
		LogDebug("TGroupCore.handleEventHelper: Broadcasting event (Command=%v) to all children", event.Message.Command)
		handled := false
		for child := g.first; child != nil; child = child.NextView() {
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
func (g *TGroupCore) drawHelper(actual TGroup) {
	// Check lockFlag first - matches C++ TGroup::draw() behavior
	if g.lockFlag != 0 {
		return
	}

	LogDebug("TGroupCore.drawHelper: Drawing group %T with %d children, first=%T, last=%T",
		actual, g.Count(), g.first, g.last)

	// Debug: Print the order of windows if this is a TDeskTop
	if _, isDesktop := actual.(*TDeskTop); isDesktop && g.first != nil {
		var order []string
		g.forEachChild(func(child TView) {
			if window, ok := child.(*TWindow); ok {
				order = append(order, fmt.Sprintf("Window%d", window.Number))
			}
		})
		LogDebug("TGroupCore.drawHelper: Window drawing order (bottom to top): %v", order)
	}

	// Use forEachChild to properly iterate the circular list without infinite loops
	// This method handles the circular list termination correctly
	g.forEachChild(func(child TView) {
		LogDebug("TGroupCore.drawHelper: Checking child %T", child)
		if child.GetState(SfVisible) {
			LogDebug("TGroupCore.drawHelper: Drawing child %T at (%d,%d)", child,
				child.GetBounds().A.X, child.GetBounds().A.Y)
			child.DrawView()
			LogDebug("TGroupCore.drawHelper: Finished drawing child %T", child)
		} else {
			LogDebug("TGroupCore.drawHelper: Skipping invisible child %T", child)
		}
	})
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
	g.drawSubViewsHelper(actual, g.first, nil)
}


// setStateGroupHelper handles state changes for groups
// When a group becomes exposed, all its children should also become exposed
func (g *TGroupCore) setStateGroupHelper(actual TGroup, flags StateFlags, enable bool) {
	LogDebug("TGroupCore.setStateGroupHelper: Called for %T with flags=%d, enable=%v", actual, flags, enable)

	// First update our own state using the base view helper
	g.TViewCore.setStateViewHelper(actual, flags, enable)

	// If we're becoming exposed, expose all children
	LogDebug("TGroupCore.setStateGroupHelper: Checking exposure: flags=%d, SfExposed=%d, flags&SfExposed=%d, enable=%v",
		flags, SfExposed, flags&SfExposed, enable)
	if (flags&SfExposed) != 0 && enable {
		LogDebug("TGroupCore.setStateGroupHelper: Group is becoming exposed, exposing children")
		// Expose all child views using proper circular list iteration
		g.forEachChild(func(child TView) {
			LogDebug("TGroupCore.setStateGroupHelper: Exposing child %T", child)
			child.SetState(SfExposed, true)
		})
	}

	// C++ TGroup::setState propagates focus to current child
	// This creates the focus chain: when a group gets focus, its current child gets focus too
	if (flags&SfFocused) != 0 && g.current != nil {
		LogDebug("TGroupCore.setStateGroupHelper: Propagating SfFocused to current child %T, enable=%v", g.current, enable)
		g.current.SetState(SfFocused, enable)
	}
}

// NOTE: SetState must be implemented by concrete types (TWindow, TDesktop, etc.)
// to pass the correct receiver to setStateGroupHelper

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
//          Results in: windowA at bottom, windowB on top (covering windowA)
//
// This follows the same pattern as DrawView for proper interface dispatch.
// insertHelper adds a view to a group with proper owner setting
// Matches C++ TGroup::insert() behavior
// The actual parameter must be the concrete group type for proper behavior
func (g *TGroupCore) insertHelper(actual TGroup, view TView) {
	if actual == nil {
		panic("insertHelper called with nil group")
	}
	if view == nil {
		panic("insertHelper called with nil view")
	}

	// Set owner to the GROUP INTERFACE, not the embedded struct
	// This is the key fix - owner is the actual group, not TGroupCore
	// MUST set owner BEFORE insertCore so the owner chain is valid for drawing
	view.SetOwner(actual)

	// Proactive cache update: if the group is already connected to a program,
	// cache that connection for the newly inserted view to avoid future owner chain walks
	// MUST happen BEFORE insertCore which may draw the view
	if app, ok := actual.(*TApplication); ok {
		// Direct program insertion via TApplication
		LogDebug("Insert: Direct program insertion via TApplication, caching program for %T", view)
		updateProgramCache(view, app)
	} else if IsInsertedInProgram(actual) {
		// Group is connected to a program, cache it for the new view
		// GetProgram will update the cache for any uncached items it walks past
		LogDebug("Insert: Group %T is connected to program, caching for %T", actual, view)
		prog := GetProgram(actual)
		updateProgramCache(view, prog)
	} else {
		LogDebug("Insert: Group %T is NOT connected to program yet, no cache update for %T", actual, view)
	}

	// Perform the insertion logic (may draw the view if group is visible and connected)
	g.insertCore(view)

	LogDebug("Insert: Inserted %T into %T, owner set to %T", view, actual, actual)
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
func (g *TGroupCore) SizeLimits() (min, max TPoint) {
	// Start with default view limits
	min, max = g.TViewCore.SizeLimits()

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
func (g *TGroupCore) firstMatch(state StateFlags, options OptionFlags) TView {
	if g.last == nil {
		return nil
	}

	current := g.first
	for current != nil {
		if current.GetState(state) &&
		   (current.GetOptions() & uint16(options)) == uint16(options) {
			LogDebug("TGroupCore.firstMatch: Found match %T with state=%v, options=%v",
				current, current.GetState(state), current.GetOptions())
			return current
		}
		current = current.NextView()
		if current == g.first {
			break // Completed circle
		}
	}
	return nil
}

// NOTE: TGroupCore deliberately does NOT implement TGroup interface
// Types that embed TGroupCore must implement Remove, InsertBefore, and Unlock