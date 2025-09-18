// Package contracts defines event capture contracts
package contracts

// EventCapturer defines the contract for views that can capture events
type EventCapturer interface {
	TView
	
	// Capture control
	BeginCapture()           // Start capturing events
	EndCapture()             // Stop capturing events
	IsCapturing() bool       // Check if currently capturing
	
	// Capture configuration
	GetCaptureMode() CaptureMode // Get capture mode
	SetCaptureMode(mode CaptureMode) // Set capture mode
}

// CaptureManager defines the contract for managing event capture
type CaptureManager interface {
	// Stack operations
	PushCapture(view TView) error    // Add view to capture stack
	PopCapture() (TView, error)       // Remove top of capture stack
	PeekCapture() TView               // View top without removing
	ClearCaptures()                   // Clear entire stack
	
	// Stack queries
	GetCaptureDepth() int             // Number of captures
	IsCapturing(view TView) bool      // Check if view is capturing
	GetCaptureStack() []TView         // Get copy of stack
	
	// Event routing
	RouteToCapture(event *TEvent) bool // Route event to capture stack
}

// GenericCaptureStack provides a type-safe capture stack
type GenericCaptureStack[T TView] struct {
	items []T
	modes []CaptureMode
}

func NewCaptureStack[T TView]() *GenericCaptureStack[T] {
	return &GenericCaptureStack[T]{
		items: make([]T, 0),
		modes: make([]CaptureMode, 0),
	}
}

func (s *GenericCaptureStack[T]) Push(view T, mode CaptureMode) {
	s.items = append(s.items, view)
	s.modes = append(s.modes, mode)
}

func (s *GenericCaptureStack[T]) Pop() Option[T] {
	if len(s.items) == 0 {
		return None[T]()
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	s.modes = s.modes[:len(s.modes)-1]
	return Some(item)
}

func (s *GenericCaptureStack[T]) Peek() Option[T] {
	if len(s.items) == 0 {
		return None[T]()
	}
	return Some(s.items[len(s.items)-1])
}

// CaptureMode defines what events can be captured
type CaptureMode int

const (
	CaptureAll CaptureMode = iota      // Capture all events
	CaptureKeyboard                    // Only keyboard events
	CaptureMouse                        // Only mouse events
	CaptureExceptAlt                   // All except Alt+key combos
	CaptureCustom                       // Use custom filter
)

// CaptureFilter defines custom capture filtering
type CaptureFilter interface {
	ShouldCapture(event *TEvent) bool // Return true to capture event
}

// CaptureStack errors
type CaptureError struct {
	Op      string // Operation that failed
	View    TView  // View involved (may be nil)
	Message string // Error description
}

func (e *CaptureError) Error() string {
	if e.View != nil {
		return e.Op + ": " + e.Message
	}
	return e.Op + ": " + e.Message + " (empty stack)"
}