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
	
	// Redraw if visible (DrawView will check if connected to program)
	if g.GetState(SfVisible) {
		DrawView(view)
	}
}

// Remove removes a child view from the group (O(1) with linked list)
func (g *TGroupCore) Remove(view TView) {
	if view == nil {
		LogDebug("TGroupCore.Remove: Called with nil view")
		return
	}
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
	
	// If removing current, select another
	if g.current == view {
		g.SelectNext()
		if g.current == view {
			g.current = nil
		}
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
	if g.GetState(SfVisible) {
		DrawView(g)
	}
}

// InsertBefore inserts a view before another view in the group
func (g *TGroupCore) InsertBefore(view, before TView) {
	if view == nil || before == nil || before.GetOwner() != g {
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
		// 'before' was first, so view becomes first
		g.first = view
	}
	
	// Set owner
	view.SetOwner(g)
	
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

// MoveToFront moves a view to the front of Z-order (O(1) operation)
func (g *TGroupCore) MoveToFront(view TView) {
	if view == nil || view.GetOwner() != g || view == g.last {
		return // Already at front or not our child
	}
	
	// Remove from current position
	prev := view.PrevView()
	next := view.NextView()
	
	if prev != nil {
		prev.SetNext(next)
	} else {
		g.first = next
	}
	
	if next != nil {
		next.SetPrev(prev)
	}
	
	// Add to end (front of Z-order)
	view.SetPrev(g.last)
	view.SetNext(nil)
	
	if g.last != nil {
		g.last.SetNext(view)
	}
	g.last = view
	
	// Redraw if visible
	if g.GetState(SfVisible) {
		DrawView(g)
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

// First returns the first child in Z-order (back-most)
func (g *TGroupCore) First() TView {
	return g.first
}

// Last returns the last child in Z-order (front-most)  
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
	}
	
	// Set new current
	g.current = view
	
	// Focus new current if we have focus
	if view != nil && g.GetState(SfFocused) {
		view.SetState(SfFocused, true)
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
		for child := g.last; child != nil; child = child.PrevView() {
			if child.GetState(SfCursorVis|SfVisible) {
				bounds := child.GetBounds()
				if bounds.Contains(event.Mouse.Where) {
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
		for child := g.last; child != nil; child = child.PrevView() {
			bounds := child.GetBounds()
			if bounds.Contains(event.Mouse.Where) {
				if child != g.current {
					g.SetCurrent(child)
				}
				return child.HandleEvent(event)
			}
		}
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
	g.TViewCore.SetState(flags, enable)
	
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

// Unlock decrements the lock counter and redraws when it reaches zero.
// This prevents flicker during batch operations like Tile or Cascade.
func (g *TGroupCore) Unlock() {
	if g.lockFlag > 0 {
		g.lockFlag--
		if g.lockFlag == 0 {
			DrawView(g)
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
	var saveOwner TGroup
	if viewCore, ok := view.(*TViewCore); ok {
		saveOwner = viewCore.owner
	}
	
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
		g.Remove(view)
	}
	
	// Restore focus
	g.SetCurrent(saveCurrent)
	
	LogDebug("TGroupCore.ExecView: Returning %d", result)
	return result
}

// GetGroupCore returns the TGroupCore for internal use
func (g *TGroupCore) GetGroupCore() *TGroupCore {
	return g
}

// InsertView inserts a view into a group with proper owner setting
// This ensures the owner is set to the actual group interface (TProgram, TWindow, etc.),
// not the embedded TGroupCore, fixing the event routing chain.
// This follows the same pattern as DrawView for proper interface dispatch.
func InsertView(group TGroup, view TView) {
	if group == nil {
		panic("InsertView called with nil group")
	}
	if view == nil {
		panic("InsertView called with nil view")
	}
	
	// Get the core through the interface method
	core := group.GetGroupCore()
	if core == nil {
		panic(fmt.Sprintf("InsertView: GetGroupCore returned nil for %T", group))
	}
	
	// Set owner to the GROUP INTERFACE, not the embedded struct
	// This is the key fix - owner is the actual group, not TGroupCore
	// MUST set owner BEFORE insertCore so the owner chain is valid for drawing
	view.SetOwner(group)

	// Proactive cache update: if the group is already connected to a program,
	// cache that connection for the newly inserted view to avoid future owner chain walks
	// MUST happen BEFORE insertCore which may draw the view
	if prog, ok := group.(*TProgramCore); ok {
		// Direct program insertion
		LogDebug("InsertView: Direct program insertion, caching program for %T", view)
		updateProgramCache(view, prog)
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
	core := group.GetGroupCore()
	if core == nil {
		panic(fmt.Sprintf("ExecView: GetGroupCore returned nil for %T", group))
	}
	
	// Call the core method with the GROUP INTERFACE as owner
	return core.ExecView(view, group)
}

// Ensure TGroupCore satisfies TGroup interface
var _ TGroup = (*TGroupCore)(nil)