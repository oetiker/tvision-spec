package tvision

import (
	"testing"
)

// TestLIFOOrder verifies that handlers are processed in LIFO order
// The last pushed handler gets events first
func TestLIFOOrder(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	var handleOrder []string

	// Create first handler
	firstHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "first")
		return false // Don't handle, let it pass through
	})

	// Create second handler
	secondHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "second")
		return false // Don't handle, let it pass through
	})

	// Create third handler
	thirdHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "third")
		return false // Don't handle, let it pass through
	})

	// Push in order
	stack.Push(firstHandler)
	stack.Push(secondHandler)
	stack.Push(thirdHandler)

	// Route event
	event := &TEvent{What: EvKeyDown}
	handled := stack.RouteEvent(event)

	// Third handler (last pushed) should be called first, then second, then first
	if len(handleOrder) != 3 || handleOrder[0] != "third" || handleOrder[1] != "second" || handleOrder[2] != "first" {
		t.Errorf("LIFO order not maintained: %v", handleOrder)
	}

	// Event should not be handled since all returned false
	if handled {
		t.Error("Event should not be handled when all handlers return false")
	}
}

// TestTopHandlerStopsProcessing verifies that when top handler handles event, lower handlers are not called
func TestTopHandlerStopsProcessing(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	var handleOrder []string

	bottomHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "bottom")
		return true
	})

	middleHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "middle")
		return false
	})

	topHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "top")
		return true // Handles the event
	})

	stack.Push(bottomHandler)
	stack.Push(middleHandler)
	stack.Push(topHandler)

	event := &TEvent{What: EvMouseDown}
	handled := stack.RouteEvent(event)

	// Should be handled by top
	if !handled {
		t.Error("Top handler should have handled the event")
	}

	// Only top should have been called
	if len(handleOrder) != 1 || handleOrder[0] != "top" {
		t.Errorf("Only top should process event: %v", handleOrder)
	}
}

// TestMiddleHandlerStopsProcessing verifies middle handler can stop processing
func TestMiddleHandlerStopsProcessing(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	var handleOrder []string

	bottomHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "bottom")
		return true
	})

	middleHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "middle")
		return true // Handles the event
	})

	topHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "top")
		return false // Doesn't handle
	})

	stack.Push(bottomHandler)
	stack.Push(middleHandler)
	stack.Push(topHandler)

	event := &TEvent{What: EvCommand}
	handled := stack.RouteEvent(event)

	// Should be handled by middle
	if !handled {
		t.Error("Middle handler should have handled the event")
	}

	// Top and middle should have been called, but not bottom
	if len(handleOrder) != 2 || handleOrder[0] != "top" || handleOrder[1] != "middle" {
		t.Errorf("Expected top then middle: %v", handleOrder)
	}
}