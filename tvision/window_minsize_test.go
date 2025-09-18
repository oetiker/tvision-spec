package tvision

import (
	"testing"
)

// TestWindowMinimumSize tests that windows respect minimum size constraints
func TestWindowMinimumSize(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	app := vt.NewTApplication(nil, nil, func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	})
	desktop := GetDeskTop(app)

	// Create a window
	window := NewTWindow(NewTRect(10, 5, 40, 15), "Test Window", 1)
	InsertView(desktop, window)
	DrawView(app)

	t.Logf("Initial window size: %dx%d", window.size.X, window.size.Y)

	// Test 1: Try to shrink below minimum size using CalcBounds
	bounds := window.GetBounds()
	delta := TPoint{X: -30, Y: -10} // Try to shrink by more than possible
	CalcBounds(window, &bounds, delta)

	// Check that width is at least MinWinSize.X (16)
	actualWidth := bounds.B.X - bounds.A.X
	if actualWidth < MinWinSize.X {
		t.Errorf("Window width %d is less than minimum %d", actualWidth, MinWinSize.X)
	}

	// Check that height is at least MinWinSize.Y (6)
	actualHeight := bounds.B.Y - bounds.A.Y
	if actualHeight < MinWinSize.Y {
		t.Errorf("Window height %d is less than minimum %d", actualHeight, MinWinSize.Y)
	}

	t.Logf("After CalcBounds with delta %v: size=%dx%d", delta, actualWidth, actualHeight)

	// Test 2: Apply the bounds and verify
	window.ChangeBounds(bounds)
	DrawView(app)

	if window.size.X < MinWinSize.X {
		t.Errorf("Applied window width %d is less than minimum %d", window.size.X, MinWinSize.X)
	}
	if window.size.Y < MinWinSize.Y {
		t.Errorf("Applied window height %d is less than minimum %d", window.size.Y, MinWinSize.Y)
	}

	// Test 3: Terminal resize simulation - larger shrink
	vt.ResizeTerminal(40, 12) // Shrink terminal

	// Window should maintain minimum size
	if window.size.X < MinWinSize.X {
		t.Errorf("After terminal resize, window width %d is less than minimum %d", window.size.X, MinWinSize.X)
	}
	if window.size.Y < MinWinSize.Y {
		t.Errorf("After terminal resize, window height %d is less than minimum %d", window.size.Y, MinWinSize.Y)
	}

	t.Logf("After terminal resize to 40x12: window size=%dx%d, pos=(%d,%d)",
		window.size.X, window.size.Y, window.origin.X, window.origin.Y)

	// Test that window was repositioned to stay within bounds
	windowRight := window.origin.X + window.size.X
	windowBottom := window.origin.Y + window.size.Y
	desktopBounds := desktop.GetBounds()

	if windowRight > desktopBounds.B.X && window.origin.X > 0 {
		t.Errorf("Window extends beyond desktop right edge unnecessarily: right=%d, desktop=%d",
			windowRight, desktopBounds.B.X)
	}
	if windowBottom > desktopBounds.B.Y && window.origin.Y > 0 {
		t.Errorf("Window extends beyond desktop bottom edge unnecessarily: bottom=%d, desktop=%d",
			windowBottom, desktopBounds.B.Y)
	}

	// Test 4: Extreme shrink - smaller than minimum size
	vt.ResizeTerminal(10, 5) // Much smaller than minimum window size

	// Window should still maintain minimum size
	if window.size.X != MinWinSize.X {
		t.Errorf("After extreme resize, window width %d should be exactly %d", window.size.X, MinWinSize.X)
	}
	if window.size.Y != MinWinSize.Y {
		t.Errorf("After extreme resize, window height %d should be exactly %d", window.size.Y, MinWinSize.Y)
	}

	t.Logf("After extreme resize to 10x5: window size=%dx%d, pos=(%d,%d)",
		window.size.X, window.size.Y, window.origin.X, window.origin.Y)

	// Test 4: Check repositioning - window should move left/up to stay visible
	if window.origin.X < 0 {
		t.Logf("Window moved left to %d to maintain minimum size", window.origin.X)
	}
	if window.origin.Y < 0 {
		t.Logf("Window moved up to %d to maintain minimum size", window.origin.Y)
	}
}