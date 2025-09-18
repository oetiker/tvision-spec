package tvision

import (
	"testing"
)

// TestWindowBasicVisual tests basic window rendering using visual snapshots
func TestWindowBasicVisual(t *testing.T) {
	// Create visual test with 80x25 terminal
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for basic window test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for basic window test
	}

	// Setup TApplication with our desktop
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Initial draw
	DrawView(app)
	

	// Test 1: Empty desktop
	vt.AssertSnapshot("empty_desktop", "Empty desktop with background pattern")

	// Test 2: Single window
	windowBounds := TRect{
		A: TPoint{X: 10, Y: 3},
		B: TPoint{X: 50, Y: 15},
	}
	window := NewTWindow(windowBounds, "Test Window", 1)
	InsertView(desktop, window)

	DrawView(app)
	
	vt.AssertSnapshot("single_window", "Desktop with single Test Window")

	// Test 3: Window activation
	window.SetState(SfActive, true)
	DrawView(app)
	
	vt.AssertSnapshot("window_active", "Test Window with active state")

	// Verify content
	vt.AssertScreenContains("Test Window")
	vt.AssertWindowCount(1)
}

// TestWindowMultipleVisual tests multiple windows with visual snapshots
func TestWindowMultipleVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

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

	// Add first window
	window1 := NewTWindow(
		TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 40, Y: 12}},
		"Window 1", 1)
	InsertView(desktop, window1)

	// Add second window overlapping
	window2 := NewTWindow(
		TRect{A: TPoint{X: 20, Y: 7}, B: TPoint{X: 55, Y: 17}},
		"Window 2", 2)
	InsertView(desktop, window2)

	DrawView(app)
	
	vt.AssertSnapshot("two_windows", "Two overlapping windows with Window 2 on top")

	// Test window activation by click
	vt.Click(10, 5) // Click on first window
	vt.AssertSnapshot("first_window_active", "Window 1 activated and brought to front")

	// Click on second window
	vt.Click(30, 10)
	vt.AssertSnapshot("second_window_active", "Window 2 activated and brought to front")

	// Verify both windows exist
	vt.AssertWindowCount(2)
}

// TestWindowColorsVisual tests window rendering with colors
func TestWindowColorsVisual(t *testing.T) {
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

	// Create colored window
	windowBounds := TRect{
		A: TPoint{X: 5, Y: 2},
		B: TPoint{X: 55, Y: 16},
	}
	window := NewTWindow(windowBounds, "Color Test", 1)
	InsertView(desktop, window)

	// Create static text controls with colors inside the window
	// These will persist through redraws
	text1 := NewTStaticText(NewTRect(2, 2, 48, 3), "Red Text")
	InsertView(window, text1)

	text2 := NewTStaticText(NewTRect(2, 4, 48, 5), "Green Text")
	InsertView(window, text2)

	text3 := NewTStaticText(NewTRect(2, 6, 48, 7), "Blue Text")
	InsertView(window, text3)

	// Force a redraw to ensure everything is rendered
	DrawView(app)
	

	// Capture text-only snapshot
	vt.AssertSnapshot("color_window_text", "Window with colored text controls")

	// Note: RGB snapshots not available in current visual testing system
}

// TestWindowDragVisual tests window dragging with visual snapshots
func TestWindowDragVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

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

	// Create draggable window
	window := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 40, Y: 12}},
		"Drag Me", WnNoNumber)
	InsertView(desktop, window)

	DrawView(app)
	
	vt.AssertSnapshot("before_drag", "Window at original position before drag")

	// Simulate dragging the window by its title bar
	vt.Drag(25, 3, 35, 8) // Drag from middle of title bar to new position
	vt.AssertSnapshot("after_drag", "Window moved to new position after drag") // Auto-waits for events before capturing

	// Verify window still exists and moved
	vt.AssertScreenContains("Drag Me")
}