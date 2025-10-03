package tvision

import (
	"testing"
	"time"
)

func TestWindowZoomVisual(t *testing.T) {
	// Create visual test with 80x25 terminal
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return InitStatusLine(bounds)
	}

	// Setup TApplication with our desktop
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Create a window with zoom capability and show initial state
	window1 := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 40, Y: 12}},
		"Zoomable Window",
		1,
	)
	window1.Flags = WfMove | WfGrow | WfClose | WfZoom
	desktop.Insert(window1)
	window1.Select(SelectEnable)
	window1.SetState(SfActive, true)  // Make sure window is active to show controls

	
	vt.AssertSnapshot("01_initial_window", "Initial window with zoom button visible")

	// Test 2: Programmatically zoom the window
	t.Logf("Before zoom: bounds=%v, size=%v", window1.GetBounds(), window1.GetBounds().Size())
	window1.Zoom()
	t.Logf("After zoom: bounds=%v, size=%v", window1.GetBounds(), window1.GetBounds().Size())

	
	vt.AssertSnapshot("02_window_zoomed", "Window zoomed to maximum size")

	// Test 3: Zoom again to restore original size
	window1.Zoom()

	
	vt.AssertSnapshot("03_window_restored", "Window restored to original size")

	// Test 4: Click on zoom button to zoom
	// Initial window at (10,3) with size (30,9), zoom button is at window.X + width - 5 = 10 + 30 - 5 = 35
	vt.Click(35, 3)

	vt.AssertSnapshot("04_mouse_zoom", "Window zoomed via mouse click on zoom button")

	// Test 5: Click zoom button again to restore
	// After zoom, window is at (0,0) with size (80,25), zoom button is at 0 + 80 - 5 = 75
	vt.Click(75, 0)

	vt.AssertSnapshot("05_mouse_restore", "Window restored via mouse click on zoom button")

	// Test 6: Create multiple windows and test zoom behavior
	window2 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 5}, B: TPoint{X: 25, Y: 15}},
		"Window 2",
		2,
	)
	window2.Flags = WfMove | WfGrow | WfClose | WfZoom
	desktop.Insert(window2)

	window3 := NewTWindow(
		TRect{A: TPoint{X: 45, Y: 8}, B: TPoint{X: 70, Y: 18}},
		"Window 3",
		3,
	)
	window3.Flags = WfMove | WfGrow | WfClose | WfZoom
	desktop.Insert(window3)


	
	vt.AssertSnapshot("06_multiple_windows", "Three windows with zoom capability")

	// Test 7: Zoom the active window (window3)
	window3.Zoom()

	
	vt.AssertSnapshot("07_window3_zoomed", "Window 3 zoomed, covering other windows")

	// Test 8: Switch to window2 and zoom it
	window2.Select(SelectEnable)
	window2.Zoom()

	
	vt.AssertSnapshot("08_window2_zoomed", "Window 2 zoomed and on top")

	// Test 9: Restore window2
	window2.Zoom()

	
	vt.AssertSnapshot("09_window2_restored", "Window 2 restored to original size")

	// Test 10: Test window without zoom flag
	window4 := NewTWindow(
		TRect{A: TPoint{X: 30, Y: 10}, B: TPoint{X: 50, Y: 20}},
		"No Zoom",
		4,
	)
	window4.Flags = WfMove | WfGrow | WfClose // No WfZoom
	desktop.Insert(window4)

	
	vt.AssertSnapshot("10_no_zoom_window", "Window without zoom capability (no zoom button)")

	// Test 11: Try to zoom window without zoom flag (should have no effect)
	window4.Zoom()

	
	vt.AssertSnapshot("11_no_zoom_attempt", "Attempting to zoom window without WfZoom flag has no effect")

	// Test 12: Test zoom with very small window
	window5 := NewTWindow(
		TRect{A: TPoint{X: 35, Y: 15}, B: TPoint{X: 45, Y: 19}},
		"Small",
		5,
	)
	window5.Flags = WfMove | WfGrow | WfClose | WfZoom
	desktop.Insert(window5)

	
	vt.AssertSnapshot("12_small_window", "Small window with zoom capability")

	// Test 13: Zoom the small window
	window5.Zoom()

	
	vt.AssertSnapshot("13_small_window_zoomed", "Small window zoomed to full size")

	// Test 14: Move a window then zoom (to test if position is restored correctly)
	window5.Zoom() // First restore it
	// Move the window
	newBounds := TRect{A: TPoint{X: 20, Y: 10}, B: TPoint{X: 30, Y: 14}}
	window5.Locate(newBounds)

	
	vt.AssertSnapshot("14_window_moved", "Window moved to new position")

	// Test 15: Zoom after moving
	window5.Zoom()

	
	vt.AssertSnapshot("15_moved_window_zoomed", "Moved window zoomed")

	// Test 16: Restore to the moved position
	window5.Zoom()

	
	vt.AssertSnapshot("16_restored_to_moved_position", "Window restored to moved position, not original")

	// Test 17: Test zoom state indicator (check if zoom button shows different icon when zoomed)
	// Create a fresh window for clear testing
	desktop.Remove(window5)
	desktop.Remove(window4)
	desktop.Remove(window3)
	desktop.Remove(window2)
	desktop.Remove(window1)

	finalWindow := NewTWindow(
		TRect{A: TPoint{X: 15, Y: 5}, B: TPoint{X: 50, Y: 15}},
		"Zoom State Test",
		6,
	)
	finalWindow.Flags = WfMove | WfGrow | WfClose | WfZoom
	desktop.Insert(finalWindow)

	
	vt.AssertSnapshot("17_zoom_button_normal", "Window with normal zoom button (up arrow)")

	// Test 18: Zoom and check button state
	finalWindow.Zoom()


	vt.AssertSnapshot("18_zoom_button_zoomed", "Window zoomed with restore button (down arrow)")

	// Drain any leftover events before F5 test
	// WHY: Previous mouse click events may still be in the queue
	time.Sleep(50 * time.Millisecond)
	for vt.terminal.HasPendingEvents() {
		time.Sleep(10 * time.Millisecond)
	}

	// Test 19: Test zoom command via F5 key
	vt.SendKey(KbF5)

	vt.AssertSnapshot("19_command_restore", "Window restored via F5 zoom command")

	// Test 20: Send zoom command again
	vt.SendKey(KbF5)

	vt.AssertSnapshot("20_command_zoom", "Window zoomed again via F5 zoom command")
}