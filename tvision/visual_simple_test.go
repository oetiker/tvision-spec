package tvision

import (
	"testing"
)

// TestVisualSimple demonstrates basic desktop and window rendering
func TestVisualSimple(t *testing.T) {
	vt := NewVisualTest(t, 40, 10)
	defer vt.Cleanup()
	
	// Create a simple desktop
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 40, Y: 10}}
	desktop := NewTDeskTop(bounds)
	vt.SetupApp(desktop)
	
	// Test 1: Empty desktop should show background pattern
	vt.Wait()
	vt.AssertSnapshot("desktop_empty_with_background_pattern", "Empty desktop with background pattern")
	
	// Test 2: Insert a window - it should be active (double-line border)
	window := NewTWindow(
		NewTRect(5, 2, 35, 8),
		"Test Window",
		WnNoNumber,
	)
	InsertView(desktop, window)
	vt.Wait()
	vt.AssertSnapshot("window_inserted_active_state", "Window with active double-line border")
	
	// Test 3: Add some content to the window to make it meaningful
	staticText := NewTStaticText(
		NewTRect(2, 1, 28, 2),
		"Hello from TWindow!",
	)
	InsertView(window, staticText)
	vt.Wait()
	vt.AssertSnapshot("window_with_static_text_content", "Window containing static text 'Hello from TWindow!'")
	
	t.Log("✓ Visual test completed successfully")
}