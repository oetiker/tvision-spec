package tvision

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
)

// Help context constants

// selfCheckLogger is where we log self-reference issues
var selfCheckLogger *log.Logger
var selfCheckLogFile string
var selfCheckWarned = make(map[string]bool) // Track what we've already warned about

// Maximum number of warnings to track before clearing the map
const maxSelfCheckWarnings = 100

// selfTrackingEnabled is cached at package init to avoid repeated getenv calls
var selfTrackingEnabled bool

func init() {
	selfTrackingEnabled = os.Getenv("TVISION_GO_SELF_TRACKING") == "1"
}

// selfTracking returns the cached value
func selfTracking() bool {
	return selfTrackingEnabled
}

// initSelfTracking initializes the self-tracking log file
func initSelfTracking() {
	if !selfTracking() || selfCheckLogger != nil {
		return // Already initialized or not enabled
	}
	
	// Create a temp file for logging
	tempFile, err := os.CreateTemp("", "tvision_self_check_*.log")
	if err != nil {
		// Fall back to stderr if we can't create a temp file (but keep it clean)
		selfCheckLogger = log.New(os.Stderr, "", 0)
		return
	}
	
	selfCheckLogFile = tempFile.Name()
	selfCheckLogger = log.New(tempFile, "", 0) // No prefix, no automatic timestamps/file info
	
	// Announce the log file location before UI starts
	fmt.Fprintf(os.Stdout, "Running in SetSelf Tracking mode (TVISION_GO_SELF_TRACKING=1)\n")
	fmt.Fprintf(os.Stdout, "Debug log: %s\n\n", selfCheckLogFile)
}

// State flags

// Option flags

// GrowMode flags

// DragMode flags (DmDragMove and DmDragGrow are in tframe.go)

type PhaseType int

const (
	PhFocused PhaseType = iota
	PhPreProcess
	PhPostProcess
)

type SelectMode int

const (
	NormalSelect SelectMode = iota
	EnterSelect
	LeaveSelect
)


// TPalette represents a color palette
type TPalette struct {
	Colors []byte
}

// NewTPalette creates a new palette from a byte array
func NewTPalette(colors []byte) *TPalette {
	return &TPalette{Colors: colors}
}

// TView interface defines the contract for all views in the system
type TView interface {
	// Bounds and positioning
	GetBounds() TRect
	SetBounds(bounds TRect)
	GetExtent() TRect
	GetClipRect() TRect
	GetOrigin() TPoint
	SizeLimits() (min, max TPoint)
	CalcBounds(bounds *TRect, delta TPoint)
	ChangeBounds(bounds TRect)
	GrowTo(x, y int)
	MoveTo(x, y int)
	MakeLocal(global TPoint) TPoint
	
	// Drawing
	Draw()
	DrawView()
	Exposed() bool
	
	// State management
	GetState(flag uint16) bool
	SetState(flag uint16, enable bool)
	Show()
	Hide()
	Focus() bool
	Select(mode SelectMode)
	
	// Event handling
	HandleEvent(event *TEvent)
	GetEvent(event *TEvent)
	PutEvent(event *TEvent)
	EventAvail() bool
	ClearEvent(event *TEvent)
	MouseEvent(event *TEvent, mask uint16) bool
	Valid(command uint16) bool
	
	// Cursor management
	SetCursor(x, y int)
	ShowCursor()
	HideCursor()
	ResetCursor()
	
	// Hierarchy
	GetOwner() TGroup
	SetOwner(owner TGroup)
	NextView() TView
	SetNext(next TView)
	PutInFrontOf(view TView)
	Locate(bounds TRect)
	
	// Help
	GetHelpCtx() uint16
	
	// Data
	DataSize() uint16
	GetData(rec interface{})
	SetData(rec interface{})
	
	// Options
	GetOptions() uint16
	SetOptions(options uint16)
	GetGrowMode() uint16
	SetGrowMode(mode uint16)
	GetDragMode() uint16
	SetDragMode(mode uint16)
	GetEventMask() uint16
	SetEventMask(mask uint16)
	
	// Dragging
	DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint)
	MoveGrow(p TPoint, s TPoint, limits TRect, minSize, maxSize TPoint, mode uint16)
	
	// Virtual dispatch setup
	SetSelf(self TView)
}

// TBaseView provides the base implementation of TView
type TBaseView struct {
	Self         TView   // Points to most derived type for virtual dispatch (must be set by derived types)
	selfInitType string  // Tracks what type Self was initialized to (for debugging)
	Bounds       TRect
	Origin       TPoint
	Size         TPoint
	Cursor       TPoint
	GrowMode     uint16
	DragMode     uint16
	HelpCtx      uint16
	State        uint16
	Options      uint16
	EventMask    uint16
	Owner        TGroup
	Next         TView
}

func NewTBaseView(bounds TRect) *TBaseView {
	v := &TBaseView{
		Bounds:    bounds,
		Origin:    bounds.A,
		Size:      TPoint{X: bounds.B.X - bounds.A.X, Y: bounds.B.Y - bounds.A.Y},
		Cursor:    TPoint{X: 0, Y: 0},
		GrowMode:  0,
		DragMode:  0x01, // DmDragMove value
		State:     SfVisible,
		Options:   0,
		EventMask: EvMouseDown | EvKeyDown | EvCommand,
	}
	v.Self = v  // Set Self to point to this instance by default
	if selfTracking() {
		v.selfInitType = "TBaseView"
	}
	return v
}

func (v *TBaseView) GetBounds() TRect {
	return v.Bounds
}

func (v *TBaseView) SetBounds(bounds TRect) {
	v.Bounds = bounds
	v.Origin = bounds.A
	v.Size.X = bounds.B.X - bounds.A.X
	v.Size.Y = bounds.B.Y - bounds.A.Y
	
	// Ensure Size is never negative
	if v.Size.X < 0 {
		v.Size.X = 0
	}
	if v.Size.Y < 0 {
		v.Size.Y = 0
	}
}

func (v *TBaseView) GetExtent() TRect {
	return NewTRect(0, 0, v.Size.X, v.Size.Y)
}

func (v *TBaseView) GetClipRect() TRect {
	return v.GetExtent()
}

func (v *TBaseView) SizeLimits() (min, max TPoint) {
	// Default minimum is 0,0
	min = TPoint{X: 0, Y: 0}
	
	// Maximum is owner's size if not fixed grow mode
	if (v.GrowMode & GfFixed) == 0 && v.Owner != nil {
		ownerSize := v.Owner.GetBounds()
		max = TPoint{X: ownerSize.B.X - ownerSize.A.X, Y: ownerSize.B.Y - ownerSize.A.Y}
	} else {
		// Otherwise unlimited
		max = TPoint{X: 32767, Y: 32767}
	}
	
	return min, max
}

// grow is a helper function for CalcBounds that handles grow mode calculations
// s is the OLD size (before resize), d is the delta (change in size)
func grow(v *TBaseView, s, d int, i *int) {
	if v.GrowMode&GfGrowRel != 0 {
		// Relative grow mode - proportional resizing
		// This complex formula maintains proportional positioning
		if s != d {
			*i = (*i * s + ((s - d) >> 1)) / (s - d)
		}
	} else {
		// Absolute grow mode - fixed offset
		*i += d
	}
}

func (v *TBaseView) CalcBounds(bounds *TRect, delta TPoint) {
	// Start with current bounds
	*bounds = v.GetBounds()
	
	// If no owner, can't calculate relative positions
	if v.Owner == nil {
		return
	}
	
	// Get owner's CURRENT size (after SetBounds was called)
	// In C++: s = owner->size.x, where owner size has already been updated
	ownerBounds := v.Owner.GetBounds()
	s := ownerBounds.B.X - ownerBounds.A.X
	d := delta.X
	
	// Adjust horizontal bounds based on grow mode
	if v.GrowMode&GfGrowLoX != 0 {
		grow(v, s, d, &bounds.A.X)
	}
	if v.GrowMode&GfGrowHiX != 0 {
		grow(v, s, d, &bounds.B.X)
	}
	
	// Adjust vertical bounds based on grow mode
	s = ownerBounds.B.Y - ownerBounds.A.Y
	d = delta.Y
	
	if v.GrowMode&GfGrowLoY != 0 {
		grow(v, s, d, &bounds.A.Y)
	}
	if v.GrowMode&GfGrowHiY != 0 {
		grow(v, s, d, &bounds.B.Y)
	}
	
	// Ensure bounds are not inverted (B must be >= A)
	if bounds.B.X < bounds.A.X {
		bounds.B.X = bounds.A.X
	}
	if bounds.B.Y < bounds.A.Y {
		bounds.B.Y = bounds.A.Y
	}
	
	// Apply size limits FIRST
	// Use Self for virtual dispatch if available
	var minSize, maxSize TPoint
	if v.Self != nil {
		LogDebug("SetBounds: Using Self.SizeLimits for %T", v.Self)
		minSize, maxSize = v.Self.SizeLimits()
	} else {
		LogDebug("SetBounds: Self is nil, using v.SizeLimits for %T", v)
		minSize, maxSize = v.SizeLimits()
	}
	width := bounds.B.X - bounds.A.X
	height := bounds.B.Y - bounds.A.Y
	
	LogDebug("SetBounds: Requested size %dx%d, min=%v, max=%v", width, height, minSize, maxSize)
	
	// Enforce minimum size
	if width < minSize.X {
		LogDebug("SetBounds: Width %d < min %d, adjusting", width, minSize.X)
		bounds.B.X = bounds.A.X + minSize.X
	}
	if height < minSize.Y {
		LogDebug("SetBounds: Height %d < min %d, adjusting", height, minSize.Y)
		bounds.B.Y = bounds.A.Y + minSize.Y
	}
	
	// Enforce maximum size
	if width > maxSize.X && maxSize.X > 0 {
		bounds.B.X = bounds.A.X + maxSize.X
	}
	if height > maxSize.Y && maxSize.Y > 0 {
		bounds.B.Y = bounds.A.Y + maxSize.Y
	}
	
	// THEN constrain to owner's bounds (but respect minimum size)
	// This is especially important during terminal resize
	if v.Owner != nil {
		ownerExtent := v.Owner.GetExtent()
		
		// If the view is larger than minimum size and extends outside owner,
		// shrink it to fit. But if owner is too small for minimum size,
		// we keep the minimum size (it will be clipped during drawing)
		
		// Adjust position if needed
		if bounds.A.X < 0 {
			shift := -bounds.A.X
			bounds.A.X = 0
			bounds.B.X += shift
		}
		if bounds.A.Y < 0 {
			shift := -bounds.A.Y
			bounds.A.Y = 0
			bounds.B.Y += shift
		}
		
		// If we extend past the owner's bounds, try to fit
		if bounds.B.X > ownerExtent.B.X {
			overrun := bounds.B.X - ownerExtent.B.X
			// First try to shift left
			if bounds.A.X >= overrun {
				bounds.A.X -= overrun
				bounds.B.X -= overrun
			} else {
				// Can't shift enough, resize if larger than minimum
				newWidth := ownerExtent.B.X - bounds.A.X
				if newWidth >= minSize.X {
					bounds.B.X = ownerExtent.B.X
				} else {
					// Keep minimum size, will be clipped
					bounds.B.X = bounds.A.X + minSize.X
				}
			}
		}
		
		if bounds.B.Y > ownerExtent.B.Y {
			overrun := bounds.B.Y - ownerExtent.B.Y
			// First try to shift up
			if bounds.A.Y >= overrun {
				bounds.A.Y -= overrun
				bounds.B.Y -= overrun
			} else {
				// Can't shift enough, resize if larger than minimum
				newHeight := ownerExtent.B.Y - bounds.A.Y
				if newHeight >= minSize.Y {
					bounds.B.Y = ownerExtent.B.Y
				} else {
					// Keep minimum size, will be clipped
					bounds.B.Y = bounds.A.Y + minSize.Y
				}
			}
		}
	}
}

func (v *TBaseView) ChangeBounds(bounds TRect) {
	v.SetBounds(bounds)
	v.DrawView() // Trigger redraw after bounds change
}

func (v *TBaseView) GrowTo(x, y int) {
	r := TRect{
		A: v.Origin,
		B: TPoint{X: v.Origin.X + x, Y: v.Origin.Y + y},
	}
	v.Locate(r) // Use Locate for proper resize with redraw
}

func (v *TBaseView) MoveTo(x, y int) {
	r := TRect{
		A: TPoint{X: x, Y: y},
		B: TPoint{X: x + v.Size.X, Y: y + v.Size.Y},
	}
	v.Locate(r) // Use Locate for proper move with redraw
}

func (v *TBaseView) Draw() {
	// Override in subclasses
}

func (v *TBaseView) DrawView() {
	if v.GetState(SfVisible) && v.GetState(SfExposed) {
		// Check for incorrect Self reference in debug mode
		if selfTracking() {
			v.checkSelfReference()
		}
		v.Self.Draw()  // Call through Self for virtual dispatch
	}
}

func (v *TBaseView) Exposed() bool {
	return v.GetState(SfExposed)
}

func (v *TBaseView) GetState(flag uint16) bool {
	return (v.State & flag) != 0
}

func (v *TBaseView) SetState(flag uint16, enable bool) {
	if enable {
		v.State |= flag
	} else {
		v.State &^= flag
	}
	
	// Handle special state changes (like C++ version)
	if v.Owner == nil {
		return
	}
	
	switch flag {
	case SfVisible:
		if enable {
			// View is being shown - redraw it
			v.DrawView()
		} else {
			// View is being hidden - redraw the area under it
			// This causes the owner to redraw the area where this view was
			if owner, ok := v.Owner.(interface{ DrawView() }); ok {
				owner.DrawView()
			}
		}
	}
}

func (v *TBaseView) Show() {
	v.SetState(SfVisible, true)
}

func (v *TBaseView) Hide() {
	v.SetState(SfVisible, false)
}

func (v *TBaseView) Focus() bool {
	// Check if already selected or modal
	if (v.State&(SfSelected|SfModal)) != 0 {
		LogDebug("Focus: View %T already selected or modal", v.Self)
		return true
	}
	
	// Check if disabled or not visible
	if v.GetState(SfDisabled) || !v.GetState(SfVisible) {
		LogDebug("Focus: View %T disabled or not visible", v.Self)
		return false
	}
	
	result := true
	
	// Recursively focus the owner chain
	if v.Owner != nil {
		LogDebug("Focus: Focusing owner of %T", v.Self)
		result = v.Owner.Focus()
		if result {
			LogDebug("Focus: Owner focused, now selecting %T", v.Self)
			// If owner successfully focused, check current view validation
			// and select this view
			if current := v.Owner.GetCurrent(); current != nil {
				if (current.GetOptions()&OfValidate) != 0 &&
					!current.Valid(CmReleasedFocus) {
					LogDebug("Focus: Current view validation failed")
					return false
				}
			}
			// Select this view making it current in its owner
			// IMPORTANT: Pass v.Self (the actual derived type) not v (the base type)
			actualView := TView(v)
			if v.Self != nil {
				actualView = v.Self
			}
			// Use NormalSelect to properly deselect the previous view
			v.Owner.SelectView(actualView, NormalSelect)
			LogDebug("Focus: SelectView called for %T", actualView)
		} else {
			LogDebug("Focus: Owner focus failed")
		}
	}
	
	LogDebug("Focus: Returning %v for %T", result, v.Self)
	return result
}

func (v *TBaseView) Select(mode SelectMode) {
	// Check if selectable
	if (v.Options & OfSelectable) == 0 || v.Owner == nil {
		return
	}
	
	// Use Self for the actual object if available
	actualView := TView(v)
	if v.Self != nil {
		actualView = v.Self
	}
	LogDebug("Select called for %T with mode=%d, OfTopSelect=%v", actualView, mode, (v.Options&OfTopSelect) != 0)
	
	// If this view has OfTopSelect (like windows), bring it to front
	if (v.Options & OfTopSelect) != 0 {
		LogDebug("Calling MakeFirst because OfTopSelect is set")
		// Use the actual view object (Self) for MakeFirst
		if v.Self != nil {
			v.Owner.MoveToFront(v.Self)
		} else {
			v.Owner.MoveToFront(v)
		}
	} else {
		// Otherwise set as current in the owner with the given mode
		if v.Self != nil {
			v.Owner.SetCurrent(v.Self, mode)
		} else {
			v.Owner.SetCurrent(v, mode)
		}
	}
}

// MakeFirst moves this view to the front of its owner's Z-order
func (v *TBaseView) MakeFirst() {
	LogDebug("MakeFirst called for %T (owner=%T)", v, v.Owner)
	if v.Owner != nil {
		v.Owner.MoveToFront(v)
	}
}

func (v *TBaseView) GetEvent(event *TEvent) {
	// Delegate to owner to get events
	if v.Owner != nil {
		v.Owner.GetEvent(event)
	} else {
		// No owner, return empty event
		ClearEvent(event)
	}
}

func (v *TBaseView) PutEvent(event *TEvent) {
	// Delegate to owner to put events
	if v.Owner != nil {
		v.Owner.PutEvent(event)
	}
}

func (v *TBaseView) HandleEvent(event *TEvent) {
	// Handle mouse down for view activation (matching C++ behavior)
	if event.What == EvMouseDown {
		// If not selected/disabled and is selectable
		if (v.State&(SfSelected|SfDisabled)) == 0 && (v.Options&OfSelectable) != 0 {
			// Try to focus this view
			if !v.Focus() || (v.Options&OfFirstClick) == 0 {
				// Either focus succeeded (and we consumed the click)
				// or view doesn't have OfFirstClick option
				ClearEvent(event)
			}
		}
	}
}

func (v *TBaseView) EventAvail() bool {
	if v.Owner != nil {
		return v.Owner.EventAvail()
	}
	return false
}

func (v *TBaseView) ClearEvent(event *TEvent) {
	event.What = EvNothing
}

// MouseEvent implements the C++ style blocking mouse event loop
// It continuously gets events until either the masked event type or MouseUp occurs
// Returns true if the event matched the mask, false if it was MouseUp
func (v *TBaseView) MouseEvent(event *TEvent, mask uint16) bool {
	for {
		v.GetEvent(event)
		if (event.What & (mask | EvMouseUp)) != 0 {
			break
		}
	}
	return event.What != EvMouseUp
}

func (v *TBaseView) Valid(command uint16) bool {
	return true
}

func (v *TBaseView) SetCursor(x, y int) {
	v.Cursor.X = x
	v.Cursor.Y = y
}

func (v *TBaseView) ShowCursor() {
	v.SetState(SfCursorVis, true)
}

func (v *TBaseView) HideCursor() {
	v.SetState(SfCursorVis, false)
}

func (v *TBaseView) ResetCursor() {
	// Override in subclasses if needed
}

func (v *TBaseView) GetOwner() TGroup {
	return v.Owner
}

func (v *TBaseView) SetOwner(owner TGroup) {
	v.Owner = owner
	// In C++, origin is NOT updated when owner changes
	// Origin stays as bounds.A, and coordinate transformation is handled by makeLocal
}

// MakeLocal converts a global point to local coordinates relative to this view
// It walks up the owner chain subtracting each owner's origin, matching C++ behavior
func (v *TBaseView) MakeLocal(global TPoint) TPoint {
	local := TPoint{
		X: global.X - v.Origin.X,
		Y: global.Y - v.Origin.Y,
	}
	
	// Walk up the owner chain
	current := v.Owner
	for current != nil {
		if view, ok := current.(TView); ok {
			origin := view.GetOrigin()
			local.X -= origin.X
			local.Y -= origin.Y
			current = view.GetOwner()
		} else {
			break
		}
	}
	
	return local
}

func (v *TBaseView) NextView() TView {
	return v.Next
}

func (v *TBaseView) SetNext(next TView) {
	v.Next = next
}

func (v *TBaseView) GetHelpCtx() uint16 {
	return v.HelpCtx
}

func (v *TBaseView) DataSize() uint16 {
	return 0
}

func (v *TBaseView) GetData(rec interface{}) {
	// Override in subclasses
}

func (v *TBaseView) SetData(rec interface{}) {
	// Override in subclasses
}

func (v *TBaseView) GetOptions() uint16 {
	return v.Options
}

func (v *TBaseView) SetOptions(options uint16) {
	v.Options = options
}

func (v *TBaseView) GetGrowMode() uint16 {
	return v.GrowMode
}

func (v *TBaseView) SetGrowMode(mode uint16) {
	v.GrowMode = mode
}

func (v *TBaseView) GetDragMode() uint16 {
	return v.DragMode
}

func (v *TBaseView) SetDragMode(mode uint16) {
	v.DragMode = mode
}

func (v *TBaseView) GetEventMask() uint16 {
	return v.EventMask
}

func (v *TBaseView) SetEventMask(mask uint16) {
	v.EventMask = mask
}

// DragView implements interactive dragging of a view
func (v *TBaseView) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	LogDebug("DragView: Starting drag with mode %d, limits (%d,%d)-(%d,%d)", 
		mode, limits.A.X, limits.A.Y, limits.B.X, limits.B.Y)
	
	// Save original position and size for escape key
	originalBounds := v.GetBounds()
	p := originalBounds.A
	s := TPoint{X: originalBounds.B.X - originalBounds.A.X, Y: originalBounds.B.Y - originalBounds.A.Y}
	
	LogDebug("DragView: Original bounds (%d,%d)-(%d,%d)", 
		originalBounds.A.X, originalBounds.A.Y, originalBounds.B.X, originalBounds.B.Y)
	
	// Set dragging state
	LogDebug("DragView: Setting SfDragging=true")
	v.SetState(SfDragging, true)
	defer func() {
		v.SetState(SfDragging, false)
		// Force redraw after dragging ends to restore normal colors
		if ProgramInstance != nil && ProgramInstance.DeskTop != nil {
			LogDebug("DragView: Forcing desktop redraw after clearing SfDragging")
			ProgramInstance.DeskTop.DrawView()
			// Screen will be flushed automatically in event loop
		}
	}()
	
	// Force immediate desktop redraw to show drag colors
	if ProgramInstance != nil && ProgramInstance.DeskTop != nil {
		LogDebug("DragView: Forcing desktop redraw after setting SfDragging")
		ProgramInstance.DeskTop.DrawView()
		// Screen will be flushed automatically in event loop
	}
	
	if event.What == EvMouseDown {
		// Mouse dragging
		v.dragMouse(event, mode, limits, minSize, maxSize, &p, &s)
	} else if event.What == EvKeyDown {
		// Keyboard dragging
		v.dragKeyboard(event, mode, limits, minSize, maxSize, &p, &s, originalBounds)
	}
	
	// Clear the event as it's been handled
	ClearEvent(event)
}

// dragMouse handles mouse-based dragging
func (v *TBaseView) dragMouse(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint, p, s *TPoint) {
	// Calculate initial mouse offset relative to view position
	mouse := MakeGlobal(event.Mouse.Where, TPoint{})
	
	var offset TPoint
	if mode&DmDragMove != 0 {
		// For move, offset is from mouse to view origin
		offset = TPoint{X: mouse.X - p.X, Y: mouse.Y - p.Y}
	} else if mode&DmDragGrow != 0 {
		// For grow from bottom-right, offset is from mouse to bottom-right corner
		offset = TPoint{X: mouse.X - (p.X + s.X), Y: mouse.Y - (p.Y + s.Y)}
	} else if mode&DmDragGrowLeft != 0 {
		// For grow from bottom-left, offset is from mouse to bottom-left corner
		offset = TPoint{X: mouse.X - p.X, Y: mouse.Y - (p.Y + s.Y)}
	}
	
	// Track mouse movement until button release
	for {
		var ev TEvent
		if v.Owner != nil {
			LogDebug("DragView: Calling GetEvent to wait for mouse events")
			v.Owner.GetEvent(&ev)
			LogDebug("DragView: Got event What=%d, Mouse at (%d,%d)", ev.What, ev.Mouse.Where.X, ev.Mouse.Where.Y)
		} else {
			return // Can't get events without owner
		}
		
		if ev.What == EvMouseUp {
			break
		}
		
		if ev.What == EvMouseMove {
			mouse = MakeGlobal(ev.Mouse.Where, TPoint{})
			
			if mode&DmDragMove != 0 {
				// Move mode: update position
				newP := TPoint{X: mouse.X - offset.X, Y: mouse.Y - offset.Y}
				v.MoveGrow(newP, *s, limits, minSize, maxSize, uint16(mode))
				*p = v.Origin  // Get actual position after constraints
			} else if mode&DmDragGrow != 0 {
				// Grow mode: update size from bottom-right
				newS := TPoint{X: mouse.X - p.X - offset.X, Y: mouse.Y - p.Y - offset.Y}
				v.MoveGrow(*p, newS, limits, minSize, maxSize, uint16(mode))
				*s = v.Size  // Get actual size after constraints
			} else if mode&DmDragGrowLeft != 0 {
				// Grow mode: update size from bottom-left
				newX := mouse.X - offset.X
				newS := TPoint{X: p.X + s.X - newX, Y: mouse.Y - p.Y - offset.Y}
				newP := TPoint{X: newX, Y: p.Y}
				v.MoveGrow(newP, newS, limits, minSize, maxSize, uint16(mode))
				*p = v.Origin  // Get actual position after constraints
				*s = v.Size    // Get actual size after constraints
			}
			
			// Redraw the entire desktop to show the movement
			// Walk up to find the top-level view (usually TProgram/TApplication)
			topView := v.Owner
			for topView != nil && topView.GetOwner() != nil {
				topView = topView.GetOwner()
			}
			if topView != nil {
				topView.DrawView()
				// Screen will be flushed automatically in event loop
			}
		}
	}
}

// keyEvent waits for a keyboard event (matching C++ TView::keyEvent)
func (v *TBaseView) keyEvent(event *TEvent) {
	for {
		v.GetEvent(event)
		if event.What == EvKeyDown {
			return
		}
	}
}

// dragKeyboard handles keyboard-based dragging
func (v *TBaseView) dragKeyboard(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint, p, s *TPoint, originalBounds TRect) {
	LogDebug("dragKeyboard: Entering keyboard drag mode with mode=%d", mode)
	
	// Keyboard drag loop - keep getting events until we get Enter or Esc
	for {
		// Wait for a keyboard event (like C++ keyEvent method)
		v.keyEvent(event)
		
		LogDebug("dragKeyboard: Got key event KeyCode=0x%04X", event.KeyDown.KeyCode)
		
		// Process the keyboard event
		handled := false
		
		// Helper function to apply changes based on mode and shift state
		// This matches the C++ change() method logic
		applyDelta := func(delta TPoint) {
			if (mode&DmDragMove) != 0 && (event.KeyDown.ControlKeyState&KbShift) == 0 {
				// Move mode: no Shift key pressed
				*p = TPoint{X: p.X + delta.X, Y: p.Y + delta.Y}
				handled = true
			} else if (mode&DmDragGrow) != 0 && (event.KeyDown.ControlKeyState&KbShift) != 0 {
				// Resize mode: Shift key pressed
				*s = TPoint{X: s.X + delta.X, Y: s.Y + delta.Y}
				handled = true
			}
		}
		
		switch event.KeyDown.KeyCode {
		case KbLeft:
			if (event.KeyDown.ControlKeyState & KbCtrlShift) != 0 {
				// Ctrl key pressed (fast movement) - check just Ctrl bit, not Shift
				applyDelta(TPoint{X: -8, Y: 0})
			} else {
				// Normal movement
				applyDelta(TPoint{X: -1, Y: 0})
			}
			
		case KbRight:
			if (event.KeyDown.ControlKeyState & KbCtrlShift) != 0 {
				// Ctrl key pressed (fast movement)
				applyDelta(TPoint{X: 8, Y: 0})
			} else {
				// Normal movement
				applyDelta(TPoint{X: 1, Y: 0})
			}
			
		case KbUp:
			if (event.KeyDown.ControlKeyState & KbCtrlShift) != 0 {
				// Ctrl key pressed (fast movement)
				applyDelta(TPoint{X: 0, Y: -4})
			} else {
				// Normal movement
				applyDelta(TPoint{X: 0, Y: -1})
			}
			
		case KbDown:
			if (event.KeyDown.ControlKeyState & KbCtrlShift) != 0 {
				// Ctrl key pressed (fast movement)
				applyDelta(TPoint{X: 0, Y: 4})
			} else {
				// Normal movement
				applyDelta(TPoint{X: 0, Y: 1})
			}
			
		case KbHome:
			if mode&DmDragMove != 0 {
				p.X = limits.A.X
				handled = true
			}
			
		case KbEnd:
			if mode&DmDragMove != 0 {
				p.X = limits.B.X - s.X
				handled = true
			}
			
		case KbPgUp:
			if mode&DmDragMove != 0 {
				p.Y = limits.A.Y
				handled = true
			}
			
		case KbPgDn:
			if mode&DmDragMove != 0 {
				p.Y = limits.B.Y - s.Y
				handled = true
			}
			
		// Handle Shift+Arrow keys for resize
		case KbShiftLeft:
			if mode&DmDragGrow != 0 {
				// Shift+Arrow: resize
				*s = TPoint{X: s.X - 1, Y: s.Y}
				handled = true
			}
		case KbShiftRight:
			if mode&DmDragGrow != 0 {
				// Shift+Arrow: resize
				*s = TPoint{X: s.X + 1, Y: s.Y}
				handled = true
			}
		case KbShiftUp:
			if mode&DmDragGrow != 0 {
				// Shift+Arrow: resize
				*s = TPoint{X: s.X, Y: s.Y - 1}
				handled = true
			}
		case KbShiftDown:
			if mode&DmDragGrow != 0 {
				// Shift+Arrow: resize
				*s = TPoint{X: s.X, Y: s.Y + 1}
				handled = true
			}
			
		// Handle Ctrl+Arrow keys for fast movement
		case KbCtrlLeft:
			if mode&DmDragMove != 0 {
				// Ctrl+Arrow: fast move
				*p = TPoint{X: p.X - 8, Y: p.Y}
				handled = true
			}
		case KbCtrlRight:
			if mode&DmDragMove != 0 {
				// Ctrl+Arrow: fast move
				*p = TPoint{X: p.X + 8, Y: p.Y}
				handled = true
			}
		case KbCtrlUp:
			if mode&DmDragMove != 0 {
				// Ctrl+Arrow: fast move
				*p = TPoint{X: p.X, Y: p.Y - 4}
				handled = true
			}
		case KbCtrlDown:
			if mode&DmDragMove != 0 {
				// Ctrl+Arrow: fast move
				*p = TPoint{X: p.X, Y: p.Y + 4}
				handled = true
			}
			
		case KbEsc:
			// Restore original bounds and exit
			v.Locate(originalBounds)
			return
			
		case KbEnter:
			// Accept the new position/size and exit
			return
		}
		
		// Check for any key that should exit drag mode (for safety)
		if event.KeyDown.KeyCode == KbEsc || event.KeyDown.KeyCode == KbEnter {
			return
		}
		
		// Apply the new position/size with constraints and redraw
		if handled {
			v.MoveGrow(*p, *s, limits, minSize, maxSize, uint16(mode))
			
			// Redraw the desktop to clear old position and show new position
			if ProgramInstance != nil && ProgramInstance.DeskTop != nil {
				ProgramInstance.DeskTop.DrawView()
			}
			
			// Screen will be flushed automatically in event loop
		}
	}
}

// MoveGrow moves and/or resizes the view with constraints
func (v *TBaseView) MoveGrow(p TPoint, s TPoint, limits TRect, minSize, maxSize TPoint, mode uint16) {
	// Enforce minimum size
	if s.X < minSize.X {
		s.X = minSize.X
	}
	if s.Y < minSize.Y {
		s.Y = minSize.Y
	}
	
	// Enforce maximum size
	if maxSize.X > 0 && s.X > maxSize.X {
		s.X = maxSize.X
	}
	if maxSize.Y > 0 && s.Y > maxSize.Y {
		s.Y = maxSize.Y
	}
	
	// Apply position limits based on mode flags
	if mode&uint16(DmLimitLoX) != 0 && p.X < limits.A.X {
		p.X = limits.A.X
	}
	if mode&uint16(DmLimitLoY) != 0 && p.Y < limits.A.Y {
		p.Y = limits.A.Y
	}
	if mode&uint16(DmLimitHiX) != 0 && p.X+s.X > limits.B.X {
		p.X = limits.B.X - s.X
	}
	if mode&uint16(DmLimitHiY) != 0 && p.Y+s.Y > limits.B.Y {
		p.Y = limits.B.Y - s.Y
	}
	
	// Ensure the view stays within limits
	if p.X < limits.A.X {
		p.X = limits.A.X
	}
	if p.Y < limits.A.Y {
		p.Y = limits.A.Y
	}
	if p.X + s.X > limits.B.X {
		if mode&uint16(DmDragGrow) != 0 || mode&uint16(DmDragGrowLeft) != 0 {
			s.X = limits.B.X - p.X
		} else {
			p.X = limits.B.X - s.X
		}
	}
	if p.Y + s.Y > limits.B.Y {
		if mode&uint16(DmDragGrow) != 0 || mode&uint16(DmDragGrowLeft) != 0 {
			s.Y = limits.B.Y - p.Y
		} else {
			p.Y = limits.B.Y - s.Y
		}
	}
	
	// Apply the new bounds
	newBounds := TRect{A: TPoint{X: p.X, Y: p.Y}, B: TPoint{X: p.X + s.X, Y: p.Y + s.Y}}
	v.Locate(newBounds)
}

// WriteBuf writes a buffer of TScreenCells to the view (matching C++ API)
func (v *TBaseView) WriteBuf(x, y, w, h int, buf *TDrawBuffer) {
	if buf == nil {
		return
	}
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
func (v *TBaseView) WriteChar(x, y int, ch rune, attr TColorAttr) {
	// Check bounds and visibility
	if !v.isVisible() || !v.inBounds(x, y) {
		return
	}
	
	// Check clipping against all owner groups up the chain
	// Start with the position relative to this view
	clipX := x
	clipY := y
	currentView := TView(v)
	
	// Walk up the owner chain checking clip rectangles
	for currentView.GetOwner() != nil {
		owner := currentView.GetOwner()
		origin := currentView.GetOrigin()
		
		// Transform to owner's coordinate system
		clipX += origin.X
		clipY += origin.Y
		
		// Check against owner's clip if it's a group
		if group, ok := owner.(*TBaseGroup); ok {
			if clipX < group.Clip.A.X || clipX >= group.Clip.B.X ||
			   clipY < group.Clip.A.Y || clipY >= group.Clip.B.Y {
				return // Outside clip bounds, don't draw
			}
		}
		
		currentView = owner
	}
	
	// Transform to absolute screen coordinates
	absX, absY := v.makeGlobal(x, y)
	
	// Write to screen buffer
	if Screen != nil {
		Screen.SetCell(absX, absY, ch, attr)
	}
}


// GetColor retrieves a color from the palette
func (v *TBaseView) GetColor(index byte) TColorAttr {
	// Walk up the owner chain to find a palette
	owner := v.Owner
	for owner != nil {
		if palette := owner.GetPalette(); palette != nil {
			if int(index) < len(palette.Colors) {
				return NewColorAttrBIOS(palette.Colors[index])
			}
		}
		owner = owner.GetOwner()
	}
	// Default color if no palette found
	return NewColorAttrBIOS(0x07)
}

// GetThemeColor returns a color from the current theme by semantic key
func (v *TBaseView) GetThemeColor(key string) TColorAttr {
	return GetThemeColor(key)
}

// ReadScreenCell reads the current character and attributes at a view-relative position
// This allows views to sample what's already on the screen (useful for transparent effects like shadows)
func (v *TBaseView) ReadScreenCell(x, y int) (rune, TColorAttr) {
	// Convert view-relative coordinates to global screen coordinates
	globalX, globalY := v.makeGlobal(x, y)
	
	// Read from the global screen buffer
	if Screen != nil {
		return Screen.GetCell(globalX, globalY)
	}
	
	// Fallback if screen is not available
	defaultAttr := GetThemeColor("desktop.background")
	return ' ', defaultAttr
}

// makeGlobal transforms view-relative coordinates to absolute screen coordinates
func (v *TBaseView) makeGlobal(x, y int) (int, int) {
	globalX := x + v.Origin.X
	globalY := y + v.Origin.Y
	
	// Walk up the owner chain
	owner := v.Owner
	for owner != nil {
		origin := owner.GetOrigin()
		globalX += origin.X
		globalY += origin.Y
		owner = owner.GetOwner()
	}
	
	return globalX, globalY
}

// isVisible checks if the view and all its parents are visible
func (v *TBaseView) isVisible() bool {
	if !v.GetState(SfVisible) {
		return false
	}
	
	// Check parent visibility
	owner := v.Owner
	for owner != nil {
		if !owner.GetState(SfVisible) {
			return false
		}
		owner = owner.GetOwner()
	}
	
	return true
}

// inBounds checks if the coordinates are within the view's bounds
func (v *TBaseView) inBounds(x, y int) bool {
	return x >= 0 && x < v.Size.X && y >= 0 && y < v.Size.Y
}

// GetOrigin returns the origin point of the view
func (v *TBaseView) GetOrigin() TPoint {
	return v.Origin
}

// SetSelf sets the Self reference for virtual dispatch
// This must be called by derived types after construction
func (v *TBaseView) SetSelf(self TView) {
	v.Self = self
	if selfTracking() {
		// Mark that SetSelf was called with the derived type
		v.selfInitType = fmt.Sprintf("%T", self)
	}
}

// getCallerInfo tries to determine what type is actually using this view
func getCallerInfo() string {
	// Look at the call stack to find useful context
	pc := make([]uintptr, 10)
	n := runtime.Callers(3, pc) // Skip runtime.Callers, getCallerInfo, and checkSelfReference
	if n > 0 {
		frames := runtime.CallersFrames(pc[:n])
		for {
			frame, more := frames.Next()
			// Look for a constructor function (New*)
			if strings.Contains(frame.Function, ".New") && !strings.Contains(frame.Function, "tvision.") {
				parts := strings.Split(frame.Function, ".")
				if len(parts) >= 2 {
					// Get the function name, e.g., "main.NewEventWindow"
					return fmt.Sprintf("%s (defined in %s:%d)", parts[len(parts)-1], frame.File, frame.Line)
				}
			}
			if !more {
				break
			}
		}
	}
	return ""
}

// checkSelfReference checks if Self was properly set to the most derived type
func (v *TBaseView) checkSelfReference() {
	// Make sure logger is initialized
	if selfCheckLogger == nil {
		initSelfTracking()
		if selfCheckLogger == nil {
			return // Can't log without logger
		}
	}
	
	// Simple check: if selfInitType still has its constructor value,
	// SetSelf wasn't called by the derived type
	currentSelfType := fmt.Sprintf("%T", v.Self)
	
	
	// Check common problematic patterns
	switch v.Self.(type) {
	case *TBaseView:
		if v.selfInitType == "TBaseView" && currentSelfType != "*tvision.TBaseView" {
			// Self still points to base, but we're in a derived type
			return // This is OK for simple TBaseView
		}
	case *TBaseGroup:
		if v.selfInitType == "TBaseView" {
			// TBaseGroup constructor updated it, but derived type didn't
			selfCheckLogger.Printf("WARNING: View has Self pointing to TBaseGroup but may need to point to a more derived type. Call SetSelf(self) in your constructor!")
		}
	case *TWindow:
		// If selfInitType is TWindow, it means TWindow's constructor was the last to set it
		// This is wrong if we're being called from a custom type
		if v.selfInitType == "TWindow" {
			// Get the window title for additional context
			windowTitle := ""
			if window, ok := v.Self.(*TWindow); ok && window.Title != "" {
				windowTitle = window.Title
			}
			
			// Create a key for duplicate detection
			warningKey := fmt.Sprintf("TWindow:%s", windowTitle)
			if selfCheckWarned[warningKey] {
				return // Already warned about this
			}
			
			// Prevent unbounded growth of the warning map
			if len(selfCheckWarned) >= maxSelfCheckWarnings {
				// Clear the map to prevent memory leaks
				selfCheckWarned = make(map[string]bool)
			}
			selfCheckWarned[warningKey] = true
			
			// Try to find the constructor that created this
			callerInfo := getCallerInfo()
			
			if callerInfo != "" {
				selfCheckLogger.Printf("WARNING: %s created a view with title %q but forgot to call SetSelf(self)! Add 'w.SetSelf(w)' to the constructor.", callerInfo, windowTitle)
			} else if windowTitle != "" {
				selfCheckLogger.Printf("WARNING: Custom view with window title %q forgot to call SetSelf(self) in constructor! Virtual dispatch will not work correctly.", windowTitle)
			} else {
				selfCheckLogger.Printf("WARNING: Custom view embedding TWindow forgot to call SetSelf(self) in constructor! Virtual dispatch will not work correctly.")
			}
		}
	default:
		// Self points to a derived type - check if it's the right one
		// This is hard to check without more context
	}
}

// PutInFrontOf moves this view in front of the target view
func (v *TBaseView) PutInFrontOf(target TView) {
	if v.Owner == nil || target == nil || target.GetOwner() != v.Owner {
		return
	}
	
	// If we're already in front of target, nothing to do
	if v.Next == target {
		return
	}
	
	// Lock the owner to prevent redraws during reordering
	v.Owner.Lock()
	defer v.Owner.Unlock()
	
	// Remove this view from its current position
	v.Owner.Remove(v)
	
	// Find the view that points to target and insert v in between
	if group, ok := v.Owner.(*TBaseGroup); ok {
		// If target is the first view (Last.Next), insert after Last
		if group.Last != nil && group.Last.NextView() == target {
			v.SetNext(target)
			group.Last.SetNext(v)
		} else {
			// Find the view before target
			var prev TView
			if group.Last != nil {
				prev = group.Last.NextView()
				for prev != nil && prev.NextView() != target {
					prev = prev.NextView()
					if prev == group.Last {
						// Target not found or we've looped around
						return
					}
				}
				if prev != nil {
					v.SetNext(target)
					prev.SetNext(v)
				}
			}
		}
		
		// After reordering, reset current to ensure proper focus
		// This matches the C++ behavior
		if (v.Options & OfSelectable) != 0 {
			group.ResetCurrent()
		}
	}
}

// Locate moves and resizes the view to the specified bounds with size limits enforcement
func (v *TBaseView) Locate(bounds TRect) {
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
	
	// Apply clamped bounds
	clampedBounds := TRect{
		A: bounds.A,
		B: TPoint{X: bounds.A.X + width, Y: bounds.A.Y + height},
	}
	
	// Only update if bounds actually changed
	if !clampedBounds.Equals(v.Bounds) {
		// Use ChangeBounds to properly update and trigger redraws
		// This matches the C++ implementation where locate() calls changeBounds()
		v.Self.ChangeBounds(clampedBounds)
	}
}

// ShutDown performs cleanup when the view is destroyed
func (v *TBaseView) ShutDown() {
	v.Hide()
	if v.Owner != nil {
		v.Owner.Remove(v)
	}
}