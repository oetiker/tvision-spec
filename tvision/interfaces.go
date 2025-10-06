package tvision

import "time"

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
	DrawView()
	DrawCursor()
	DrawUnderRect(rect TRect, lastView TView)
	Exposed() bool

	// State management
	GetState(flag StateFlags) bool
	SetState(flag StateFlags, enable bool)
	Show()
	Hide()
	Focus() bool
	Select(mode SelectMode)
	BlockCursor()
	NormalCursor()
	ResetCursor()
	ShutDown()
	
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
	Locate(bounds TRect)
	GetOptions() uint16
	GetNext() TView  // Get raw next pointer (maintains circular list)
	NextView() TView // Get next view for iteration (returns nil at end)
	PrevView() TView
	SetNext(next TView)
	MakeFirst()
	PutInFrontOf(target TView)
	
	// Drag support (matching C++ TView)
	DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint)
	GetDragMode() byte
}

// TGroup is the interface for container views
type TGroup interface {
	TView
	
	// Child management
	Remove(view TView)
	Insert(view TView)
	InsertBefore(view, before TView)
	ExecView(view TView) <-chan CommandCode
	ForEach(fn func(TView))
	IndexOf(view TView) int
	At(index int) TView
	Count() int
	First() TView
	Last() TView
	
	// Drawing
	DrawSubViews(start, end TView)
	Redraw()

	// Clipping
	GetClip() TRect
	SetClip(rect TRect)

	// Focus management
	SelectNext()
	SelectPrev()
	GetCurrent() TView
	SetCurrent(view TView)
	ResetCurrent() // Finds and focuses first selectable view
	
	// Search
	FindByPoint(p TPoint) TView

	// Buffer management
	GetBuffer() []TScreenCell

	// Lock management
	Lock()
	Unlock()
	IsLocked() bool
}

// TProgram is the interface for program components
type TProgram interface {
	TGroup

	// Program lifecycle
	Run()
	Execute() uint16
	EndModal(command uint16)
	Suspend()
	Resume()

	// Event system
	GetEvent(event *TEvent)
	PutEvent(event *TEvent)
	EventAvail() bool
	Idle()

	// Capture stack management
	PushCapture(view TView)
	PopCapture() TView
	PeekCapture() TView
	RouteToCapture(event *TEvent) bool
	ClearCapture()
	HasModalCapture() bool
	PushCaptureHandler(handler TCaptureHandler)
	PopCaptureHandler() TCaptureHandler
	GetCaptureStack() *TCaptureStack

	// Dialog execution
	ExecuteModal(dialog *TDialog) CommandCode
	ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode

	// Screen management
	InitScreen()
	SetScreenMode(mode uint16)
	GetScreen() *TScreen
	GetMenuBar() *TMenuBar
	GetStatusLine() *TStatusLine
	GetDeskTop() *TDeskTop

	// Window management
	InsertWindow(window *TWindow) *TWindow
	ValidView(view TView) TView

	// Timer system
	SetTimer(timeoutMs uint, periodMs int) TTimerId
	KillTimer(id TTimerId)

	// Visual updates
	RegisterPendingVisualUpdate(delay time.Duration, description string) VisualUpdateHandle
	CancelVisualUpdate(handle VisualUpdateHandle)
	HasPendingVisualUpdates() bool

	// Diagnostics
	GetEventDiagnostics() EventDiagnostics
}

// DataExchange interface for views that can exchange data
// Matches C++ setData/getData pattern
type DataExchange interface {
	SetData(data interface{})
	GetData(data interface{})
}

// SelectMode for view selection
type SelectMode int

const (
	SelectDisable SelectMode = iota
	SelectEnable
)