package tvision

import (
	"testing"
)

// TestWindowLeftResize specifically tests left corner resize
func TestWindowLeftResize(t *testing.T) {
	// Create visual test with 60x20 terminal
	vt := NewVisualTest(t, 60, 20)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	// Setup TApplication with no menu or status line
	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a window with resize capability
	window := NewTWindow(
		TRect{A: TPoint{X: 15, Y: 5}, B: TPoint{X: 45, Y: 14}},
		"Left Resize Test",
		WnNoNumber)

	// Ensure window has grow flag
	window.Flags |= WfGrow

	InsertView(desktop, window)

	DrawView(app)
	vt.AssertSnapshot("initial_window", "Window before left resize")

	// Test bottom-left corner resize
	// Window is at (15,5) to (45,14), so bottom-left corner is at (15,13)
	LogDebug("TEST: Clicking at (15,13) for bottom-left corner")
	vt.Click(15, 13)  // Click on bottom-left corner
	vt.AssertSnapshot("left_corner_selected", "Selected bottom-left corner")

	// Now drag to resize left
	LogDebug("TEST: Dragging from (15,13) to (10,16)")
	vt.Drag(15, 13, 10, 16)
	vt.AssertSnapshot("after_left_resize", "Window after left resize")

	// Verify window still exists
	vt.AssertScreenContains("Left Resize Test")
}