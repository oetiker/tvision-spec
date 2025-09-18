package tvision

import (
	"testing"
)

// TestWindowFocusVisual tests that window content is preserved when losing focus
func TestWindowFocusVisual(t *testing.T) {
	// Create visual test with 60x20 terminal
	vt := NewVisualTest(t, 60, 20)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	// Setup TApplication with no menu or status line
	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a window with some content
	window := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 40, Y: 12}},
		"Test Window",
		WnNoNumber)
	InsertView(desktop, window)

	// Add a button to the window
	button := NewTButton(
		TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 15, Y: 4}},
		"OK",
		CmOK,
		BfDefault)
	InsertView(window, button)

	DrawView(app)
	vt.AssertSnapshot("window_focused", "Window with content while focused")

	// Click on the desktop background to unfocus the window
	vt.Click(5, 5)  // Click outside the window

	// The system should handle the redraw automatically
	vt.AssertSnapshot("window_unfocused", "Window should still show content when unfocused")
}