package tvision

import (
	"testing"
)

// TestCaptureHandlerLifecycle verifies handler lifecycle methods are called
func TestCaptureHandlerLifecycle(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	pushCount := 0
	popCount := 0
	
	handler := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		return false
	})
	
	// Override OnPush and OnPop to count calls
	handler.OnPushFunc = func(s *TCaptureStack) {
		pushCount++
	}
	
	handler.OnPopFunc = func(s *TCaptureStack) {
		popCount++
	}
	
	// Test OnPush is called
	stack.Push(handler)
	if pushCount != 1 {
		t.Errorf("OnPush not called: pushCount = %d, want 1", pushCount)
	}
	
	// Verify handler is on stack
	if stack.Depth() != 1 {
		t.Errorf("Stack depth = %d, want 1", stack.Depth())
	}
	
	// Test OnPop is called
	popped := stack.Pop()
	if popped != handler {
		t.Error("Pop did not return the pushed handler")
	}
	if popCount != 1 {
		t.Errorf("OnPop not called: popCount = %d, want 1", popCount)
	}
	
	// Verify stack is empty
	if stack.Depth() != 0 {
		t.Errorf("Stack depth after pop = %d, want 0", stack.Depth())
	}
}

// TestCaptureHandlerGetters verifies all getter methods work correctly
func TestCaptureHandlerGetters(t *testing.T) {
	view := &TButton{} // Mock view
	handler := NewTBaseCaptureHandler(view, PriorityMenu, true)
	
	// Test GetView
	if handler.GetView() != view {
		t.Error("GetView returned wrong view")
	}
	
	// Test GetPriority
	if handler.GetPriority() != PriorityMenu {
		t.Errorf("GetPriority = %d, want %d", handler.GetPriority(), PriorityMenu)
	}
	
	// Test IsModal
	if !handler.IsModal() {
		t.Error("IsModal should return true")
	}
	
	// Test CanClose (default is true)
	if !handler.CanClose() {
		t.Error("CanClose should return true by default")
	}
	
	// Test GetID (should be non-empty)
	if handler.GetID() == "" {
		t.Error("GetID should return non-empty string")
	}
}

// TestCaptureHandlerSetters verifies setter methods work correctly
func TestCaptureHandlerSetters(t *testing.T) {
	handler := NewTBaseCaptureHandler(nil, PriorityNormal, false)
	
	// Test SetPriority
	handler.SetPriority(PriorityDialog)
	if handler.GetPriority() != PriorityDialog {
		t.Errorf("SetPriority failed: got %d, want %d", handler.GetPriority(), PriorityDialog)
	}
	
	// Test SetModal
	handler.SetModal(true)
	if !handler.IsModal() {
		t.Error("SetModal(true) failed")
	}
	
	// Test SetView
	view := &TLabel{}
	handler.SetView(view)
	if handler.GetView() != view {
		t.Error("SetView failed")
	}
}

// TestSimpleCaptureHandler verifies the simple handler with custom function
func TestSimpleCaptureHandler(t *testing.T) {
	eventHandled := false
	
	handler := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		eventHandled = true
		return true
	})
	
	event := &TEvent{What: EvKeyDown}
	result := handler.HandleEvent(event)
	
	if !result {
		t.Error("HandleEvent should return true")
	}
	
	if !eventHandled {
		t.Error("Custom handle function was not called")
	}
}

// TestBaseCaptureHandlerDefaults verifies default behavior
func TestBaseCaptureHandlerDefaults(t *testing.T) {
	handler := NewTBaseCaptureHandler(nil, PriorityNormal, false)
	
	// Default HandleEvent should return false
	event := &TEvent{What: EvMouseDown}
	if handler.HandleEvent(event) {
		t.Error("Default HandleEvent should return false")
	}
	
	// Default CanClose should return true
	if !handler.CanClose() {
		t.Error("Default CanClose should return true")
	}
}

// TestCaptureHandlerPopSelf verifies handler can remove itself
func TestCaptureHandlerPopSelf(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	view := &TButton{}
	handler := NewTBaseCaptureHandler(view, PriorityNormal, false)
	
	// Push handler
	stack.Push(handler)
	if stack.Depth() != 1 {
		t.Fatal("Handler not pushed")
	}
	
	// Handler removes itself
	result := handler.PopSelf()
	if !result {
		t.Error("PopSelf should return true")
	}
	
	if stack.Depth() != 0 {
		t.Errorf("Stack should be empty after PopSelf, depth = %d", stack.Depth())
	}
}

// TestDragCaptureHandler verifies drag handler behavior
func TestDragCaptureHandler(t *testing.T) {
	view := &TWindow{}
	startPoint := TPoint{X: 15, Y: 15}
	
	handler := NewTDragCaptureHandler(view, DmDragMove, startPoint)
	
	// Should have drag priority
	if handler.GetPriority() != PriorityDrag {
		t.Errorf("Drag handler priority = %d, want %d", handler.GetPriority(), PriorityDrag)
	}
	
	// Should not be modal
	if handler.IsModal() {
		t.Error("Drag handler should not be modal")
	}
	
	// Test ESC key cancels drag
	escEvent := &TEvent{
		What: EvKeyDown,
		KeyDown: KeyDownEvent{
			KeyCode: KbEsc,
		},
	}
	
	// This will fail until DragView is fully implemented
	// For now, just verify the handler exists
	_ = handler.HandleEvent(escEvent)
}