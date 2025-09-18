package tvision

import (
	"fmt"
	"testing"
)

// TestScrollBarValueDebug tests if scrollbar values actually change with interactions
func TestScrollBarValueDebug(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup application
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

	// Create window
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 22}}, "Debug Test", WnNoNumber)
	InsertView(desktop, window)

	// Create a vertical scrollbar
	vScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 3}, B: TPoint{X: 21, Y: 15}})
	vScroll.SetParams(25, 0, 100, 10, 5) // Start at 25
	InsertView(window, vScroll)

	DrawView(app)
	

	// Debug: Print initial state
	fmt.Printf("Initial value: %d (expected 25)\n", vScroll.Value)
	fmt.Printf("Initial indicator position: %d\n", vScroll.getPos())

	// Test clicking up arrow
	// Scrollbar is at window position (20,3), window is at (5,2), so screen position is (25,5)
	vt.Click(25, 5) // Click up arrow at top of scrollbar
	DrawView(app)
	

	fmt.Printf("After up arrow click value: %d (expected 20)\n", vScroll.Value)
	fmt.Printf("After up arrow click indicator position: %d\n", vScroll.getPos())

	// Test clicking down arrow
	// Bottom of scrollbar is at Y position 3+11=14 relative to window, so screen Y is 2+14=16
	vt.Click(25, 16) // Click down arrow
	DrawView(app)
	

	fmt.Printf("After down arrow click value: %d (expected 25)\n", vScroll.Value)
	fmt.Printf("After down arrow click indicator position: %d\n", vScroll.getPos())

	// Verify values changed
	if vScroll.Value == 25 {
		t.Error("Scrollbar value didn't change after clicks!")
	}
}

// TestScrollBarDrawDebug tests the drawing of a single scrollbar at different values
func TestScrollBarDrawDebug(t *testing.T) {
	vt := NewVisualTest(t, 30, 15)

	// Create a simple app with just a scrollbar
	app := vt.NewTApplication(nil, nil, NewTDeskTop)
	desktop := GetDeskTop(app)

	// Create window
	window := NewTWindow(TRect{A: TPoint{X: 2, Y: 1}, B: TPoint{X: 28, Y: 13}}, "Draw Test", WnNoNumber)
	InsertView(desktop, window)

	// Create scrollbar
	sb := NewTScrollBar(TRect{A: TPoint{X: 10, Y: 2}, B: TPoint{X: 11, Y: 10}})
	sb.SetParams(0, 0, 100, 10, 5)
	InsertView(window, sb)

	// Test different values
	values := []int{0, 25, 50, 75, 100}
	for _, val := range values {
		sb.SetValue(val)
		DrawView(app)
		

		pos := sb.getPos()
		fmt.Printf("Value %d: indicator at position %d\n", val, pos)

		// Take snapshot for visual inspection
		vt.AssertSnapshot(fmt.Sprintf("debug/scrollbar_at_%d", val),
			fmt.Sprintf("Scrollbar with value %d/100", val))

		// Verify position calculation
		expectedPos := 1 + (val * 6 / 100) // 6 = size(8) - 2(arrows) - 0 for rounding
		if pos < expectedPos-1 || pos > expectedPos+1 {
			t.Errorf("Value %d: Expected pos around %d, got %d", val, expectedPos, pos)
		}
	}
}