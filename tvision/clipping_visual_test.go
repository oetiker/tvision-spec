package tvision

import (
	"testing"
)

// TestClippingVisual tests that child views are properly clipped to parent bounds
func TestClippingVisual(t *testing.T) {
	// Create visual test with 60x20 terminal
	vt := NewVisualTest(t, 60, 20)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	// Setup TApplication
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a small window
	window := NewTWindow(
		TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 30, Y: 10}},
		"Small Window",
		WnNoNumber)
	InsertView(desktop, window)

	// Create a button that's partially outside the window bounds
	// Window interior is 18x5 (20x7 minus 1 for frame on each side)
	// Place button at x=15 which would extend past the right edge
	button := NewTButton(
		TRect{A: TPoint{X: 15, Y: 2}, B: TPoint{X: 25, Y: 4}},
		"Long Button",
		CmOK,
		BfDefault)
	InsertView(window, button)

	// Create a label that extends past the bottom
	label := NewTLabel(
		TRect{A: TPoint{X: 2, Y: 4}, B: TPoint{X: 15, Y: 6}},
		"This text should be clipped",
		nil)
	InsertView(window, label)

	DrawView(app)
	
	vt.AssertSnapshot("clipping_issue", "Button and label should be clipped at window boundaries")

	// Now resize the window to be smaller
	window.SetBounds(TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 25, Y: 8}})
	DrawView(app)
	
	vt.AssertSnapshot("clipping_after_resize", "After shrinking window, children should be clipped more")
}