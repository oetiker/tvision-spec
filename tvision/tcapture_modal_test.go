package tvision

import (
	"testing"
)

// TestModalBlocking verifies modal handlers block lower priority handlers
func TestModalBlocking(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	// Create non-modal normal handler
	normalHandler := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "normal")
		return true
	})
	
	// Create modal dialog handler that doesn't handle the event
	modalHandler := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal")
		return false // Doesn't handle, but still modal
	})
	
	stack.Push(normalHandler)
	stack.Push(modalHandler)
	
	// Route event
	event := &TEvent{What: EvKeyDown}
	handled := stack.RouteEvent(event)
	
	// Modal should have been called
	if len(handleOrder) != 1 || handleOrder[0] != "modal" {
		t.Errorf("Modal handler not called: %v", handleOrder)
	}
	
	// Event should NOT be handled (modal returned false)
	if handled {
		t.Error("Event should not be marked as handled when modal returns false")
	}
	
	// Normal handler should NOT have been called (blocked by modal)
	if len(handleOrder) > 1 {
		t.Error("Modal should block lower priority handlers even when returning false")
	}
}

// TestModalHandlesEvent verifies modal handler that handles events
func TestModalHandlesEvent(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	normalHandler := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "normal")
		return true
	})
	
	modalHandler := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal")
		return true // Handles the event
	})
	
	stack.Push(normalHandler)
	stack.Push(modalHandler)
	
	event := &TEvent{What: EvMouseDown}
	handled := stack.RouteEvent(event)
	
	// Should be handled by modal
	if !handled {
		t.Error("Modal handler should have handled the event")
	}
	
	// Only modal should have been called
	if len(handleOrder) != 1 || handleOrder[0] != "modal" {
		t.Errorf("Only modal should process event: %v", handleOrder)
	}
}

// TestMultipleModals verifies behavior with multiple modal handlers
func TestMultipleModals(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	// First modal (lower priority)
	modal1 := NewTSimpleCaptureHandler(nil, PriorityMenu, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal1")
		return false
	})
	
	// Second modal (higher priority)
	modal2 := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal2")
		return false
	})
	
	stack.Push(modal1)
	stack.Push(modal2)
	
	event := &TEvent{What: EvCommand}
	stack.RouteEvent(event)
	
	// Only highest priority modal should get event
	if len(handleOrder) != 1 || handleOrder[0] != "modal2" {
		t.Errorf("Only highest priority modal should get event: %v", handleOrder)
	}
}

// TestNonModalAboveModal verifies non-modal with higher priority than modal
func TestNonModalAboveModal(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	// Modal with medium priority
	modal := NewTSimpleCaptureHandler(nil, PriorityMenu, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal")
		return false
	})
	
	// Non-modal with higher priority
	nonModal := NewTSimpleCaptureHandler(nil, PriorityDialog, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "non-modal")
		return false
	})
	
	stack.Push(modal)
	stack.Push(nonModal)
	
	event := &TEvent{What: EvKeyDown}
	stack.RouteEvent(event)
	
	// Non-modal should get it first (higher priority)
	if len(handleOrder) < 1 || handleOrder[0] != "non-modal" {
		t.Error("Higher priority non-modal should get event first")
	}
	
	// Modal should also get it (since non-modal didn't handle)
	if len(handleOrder) != 2 || handleOrder[1] != "modal" {
		t.Errorf("Modal should still block after non-modal: %v", handleOrder)
	}
}

// TestHasModal verifies HasModal detection
func TestHasModal(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	// Initially no modal
	if stack.HasModal() {
		t.Error("Empty stack should not have modal")
	}
	
	// Add non-modal
	nonModal := NewTBaseCaptureHandler(nil, PriorityNormal, false)
	stack.Push(nonModal)
	
	if stack.HasModal() {
		t.Error("Stack with only non-modal should return false")
	}
	
	// Add modal
	modal := NewTBaseCaptureHandler(nil, PriorityDialog, true)
	stack.Push(modal)
	
	if !stack.HasModal() {
		t.Error("Stack with modal should return true")
	}
	
	// Remove modal
	stack.Pop()
	
	if stack.HasModal() {
		t.Error("Stack should not have modal after removal")
	}
}

// TestGetTopModal verifies getting the top modal handler
func TestGetTopModal(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	// No modal initially
	if stack.GetTopModal() != nil {
		t.Error("GetTopModal should return nil for empty stack")
	}
	
	// Add modals with different priorities
	modal1 := NewTBaseCaptureHandler(nil, PriorityNormal, true)
	modal2 := NewTBaseCaptureHandler(nil, PriorityMenu, true)
	modal3 := NewTBaseCaptureHandler(nil, PriorityDialog, true)
	
	stack.Push(modal1)
	top := stack.GetTopModal()
	if top != modal1 {
		t.Error("Should return first modal")
	}
	
	stack.Push(modal2)
	top = stack.GetTopModal()
	if top != modal2 {
		t.Error("Should return higher priority modal")
	}
	
	stack.Push(modal3)
	top = stack.GetTopModal()
	if top != modal3 {
		t.Error("Should return highest priority modal")
	}
	
	// Add non-modal with even higher priority
	nonModal := NewTBaseCaptureHandler(nil, PriorityDrag, false)
	stack.Push(nonModal)
	
	top = stack.GetTopModal()
	if top != modal3 {
		t.Error("Should still return highest modal, not non-modal")
	}
}

// TestModalBlockingChain verifies modal blocks entire chain below
func TestModalBlockingChain(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	// Create chain of handlers
	h1 := NewTSimpleCaptureHandler(nil, 1, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "h1")
		return false
	})
	
	h2 := NewTSimpleCaptureHandler(nil, 2, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "h2")
		return false
	})
	
	modalH3 := NewTSimpleCaptureHandler(nil, 3, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal3")
		return false
	})
	
	h4 := NewTSimpleCaptureHandler(nil, 4, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "h4")
		return false
	})
	
	h5 := NewTSimpleCaptureHandler(nil, 5, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "h5")
		return false
	})
	
	// Push all
	stack.Push(h1)
	stack.Push(h2)
	stack.Push(modalH3)
	stack.Push(h4)
	stack.Push(h5)
	
	event := &TEvent{What: EvKeyDown}
	stack.RouteEvent(event)
	
	// Should process h5, h4, then modal3 blocks rest
	expectedOrder := []string{"h5", "h4", "modal3"}
	
	if len(handleOrder) != len(expectedOrder) {
		t.Fatalf("Wrong number of handlers called: %d, want %d", len(handleOrder), len(expectedOrder))
	}
	
	for i, expected := range expectedOrder {
		if handleOrder[i] != expected {
			t.Errorf("Handler[%d] = %s, want %s", i, handleOrder[i], expected)
		}
	}
}

// TestModalWithSamePriority verifies modal behavior with same priority handlers
func TestModalWithSamePriority(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var handleOrder []string
	
	// Two handlers with same priority, one modal
	nonModal := NewTSimpleCaptureHandler(nil, PriorityDialog, false, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "non-modal")
		return false
	})
	
	modal := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		handleOrder = append(handleOrder, "modal")
		return false
	})
	
	// Push non-modal first
	stack.Push(nonModal)
	stack.Push(modal)
	
	event := &TEvent{What: EvMouseMove}
	stack.RouteEvent(event)
	
	// With stable sort, modal should be processed first (pushed later)
	if len(handleOrder) != 1 || handleOrder[0] != "modal" {
		t.Errorf("Modal should block even with same priority: %v", handleOrder)
	}
}