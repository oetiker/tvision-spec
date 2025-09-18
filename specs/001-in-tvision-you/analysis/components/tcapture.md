# TCapture - Advanced Event Capture System

## Overview
The `tcapture.go` file implements a sophisticated event capture and routing system that has no equivalent in the original C++ TVision. This modernization component provides advanced event management capabilities essential for complex UI operations, modal dialogs, drag-and-drop, and visual testing.

## Core Architecture

### TCaptureHandler Interface
```go
type TCaptureHandler interface {
    HandleEvent(event *TEvent) bool        // Process events
    OnPush(stack *TCaptureStack)          // Stack entry callback
    OnPop(stack *TCaptureStack)           // Stack exit callback
    GetPriority() int                     // Event processing priority
    IsModal() bool                        // Blocks lower priority handlers
    CanClose() bool                       // Validation for safe removal
    GetView() TView                       // Associated view (optional)
    GetID() string                        // Unique debugging identifier
}
```

### TCaptureStack - Priority-Based Event Router
```go
type TCaptureStack struct {
    mu       sync.RWMutex      // Thread-safe operations
    handlers []TCaptureHandler // Sorted by priority
    program  *TProgram         // Program context
}
```

**Key Features:**
- **Priority-based routing**: Higher priority handlers receive events first
- **Modal support**: Modal handlers block events to lower priority handlers
- **Thread safety**: Concurrent access protection with RWMutex
- **Automatic sorting**: Maintains priority order automatically

## Advanced Event Routing

### Priority-Based Processing
```go
func (s *TCaptureStack) RouteEvent(event *TEvent) bool {
    // Copy handlers to avoid lock contention
    handlers := make([]TCaptureHandler, len(s.handlers))
    copy(handlers, s.handlers)

    var modalFound bool

    // Process in priority order (highest first)
    for _, handler := range handlers {
        if handler.IsModal() {
            modalFound = true
        }

        if handler.HandleEvent(event) {
            return true // Event consumed
        }

        // Modal handlers block further processing
        if modalFound {
            return false
        }
    }

    return false
}
```

**Algorithm Benefits:**
1. **Lock-free processing**: Copies handler list to minimize lock contention
2. **Modal blocking**: Modal handlers prevent event propagation
3. **Priority enforcement**: Ensures high-priority handlers get first chance
4. **Early termination**: Stops processing when event is handled

### Standard Priority Levels
- **Normal**: 0 - Regular UI components
- **Menu**: 10 - Menu system operations
- **Dialog**: 20 - Dialog and popup windows
- **Drag**: 30 - Drag-and-drop operations
- **Testing**: Custom priorities for visual testing framework

## Handler Lifecycle Management

### Stack Operations
```go
func (s *TCaptureStack) Push(handler TCaptureHandler) {
    // Prevent duplicate view handlers
    if view := handler.GetView(); view != nil {
        s.removeByViewLocked(view)
    }

    // Add and sort by priority
    s.handlers = append(s.handlers, handler)
    s.sortHandlersLocked()

    // Notify handler
    handler.OnPush(s)
}
```

**Lifecycle Features:**
- **Duplicate prevention**: One handler per view maximum
- **Automatic sorting**: Maintains priority order
- **Lifecycle notifications**: OnPush/OnPop callbacks
- **State management**: Handlers can initialize/cleanup resources

### View Association
```go
func (s *TCaptureStack) RemoveByView(view TView) bool {
    // Safe handler removal by view reference
    for i, handler := range s.handlers {
        if handler.GetView() == view {
            handler.OnPop(s)
            s.handlers = append(s.handlers[:i], s.handlers[i+1:]...)
            return true
        }
    }
    return false
}
```

## Base Handler Implementation

### TBaseCaptureHandler
```go
type TBaseCaptureHandler struct {
    id       string         // Unique identifier for debugging
    view     TView          // Associated view (optional)
    priority int            // Processing priority
    modal    bool           // Modal behavior flag
    stack    *TCaptureStack // Reference to containing stack

    // Optional callback functions
    OnPushFunc func(*TCaptureStack)
    OnPopFunc  func(*TCaptureStack)
}
```

**Features:**
- **Unique identification**: Atomic counter-based ID generation
- **Flexible callbacks**: Optional push/pop behavior customization
- **View type identification**: Debug IDs include view type names
- **Self-management**: Handlers can remove themselves from stack

### TSimpleCaptureHandler
```go
type TSimpleCaptureHandler struct {
    *TBaseCaptureHandler
    handleFunc func(*TEvent) bool // Custom event handling
}
```

Provides easy event handling through function closures:
```go
handler := NewTSimpleCaptureHandler(view, 20, true, func(event *TEvent) bool {
    if event.What == evKeyDown && event.KeyDown.KeyCode == kbEsc {
        // Handle escape key
        return true
    }
    return false
})
```

## Advanced Features

### Modal Handler Support
Modal handlers create exclusive event processing contexts:

```go
if handler.IsModal() {
    modalFound = true
}

// Process event...

if modalFound {
    return false // Block further propagation
}
```

**Use Cases:**
- **Dialog boxes**: Prevent background interaction
- **Menu systems**: Exclusive menu navigation
- **Drag operations**: Capture all mouse movement
- **Testing frameworks**: Isolate test events

### Thread Safety
The system provides comprehensive thread safety:

```go
type TCaptureStack struct {
    mu       sync.RWMutex      // Reader-writer lock
    handlers []TCaptureHandler // Protected handler list
}

func (s *TCaptureStack) RouteEvent(event *TEvent) bool {
    s.mu.RLock()
    handlers := make([]TCaptureHandler, len(s.handlers))
    copy(handlers, s.handlers)
    s.mu.RUnlock()
    // Process without holding lock
}
```

**Benefits:**
- **Concurrent reads**: Multiple goroutines can read handler list
- **Protected writes**: Handler modifications are serialized
- **Lock minimization**: Event processing doesn't hold locks
- **Deadlock prevention**: No nested lock acquisition

### Debugging and Introspection
The system provides extensive debugging capabilities:

```go
func (h *TBaseCaptureHandler) GetID() string {
    // Generate meaningful debug IDs
    if h.view != nil {
        return fmt.Sprintf("%T_%d", h.view, counter)
    }
    return fmt.Sprintf("handler_%d", counter)
}
```

**Debug Features:**
- **Unique identification**: Every handler has a unique ID
- **Type information**: View type included in debug output
- **Stack depth tracking**: Monitor capture stack depth
- **Event tracing**: Log event routing decisions

## Integration with Visual Testing

### Test Event Isolation
The capture system enables isolated testing environments:

```go
// Create test-specific handler
testHandler := NewTSimpleCaptureHandler(nil, 100, true, func(event *TEvent) bool {
    // Capture all events for testing
    return testFramework.RecordEvent(event)
})

// Push handler to isolate test events
program.CaptureStack.Push(testHandler)
```

### Modal Testing Support
Modal handlers provide perfect isolation for visual testing:
- **Event capture**: All events routed to test framework
- **State isolation**: Prevents interference with main application
- **Cleanup guarantee**: OnPop callbacks ensure proper cleanup

## Modernization Benefits

### Original TVision Limitations
- **Simple event routing**: Direct view-to-view event passing
- **No priority system**: First-come-first-served event processing
- **Limited modal support**: Basic modal dialog support only
- **No testing hooks**: No framework for automated testing

### Modern Enhancements
- **Sophisticated routing**: Priority-based, modal-aware event system
- **Flexible architecture**: Pluggable handlers with customizable behavior
- **Thread safety**: Safe for concurrent access and modern Go programs
- **Testing integration**: Built-in support for visual testing and automation
- **Debug support**: Comprehensive logging and introspection
- **Resource management**: Automatic lifecycle management with callbacks

### Architectural Improvements
- **Separation of concerns**: Event routing separated from view logic
- **Extensibility**: Easy to add new handler types and behaviors
- **Performance**: Lock-free event processing for better responsiveness
- **Maintainability**: Clean interfaces and modular design
- **Testability**: Built-in support for testing and verification

The capture system represents a fundamental architectural improvement that enables sophisticated UI operations, comprehensive testing frameworks, and modern concurrent programming patterns while maintaining the performance characteristics essential for terminal-based applications.