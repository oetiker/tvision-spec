package tvision

import (
	"testing"
)

func TestWindowDecorationsVisual(t *testing.T) {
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

	// Test 1: All decorations enabled (default)
	window1 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 35, Y: 10}},
		"All Decorations",
		1,
	)
	// Default flags: WfMove | WfGrow | WfClose | WfZoom
	InsertView(desktop, window1)
	window1.Select(SelectEnable)  // Make window selected
	window1.SetState(SfActive, true)  // Make window active to show decorations
	DrawView(app)
	
	vt.AssertSnapshot("01_all_decorations", "Window with all decorations enabled")

	// Test 2: No close button
	window1.Flags &= ^WfClose  // Clear close flag
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("02_no_close", "Window without close button")

	// Test 3: No zoom button
	window1.Flags |= WfClose    // Restore close
	window1.Flags &= ^WfZoom    // Clear zoom flag
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("03_no_zoom", "Window without zoom button")

	// Test 4: No resize (no grow flag means no resize corners)
	window1.Flags |= WfZoom     // Restore zoom
	window1.Flags &= ^WfGrow    // Clear grow flag
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("04_no_resize", "Window without resize corners")

	// Test 5: Only move enabled (minimal decorations)
	window1.Flags = WfMove
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("05_move_only", "Window with only move capability")

	// Test 6: Create second window to test inactive window decorations
	window2 := NewTWindow(
		TRect{A: TPoint{X: 40, Y: 4}, B: TPoint{X: 70, Y: 12}},
		"Second Window",
		2,
	)
	window2.Flags = WfMove | WfClose | WfZoom | WfGrow  // All decorations
	InsertView(desktop, window2)
	DrawView(app)
	
	vt.AssertSnapshot("06_inactive_window", "First window inactive, second active")

	// Test 7: Make window1 active again to see decorations reappear
	window1.Flags = WfMove | WfClose | WfZoom | WfGrow  // Restore all decorations
	window1.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("07_window1_active_again", "First window active again with all decorations")

	// Test 8: Test dynamic flag changes on active window
	window1.Flags = WfMove | WfClose  // Only move and close
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("08_dynamic_change_move_close", "Active window with only move and close")

	// Test 9: Add grow flag dynamically
	window1.Flags |= WfGrow
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("09_dynamic_add_grow", "Dynamically added grow capability")

	// Test 10: Add zoom flag dynamically
	window1.Flags |= WfZoom
	DrawView(window1.Frame)
	
	vt.AssertSnapshot("10_dynamic_add_zoom", "Dynamically added zoom capability")

	// Test 11: Test with very small window to ensure decorations handle size constraints
	window3 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 15}, B: TPoint{X: 15, Y: 19}},
		"Tiny",
		3,
	)
	window3.Flags = WfMove | WfClose | WfZoom | WfGrow
	InsertView(desktop, window3)
	DrawView(app)
	
	vt.AssertSnapshot("11_small_window_decorations", "Small window with all decorations")

	// Test 12: Inactive window should not show resize corners even with WfGrow
	window2.Select(SelectEnable)  // Make window2 active
	DrawView(app)
	
	vt.AssertSnapshot("12_inactive_no_resize_corners", "Inactive windows don't show resize corners")

	// Test 13: Test window without any flags
	window4 := NewTWindow(
		TRect{A: TPoint{X: 45, Y: 15}, B: TPoint{X: 65, Y: 20}},
		"No Flags",
		4,
	)
	window4.Flags = 0  // No flags at all
	InsertView(desktop, window4)
	DrawView(app)
	
	vt.AssertSnapshot("13_no_flags", "Window with no flags at all")

	// Test 14: Only close and zoom (no move, no grow)
	window4.Flags = WfClose | WfZoom
	DrawView(window4.Frame)
	
	vt.AssertSnapshot("14_close_zoom_only", "Window with only close and zoom")
}