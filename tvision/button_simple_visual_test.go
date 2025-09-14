package tvision

import (
	"testing"
)

// TestButtonSimpleVisual tests basic button rendering
func TestButtonSimpleVisual(t *testing.T) {
	vt := NewVisualTest(t, 50, 12)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 50, Y: 11}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this simple test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this simple test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Initial draw to see the state
	DrawView(app)
	app.screen.Flush()

	// Just desktop initially
	vt.AssertSnapshot("button_simple/01_desktop", "Empty desktop with background pattern")

	// Add a window
	window := NewTWindow(NewTRect(5, 2, 45, 9), "Buttons", WnNoNumber)
	desktop = GetDeskTop(app)
	InsertView(desktop, window)

	// Draw after inserting
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("button_simple/02_window", "Empty window titled 'Buttons'")

	// Add a single button to test
	button := NewTButton(NewTRect(2, 2, 15, 4), "Test", CmOK, BfNormal)
	InsertView(window, button)

	// Draw after inserting
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("button_simple/03_button_added", "Window with Test button added")

	t.Log("✓ Button visual test completed")
}

// TestButtonHotkeySimpleVisual tests hotkey rendering in buttons
func TestButtonHotkeySimpleVisual(t *testing.T) {
	vt := NewVisualTest(t, 50, 12)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 50, Y: 11}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this simple test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this simple test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Add a window
	window := NewTWindow(NewTRect(5, 2, 45, 9), "Hotkeys", WnNoNumber)
	desktop = GetDeskTop(app)
	InsertView(desktop, window)

	// Button with hotkey marker
	button := NewTButton(NewTRect(2, 2, 20, 4), "~O~K", CmOK, BfNormal)
	InsertView(window, button)

	// Draw after all insertions
	DrawView(app)
	app.screen.Flush()

	vt.AssertSnapshot("button_hotkey/01_ok_button", "Window with OK button showing hotkey O")

	// Add another button with different hotkey - adjust position to fit
	button2 := NewTButton(NewTRect(18, 2, 34, 4), "~C~ancel", CmCancel, BfNormal)
	InsertView(window, button2)

	// Draw after inserting
	DrawView(app)
	app.screen.Flush()

	vt.AssertSnapshot("button_hotkey/02_two_buttons", "Window with OK and Cancel buttons with hotkeys")

	t.Log("✓ Button hotkey visual test completed")
}