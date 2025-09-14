package tvision

// TView is the interface for all view components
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
	Exposed() bool
	
	// State management
	GetState(flag StateFlags) bool
	SetState(flag StateFlags, enable bool)
	Show()
	Hide()
	Focus() bool
	Select(mode SelectMode)
	
	// Event handling
	HandleEvent(event *TEvent) bool
	GetEvent(event *TEvent)
	PutEvent(event *TEvent)
	
	// Validation
	Valid(command CommandCode) bool
	
	// Hierarchy
	GetOwner() TGroup
	SetOwner(owner TGroup)
	
	// View management
	PutInFrontOf(target TView)
	Locate(bounds TRect)
	GetOptions() uint16
	NextView() TView
	PrevView() TView
	SetNext(next TView)
	SetPrev(prev TView)
	
	// Drag support (matching C++ TView)
	DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint)
	GetDragMode() byte
}

// TGroup is the interface for container views
type TGroup interface {
	TView
	
	// Child management
	Remove(view TView)
	InsertBefore(view, before TView)
	MoveToFront(view TView)
	ForEach(fn func(TView))
	IndexOf(view TView) int
	At(index int) TView
	Count() int
	First() TView
	Last() TView
	
	// Drawing
	DrawSubViews(start, end TView)
	Redraw()
	
	// Focus management
	SelectNext()
	SelectPrev()
	GetCurrent() TView
	SetCurrent(view TView)
	
	// Search
	FindByPoint(p TPoint) TView
	
	// Internal access for helper functions
	GetGroupCore() *TGroupCore
}

// SelectMode for view selection
type SelectMode int

const (
	SelectDisable SelectMode = iota
	SelectEnable
)