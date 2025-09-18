package tvision

import (
	"testing"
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
		return nil // No status line for this test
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
	InsertView(desktop, window1)
	window1.Select(SelectEnable)
	window1.SetState(SfActive, true)  // Make sure window is active to show controls
	DrawView(app)
	
	vt.AssertSnapshot("01_initial_window", "Initial window with zoom button visible")

	// Test 2: Programmatically zoom the window
	t.Logf("Before zoom: bounds=%v, size=%v", window1.GetBounds(), window1.GetBounds().Size())
	window1.Zoom()
	t.Logf("After zoom: bounds=%v, size=%v", window1.GetBounds(), window1.GetBounds().Size())
	DrawView(app)
	
	vt.AssertSnapshot("02_window_zoomed", "Window zoomed to maximum size")

	// Test 3: Zoom again to restore original size
	window1.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("03_window_restored", "Window restored to original size")

	// Test 4: Click on zoom button to zoom
	mouseEvent := TEvent{
		What: EvMouseDown,
		Mouse: MouseEvent{
			Where:   TPoint{X: 35, Y: 3}, // Position of zoom button (window.X + width - 5)
			Buttons: MbLeftButton,
		},
	}
	// Convert to global coordinates for the frame
	globalPoint := window1.Frame.MakeGlobal(TPoint{X: 25, Y: 0}) // 25 = 30 (width) - 5 (zoom button offset)
	mouseEvent.Mouse.Where = globalPoint
	window1.Frame.HandleEvent(&mouseEvent)
	DrawView(app)
	
	vt.AssertSnapshot("04_mouse_zoom", "Window zoomed via mouse click on zoom button")

	// Test 5: Click zoom button again to restore
	mouseEvent.Mouse.Where = TPoint{X: 75, Y: 3} // New position after zoom (should be near right edge)
	window1.Frame.HandleEvent(&mouseEvent)
	DrawView(app)
	
	vt.AssertSnapshot("05_mouse_restore", "Window restored via mouse click on zoom button")

	// Test 6: Create multiple windows and test zoom behavior
	window2 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 5}, B: TPoint{X: 25, Y: 15}},
		"Window 2",
		2,
	)
	window2.Flags = WfMove | WfGrow | WfClose | WfZoom
	InsertView(desktop, window2)

	window3 := NewTWindow(
		TRect{A: TPoint{X: 45, Y: 8}, B: TPoint{X: 70, Y: 18}},
		"Window 3",
		3,
	)
	window3.Flags = WfMove | WfGrow | WfClose | WfZoom
	InsertView(desktop, window3)

	DrawView(app)
	
	vt.AssertSnapshot("06_multiple_windows", "Three windows with zoom capability")

	// Test 7: Zoom the active window (window3)
	window3.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("07_window3_zoomed", "Window 3 zoomed, covering other windows")

	// Test 8: Switch to window2 and zoom it
	window2.Select(SelectEnable)
	window2.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("08_window2_zoomed", "Window 2 zoomed and on top")

	// Test 9: Restore window2
	window2.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("09_window2_restored", "Window 2 restored to original size")

	// Test 10: Test window without zoom flag
	window4 := NewTWindow(
		TRect{A: TPoint{X: 30, Y: 10}, B: TPoint{X: 50, Y: 20}},
		"No Zoom",
		4,
	)
	window4.Flags = WfMove | WfGrow | WfClose // No WfZoom
	InsertView(desktop, window4)
	DrawView(app)
	
	vt.AssertSnapshot("10_no_zoom_window", "Window without zoom capability (no zoom button)")

	// Test 11: Try to zoom window without zoom flag (should have no effect)
	window4.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("11_no_zoom_attempt", "Attempting to zoom window without WfZoom flag has no effect")

	// Test 12: Test zoom with very small window
	window5 := NewTWindow(
		TRect{A: TPoint{X: 35, Y: 15}, B: TPoint{X: 45, Y: 19}},
		"Small",
		5,
	)
	window5.Flags = WfMove | WfGrow | WfClose | WfZoom
	InsertView(desktop, window5)
	DrawView(app)
	
	vt.AssertSnapshot("12_small_window", "Small window with zoom capability")

	// Test 13: Zoom the small window
	window5.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("13_small_window_zoomed", "Small window zoomed to full size")

	// Test 14: Move a window then zoom (to test if position is restored correctly)
	window5.Zoom() // First restore it
	// Move the window
	newBounds := TRect{A: TPoint{X: 20, Y: 10}, B: TPoint{X: 30, Y: 14}}
	window5.Locate(newBounds)
	DrawView(app)
	
	vt.AssertSnapshot("14_window_moved", "Window moved to new position")

	// Test 15: Zoom after moving
	window5.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("15_moved_window_zoomed", "Moved window zoomed")

	// Test 16: Restore to the moved position
	window5.Zoom()
	DrawView(app)
	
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
	InsertView(desktop, finalWindow)
	DrawView(app)
	
	vt.AssertSnapshot("17_zoom_button_normal", "Window with normal zoom button (up arrow)")

	// Test 18: Zoom and check button state
	finalWindow.Zoom()
	DrawView(app)
	
	vt.AssertSnapshot("18_zoom_button_zoomed", "Window zoomed with restore button (down arrow)")

	// Test 19: Test zoom command via evCommand event
	var cmdEvent TEvent
	cmdEvent.What = EvCommand
	cmdEvent.Message.Command = CmZoom
	finalWindow.HandleEvent(&cmdEvent)
	DrawView(app)
	
	vt.AssertSnapshot("19_command_restore", "Window restored via CmZoom command")

	// Test 20: Send zoom command again
	cmdEvent.What = EvCommand
	cmdEvent.Message.Command = CmZoom
	finalWindow.HandleEvent(&cmdEvent)
	DrawView(app)
	
	vt.AssertSnapshot("20_command_zoom", "Window zoomed again via CmZoom command")
}