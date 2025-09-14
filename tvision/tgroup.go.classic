package tvision

// TGroup interface for views that can contain child views
type TGroup interface {
	TView
	
	// Child management
	Insert(view TView)
	Remove(view TView)
	RemoveAll()
	ForEach(fn func(view TView))
	FirstThat(fn func(view TView) bool) TView
	GetSubViewAt(p TPoint) TView
	MoveToFront(view TView)
	
	// Focus management
	SelectNext(forward bool)
	GetCurrent() TView  // Returns the currently focused child view
	SetCurrent(view TView, mode SelectMode)
	SelectView(view TView, mode SelectMode)  // Select a specific view
	ResetCurrent()  // Reset current to first selectable view
	
	// Event dispatching
	GetEvent(event *TEvent)
	PutEvent(event *TEvent)
	EventAvail() bool
	
	// Modal execution
	ExecView(view TView) uint16
	
	// Drawing
	Redraw()
	Lock()
	Unlock()
	
	// Palette
	GetPalette() *TPalette
}

// TBaseGroup provides base implementation for groups
type TBaseGroup struct {
	*TBaseView
	Last     TView
	Current  TView
	Phase    PhaseType
	Buffer   []rune
	EndState uint16
	Palette  *TPalette
	Clip     TRect  // Clipping rectangle for child views
}

func NewTBaseGroup(bounds TRect) *TBaseGroup {
	g := &TBaseGroup{
		TBaseView: NewTBaseView(bounds),
		Phase:     PhFocused,
	}
	g.Options = OfSelectable | OfBuffered
	g.EventMask = 0xFFFF
	g.Self = g  // Set Self to point to this group instance
	if selfTracking() {
		g.selfInitType = "TBaseGroup"
	}
	g.Clip = g.GetExtent()  // Initialize clip to full extent (like C++)
	return g
}

func (g *TBaseGroup) Insert(view TView) {
	if view == nil {
		return
	}
	
	// Set owner to Self (the actual derived type like TWindow) if available,
	// otherwise use g (TBaseGroup). This ensures broadcast events reach the correct owner.
	if g.Self != nil {
		view.SetOwner(g.Self.(TGroup))
	} else {
		view.SetOwner(g)
	}
	
	if g.Last == nil {
		// First view in the group
		view.SetNext(view)
		g.Last = view
	} else {
		// Insert at the end
		view.SetNext(g.Last.NextView())
		g.Last.SetNext(view)
		g.Last = view
	}
	
	// Mark the view as exposed and visible so it will draw
	view.SetState(SfExposed, true)
	view.Show()  // Make it visible (matching C++ which calls show())
	
	// Make the new view current if:
	// 1. No current view exists yet, OR
	// 2. The view has OfTopSelect (like windows) - it should become active when inserted
	if (view.GetOptions()&OfSelectable) != 0 {
		if g.Current == nil {
			// First selectable view - use EnterSelect
			g.SetCurrent(view, EnterSelect)
		} else if (view.GetOptions()&OfTopSelect) != 0 {
			// View with OfTopSelect (like windows) - use NormalSelect to deselect previous
			g.SetCurrent(view, NormalSelect)
		}
	}
}

// MoveToFront moves a view to the front of the Z-order (makes it last in the list)
func (g *TBaseGroup) MoveToFront(view TView) {
	LogDebug("MoveToFront called for %T (owner=%T, g=%T)", view, view.GetOwner(), g)
	
	// Use g.Self (the actual group like TDeskTop) for comparison if available
	actualGroup := TGroup(g)
	if g.Self != nil {
		if grp, ok := g.Self.(TGroup); ok {
			actualGroup = grp
		}
	}
	
	if view == nil || g.Last == nil || view.GetOwner() != actualGroup {
		LogDebug("MoveToFront early return: view=%v, Last=%v, owner match=%v", 
			view != nil, g.Last != nil, view != nil && view.GetOwner() == actualGroup)
		return
	}
	
	// If already at front (is Last), nothing to do
	if g.Last == view {
		LogDebug("MoveToFront: already at front")
		return
	}
	
	// If only one or two views, nothing to reorder
	if g.Last.NextView() == view && view.NextView() == g.Last {
		// Just two views, swap Last pointer
		g.Last = view
		return
	}
	
	// Find the view before the one to move
	var prev TView = g.Last
	for prev.NextView() != view {
		prev = prev.NextView()
		if prev == g.Last {
			// View not found in list
			return
		}
	}
	
	// Remove view from its current position
	prev.SetNext(view.NextView())
	
	// Insert after current Last (making it the new Last)
	view.SetNext(g.Last.NextView())
	g.Last.SetNext(view)
	g.Last = view
}

func (g *TBaseGroup) Remove(view TView) {
	if view == nil || g.Last == nil {
		return
	}
	
	// Save the visible state and hide the view (like C++ version)
	wasVisible := view.GetState(SfVisible)
	if wasVisible {
		view.SetState(SfVisible, false)
	}
	
	// Special case: only one view
	if g.Last == view && view.NextView() == view {
		g.Last = nil
		if g.Current == view {
			g.Current = nil
		}
		view.SetOwner(nil)
		view.SetNext(nil)
		
		// Restore visible state after removal
		if wasVisible {
			view.SetState(SfVisible, true)
		}
		return
	}
	
	// Find the view before the one to remove
	var prev TView = g.Last
	for prev.NextView() != view {
		prev = prev.NextView()
		if prev == g.Last {
			// View not found
			return
		}
	}
	
	// Remove from chain
	prev.SetNext(view.NextView())
	
	// Update Last if necessary
	if g.Last == view {
		g.Last = prev
	}
	
	// Update Current if necessary
	if g.Current == view {
		g.Current = nil
		if g.Last != nil {
			g.SelectNext(true)
		}
	}
	
	view.SetOwner(nil)
	view.SetNext(nil)
	
	// Restore visible state after removal (like C++ version)
	if wasVisible {
		view.SetState(SfVisible, true)
	}
}

func (g *TBaseGroup) RemoveAll() {
	for g.Last != nil {
		first := g.Last.NextView()
		g.Remove(first)
	}
}

func (g *TBaseGroup) ForEach(fn func(view TView)) {
	if g.Last == nil {
		return
	}
	
	current := g.Last.NextView()
	for {
		next := current.NextView()
		fn(current)
		current = next
		// Check if g.Last became nil during fn() or current is nil
		if current == nil || g.Last == nil || current == g.Last.NextView() {
			break
		}
	}
}

func (g *TBaseGroup) FirstThat(fn func(view TView) bool) TView {
	if g.Last == nil {
		return nil
	}
	
	
	// Build a list of all views
	var views []TView
	current := g.Last.NextView()
	for {
		views = append(views, current)
		if current == g.Last {
			break
		}
		current = current.NextView()
	}
	
	// Search from last to first (frontmost to backmost in Z-order)
	// This ensures topmost windows are checked first for mouse events
	iteration := 0
	for i := len(views) - 1; i >= 0; i-- {
		iteration++
		view := views[i]
		
		
		if fn(view) {
			return view
		}
	}
	
	
	return nil
}

func (g *TBaseGroup) GetSubViewAt(p TPoint) TView {
	if !g.GetExtent().Contains(p) {
		return nil
	}
	
	// Search from front to back (reverse Z-order)
	if g.Last == nil {
		return nil
	}
	
	// Convert to global coordinates
	globalP := TPoint{
		X: p.X + g.Origin.X,
		Y: p.Y + g.Origin.Y,
	}
	
	// Check children from top to bottom (last inserted first)
	current := g.Last
	for {
		bounds := current.GetBounds()
		if bounds.Contains(globalP) && current.GetState(SfVisible) {
			// Check if this view has children
			if group, ok := current.(TGroup); ok {
				// Convert to child's local coordinates
				localP := TPoint{
					X: globalP.X - bounds.A.X,
					Y: globalP.Y - bounds.A.Y,
				}
				if child := group.GetSubViewAt(localP); child != nil {
					return child
				}
			}
			return current
		}
		
		current = current.NextView()
		if current == g.Last {
			break
		}
	}
	
	return nil
}

func (g *TBaseGroup) SelectNext(forward bool) {
	if g.Last == nil {
		return
	}
	
	start := g.Current
	if start == nil {
		start = g.Last.NextView()
	}
	
	current := start
	for {
		if forward {
			current = current.NextView()
		} else {
			// Go backward - find previous
			prev := current
			for prev.NextView() != current {
				prev = prev.NextView()
			}
			current = prev
		}
		
		if (current.GetOptions()&OfSelectable) != 0 && 
		   current.GetState(SfVisible) && 
		   !current.GetState(SfDisabled) {
			// Use NormalSelect to deselect the previous control
			// EnterSelect is for modal dialogs where we keep the old selection
			g.SetCurrent(current, NormalSelect)
			return
		}
		
		if current == start {
			break
		}
	}
}

// GetCurrent returns the currently focused child view
// Note: In C++ this is current(), but in Go we use GetCurrent() to avoid
// conflict with the exported Current field which derived types may need to access
func (g *TBaseGroup) GetCurrent() TView {
	return g.Current
}

// SelectView selects a specific view in the group
func (g *TBaseGroup) SelectView(view TView, mode SelectMode) {
	LogDebug("SelectView: Called for %T with mode=%d", view, mode)
	// Use g.Self (the actual group like TDeskTop) for comparison if available
	actualGroup := TGroup(g)
	if g.Self != nil {
		if grp, ok := g.Self.(TGroup); ok {
			actualGroup = grp
		}
	}
	
	if view != nil && view.GetOwner() == actualGroup {
		LogDebug("SelectView: View owner matches, calling SetCurrent")
		g.SetCurrent(view, mode)
	} else {
		var ownerType interface{} = nil
		if view != nil {
			ownerType = view.GetOwner()
		}
		LogDebug("SelectView: View is nil or owner doesn't match (view=%v, owner=%T, actualGroup=%T)", 
			view != nil, ownerType, actualGroup)
	}
}

func (g *TBaseGroup) SetCurrent(view TView, mode SelectMode) {
	if g.Current == view {
		return
	}
	
	LogDebug("TBaseGroup.SetCurrent: old=%T, new=%T, mode=%d, groupFocused=%v", 
		g.Current, view, mode, g.GetState(SfFocused))
	
	g.Lock()
	defer g.Unlock()
	
	// Focus the old current view off
	if g.Current != nil {
		g.Current.SetState(SfFocused, false)
	}
	
	// Handle selection states based on mode
	// normalSelect: deselect old, select new
	// enterSelect: keep old selected, select new (for modal)
	// leaveSelect: deselect old, don't select new
	if mode != EnterSelect && g.Current != nil {
		g.Current.SetState(SfSelected, false)
	}
	
	if mode != LeaveSelect && view != nil {
		view.SetState(SfSelected, true)
	}
	
	// Set new current
	g.Current = view
	
	// Focus the new current view if group is focused
	if g.GetState(SfFocused) && view != nil {
		view.SetState(SfFocused, true)
		LogDebug("TBaseGroup.SetCurrent: Set focus on %T", view)
	}
}

// ResetCurrent finds and selects the first selectable view 
// This is called after Z-order changes to ensure proper focus
func (g *TBaseGroup) ResetCurrent() {
	// Find the first visible and selectable view
	newCurrent := g.FirstThat(func(view TView) bool {
		return view.GetState(SfVisible) && 
			   !view.GetState(SfDisabled) &&
			   (view.GetOptions() & OfSelectable) != 0
	})
	
	if newCurrent != nil {
		g.SetCurrent(newCurrent, NormalSelect)
	}
}

func (g *TBaseGroup) GetEvent(event *TEvent) {
	// Delegate to owner to get events
	if g.Owner != nil {
		g.Owner.GetEvent(event)
	} else {
		// No owner, return empty event
		ClearEvent(event)
	}
}

func (g *TBaseGroup) PutEvent(event *TEvent) {
	// Delegate to owner to put events
	if g.Owner != nil {
		g.Owner.PutEvent(event)
	}
}

func (g *TBaseGroup) EventAvail() bool {
	// Check if events are available
	if g.Owner != nil {
		return g.Owner.EventAvail()
	}
	return false
}

func (g *TBaseGroup) ExecView(view TView) uint16 {
	if view == nil {
		return CmCancel
	}
	
	LogDebug("TGroup.ExecView: Starting with view %T", view)
	
	// Save current state
	saveCurrent := g.Current
	saveOwner := view.GetOwner()
	
	// Only insert if view doesn't have an owner (matching C++ lines)
	if saveOwner == nil {
		LogDebug("TGroup.ExecView: Inserting view (no owner)")
		g.Insert(view)
	} else {
		LogDebug("TGroup.ExecView: View already has owner, not inserting")
	}
	
	// Make it modal and current
	view.SetState(SfModal, true)
	g.SetCurrent(view, EnterSelect)
	
	// Execute the view modally if it has an Execute method
	result := uint16(0)
	if executer, ok := view.(interface{ Execute() uint16 }); ok {
		result = executer.Execute()
		LogDebug("TGroup.ExecView: Execute() returned %d", result)
	} else {
		LogDebug("TGroup.ExecView: View does not implement Execute()")
	}
	
	// Only remove if we inserted it
	if saveOwner == nil {
		g.Remove(view)
		// Redraw to clear the area where the modal view was
		if g.Self != nil {
			g.Self.DrawView()
		} else {
			g.DrawView()
		}
		// Screen will be flushed automatically in event loop
	}
	
	// Restore state
	g.SetCurrent(saveCurrent, LeaveSelect)
	view.SetState(SfModal, false)
	
	return result
}

func (g *TBaseGroup) HandleEvent(event *TEvent) {
	// Don't call base handler first for groups - it was consuming all events
	if event.What == EvNothing {
		return
	}
	
	// Check if this is a focused or positional event
	if (event.What & FocusedEvents) != 0 {
		// Three-phase processing for keyboard/command events
		// Phase 1: Pre-process
		g.Phase = PhPreProcess
		g.ForEach(func(view TView) {
			if event.What == EvNothing {
				return
			}
			// Check options and event mask
			if (view.GetOptions()&OfPreProcess) != 0 && g.shouldDeliverEvent(view, event) {
				view.HandleEvent(event)
			}
		})
	
		// Phase 2: Focused
		g.Phase = PhFocused
		if event.What != EvNothing && g.Current != nil && g.shouldDeliverEvent(g.Current, event) {
			if event.What == EvKeyDown {
				LogDebug("TBaseGroup: Delivering KeyDown to current=%T (keycode=%d)", 
					g.Current, event.KeyDown.KeyCode)
			}
			g.Current.HandleEvent(event)
		}
		
		// Phase 3: Post-process
		g.Phase = PhPostProcess
		if event.What != EvNothing {
			g.ForEach(func(view TView) {
				if event.What == EvNothing {
					return
				}
				// Check options and event mask
				if (view.GetOptions()&OfPostProcess) != 0 && g.shouldDeliverEvent(view, event) {
					view.HandleEvent(event)
				}
			})
		}
	} else if event.What != EvNothing {
		// Not a focused event - check if it's positional
		g.Phase = PhFocused
		if (event.What & PositionalEvents) != 0 {
			// Find the first view that contains the mouse position (back to front)
			target := g.findMouseTarget(event)
			LogDebug("TGroup: findMouseTarget returned %T", target)
			
			
			if target != nil {
				canDeliver := g.shouldDeliverEvent(target, event)
				LogDebug("TGroup: shouldDeliverEvent returned %v for %T", canDeliver, target)
				
				
				if canDeliver {
				
					// Pass the event to the target
					target.HandleEvent(event)
					
				} else {
					LogDebug("TGroup: Event delivery blocked by shouldDeliverEvent for %T", target)
				}
			}
		} else {
			// Other events go to all views (including broadcast)
			g.ForEach(func(view TView) {
				if event.What == EvNothing {
					return
				}
				if g.shouldDeliverEvent(view, event) {
					view.HandleEvent(event)
				}
			})
		}
	}
	
}

// shouldDeliverEvent checks if an event should be delivered to a view
func (g *TBaseGroup) shouldDeliverEvent(view TView, event *TEvent) bool {
	LogDebug("shouldDeliverEvent: Checking view %T for event.What=%d", view, event.What)
	if view == nil {
		LogDebug("shouldDeliverEvent: view is nil, returning false")
		return false
	}
	
	// Skip disabled views for positional/focused events
	if view.GetState(SfDisabled) && (event.What&(PositionalEvents|FocusedEvents)) != 0 {
		LogDebug("shouldDeliverEvent: view %T is disabled for positional/focused events, returning false", view)
		return false
	}
	
	// Check event mask - view must accept this type of event
	eventMask := view.GetEventMask()
	LogDebug("shouldDeliverEvent: view %T eventMask=%d & event.What=%d = %d", view, eventMask, event.What, event.What & eventMask)
	if (event.What & eventMask) == 0 {
		LogDebug("shouldDeliverEvent: view %T does not accept this event type (mask=%d), returning false", view, eventMask)
		return false
	}
	
	LogDebug("shouldDeliverEvent: Returning true for view %T", view)
	return true
}

// findMouseTarget finds the view that contains the mouse position
func (g *TBaseGroup) findMouseTarget(event *TEvent) TView {
	if g.Last == nil {
		return nil
	}
	
	// Build a list of all views to search in reverse order
	// (from frontmost to backmost)
	var views []TView
	current := g.Last.NextView()
	for {
		views = append(views, current)
		if current == g.Last {
			break
		}
		current = current.NextView()
	}
	
	// Search from last to first (frontmost to backmost)
	// This ensures topmost windows get mouse events first
	for i := len(views) - 1; i >= 0; i-- {
		view := views[i]
		
		// Check if view is visible and contains the mouse position
		if view.GetState(SfVisible) {
			// Convert mouse to view's local coordinates and check if it's within the view's extent
			// This matches C++ mouseInView behavior
			local := view.MakeLocal(event.Mouse.Where)
			extent := view.GetExtent()
			
			LogDebug("findMouseTarget: Checking view %T at index %d", view, i)
			if win, ok := view.(*TWindow); ok {
				LogDebug("  Window %d: mouse global=(%d,%d), local=(%d,%d), extent=(%d,%d)-(%d,%d), contains=%v",
					win.Number, event.Mouse.Where.X, event.Mouse.Where.Y, 
					local.X, local.Y,
					extent.A.X, extent.A.Y, extent.B.X, extent.B.Y,
					extent.Contains(local))
			}
			
			if extent.Contains(local) {
				LogDebug("  -> Found target: %T", view)
				return view
			}
		}
	}
	
	LogDebug("findMouseTarget: No target found for position (%d,%d)", 
		event.Mouse.Where.X, event.Mouse.Where.Y)
	return nil
}

func (g *TBaseGroup) Draw() {
	// Save current clip rectangle
	oldClip := g.Clip
	
	// Set clip to the intersection with parent's clip during drawing
	g.Clip = g.GetClipRect()
	
	// Draw all child views
	if g.Last == nil {
		return
	}
	
	// Draw from back to front
	current := g.Last.NextView()
	for {
		if current.GetState(SfVisible) {
			current.Draw()
		}
		current = current.NextView()
		if current == g.Last.NextView() {
			break
		}
	}
	
	// Restore original clip rectangle
	g.Clip = oldClip
}

// GetClipRect returns the clipping rectangle for this group
// It intersects this group's extent with the owner's clip rectangle
func (g *TBaseGroup) GetClipRect() TRect {
	clip := g.GetExtent()
	
	// If we have an owner with a clip rectangle, intersect with it
	if g.Owner != nil {
		if ownerGroup, ok := g.Owner.(*TBaseGroup); ok {
			// Convert owner's clip to our coordinate system
			ownerClip := TRect{
				A: TPoint{
					X: ownerGroup.Clip.A.X - g.Origin.X,
					Y: ownerGroup.Clip.A.Y - g.Origin.Y,
				},
				B: TPoint{
					X: ownerGroup.Clip.B.X - g.Origin.X,
					Y: ownerGroup.Clip.B.Y - g.Origin.Y,
				},
			}
			clip = *clip.Intersect(ownerClip)
		}
	}
	
	return clip
}

// DrawView draws the group if visible and exposed
func (g *TBaseGroup) DrawView() {
	if g.GetState(SfVisible) && g.GetState(SfExposed) {
		// Check for incorrect Self reference in debug mode  
		if selfTracking() {
			g.checkSelfReference()
		}
		g.Self.Draw()  // Call through Self for virtual dispatch
	}
}

func (g *TBaseGroup) Redraw() {
	g.Self.Draw()  // Call through Self for virtual dispatch
}

func (g *TBaseGroup) Lock() {
	// Implement if needed for thread safety
}

func (g *TBaseGroup) Unlock() {
	// Implement if needed for thread safety
}

// ShutDown cleans up the group and its children
func (g *TBaseGroup) ShutDown() {
	// Remove all children
	g.RemoveAll()
	// Call base shutdown
	g.TBaseView.ShutDown()
}

// SetState handles group state changes, including SfActive propagation to children
func (g *TBaseGroup) SetState(aState uint16, enable bool) {
	// Call base SetState first
	g.TBaseView.SetState(aState, enable)
	
	// Propagate SfActive and SfDragging to all children (following C++ TGroup::setState)
	if (aState & (SfActive | SfDragging)) != 0 {
		g.ForEach(func(view TView) {
			view.SetState(aState, enable)
		})
	}
}

// ChangeBounds handles resizing of the group and cascades changes to children
func (g *TBaseGroup) ChangeBounds(bounds TRect) {
	// Calculate size delta
	delta := TPoint{
		X: (bounds.B.X - bounds.A.X) - g.Size.X,
		Y: (bounds.B.Y - bounds.A.Y) - g.Size.Y,
	}
	
	if delta.X == 0 && delta.Y == 0 {
		// Just moved, no resize - simple case
		// Use Self for proper virtual dispatch if available
		if g.Self != nil {
			g.Self.SetBounds(bounds)
		} else {
			g.SetBounds(bounds)
		}
		g.Clip = g.GetExtent() // Update clip rectangle
		g.DrawView()
	} else {
		// Resized - need to adjust children
		LogDebug("TBaseGroup.ChangeBounds: About to call SetBounds, g=%T, g.Self=%T", g, g.Self)
		// Use Self for proper virtual dispatch if available
		if g.Self != nil {
			g.Self.SetBounds(bounds)
		} else {
			g.SetBounds(bounds)
		}
		g.Clip = g.GetExtent() // Update clip rectangle for new size
		
		// Recalculate child bounds based on their grow modes
		g.ForEach(func(view TView) {
			var newBounds TRect
			view.CalcBounds(&newBounds, delta)
			view.ChangeBounds(newBounds)
		})
		
		// Redraw parent first to clear old content
		if g.Owner != nil {
			if ownerView, ok := g.Owner.(interface{ DrawView() }); ok {
				ownerView.DrawView()
			}
		} else {
			// Redraw just this group
			g.DrawView()
		}
	}
}

// GetPalette returns the palette for the group
func (g *TBaseGroup) GetPalette() *TPalette {
	if g.Palette != nil {
		return g.Palette
	}
	// Try parent's palette
	if g.Owner != nil {
		return g.Owner.GetPalette()
	}
	return nil
}