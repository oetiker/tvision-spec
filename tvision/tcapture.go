package tvision

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Global counter for generating unique handler IDs
var handlerIDCounter uint64

// TCaptureHandler processes events while on the capture stack.
// Handlers receive events before normal view routing and can
// prevent events from reaching other handlers.
type TCaptureHandler interface {
	// HandleEvent processes an event, returning true if handled.
	// If true is returned, the event will not be passed to other handlers.
	HandleEvent(event *TEvent) bool

	// OnPush is called when the handler is pushed onto the capture stack.
	// This allows the handler to initialize state or save context.
	OnPush(stack *TCaptureStack)

	// OnPop is called when the handler is popped from the capture stack.
	// This allows the handler to clean up state or restore context.
	OnPop(stack *TCaptureStack)

	// CanClose returns true if this handler can be safely popped from the stack.
	// This allows handlers to validate state before removal.
	CanClose() bool

	// GetView returns the associated view, or nil if no view is associated.
	GetView() TView

	// GetID returns a unique identifier for debugging purposes.
	GetID() string
}

// TCaptureStack manages a LIFO stack of capture handlers.
// The topmost handler (last pushed) receives events first.
type TCaptureStack struct {
	mu       sync.RWMutex
	handlers []TCaptureHandler
	program  *TProgramCore
}

// NewTCaptureStack creates a new capture stack
func NewTCaptureStack(program *TProgramCore) *TCaptureStack {
	return &TCaptureStack{
		handlers: make([]TCaptureHandler, 0),
		program:  program,
	}
}

// Push adds a handler to the top of the stack
func (s *TCaptureStack) Push(handler TCaptureHandler) {
	if handler == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if this view already has a handler
	if view := handler.GetView(); view != nil {
		// Remove any existing handler for this view
		s.removeByViewLocked(view)
	}

	// Add the new handler to the end (top of stack)
	s.handlers = append(s.handlers, handler)

	// Notify handler it was pushed
	handler.OnPush(s)

	LogDebug("TCaptureStack.Push: Added handler %T (ID=%s), stack depth now %d",
		handler, handler.GetID(), len(s.handlers))
}

// Pop removes and returns the top handler from the stack
func (s *TCaptureStack) Pop() TCaptureHandler {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.handlers) == 0 {
		return nil
	}

	// Get the top handler (last in the slice)
	lastIdx := len(s.handlers) - 1
	handler := s.handlers[lastIdx]
	s.handlers = s.handlers[:lastIdx]

	// Notify handler it was popped
	handler.OnPop(s)

	LogDebug("TCaptureStack.Pop: Removed handler %s, stack depth now %d",
		handler.GetID(), len(s.handlers))

	return handler
}

// Peek returns the top handler without removing it
func (s *TCaptureStack) Peek() TCaptureHandler {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.handlers) == 0 {
		return nil
	}

	// Return the top handler (last in the slice)
	return s.handlers[len(s.handlers)-1]
}

// RouteEvent routes an event through the capture stack
func (s *TCaptureStack) RouteEvent(event *TEvent) bool {
	s.mu.RLock()
	handlers := make([]TCaptureHandler, len(s.handlers))
	copy(handlers, s.handlers)
	s.mu.RUnlock()

	// Process handlers from top to bottom (end to start)
	for i := len(handlers) - 1; i >= 0; i-- {
		handler := handlers[i]

		// Let handler process the event
		if handler.HandleEvent(event) {
			LogDebug("TCaptureStack.RouteEvent: Event handled by %s", handler.GetID())
			return true
		}
	}

	return false
}

// Clear removes all handlers from the stack
func (s *TCaptureStack) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Pop all handlers in reverse order
	for i := len(s.handlers) - 1; i >= 0; i-- {
		s.handlers[i].OnPop(s)
	}
	
	s.handlers = s.handlers[:0]
	LogDebug("TCaptureStack.Clear: Stack cleared")
}

// Depth returns the current stack depth
func (s *TCaptureStack) Depth() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.handlers)
}

// FindByView finds a handler by its associated view
func (s *TCaptureStack) FindByView(view TView) TCaptureHandler {
	if view == nil {
		return nil
	}
	
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	for _, handler := range s.handlers {
		if handler.GetView() == view {
			return handler
		}
	}
	
	return nil
}

// RemoveByView removes a handler by its associated view
func (s *TCaptureStack) RemoveByView(view TView) bool {
	if view == nil {
		return false
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	return s.removeByViewLocked(view)
}

// removeByViewLocked removes a handler by view (must be called with lock held)
func (s *TCaptureStack) removeByViewLocked(view TView) bool {
	for i, handler := range s.handlers {
		if handler.GetView() == view {
			// Remove the handler
			handler.OnPop(s)
			s.handlers = append(s.handlers[:i], s.handlers[i+1:]...)
			LogDebug("TCaptureStack.removeByViewLocked: Removed handler for view %T", view)
			return true
		}
	}
	return false
}

// GetHandlers returns a copy of all handlers in LIFO order (top to bottom)
func (s *TCaptureStack) GetHandlers() []TCaptureHandler {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]TCaptureHandler, len(s.handlers))
	// Reverse copy to get LIFO order (top of stack first)
	for i := 0; i < len(s.handlers); i++ {
		result[i] = s.handlers[len(s.handlers)-1-i]
	}
	return result
}

// TBaseCaptureHandler provides a base implementation of TCaptureHandler.
// Embed this struct to get default implementations of all methods.
type TBaseCaptureHandler struct {
	id       string         // Unique identifier
	view     TView          // Associated view (optional)
	stack    *TCaptureStack // Reference to containing stack

	// Optional callback functions
	OnPushFunc func(*TCaptureStack) // Called when pushed onto stack
	OnPopFunc  func(*TCaptureStack) // Called when popped from stack
}

// NewTBaseCaptureHandler creates a new base capture handler
func NewTBaseCaptureHandler(view TView) *TBaseCaptureHandler {
	// Generate unique ID
	counter := atomic.AddUint64(&handlerIDCounter, 1)
	id := fmt.Sprintf("handler_%d", counter)

	if view != nil {
		// Include view info in ID for better debugging
		id = fmt.Sprintf("handler_%d_for_%T", counter, view)
	}

	return &TBaseCaptureHandler{
		id:   id,
		view: view,
	}
}

// HandleEvent provides a default implementation that doesn't handle any events
func (h *TBaseCaptureHandler) HandleEvent(event *TEvent) bool {
	return false
}

// OnPush is called when the handler is pushed onto the stack
func (h *TBaseCaptureHandler) OnPush(stack *TCaptureStack) {
	h.stack = stack
	LogDebug("TBaseCaptureHandler.OnPush: %s pushed", h.id)
	if h.OnPushFunc != nil {
		h.OnPushFunc(stack)
	}
}

// OnPop is called when the handler is popped from the stack
func (h *TBaseCaptureHandler) OnPop(stack *TCaptureStack) {
	LogDebug("TBaseCaptureHandler.OnPop: %s popped", h.id)
	if h.OnPopFunc != nil {
		h.OnPopFunc(stack)
	}
	h.stack = nil
}

// CanClose returns true if this handler can be safely popped from the stack
func (h *TBaseCaptureHandler) CanClose() bool {
	return true
}

// GetView returns the associated view
func (h *TBaseCaptureHandler) GetView() TView {
	return h.view
}

// SetView sets the associated view
func (h *TBaseCaptureHandler) SetView(view TView) {
	h.view = view
}

// GetID returns a unique identifier for debugging purposes
func (h *TBaseCaptureHandler) GetID() string {
	return h.id
}

// GetStack returns the capture stack this handler is on
func (h *TBaseCaptureHandler) GetStack() *TCaptureStack {
	return h.stack
}

// PopSelf removes this handler from its capture stack
func (h *TBaseCaptureHandler) PopSelf() bool {
	if h.stack == nil {
		return false
	}
	
	// Find and remove ourselves
	if h.view != nil {
		return h.stack.RemoveByView(h.view)
	}
	
	// If no view, we need to pop until we find ourselves
	handlers := h.stack.GetHandlers()
	for _, handler := range handlers {
		if handler.GetID() == h.id {
			// Found ourselves, now pop until we're gone
			for h.stack.Peek() != nil && h.stack.Peek().GetID() != h.id {
				h.stack.Pop()
			}
			if h.stack.Peek() != nil && h.stack.Peek().GetID() == h.id {
				h.stack.Pop()
				return true
			}
		}
	}
	
	return false
}

// TSimpleCaptureHandler is a basic handler with customizable behavior
type TSimpleCaptureHandler struct {
	*TBaseCaptureHandler
	handleFunc func(*TEvent) bool // Custom event handling function
}

// NewTSimpleCaptureHandler creates a simple handler with a custom handle function
func NewTSimpleCaptureHandler(view TView, handleFunc func(*TEvent) bool) *TSimpleCaptureHandler {
	return &TSimpleCaptureHandler{
		TBaseCaptureHandler: NewTBaseCaptureHandler(view),
		handleFunc:          handleFunc,
	}
}

// HandleEvent calls the custom handle function if provided
func (h *TSimpleCaptureHandler) HandleEvent(event *TEvent) bool {
	if h.handleFunc != nil {
		return h.handleFunc(event)
	}
	return false
}

// SetHandleFunc updates the event handler function
func (h *TSimpleCaptureHandler) SetHandleFunc(f func(*TEvent) bool) {
	h.handleFunc = f
}