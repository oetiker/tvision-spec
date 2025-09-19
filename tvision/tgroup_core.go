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
	// Note: InsertView already validates view is not nil
	// Add to end of linked list (front of Z-order)
	view.SetPrev(g.last)
	view.SetNext(nil)
	
	if g.last != nil {
		g.last.SetNext(view)
	} else {
		// First child
		g.first = view
	}
	g.last = view
	
	// Note: Owner is NOT set here - that's handled by InsertView
	
	// If parent is exposed, expose the child
	if g.GetState(SfExposed) {
		view.SetState(SfExposed, true)
	}
	
	// If this is the first child and group has focus, focus it
	if g.first == view && g.GetState(SfFocused) {
		g.current = view
		view.SetState(SfFocused, true)
	}

	// For views with OfTopSelect (like windows), automatically select them when inserted
	// This makes newly inserted windows come to front and become active
	if (view.GetOptions() & OfTopSelect) != 0 {
		view.Select(SelectEnable)
	}

	// Redraw if visible (DrawView will check if connected to program)
	if g.GetState(SfVisible) {
		DrawView(view)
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
	
	// Update linked list pointers
	prev := view.PrevView()
	next := view.NextView()
	
	if prev != nil {
		prev.SetNext(next)
	} else {
		// Was first child
		g.first = next
	}
	
	if next != nil {
		next.SetPrev(prev)
	} else {
		// Was last child
		g.last = prev
	}
	
	// Clear view's pointers
	view.SetPrev(nil)
	view.SetNext(nil)
	view.SetOwner(nil)
	view.SetState(SfFocused, false)
	
	// Redraw area where view was (DrawView will check if connected to program)
	if actual.GetState(SfVisible) {
		DrawView(actual)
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
	if view == nil {
		return
	}

	// Handle inserting at end (nil target = make it topmost/last)
	if before == nil {
		// Insert as the new "last" (topmost window in Z-order)
		if g.last == nil {
			// Empty group - view becomes both first and last
			g.first = view
			g.last = view
			view.SetPrev(nil)
			view.SetNext(nil)
		} else {
			// Add after current last (make it the new topmost)
			g.last.SetNext(view)
			view.SetPrev(g.last)
			view.SetNext(nil)
			g.last = view
		}
		view.SetOwner(actual)

		// Redraw
		if g.GetState(SfVisible) {
			DrawView(view)
		}
		return
	}

	// Validate that 'before' belongs to this group
	if before.GetOwner() != actual {
		return
	}

	// Insert view before 'before' in the linked list
	prev := before.PrevView()

	view.SetPrev(prev)
	view.SetNext(before)
	before.SetPrev(view)

	if prev != nil {
		prev.SetNext(view)
	} else {
		// 'before' was first, so view becomes the new first (bottom of stack)
		g.first = view
	}

	// Set owner to actual group
	view.SetOwner(actual)

	// Redraw
	if g.GetState(SfVisible) {
		DrawView(view)
	}
}

// ForEach iterates over all child views
func (g *TGroupCore) ForEach(fn func(TView)) {
	// Traverse linked list from first to last
	for view := g.first; view != nil; view = view.NextView() {
		fn(view)
	}
}


// IndexOf returns the index of a child view, or -1 if not found
func (g *TGroupCore) IndexOf(view TView) int {
	i := 0
	for v := g.first; v != nil; v = v.NextView() {
		if v == view {
			return i
		}
		i++
	}
	return -1
}

// At returns the child at the given index, or nil if out of bounds
func (g *TGroupCore) At(index int) TView {
	if index < 0 {
		return nil
	}
	i := 0
	for v := g.first; v != nil; v = v.NextView() {
		if i == index {
			return v
		}
		i++
	}
	return nil
}

// Count returns the number of children
func (g *TGroupCore) Count() int {
	count := 0
	for v := g.first; v != nil; v = v.NextView() {
		count++
	}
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
	if view == g.current {
		return
	}

	// Unfocus old current
	if g.current != nil {
		g.current.SetState(SfFocused, false)
		// For selectable views (like windows), also deselect the old current
		// This ensures only one window is selected at a time
		if (g.current.GetOptions() & OfSelectable) != 0 {
			g.current.SetState(SfSelected, false)
		}
	}

	// Set new current
	g.current = view

	// Focus new current if we have focus
	if view != nil && g.GetState(SfFocused) {
		view.SetState(SfFocused, true)
	}

	// For selectable views (like windows), also select the new current
	// This ensures the new window becomes active and shows double-line frame
	if view != nil && (view.GetOptions() & OfSelectable) != 0 {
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
	for view := start; view != nil; view = view.NextView() {
		if view.GetState(SfCursorVis|SfVisible) {
			g.SetCurrent(view)
			return
		}
	}
	
	// Wrap around and check from beginning
	for view := g.first; view != start; view = view.NextView() {
		if view != nil && view.GetState(SfCursorVis|SfVisible) {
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
	for view := start; view != nil; view = view.PrevView() {
		if view.GetState(SfCursorVis|SfVisible) {
			g.SetCurrent(view)
			return
		}
	}
	
	// Wrap around and check from end
	for view := g.last; view != start; view = view.PrevView() {
		if view != nil && view.GetState(SfCursorVis|SfVisible) {
			g.SetCurrent(view)
			return
		}
	}
}

// HandleEvent routes events to children
func (g *TGroupCore) HandleEvent(event *TEvent) bool {
	// Phase-based event processing
	
	// Phase 1: Focused phase - give focused child first chance
	if g.phase == PhaseFocusing {
		if g.current != nil && g.current.GetState(SfCursorVis|SfVisible) {
			if g.current.HandleEvent(event) {
				return true
			}
		}
		return false
	}
	
	// Phase 2: Positional phase - for mouse events
	if g.phase == PhasePositional && event.What == EvMouse {
		// Find child under mouse position (traverse from last/front to first/back)
		// Convert mouse coordinates to local coordinates relative to this group
		localMouse := g.MakeLocal(event.Mouse.Where)
		for child := g.last; child != nil; child = child.PrevView() {
			if child.GetState(SfCursorVis|SfVisible) {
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
		
	case EvMouse:
		// Click to focus - traverse from last (front) to first (back)
		// We need to check front-most views first for proper Z-order
		// Convert mouse coordinates to local coordinates relative to this group
		localMouse := g.MakeLocal(event.Mouse.Where)
		for child := g.last; child != nil; child = child.PrevView() {
			bounds := child.GetBounds()
			if bounds.Contains(localMouse) {
				if child != g.current {
					g.SetCurrent(child)
				}
				return child.HandleEvent(event)
			}
		}

	case EvBroadcast:
		// Broadcast events should be sent to all child views
		LogDebug("TGroupCore.HandleEvent: Broadcasting event to all children")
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

// Draw renders the group and its children
func (g *TGroupCore) Draw() {
	LogDebug("TGroupCore.Draw: Drawing group with %d children", g.Count())
	// Draw all visible children in order
	for child := g.first; child != nil; child = child.NextView() {
		if child.GetState(SfVisible) {
			LogDebug("TGroupCore.Draw: Drawing child %T at (%d,%d)", child, 
				child.GetBounds().A.X, child.GetBounds().A.Y)
			DrawView(child)
			LogDebug("TGroupCore.Draw: Finished drawing child %T", child)
		}
	}
}

// DrawSubViews draws child views from start to end (exclusive)
// This is crucial for partial redraws when views overlap
func (g *TGroupCore) DrawSubViews(start, end TView) {
	for view := start; view != end; view = view.NextView() {
		if view == nil {
			break
		}
		DrawView(view)
	}
}

// Redraw redraws all child views (calls DrawSubViews from first to nil)
func (g *TGroupCore) Redraw() {
	g.DrawSubViews(g.first, nil)
}

// DrawView draws the group if visible and not locked
func (g *TGroupCore) DrawView() {
	if g.GetState(SfVisible) && g.lockFlag == 0 {
		g.Draw()
	}
}

// SetState handles state changes for the group
func (g *TGroupCore) SetState(flags StateFlags, enable bool) {
	g.setStateHelper(g, flags, enable)
	
	// Handle focus changes
	if flags&SfFocused != 0 {
		if enable && g.current != nil {
			g.current.SetState(SfFocused, true)
		} else if !enable && g.current != nil {
			g.current.SetState(SfFocused, false)
		}
	}
	
	// Handle exposure changes - expose/unexpose all visible children
	// This matches C++ TGroup::setState behavior with forEach(doExpose)
	if flags&SfExposed != 0 {
		for child := g.first; child != nil; child = child.NextView() {
			if child.GetState(SfVisible) {
				child.SetState(SfExposed, enable)
			}
		}
	}
}

// Select implements TView interface
func (g *TGroupCore) Select(mode SelectMode) {
	g.selectWithHierarchy(g, mode)
}

// Focus implements TView interface
func (g *TGroupCore) Focus() bool {
	return g.focusHelper(g)
}

// Locate implements TView interface
func (g *TGroupCore) Locate(bounds TRect) {
	g.locateHelper(g, bounds)
}

// DragView implements TView interface
func (g *TGroupCore) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	g.dragViewHelper(g, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (g *TGroupCore) Show() {
	g.showHelper(g)
}

// Hide implements TView interface
func (g *TGroupCore) Hide() {
	g.hideHelper(g)
}

// BlockCursor implements TView interface
func (g *TGroupCore) BlockCursor() {
	g.blockCursorHelper(g)
}

// NormalCursor implements TView interface
func (g *TGroupCore) NormalCursor() {
	g.normalCursorHelper(g)
}

// ShutDown implements TView interface
func (g *TGroupCore) ShutDown() {
	g.shutDownHelper(g)
}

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
			DrawView(actual)
		}
	}
}

// ExecView executes a view modally and returns the command result
func (g *TGroupCore) ExecView(view TView, owner TGroup) uint16 {
	if view == nil {
		return CmCancel
	}
	
	LogDebug("TGroupCore.ExecView: Starting with view %T, owner %T", view, owner)
	
	// Save current state
	saveCurrent := g.current
	saveOwner := view.GetOwner()
	
	// Only insert if view doesn't have an owner
	if saveOwner == nil {
		LogDebug("TGroupCore.ExecView: Inserting view (no owner)")
		// Use insertCore and set owner to the containing interface
		g.insertCore(view)
		view.SetOwner(owner)  // Use the containing interface as owner
	} else {
		LogDebug("TGroupCore.ExecView: View already has owner, not inserting")
	}
	
	// Make it modal and current
	view.SetState(SfModal, true)
	g.SetCurrent(view)
	
	// Execute the view modally if it has an Execute method
	result := uint16(0)
	if executer, ok := view.(interface{ Execute() uint16 }); ok {
		result = executer.Execute()
		LogDebug("TGroupCore.ExecView: Execute() returned %d", result)
	} else {
		LogDebug("TGroupCore.ExecView: View does not implement Execute()")
		result = CmCancel
	}
	
	// Restore state
	view.SetState(SfModal, false)
	
	// Remove view if we inserted it
	if saveOwner == nil {
		LogDebug("TGroupCore.ExecView: Removing inserted view")
		// Can't call g.Remove since it doesn't exist - need to call removeHelper
		// But we need the actual type! This is a problem - ExecView needs actual too
		g.removeHelper(owner, view)
	}
	
	// Restore focus
	g.SetCurrent(saveCurrent)
	
	LogDebug("TGroupCore.ExecView: Returning %d", result)
	return result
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
func InsertView(group TGroup, view TView) {
	if group == nil {
		panic("InsertView called with nil group")
	}
	if view == nil {
		panic("InsertView called with nil view")
	}
	
	// Get the core through the interface method
	// Use type assertion to access private method
	var core *TGroupCore
	if g, ok := group.(interface{ getGroupCore() *TGroupCore }); ok {
		core = g.getGroupCore()
	}
	if core == nil {
		panic(fmt.Sprintf("InsertView: getGroupCore returned nil for %T", group))
	}
	
	// Set owner to the GROUP INTERFACE, not the embedded struct
	// This is the key fix - owner is the actual group, not TGroupCore
	// MUST set owner BEFORE insertCore so the owner chain is valid for drawing
	view.SetOwner(group)

	// Proactive cache update: if the group is already connected to a program,
	// cache that connection for the newly inserted view to avoid future owner chain walks
	// MUST happen BEFORE insertCore which may draw the view
	if app, ok := group.(*TApplication); ok {
		// Direct program insertion via TApplication
		LogDebug("InsertView: Direct program insertion via TApplication, caching program for %T", view)
		updateProgramCache(view, app.TProgramCore)
	} else if IsInsertedInProgram(group) {
		// Group is connected to a program, cache it for the new view
		// GetProgram will update the cache for any uncached items it walks past
		LogDebug("InsertView: Group %T is connected to program, caching for %T", group, view)
		prog := GetProgram(group)
		updateProgramCache(view, prog)
	} else {
		LogDebug("InsertView: Group %T is NOT connected to program yet, no cache update for %T", group, view)
	}

	// Perform the insertion logic (may draw the view if group is visible and connected)
	core.insertCore(view)

	LogDebug("InsertView: Inserted %T into %T, owner set to %T", view, group, group)
}

// ExecView executes a view modally in a group with proper owner setting
func ExecView(group TGroup, view TView) uint16 {
	if group == nil {
		panic("ExecView called with nil group")
	}
	if view == nil {
		panic("ExecView called with nil view")
	}

	// Get the core through the interface method
	// Use type assertion to access private method
	var core *TGroupCore
	if g, ok := group.(interface{ getGroupCore() *TGroupCore }); ok {
		core = g.getGroupCore()
	}
	if core == nil {
		panic(fmt.Sprintf("ExecView: getGroupCore returned nil for %T", group))
	}
	
	// Call the core method with the GROUP INTERFACE as owner
	return core.ExecView(view, group)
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

// NOTE: TGroupCore deliberately does NOT implement TGroup interface
// Types that embed TGroupCore must implement Remove, InsertBefore, and Unlock