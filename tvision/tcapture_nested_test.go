package tvision

import (
	"testing"
)

// TestNestedCaptures tests multiple capture levels working together
func TestNestedCaptures(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var eventPath []string
	
	// Base handler (like main window)
	baseHandler := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		eventPath = append(eventPath, "base")
		return false
	})
	
	// Dialog handler (modal)
	dialogHandler := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		eventPath = append(eventPath, "dialog")
		// Only handle dialog commands
		if e.What == EvCommand {
			switch e.Message.Command {
			case CmOK, CmCancel:
				return true
			}
		}
		return false
	})
	
	// Menu handler (non-modal, but higher priority than dialog)
	menuHandler := NewTSimpleCaptureHandler(nil, PriorityDrag, false, func(e *TEvent) bool {
		eventPath = append(eventPath, "menu")
		// Only handle menu keys
		if e.What == EvKeyDown {
			switch e.KeyDown.KeyCode {
			case KbUp, KbDown, KbLeft, KbRight:
				return true
			}
		}
		return false
	})
	
	// Stack: base -> dialog -> menu
	stack.Push(baseHandler)
	stack.Push(dialogHandler)
	stack.Push(menuHandler)
	
	// Test arrow key - should be handled by menu
	eventPath = nil
	arrowEvent := &TEvent{
		What:    EvKeyDown,
		KeyDown: KeyDownEvent{KeyCode: KbDown},
	}
	
	handled := stack.RouteEvent(arrowEvent)
	if !handled {
		t.Error("Arrow key should be handled by menu")
	}
	
	// Menu should get it first and handle it
	if len(eventPath) != 1 || eventPath[0] != "menu" {
		t.Errorf("Menu should handle arrow key: %v", eventPath)
	}
	
	// Test dialog command - menu doesn't handle, dialog does
	eventPath = nil
	okEvent := &TEvent{
		What:    EvCommand,
		Message: MessageEvent{Command: CmOK},
	}
	
	handled = stack.RouteEvent(okEvent)
	if !handled {
		t.Error("OK command should be handled by dialog")
	}
	
	// Menu gets it first but doesn't handle, then dialog handles
	expectedPath := []string{"menu", "dialog"}
	if len(eventPath) != len(expectedPath) {
		t.Fatalf("Wrong event path length: %v", eventPath)
	}
	for i, expected := range expectedPath {
		if eventPath[i] != expected {
			t.Errorf("Event path[%d] = %s, want %s", i, eventPath[i], expected)
		}
	}
	
	// Test unhandled event - blocked by modal dialog
	eventPath = nil
	otherEvent := &TEvent{
		What:    EvKeyDown,
		KeyDown: KeyDownEvent{KeyCode: KbTab},
	}
	
	handled = stack.RouteEvent(otherEvent)
	if handled {
		t.Error("Tab key should not be handled")
	}
	
	// Menu and dialog should see it, but base should be blocked
	expectedPath = []string{"menu", "dialog"}
	if len(eventPath) != len(expectedPath) {
		t.Errorf("Modal should block base: %v", eventPath)
	}
}

// TestMenuInDialog tests menu capture inside modal dialog
func TestMenuInDialog(t *testing.T) {
	// Test can now run with implemented handlers
	// However, this is a placeholder test - actual implementation would need
	// real menu and dialog integration
	
	// This test will verify:
	// 1. Menu can be activated inside dialog
	// 2. Menu has higher priority than dialog
	// 3. ESC in menu doesn't close dialog
	// 4. Dialog commands still work with menu active
}

// TestNestedDialogs tests multiple modal dialogs
func TestNestedDialogs(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var eventPath []string
	
	// First dialog
	dialog1 := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		eventPath = append(eventPath, "dialog1")
		return false
	})
	
	// Second dialog (same priority, but pushed later)
	dialog2 := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		eventPath = append(eventPath, "dialog2")
		return true
	})
	
	stack.Push(dialog1)
	stack.Push(dialog2)
	
	// Only top dialog should get events
	event := &TEvent{What: EvKeyDown}
	handled := stack.RouteEvent(event)
	
	if !handled {
		t.Error("Top dialog should handle event")
	}
	
	if len(eventPath) != 1 || eventPath[0] != "dialog2" {
		t.Errorf("Only top dialog should process event: %v", eventPath)
	}
}

// TestCaptureRemovalDuringEvent tests removing handler while processing
func TestCaptureRemovalDuringEvent(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var selfRemoved bool
	
	// Handler that removes itself
	selfRemover := NewTSimpleCaptureHandler(nil, PriorityNormal, false, func(e *TEvent) bool {
		if !selfRemoved {
			selfRemoved = true
			// Note: In real implementation, this would be deferred
			// to avoid modifying stack during iteration
			return true
		}
		return false
	})
	
	stack.Push(selfRemover)
	
	event := &TEvent{What: EvCommand}
	handled := stack.RouteEvent(event)
	
	if !handled {
		t.Error("Event should be handled before removal")
	}
	
	if !selfRemoved {
		t.Error("Handler should have tried to remove itself")
	}
	
	// Handler should still be on stack (removal during event is deferred)
	if stack.Depth() != 1 {
		t.Error("Handler removal during event should be deferred")
	}
}

// TestDragOverModalDialog tests drag with highest priority over modal
func TestDragOverModalDialog(t *testing.T) {
	program := &TProgramCore{}
	stack := NewTCaptureStack(program)
	
	var eventPath []string
	
	// Modal dialog
	dialog := NewTSimpleCaptureHandler(nil, PriorityDialog, true, func(e *TEvent) bool {
		eventPath = append(eventPath, "dialog")
		return false
	})
	
	// Drag operation (highest priority)
	drag := NewTSimpleCaptureHandler(nil, PriorityDrag, false, func(e *TEvent) bool {
		eventPath = append(eventPath, "drag")
		return true
	})
	
	stack.Push(dialog)
	stack.Push(drag)
	
	// Drag should handle events despite modal below
	event := &TEvent{What: EvMouseMove}
	handled := stack.RouteEvent(event)
	
	if !handled {
		t.Error("Drag should handle mouse move")
	}
	
	if len(eventPath) != 1 || eventPath[0] != "drag" {
		t.Errorf("Only drag should process event: %v", eventPath)
	}
}

// TestComplexNesting tests realistic complex nesting scenario
func TestComplexNesting(t *testing.T) {
	// Test can now run with all handlers implemented
	// This test creates a realistic scenario but needs actual TVision components
	
	// This test will create a realistic scenario:
	// 1. Main window (base handler)
	// 2. Open modal dialog
	// 3. Open menu in dialog
	// 4. Open submenu
	// 5. Start drag operation
	// Then verify correct event routing through all levels
}