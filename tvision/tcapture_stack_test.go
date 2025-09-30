package tvision

import (
	"testing"
)

// TestCaptureStackLIFO verifies handlers are processed in LIFO order
func TestCaptureStackLIFO(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	var eventOrder []string

	// Create handlers
	firstHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		eventOrder = append(eventOrder, "first")
		return false // Don't consume event
	})

	secondHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		eventOrder = append(eventOrder, "second")
		return false // Don't consume event
	})

	thirdHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		eventOrder = append(eventOrder, "third")
		return true // Consume event
	})

	// Push in order
	stack.Push(firstHandler)
	stack.Push(secondHandler)
	stack.Push(thirdHandler)

	// Verify stack depth
	if stack.Depth() != 3 {
		t.Errorf("Stack depth = %d, want 3", stack.Depth())
	}

	// Route an event
	event := &TEvent{What: EvKeyDown}
	handled := stack.RouteEvent(event)

	if !handled {
		t.Error("Event should have been handled by third handler")
	}

	// Check order - should be third first (LIFO - last pushed)
	if len(eventOrder) != 1 || eventOrder[0] != "third" {
		t.Errorf("Event routing order wrong: %v, expected [third]", eventOrder)
	}

	// Test with non-consuming handlers
	eventOrder = nil
	thirdHandler.handleFunc = func(e *TEvent) bool {
		eventOrder = append(eventOrder, "third")
		return false // Don't consume this time
	}

	handled = stack.RouteEvent(event)

	if handled {
		t.Error("Event should not have been handled when all return false")
	}

	// Should have been offered to all handlers in LIFO order
	expectedOrder := []string{"third", "second", "first"}
	if len(eventOrder) != len(expectedOrder) {
		t.Fatalf("Wrong number of handlers called: %d, want %d", len(eventOrder), len(expectedOrder))
	}

	for i, expected := range expectedOrder {
		if eventOrder[i] != expected {
			t.Errorf("Handler order[%d] = %s, want %s", i, eventOrder[i], expected)
		}
	}
}

// TestCaptureStackPushPop verifies basic push/pop operations
func TestCaptureStackPushPop(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	// Test empty stack
	if stack.Depth() != 0 {
		t.Errorf("New stack depth = %d, want 0", stack.Depth())
	}
	
	popped := stack.Pop()
	if popped != nil {
		t.Error("Pop from empty stack should return nil")
	}
	
	// Push multiple handlers
	h1 := NewTSimpleCaptureHandler(nil, nil)
	h2 := NewTSimpleCaptureHandler(nil, nil)
	h3 := NewTSimpleCaptureHandler(nil, nil)
	
	stack.Push(h1)
	stack.Push(h2)
	stack.Push(h3)
	
	if stack.Depth() != 3 {
		t.Errorf("Stack depth after 3 pushes = %d, want 3", stack.Depth())
	}
	
	// Pop should return highest priority first
	popped = stack.Pop()
	if popped != h3 {
		t.Error("Should pop highest priority handler first")
	}
	
	if stack.Depth() != 2 {
		t.Errorf("Stack depth after pop = %d, want 2", stack.Depth())
	}
}

// TestCaptureStackPeek verifies peek operation
func TestCaptureStackPeek(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	// Peek empty stack
	if stack.Peek() != nil {
		t.Error("Peek on empty stack should return nil")
	}
	
	handler := NewTSimpleCaptureHandler(nil, nil)
	stack.Push(handler)
	
	// Peek should return handler without removing
	peeked := stack.Peek()
	if peeked != handler {
		t.Error("Peek returned wrong handler")
	}
	
	if stack.Depth() != 1 {
		t.Errorf("Peek should not change depth, got %d", stack.Depth())
	}
	
	// Peek again should return same
	peeked2 := stack.Peek()
	if peeked2 != handler {
		t.Error("Second peek returned different handler")
	}
}

// TestCaptureStackClear verifies clear operation
func TestCaptureStackClear(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	popCounts := make(map[string]int)
	
	// Push multiple handlers
	for i := 0; i < 5; i++ {
		id := string(rune('A' + i))
		handler := NewTSimpleCaptureHandler(nil, nil)
		
		// Track OnPop calls
		handler.OnPopFunc = func(s *TCaptureStack) {
			popCounts[id]++
		}
		
		stack.Push(handler)
	}
	
	if stack.Depth() != 5 {
		t.Fatalf("Stack depth = %d, want 5", stack.Depth())
	}
	
	// Clear stack
	stack.Clear()
	
	if stack.Depth() != 0 {
		t.Errorf("Stack depth after clear = %d, want 0", stack.Depth())
	}
	
	// Verify all handlers got OnPop called
	for id, count := range popCounts {
		if count != 1 {
			t.Errorf("Handler %s OnPop count = %d, want 1", id, count)
		}
	}
}

// TestCaptureStackFindByView verifies finding handlers by view
func TestCaptureStackFindByView(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	view1 := &TButton{}
	view2 := &TLabel{}
	
	h1 := NewTSimpleCaptureHandler(view1, nil)
	h2 := NewTSimpleCaptureHandler(view2, nil)
	h3 := NewTSimpleCaptureHandler(nil, nil) // No view
	
	stack.Push(h1)
	stack.Push(h2)
	stack.Push(h3)
	
	// Find by view1
	found := stack.FindByView(view1)
	if found != h1 {
		t.Error("FindByView(view1) returned wrong handler")
	}
	
	// Find by view2
	found = stack.FindByView(view2)
	if found != h2 {
		t.Error("FindByView(view2) returned wrong handler")
	}
	
	// Find non-existent view
	notFound := &TCheckBox{}
	found = stack.FindByView(notFound)
	if found != nil {
		t.Error("FindByView should return nil for non-existent view")
	}
	
	// Find with nil view
	found = stack.FindByView(nil)
	if found != nil {
		t.Error("FindByView(nil) should return nil")
	}
}

// TestCaptureStackRemoveByView verifies removing handlers by view
func TestCaptureStackRemoveByView(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	view1 := &TButton{}
	view2 := &TLabel{}
	
	h1 := NewTSimpleCaptureHandler(view1, nil)
	h2 := NewTSimpleCaptureHandler(view2, nil)
	
	stack.Push(h1)
	stack.Push(h2)
	
	if stack.Depth() != 2 {
		t.Fatalf("Initial depth = %d, want 2", stack.Depth())
	}
	
	// Remove by view1
	removed := stack.RemoveByView(view1)
	if !removed {
		t.Error("RemoveByView should return true when handler removed")
	}
	
	if stack.Depth() != 1 {
		t.Errorf("Depth after removal = %d, want 1", stack.Depth())
	}
	
	// Verify correct handler remains
	remaining := stack.FindByView(view2)
	if remaining != h2 {
		t.Error("Wrong handler remained after removal")
	}
	
	// Try to remove non-existent
	removed = stack.RemoveByView(view1)
	if removed {
		t.Error("RemoveByView should return false for non-existent view")
	}
}

// TestCaptureStackDuplicateView verifies duplicate view handling
func TestCaptureStackDuplicateView(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	view := &TButton{}

	h1 := NewTSimpleCaptureHandler(view, nil)
	h2 := NewTSimpleCaptureHandler(view, nil)

	stack.Push(h1)
	stack.Push(h2) // Should replace h1

	if stack.Depth() != 1 {
		t.Errorf("Stack should have 1 handler after duplicate view, got %d", stack.Depth())
	}

	found := stack.FindByView(view)
	if found != h2 {
		t.Error("Newer handler should replace older with same view")
	}
}

// TestCaptureStackManyHandlers verifies stack can handle many handlers
func TestCaptureStackManyHandlers(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)

	// Push many handlers
	for i := 0; i < 100; i++ {
		handler := NewTSimpleCaptureHandler(nil, nil)
		stack.Push(handler)
	}

	if stack.Depth() != 100 {
		t.Errorf("Stack should accept 100 handlers, got %d", stack.Depth())
	}

	// Pop them all
	for i := 0; i < 100; i++ {
		if stack.Pop() == nil {
			t.Errorf("Pop failed at iteration %d", i)
		}
	}

	if stack.Depth() != 0 {
		t.Errorf("Stack should be empty after popping all, got %d", stack.Depth())
	}
}

// TestCaptureStackGetHandlers verifies getting all handlers
func TestCaptureStackGetHandlers(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	h1 := NewTSimpleCaptureHandler(nil, nil)
	h2 := NewTSimpleCaptureHandler(nil, nil)
	h3 := NewTSimpleCaptureHandler(nil, nil)
	
	stack.Push(h1)
	stack.Push(h2)
	stack.Push(h3)
	
	handlers := stack.GetHandlers()
	
	if len(handlers) != 3 {
		t.Fatalf("GetHandlers returned %d handlers, want 3", len(handlers))
	}
	
	// Should be in LIFO order (last pushed first)
	if handlers[0] != h3 {
		t.Error("First handler should be last pushed (h3)")
	}
	if handlers[1] != h2 {
		t.Error("Second handler should be h2")
	}
	if handlers[2] != h1 {
		t.Error("Third handler should be first pushed (h1)")
	}
}