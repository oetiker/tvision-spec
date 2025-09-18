package tvision

import (
	"testing"
)

// TestDemoWindowVisual tests the demo window with status line and menu bar
func TestDemoWindowVisual(t *testing.T) {
	// Create visual test with 80x25 terminal
	vt := NewVisualTest(t, 80, 25)

	// Initialize status line like in demo
	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1

		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~F1~ Help", KbF1, CmHelp,
						NewTStatusItem("~F3~ Open", KbF3, CmOpen,
							NewTStatusItem("~Alt-F3~ Close", KbAltF3, CmClose,
								NewTStatusItem("", KbF10, CmMenu, nil))))),
				nil))
	}

	// Use default menu bar
	initMenuBar := func(bounds TRect) *TMenuBar {
		return InitMenuBar(bounds)
	}

	// Use default desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	// Setup TApplication
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Initial draw - empty desktop with menu and status
	DrawView(app)
	
	vt.AssertSnapshot("demo_initial", "Desktop with menu bar and status line")

	// Create the demo window
	sampleWindow := NewTWindow(
		NewTRect(10, 5, 70, 20),
		"Demo Window",
		0)

	// Add static text to the window
	staticText := NewTStaticText(
		NewTRect(5, 2, 50, 10),
		"Welcome to TVision Go Demo!\n\n"+
			"This is a test window to verify\n"+
			"that rendering is working correctly.\n\n"+
			"Menu bar should be at the top.\n"+
			"Status line should be at the bottom.\n"+
			"Desktop background should be visible.")

	InsertView(sampleWindow, staticText)
	InsertView(desktop, sampleWindow)

	DrawView(app)
	
	vt.AssertSnapshot("demo_with_window", "Demo window with content displayed")

	// Test window dragging
	// Click and drag the window title bar
	vt.Drag(35, 5, 20, 3) // Drag from middle of title bar to new position
	vt.AssertSnapshot("demo_after_drag", "Demo window after dragging to new position")

	// Test window activation
	vt.Click(15, 7) // Click inside the window
	vt.AssertSnapshot("demo_window_active", "Demo window activated")

	// Test menu interaction
	vt.SendKey(KbF10) // Activate menu
	vt.AssertSnapshot("demo_menu_active", "Menu bar activated")

	vt.SendKey(KbEsc) // Deactivate menu
	vt.AssertSnapshot("demo_menu_closed", "Menu bar deactivated")

	// Verify content
	vt.AssertScreenContains("Demo Window")
	vt.AssertScreenContains("Welcome to TVision Go Demo!")
	vt.AssertScreenContains("Alt-X")
	vt.AssertScreenContains("F1")
}

// TestDemoWindowDragDebug tests window dragging with detailed debugging
func TestDemoWindowDragDebug(t *testing.T) {
	// Create visual test with smaller terminal for easier debugging
	vt := NewVisualTest(t, 60, 20)

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu for simplified test
	}

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a simple window
	window := NewTWindow(
		NewTRect(10, 3, 40, 12),
		"Test Drag",
		WnNoNumber)
	InsertView(desktop, window)

	DrawView(app)
	
	vt.AssertSnapshot("drag_test_initial", "Initial window position before drag")

	// Test drag operation step by step
	// First, activate the window
	vt.Click(25, 3) // Click on title bar
	vt.AssertSnapshot("drag_test_clicked", "Window after clicking title bar")

	// Now drag the window
	vt.Drag(25, 3, 15, 5) // Drag from title bar to new position
	vt.AssertSnapshot("drag_test_dragged", "Window after dragging")

	// Try another drag
	vt.Drag(15, 5, 30, 8)
	vt.AssertSnapshot("drag_test_dragged_again", "Window after second drag")

	// Verify window still exists
	vt.AssertScreenContains("Test Drag")
}