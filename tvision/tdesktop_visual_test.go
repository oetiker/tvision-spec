package tvision

import (
	"testing"
)

// TestTDeskTopVisual comprehensively tests TDeskTop rendering and behavior
func TestTDeskTopVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for NewTApplication
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 80, 24))
	}

	// Create application
	app := vt.NewTApplication(nil, nil, initDeskTop)

	// Test 1: Empty desktop
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop/01_empty_desktop", "Empty desktop showing background pattern")

	// Test 2: Desktop with single window
	window1 := NewTWindow(NewTRect(10, 5, 40, 15), "First Window", 1)
	content1 := NewTStaticText(NewTRect(2, 2, 25, 4), "Content of the\nfirst window")
	InsertView(window1, content1)
	desktop := GetDeskTop(app)
	InsertView(desktop, window1)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop/02_single_window", "Desktop with one window showing background pattern around it")

	// Test 3: Desktop with multiple windows
	window2 := NewTWindow(NewTRect(35, 8, 65, 18), "Second Window", 2)
	content2 := NewTStaticText(NewTRect(2, 2, 25, 4), "Second window\ncontent here")
	InsertView(window2, content2)
	InsertView(desktop, window2)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop/03_multiple_windows", "Desktop with two windows showing window management")

	// Test 4: Overlapping windows
	window3 := NewTWindow(NewTRect(20, 10, 55, 20), "Overlapping", 3)
	content3 := NewTStaticText(NewTRect(2, 2, 30, 4), "This window overlaps\nthe others")
	InsertView(window3, content3)
	InsertView(desktop, window3)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop/04_overlapping_windows", "Three overlapping windows showing Z-order management")
}

// TestTDeskTopBackgroundVisual tests desktop background functionality
func TestTDeskTopBackgroundVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Test 1: Default background pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_background/01_default_pattern", "Desktop with default background pattern (light shade)")

	// Test 2: Custom background pattern
	initDeskTop2 := func(bounds TRect) *TDeskTop {
		desktop := NewTDeskTop(NewTRect(0, 0, 60, 14))
		desktop.Background.Pattern = '▓' // Medium shade
		return desktop
	}

	app2 := vt.NewTApplication(nil, nil, initDeskTop2)
	desktop2 := GetDeskTop(app2)
	DrawView(app2)
	app2.screen.Flush()
	vt.AssertSnapshot("tdesktop_background/02_custom_pattern", "Desktop with custom background pattern (medium shade)")

	// Test 3: Background with window showing contrast
	window := NewTWindow(NewTRect(15, 4, 45, 10), "Contrast Test", 1)
	InsertView(window, NewTStaticText(NewTRect(2, 1, 25, 3), "Window content\nagainst background"))
	InsertView(desktop2, window)
	DrawView(app2)
	app2.screen.Flush()
	vt.AssertSnapshot("tdesktop_background/03_window_contrast", "Window showing contrast against custom background pattern")
}

// TestTDeskTopWindowManagementVisual tests window management operations
func TestTDeskTopWindowManagementVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 70, 19))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create several windows
	window1 := NewTWindow(NewTRect(5, 2, 25, 8), "Window 1", 1)
	window2 := NewTWindow(NewTRect(20, 5, 40, 11), "Window 2", 2)
	window3 := NewTWindow(NewTRect(35, 8, 55, 14), "Window 3", 3)

	// Add simple content to distinguish windows
	InsertView(window1, NewTStaticText(NewTRect(2, 1, 15, 2), "First"))
	InsertView(window2, NewTStaticText(NewTRect(2, 1, 15, 2), "Second"))
	InsertView(window3, NewTStaticText(NewTRect(2, 1, 15, 2), "Third"))

	InsertView(desktop, window1)
	InsertView(desktop, window2)
	InsertView(desktop, window3)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_management/01_three_windows", "Three windows inserted in sequence")

	// Test window activation by clicking
	vt.Click(15, 6) // Click on window1
	vt.AssertSnapshot("tdesktop_management/02_first_activated", "First window brought to front after click")

	// Test clicking on different window
	vt.Click(45, 11) // Click on window3
	vt.AssertSnapshot("tdesktop_management/03_third_activated", "Third window activated, changing Z-order")
}

// TestTDeskTopResizeVisual tests desktop resizing behavior
func TestTDeskTopResizeVisual(t *testing.T) {
	// Start with a small terminal
	vt := NewVisualTest(t, 50, 12)

	// Test 1: Small desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 50, 11))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 35, 8), "Resizable", 1)
	InsertView(window, NewTStaticText(NewTRect(2, 1, 25, 3), "Window on small\ndesktop"))
	InsertView(desktop, window)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_resize/01_small_desktop", "Window on small desktop (50x12)")

	// Test 2: Resize terminal to larger size
	vt.ResizeTerminal(80, 20)

	// Add another window to show the increased space
	window2 := NewTWindow(NewTRect(40, 5, 70, 15), "New Space", 2)
	InsertView(window2, NewTStaticText(NewTRect(2, 1, 25, 3), "Using expanded\ndesktop area"))
	InsertView(desktop, window2)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_resize/02_large_desktop", "Same window plus new window after resize to 80x20")
}

// TestTDeskTopEventHandlingVisual tests desktop event handling
func TestTDeskTopEventHandlingVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create windows for event testing
	window1 := NewTWindow(NewTRect(5, 2, 30, 8), "Event Test 1", 1)
	InsertView(window1, NewTStaticText(NewTRect(2, 1, 20, 3), "First window\nfor events"))

	window2 := NewTWindow(NewTRect(25, 6, 50, 12), "Event Test 2", 2)
	InsertView(window2, NewTStaticText(NewTRect(2, 1, 20, 3), "Second window\nfor events"))

	InsertView(desktop, window1)
	InsertView(desktop, window2)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_events/01_initial_state", "Two windows ready for event testing")

	// Test keyboard navigation (Tab to next window)
	vt.SendKey(KbTab)
	vt.AssertSnapshot("tdesktop_events/02_after_tab", "State after Tab key press for window navigation")

	// Test clicking on desktop background
	vt.Click(10, 10) // Click on empty area
	vt.AssertSnapshot("tdesktop_events/03_background_click", "State after clicking on desktop background")
}

// TestTDeskTopMultipleVisual tests desktop with many windows
func TestTDeskTopMultipleVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 80, 24))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create multiple windows in different positions
	windows := []struct {
		bounds TRect
		title  string
		number int
	}{
		{NewTRect(5, 2, 25, 8), "Window A", 1},
		{NewTRect(20, 4, 40, 10), "Window B", 2},
		{NewTRect(35, 6, 55, 12), "Window C", 3},
		{NewTRect(10, 10, 30, 16), "Window D", 4},
		{NewTRect(45, 8, 65, 14), "Window E", 5},
		{NewTRect(25, 14, 50, 20), "Window F", 6},
	}

	for _, w := range windows {
		window := NewTWindow(w.bounds, w.title, w.number)
		content := NewTStaticText(NewTRect(2, 1, 15, 2), w.title)
		InsertView(window, content)
		InsertView(desktop, window)
	}

	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_multiple/01_many_windows", "Desktop with six windows showing complex window management")

	// Test clicking on different windows to see Z-order changes
	vt.Click(15, 6) // Click on Window A
	vt.AssertSnapshot("tdesktop_multiple/02_window_a_front", "Window A brought to front from complex layout")

	vt.Click(55, 11) // Click on Window E
	vt.AssertSnapshot("tdesktop_multiple/03_window_e_front", "Window E brought to front from complex layout")
}

// TestTDeskTopEdgeCasesVisual tests desktop edge cases and boundary conditions
func TestTDeskTopEdgeCasesVisual(t *testing.T) {
	vt := NewVisualTest(t, 40, 10)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 40, 9))
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Very small desktop
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_edge/01_tiny_desktop", "Very small desktop showing background pattern")

	// Test 2: Window at desktop edge
	edgeWindow := NewTWindow(NewTRect(0, 0, 20, 5), "Edge Window", 1)
	InsertView(edgeWindow, NewTStaticText(NewTRect(1, 1, 15, 2), "At edge"))
	InsertView(desktop, edgeWindow)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_edge/02_edge_window", "Window positioned at desktop edge")

	// Test 3: Window extending to desktop boundary
	fullWindow := NewTWindow(NewTRect(20, 4, 40, 9), "Full Edge", 2)
	InsertView(fullWindow, NewTStaticText(NewTRect(1, 1, 15, 2), "To boundary"))
	InsertView(desktop, fullWindow)
	DrawView(app)
	
	vt.AssertSnapshot("tdesktop_edge/03_boundary_window", "Window extending to desktop boundary")
}