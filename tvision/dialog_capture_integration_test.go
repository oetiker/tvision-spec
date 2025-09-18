package tvision

import (
	"testing"
	"time"
)

// TestDialogCaptureIntegration tests dialog modal behavior through capture stack
func TestDialogCaptureIntegration(t *testing.T) {
	// Use visual test framework which provides mock screen
	vt := NewVisualTest(t, 80, 25)

	// Create a minimal application for testing
	app := vt.NewTApplication(nil, nil, nil)
	program := app.TProgramCore
	stack := NewTCaptureStack(program)

	// Create dialog with program as context
	dialog := NewTDialog(program, NewTRect(10, 5, 50, 15), "Test Dialog")
	
	// Create dialog capture handler (to be implemented)
	dialogHandler := NewTDialogCaptureHandler(dialog)
	stack.Push(dialogHandler)
	
	// Dialog handlers now handle modality internally
	// No need to check IsModal
	
	// Test OK command closes dialog
	okCommand := &TEvent{
		What: EvCommand,
		Message: MessageEvent{Command: CmOK},
	}
	
	handled := stack.RouteEvent(okCommand)
	if !handled {
		t.Error("Dialog should handle OK command")
	}
	
	// Get result channel
	resultChan := dialogHandler.GetResult()
	
	select {
	case result := <-resultChan:
		if result != CmOK {
			t.Errorf("Expected CmOK result, got %v", result)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for dialog result")
	}
}

// TestDialogESCHandling tests ESC key closes dialog with Cancel
func TestDialogESCHandling(t *testing.T) {
	// Use visual test framework which provides mock screen
	vt := NewVisualTest(t, 80, 25)

	// Create a minimal application for testing
	app := vt.NewTApplication(nil, nil, nil)
	program := app.TProgramCore
	stack := NewTCaptureStack(program)

	// Create dialog with program as context
	dialog := NewTDialog(program, NewTRect(10, 5, 50, 15), "Test Dialog")
	
	// Create dialog capture handler
	dialogHandler := NewTDialogCaptureHandler(dialog)
	stack.Push(dialogHandler)
	
	// Test ESC key triggers CmCancel
	escEvent := &TEvent{
		What: EvKeyDown,
		KeyDown: KeyDownEvent{KeyCode: KbEsc},
	}
	
	handled := stack.RouteEvent(escEvent)
	if !handled {
		t.Error("Dialog should handle ESC key")
	}
	
	// Get result channel
	resultChan := dialogHandler.GetResult()
	
	select {
	case result := <-resultChan:
		if result != CmCancel {
			t.Errorf("Expected CmCancel result from ESC, got %v", result)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for dialog result")
	}
	
	// Verify dialog was removed from stack
	if stack.Depth() != 0 {
		t.Error("Dialog should be removed from stack after ESC")
	}
}

// TestDialogCommandValidation tests dialog command validation
func TestDialogCommandValidation(t *testing.T) {
	// Use visual test framework which provides mock screen
	vt := NewVisualTest(t, 80, 25)

	// Create a minimal application for testing
	app := vt.NewTApplication(nil, nil, nil)
	program := app.TProgramCore
	stack := NewTCaptureStack(program)

	// Create dialog with program as context
	dialog := NewTDialog(program, NewTRect(10, 5, 50, 15), "Test Dialog")
	dialogHandler := NewTDialogCaptureHandler(dialog)
	stack.Push(dialogHandler)
	
	// Test valid command closes dialog
	okEvent := &TEvent{
		What: EvCommand,
		Message: MessageEvent{Command: CmOK},
	}
	
	handled := stack.RouteEvent(okEvent)
	if !handled {
		t.Error("Dialog should handle OK command")
	}
	
	// Verify result
	select {
	case result := <-dialogHandler.GetResult():
		if result != CmOK {
			t.Errorf("Expected CmOK result, got %v", result)
		}
	default:
		t.Error("Result should be available immediately")
	}
}

// TestDialogModalBlocking tests dialog blocks all lower handlers
func TestDialogModalBlocking(t *testing.T) {
	// Use visual test framework which provides mock screen
	vt := NewVisualTest(t, 80, 25)

	// Create a minimal application for testing
	app := vt.NewTApplication(nil, nil, nil)
	program := app.TProgramCore
	stack := NewTCaptureStack(program)

	var baseHandled bool
	baseHandler := NewTSimpleCaptureHandler(nil, func(e *TEvent) bool {
		baseHandled = true
		return true
	})
	stack.Push(baseHandler)

	// Add modal dialog with program as context
	dialog := NewTDialog(program, NewTRect(10, 5, 50, 15), "Test Dialog")
	dialogHandler := NewTDialogCaptureHandler(dialog)
	stack.Push(dialogHandler)
	
	// Send event that dialog doesn't handle
	event := &TEvent{
		What: EvKeyDown,
		KeyDown: KeyDownEvent{KeyCode: KbTab},
	}
	
	stack.RouteEvent(event)
	
	// Base handler should NOT have been called (blocked by modal)
	if baseHandled {
		t.Error("Modal dialog should block events to lower handlers")
	}
}

// TestDialogResultChannel tests result channel behavior
func TestDialogResultChannel(t *testing.T) {
	// Use visual test framework which provides mock screen
	vt := NewVisualTest(t, 80, 25)

	// Create a minimal application for testing
	app := vt.NewTApplication(nil, nil, nil)
	program := app.TProgramCore

	// Create dialog with program as context
	dialog := NewTDialog(program, NewTRect(10, 5, 50, 15), "Test Dialog")
	dialogHandler := NewTDialogCaptureHandler(dialog)
	
	// Channel should be created
	resultChan := dialogHandler.GetResult()
	if resultChan == nil {
		t.Fatal("Result channel should be created on handler creation")
	}
	
	// EndModal should send result
	dialogHandler.EndModal(CmOK)
	
	select {
	case result := <-resultChan:
		if result != CmOK {
			t.Errorf("Expected CmOK, got %v", result)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for result")
	}
	
	// Multiple calls should be safe (channel already closed)
	dialogHandler.EndModal(CmCancel) // Should not panic
}