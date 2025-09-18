package tvision

import (
	"testing"
)

// TestWindowSwitchingVisual tests window focus and Z-order switching with mouse clicks
func TestWindowSwitchingVisual(t *testing.T) {
	// Create visual test with 80x25 terminal
	vt := NewVisualTest(t, 80, 25)

	// Create desktop with proper bounds
	bounds := TRect{
		A: TPoint{X: 0, Y: 0},
		B: TPoint{X: 80, Y: 24},
	}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Simple menu bar for testing
		bounds.B.Y = bounds.A.Y + 1
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup TApplication with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app (reassign, don't redeclare)
	desktop = GetDeskTop(app)

	// Create three overlapping windows
	window1 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 35, Y: 12}},
		"Window 1", 1)
	InsertView(desktop, window1)

	window2 := NewTWindow(
		TRect{A: TPoint{X: 15, Y: 6}, B: TPoint{X: 45, Y: 16}},
		"Window 2", 2)
	InsertView(desktop, window2)

	window3 := NewTWindow(
		TRect{A: TPoint{X: 25, Y: 10}, B: TPoint{X: 55, Y: 20}},
		"Window 3", 3)
	InsertView(desktop, window3)

	// Select the last window to make it active (typical TurboVision behavior)
	window3.Select(SelectEnable)

	// Initial draw and state - window3 should be on top and active
	DrawView(app)
	
	vt.AssertSnapshot("initial_three_windows", "Three overlapping windows with Window 3 active")

	// Click on window1's title bar to activate it
	vt.Click(20, 2)  // Center of window1's title bar
	DrawView(app)
	
	vt.AssertSnapshot("window1_activated", "Window 1 brought to front and activated")

	// Click on window2 to activate it
	// Note: Window 1 is now on top, so we need to click on a part of Window 2 that's not covered
	vt.Click(40, 7)  // Right side of window2 that's not covered by window1
	DrawView(app)
	
	vt.AssertSnapshot("window2_activated", "Window 2 brought to front and activated")

	// Click on partially visible window3
	vt.Click(50, 18)  // Visible part of window3
	DrawView(app)
	
	vt.AssertSnapshot("window3_reactivated", "Window 3 brought back to front and activated")

	// Click on desktop background (should not change active window)
	vt.Click(2, 2)  // Empty area
	DrawView(app)
	
	vt.AssertSnapshot("background_click", "Window 3 remains active after background click")

	// Verify all windows still exist
	vt.AssertWindowCount(3)
}

// TestWindowZOrderVisual tests that windows properly move to front when activated
func TestWindowZOrderVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 70, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Simple menu bar for testing
		bounds.B.Y = bounds.A.Y + 1
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup TApplication with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app (reassign, don't redeclare)
	desktop = GetDeskTop(app)

	// Create two overlapping windows
	window1 := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 40, Y: 12}},
		"First Window", 1)
	InsertView(desktop, window1)

	window2 := NewTWindow(
		TRect{A: TPoint{X: 20, Y: 6}, B: TPoint{X: 50, Y: 15}},
		"Second Window", 2)
	InsertView(desktop, window2)

	// Select the last window to make it active (typical TurboVision behavior)
	window2.Select(SelectEnable)

	// Window 2 should be on top initially
	DrawView(app)
	
	vt.AssertSnapshot("zorder_initial", "Two windows with Second Window on top")

	// Click on the visible part of window 1
	vt.Click(15, 5)  // Part of window1 not covered by window2
	DrawView(app)
	
	vt.AssertSnapshot("zorder_window1_raised", "First Window raised to top after click")

	// Click on window 2 title to bring it back to front
	// Window2 is at (20,6) to (50,15), Window1 is at (10,3) to (40,12)
	// After Window1 is raised, it covers up to x=40, so click at x=45 to hit Window2
	vt.Click(45, 6)
	DrawView(app)
	
	vt.AssertSnapshot("zorder_window2_raised", "Second Window raised back to top")
}

// TestWindowFocusTraversalVisual tests keyboard navigation between windows
func TestWindowFocusTraversalVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Simple menu bar for testing
		bounds.B.Y = bounds.A.Y + 1
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup TApplication with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app (reassign, don't redeclare)
	desktop = GetDeskTop(app)

	// Create three non-overlapping windows for clear visibility
	window1 := NewTWindow(
		TRect{A: TPoint{X: 2, Y: 2}, B: TPoint{X: 25, Y: 10}},
		"Window A", 1)
	InsertView(desktop, window1)

	window2 := NewTWindow(
		TRect{A: TPoint{X: 28, Y: 2}, B: TPoint{X: 51, Y: 10}},
		"Window B", 2)
	InsertView(desktop, window2)

	window3 := NewTWindow(
		TRect{A: TPoint{X: 54, Y: 2}, B: TPoint{X: 77, Y: 10}},
		"Window C", 3)
	InsertView(desktop, window3)

	// Select the last window to make it active (typical TurboVision behavior)
	window3.Select(SelectEnable)

	// Initial state - window3 (C) should be active
	DrawView(app)
	
	vt.AssertSnapshot("focus_initial", "Three non-overlapping windows with Window C active")

	// Use keyboard to cycle through windows
	// F6 typically cycles windows forward in Turbo Vision
	vt.SendKey(KbF6)  // Cycle to next window
	DrawView(app)
	vt.AssertSnapshot("focus_after_f6", "Focus cycled to next window after F6 key")

	// All three windows should still be visible
	vt.AssertWindowCount(3)
	vt.AssertScreenContains("Window A")
	vt.AssertScreenContains("Window B")
	vt.AssertScreenContains("Window C")
}