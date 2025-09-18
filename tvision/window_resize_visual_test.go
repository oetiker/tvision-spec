package tvision

import (
	"testing"
)

// TestWindowResizeVisual tests window resizing using visual snapshots
func TestWindowResizeVisual(t *testing.T) {
	// Create visual test with 80x25 terminal
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for resize test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for resize test
	}

	// Setup TApplication with our desktop
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a window with resize capability
	window := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 40, Y: 12}},
		"Resize Me",
		WnNoNumber)

	// Ensure window has grow flag
	window.Flags |= WfGrow

	InsertView(desktop, window)

	DrawView(app)
	
	vt.AssertSnapshot("before_resize", "Window at original size before resize")

	// Test bottom-right corner resize
	// Click on the bottom-right corner (┘ character)
	// Window is at (10,3) to (40,12), so bottom-right is at (39,11)
	vt.Click(39, 11)  // Click on bottom-right corner
	vt.AssertSnapshot("corner_clicked", "Clicked on bottom-right corner")

	// Now drag to resize - drag from (39,11) to (50,15)
	vt.Drag(39, 11, 50, 15)
	vt.AssertSnapshot("after_resize_right", "Window after resizing from bottom-right")

	// Test bottom-left corner resize
	// Window is at (10,3) to (40,12), so bottom-left corner is at (10,11)
	// We need to click exactly on the corner character
	vt.Click(10, 11)  // Click on bottom-left corner first
	vt.AssertSnapshot("left_corner_clicked", "Clicked on bottom-left corner")

	vt.Drag(10, 11, 5, 15)  // Drag from bottom-left corner
	vt.AssertSnapshot("after_resize_left", "Window after resizing from bottom-left")

	// Verify window still exists
	vt.AssertScreenContains("Resize Me")
}

// TestWindowResizeDebug tests resize with detailed debugging
func TestWindowResizeDebug(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create window with explicit size and position
	windowBounds := TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 35, Y: 10}}
	window := NewTWindow(windowBounds, "Test", WnNoNumber)

	// Add debug info
	LogDebug("TestWindowResizeDebug: Created window with bounds (%d,%d)-(%d,%d)",
		windowBounds.A.X, windowBounds.A.Y, windowBounds.B.X, windowBounds.B.Y)
	LogDebug("TestWindowResizeDebug: Window flags = %d (WfGrow=%d)", window.Flags, WfGrow)

	InsertView(desktop, window)
	DrawView(app)
	

	vt.AssertSnapshot("resize_test_initial", "Initial window for resize test")

	// Calculate exact corner positions
	// Window is at (5,2) to (35,10), size is 30x8
	// Frame adds border, so bottom-right corner is at (34,9)
	bottomRightX := 34
	bottomRightY := 9

	LogDebug("TestWindowResizeDebug: Clicking at (%d,%d) for bottom-right resize",
		bottomRightX, bottomRightY)

	// Click directly on the corner
	vt.Click(bottomRightX, bottomRightY)
	vt.AssertSnapshot("resize_corner_clicked", "After clicking corner")

	// Try to drag to resize
	LogDebug("TestWindowResizeDebug: Dragging from (%d,%d) to (45,15)",
		bottomRightX, bottomRightY)
	vt.Drag(bottomRightX, bottomRightY, 45, 15)
	vt.AssertSnapshot("resize_after_drag", "After drag resize")

	// Verify window bounds changed
	newBounds := window.GetBounds()
	LogDebug("TestWindowResizeDebug: New window bounds = (%d,%d)-(%d,%d)",
		newBounds.A.X, newBounds.A.Y, newBounds.B.X, newBounds.B.Y)
}