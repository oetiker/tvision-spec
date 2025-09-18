// Package contracts defines the interface contracts for TVision components
// Using Go 1.23+ features including generics where beneficial
package contracts

// TView defines the contract for all view components
type TView interface {
	// Drawing operations
	Draw()                    // Draw the view to screen buffer
	DrawView()               // Draw view and children if visible
	
	// Event handling
	HandleEvent(event *TEvent) bool // Process event, return true if handled
	
	// Geometry management
	GetBounds() TRect         // Get view bounds
	SetBounds(bounds TRect)   // Set view bounds
	SizeLimits(min, max *TPoint) // Get size constraints
	CalcBounds(bounds TRect, delta TPoint) TRect // Calculate new bounds
	ChangeBounds(bounds TRect) // Change bounds and notify
	
	// State management  
	GetState(flags ViewState) bool // Check state flags
	SetState(flags ViewState, enable bool) // Modify state flags
	
	// Hierarchy management
	GetParent() TView         // Get parent container
	SetParent(parent TView)   // Set parent container
	
	// Focus management
	Focus()                   // Request focus
	Valid(command uint16) bool // Validate command
}

// TGroup defines the contract for container components
type TGroup interface {
	TView // Inherits all TView methods
	
	// Child management
	Insert(view TView)        // Add child view
	Remove(view TView)        // Remove child view  
	ForEach(fn func(TView))   // Iterate over children
	IndexOf(view TView) int   // Get child index
	At(index int) TView       // Get child at index
	Count() int               // Get child count
	
	// Focus management
	SelectNext()              // Focus next child
	SelectPrev()              // Focus previous child
	GetCurrent() TView        // Get focused child
	SetCurrent(view TView)    // Set focused child
	
	// Event routing
	HandleEvent(event *TEvent) bool // Route to children
}

// TypedGroup provides a generic container for specific view types
// This allows compile-time type safety for homogeneous collections
type TypedGroup[T TView] interface {
	TView
	
	// Type-safe child management
	Insert(view T)
	Remove(view T) bool
	ForEach(fn func(T))
	At(index int) Option[T]
	Find(predicate func(T) bool) Option[T]
	Count() int
	Children() []T
}

// Supporting types for contracts

type TRect struct {
	A, B TPoint // Top-left and bottom-right corners
}

type TPoint struct {
	X, Y int
}

type TEvent struct {
	Type    EventType
	KeyCode KeyCode  
	Mouse   MouseEvent
	Command uint16
}

type EventType int

const (
	EventKeyboard EventType = iota
	EventMouse
	EventCommand
	EventBroadcast
)

type ViewState uint16

const (
	StateVisible ViewState = 1 << iota
	StateEnabled
	StateFocused
	StateModal
	StateSelected
)

type KeyCode int
type MouseEvent struct {
	Pos     TPoint
	Buttons MouseButton
	Action  MouseAction
}

type MouseButton int
type MouseAction int