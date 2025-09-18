package tvision

import (
	"testing"
)

// TestTScrollBarVisual comprehensively tests TScrollBar rendering and behavior
func TestTScrollBarVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Test empty desktop first
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/00_empty_desktop", "Empty desktop before adding scrollbars")

	// Create a window to hold our scrollbar tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 20}}, "TScrollBar Test", WnNoNumber)
	InsertView(desktop, window)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/01_window_created", "Window created for scrollbar testing")

	// Test 1: Basic vertical scrollbar with no range (inactive)
	vScrollInactive := NewTScrollBar(TRect{A: TPoint{X: 10, Y: 3}, B: TPoint{X: 11, Y: 10}})
	vScrollInactive.SetParams(0, 0, 0, 1, 1) // No range - should show inactive
	InsertView(window, vScrollInactive)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/02_vertical_inactive", "Vertical scrollbar with no range (inactive state)")

	// Test 2: Active vertical scrollbar at minimum position
	vScrollMin := NewTScrollBar(TRect{A: TPoint{X: 15, Y: 3}, B: TPoint{X: 16, Y: 10}})
	vScrollMin.SetParams(0, 0, 100, 10, 1) // Value at minimum
	InsertView(window, vScrollMin)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/03_vertical_min", "Vertical scrollbar at minimum position (0/100)")

	// Test 3: Active vertical scrollbar at middle position
	vScrollMid := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 3}, B: TPoint{X: 21, Y: 10}})
	vScrollMid.SetParams(50, 0, 100, 10, 1) // Value at middle
	InsertView(window, vScrollMid)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/04_vertical_middle", "Vertical scrollbar at middle position (50/100)")

	// Test 4: Active vertical scrollbar at maximum position
	vScrollMax := NewTScrollBar(TRect{A: TPoint{X: 25, Y: 3}, B: TPoint{X: 26, Y: 10}})
	vScrollMax.SetParams(100, 0, 100, 10, 1) // Value at maximum
	InsertView(window, vScrollMax)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/05_vertical_max", "Vertical scrollbar at maximum position (100/100)")

	// Test 5: Basic horizontal scrollbar with no range (inactive)
	hScrollInactive := NewTScrollBar(TRect{A: TPoint{X: 30, Y: 4}, B: TPoint{X: 40, Y: 5}})
	hScrollInactive.SetParams(0, 0, 0, 1, 1) // No range - should show inactive
	InsertView(window, hScrollInactive)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/06_horizontal_inactive", "Horizontal scrollbar with no range (inactive state)")

	// Test 6: Active horizontal scrollbar at minimum position
	hScrollMin := NewTScrollBar(TRect{A: TPoint{X: 30, Y: 6}, B: TPoint{X: 40, Y: 7}})
	hScrollMin.SetParams(0, 0, 100, 10, 1) // Value at minimum
	InsertView(window, hScrollMin)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/07_horizontal_min", "Horizontal scrollbar at minimum position (0/100)")

	// Test 7: Active horizontal scrollbar at middle position
	hScrollMid := NewTScrollBar(TRect{A: TPoint{X: 30, Y: 8}, B: TPoint{X: 40, Y: 9}})
	hScrollMid.SetParams(50, 0, 100, 10, 1) // Value at middle
	InsertView(window, hScrollMid)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/08_horizontal_middle", "Horizontal scrollbar at middle position (50/100)")

	// Test 8: Active horizontal scrollbar at maximum position
	hScrollMax := NewTScrollBar(TRect{A: TPoint{X: 30, Y: 10}, B: TPoint{X: 40, Y: 11}})
	hScrollMax.SetParams(100, 0, 100, 10, 1) // Value at maximum
	InsertView(window, hScrollMax)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/09_horizontal_max", "Horizontal scrollbar at maximum position (100/100)")

	// Test 9: Small range scrollbars (different granularity)
	vScrollSmall := NewTScrollBar(TRect{A: TPoint{X: 45, Y: 3}, B: TPoint{X: 46, Y: 10}})
	vScrollSmall.SetParams(2, 0, 5, 2, 1) // Small range 0-5, value 2
	InsertView(window, vScrollSmall)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/10_vertical_small_range", "Vertical scrollbar with small range (2/5)")

	// Test 10: Large range scrollbars
	vScrollLarge := NewTScrollBar(TRect{A: TPoint{X: 50, Y: 3}, B: TPoint{X: 51, Y: 10}})
	vScrollLarge.SetParams(250, 0, 1000, 50, 5) // Large range 0-1000, value 250
	InsertView(window, vScrollLarge)
	DrawView(app)
	
	vt.AssertSnapshot("tscrollbar/11_vertical_large_range", "Vertical scrollbar with large range (250/1000)")
}

// TestTScrollBarInteractionVisual tests scrollbar mouse and keyboard interactions
func TestTScrollBarInteractionVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold our interaction tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 22}}, "ScrollBar Interaction Test", WnNoNumber)
	InsertView(desktop, window)

	// Create a vertical scrollbar for interaction testing
	vScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 3}, B: TPoint{X: 21, Y: 15}})
	vScroll.SetParams(25, 0, 100, 10, 5) // Range 0-100, value 25, page=10, arrow=5
	InsertView(window, vScroll)

	// Create a horizontal scrollbar for interaction testing
	hScroll := NewTScrollBar(TRect{A: TPoint{X: 25, Y: 8}, B: TPoint{X: 45, Y: 9}})
	hScroll.SetParams(30, 0, 100, 15, 3) // Range 0-100, value 30, page=15, arrow=3
	InsertView(window, hScroll)

	DrawView(app)
	
	vt.AssertSnapshot("interaction/01_initial_state", "Initial state before interactions (vertical=25, horizontal=30)")

	// Test mouse interactions on vertical scrollbar

	// Test clicking up arrow
	// Window at (5,2), scrollbar at (20,3) relative to window = screen (25,5)
	vt.Click(25, 5) // Click up arrow
	DrawView(app)
	
	vt.AssertSnapshot("interaction/02_up_arrow_click", "After clicking up arrow (should be 20)")

	// Test clicking down arrow
	// Bottom of scrollbar at Y: 3+11=14 relative to window = screen Y: 2+14=16
	vt.Click(25, 16) // Click down arrow
	DrawView(app)
	
	vt.AssertSnapshot("interaction/03_down_arrow_click", "After clicking down arrow (should be 25 again)")

	// Test clicking in page up area (above indicator)
	vt.Click(25, 7) // Click in page up area (a couple positions down from top)
	DrawView(app)
	
	vt.AssertSnapshot("interaction/04_page_up_click", "After clicking page up area (should be 15)")

	// Test clicking in page down area (below indicator)
	vt.Click(25, 12) // Click in page down area (a couple positions up from bottom)
	DrawView(app)
	
	vt.AssertSnapshot("interaction/05_page_down_click", "After clicking page down area (should be 25)")

	// Test horizontal scrollbar interactions

	// Test clicking left arrow
	// Horizontal scrollbar at (25,8) relative to window = screen (30,10)
	vt.Click(30, 10) // Click left arrow
	DrawView(app)
	
	vt.AssertSnapshot("interaction/06_left_arrow_click", "After clicking left arrow (should be 27)")

	// Test clicking right arrow
	// Right end of horizontal scrollbar at X: 25+19=44 relative to window = screen X: 5+44=49
	vt.Click(49, 10) // Click right arrow
	DrawView(app)
	
	vt.AssertSnapshot("interaction/07_right_arrow_click", "After clicking right arrow (should be 30)")

	// Test clicking in page left area
	vt.Click(35, 10) // Click in page left area (a few positions from left arrow)
	DrawView(app)
	
	vt.AssertSnapshot("interaction/08_page_left_click", "After clicking page left area (should jump to around 15)")

	// Test clicking in page right area
	vt.Click(45, 10) // Click in page right area (a few positions from right arrow)
	DrawView(app)
	
	vt.AssertSnapshot("interaction/09_page_right_click", "After clicking page right area (should jump to around 70)")

	// Test focus and keyboard navigation
	vScroll.Select(SelectEnable) // Focus the vertical scrollbar
	DrawView(app)
	
	vt.AssertSnapshot("interaction/10_vertical_focused", "Vertical scrollbar focused")
}

// TestTScrollBarKeyboardVisual tests scrollbar keyboard interactions
func TestTScrollBarKeyboardVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold our keyboard tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 22}}, "ScrollBar Keyboard Test", WnNoNumber)
	InsertView(desktop, window)

	// Create vertical scrollbar
	vScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 3}, B: TPoint{X: 21, Y: 15}})
	vScroll.SetParams(50, 0, 100, 10, 5) // Start at middle
	InsertView(window, vScroll)
	vScroll.Select(SelectEnable) // Focus it

	DrawView(app)
	
	vt.AssertSnapshot("keyboard/01_initial_focused", "Vertical scrollbar focused at middle position (50/100)")

	// Test arrow keys
	vt.SendKey(KbUp)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/02_up_key", "After Up key (should be 45)")

	vt.SendKey(KbDown)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/03_down_key", "After Down key (should be 50)")

	vt.SendKey(KbDown)
	vt.SendKey(KbDown)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/04_multiple_down", "After two more Down keys (should be 60)")

	// Test page keys
	vt.SendKey(KbPgUp)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/05_page_up", "After Page Up key (should be 50)")

	vt.SendKey(KbPgDn)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/06_page_down", "After Page Down key (should be 60)")

	// Test Home/End keys
	vt.SendKey(KbHome)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/07_home_key", "After Home key (should be 0)")

	vt.SendKey(KbEnd)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/08_end_key", "After End key (should be 100)")

	// Test horizontal scrollbar keyboard navigation
	window.Remove(vScroll)
	hScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 8}, B: TPoint{X: 50, Y: 9}})
	hScroll.SetParams(40, 0, 100, 20, 5) // Range 0-100, value 40
	InsertView(window, hScroll)
	hScroll.Select(SelectEnable) // Focus it

	DrawView(app)
	
	vt.AssertSnapshot("keyboard/09_horizontal_focused", "Horizontal scrollbar focused (40/100)")

	// Test horizontal arrow keys
	vt.SendKey(KbLeft)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/10_left_key", "After Left key (should be 35)")

	vt.SendKey(KbRight)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/11_right_key", "After Right key (should be 40)")

	vt.SendKey(KbHome)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/12_horizontal_home", "After Home key (should be 0)")

	vt.SendKey(KbEnd)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard/13_horizontal_end", "After End key (should be 100)")
}

// TestTScrollBarValueChangeVisual tests programmatic value changes and range handling
func TestTScrollBarValueChangeVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold our value change tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 20}}, "ScrollBar Value Changes", WnNoNumber)
	InsertView(desktop, window)

	// Create scrollbars for testing value changes
	vScroll := NewTScrollBar(TRect{A: TPoint{X: 15, Y: 3}, B: TPoint{X: 16, Y: 15}})
	hScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 8}, B: TPoint{X: 40, Y: 9}})

	InsertView(window, vScroll)
	InsertView(window, hScroll)

	// Test initial empty state
	DrawView(app)
	
	vt.AssertSnapshot("values/01_initial_empty", "Initial empty scrollbars (no range set)")

	// Test setting initial range and values
	vScroll.SetParams(0, 0, 50, 5, 1)
	hScroll.SetParams(0, 0, 50, 5, 1)
	DrawView(app)
	
	vt.AssertSnapshot("values/02_range_0_to_50", "Range set to 0-50, values at 0")

	// Test setting value to middle
	vScroll.SetValue(25)
	hScroll.SetValue(25)
	DrawView(app)
	
	vt.AssertSnapshot("values/03_middle_values", "Values set to middle (25/50)")

	// Test setting value to maximum
	vScroll.SetValue(50)
	hScroll.SetValue(50)
	DrawView(app)
	
	vt.AssertSnapshot("values/04_maximum_values", "Values set to maximum (50/50)")

	// Test changing range while maintaining position ratio
	vScroll.SetRange(0, 100) // Double the range
	hScroll.SetRange(0, 100)
	DrawView(app)
	
	vt.AssertSnapshot("values/05_expanded_range", "Range expanded to 0-100, values still at 50")

	// Test setting values beyond range (should be clamped)
	vScroll.SetValue(150) // Should clamp to 100
	hScroll.SetValue(-10) // Should clamp to 0
	DrawView(app)
	
	vt.AssertSnapshot("values/06_clamped_values", "Values clamped (vertical=100, horizontal=0)")

	// Test setting custom step sizes
	vScroll.SetStep(20, 3) // page=20, arrow=3
	hScroll.SetStep(15, 2) // page=15, arrow=2
	vScroll.SetValue(50)
	hScroll.SetValue(50)
	DrawView(app)
	
	vt.AssertSnapshot("values/07_custom_steps", "Custom step sizes set, values at 50")

	// Test edge case: min > max (should handle gracefully)
	vScroll.SetParams(25, 100, 50, 10, 1) // min > max, should adjust
	DrawView(app)
	
	vt.AssertSnapshot("values/08_invalid_range", "Invalid range (min=100, max=50) handled gracefully")

	// Test single value range (min == max)
	hScroll.SetParams(42, 42, 42, 5, 1) // Single value
	DrawView(app)
	
	vt.AssertSnapshot("values/09_single_value_range", "Single value range (42-42)")

	// Test very small scrollbars
	smallV := NewTScrollBar(TRect{A: TPoint{X: 50, Y: 5}, B: TPoint{X: 51, Y: 8}}) // 3 high
	smallH := NewTScrollBar(TRect{A: TPoint{X: 55, Y: 10}, B: TPoint{X: 60, Y: 11}}) // 5 wide
	smallV.SetParams(2, 0, 10, 3, 1)
	smallH.SetParams(3, 0, 10, 2, 1)
	InsertView(window, smallV)
	InsertView(window, smallH)
	DrawView(app)
	
	vt.AssertSnapshot("values/10_small_scrollbars", "Very small scrollbars (3x1 and 1x5)")
}

// TestTScrollBarDragVisual tests dragging the scrollbar indicator/thumb
func TestTScrollBarDragVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold our drag tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 20}}, "ScrollBar Drag Test", WnNoNumber)
	InsertView(desktop, window)

	// Create vertical scrollbar for drag testing
	vScroll := NewTScrollBar(TRect{A: TPoint{X: 20, Y: 4}, B: TPoint{X: 21, Y: 16}})
	vScroll.SetParams(30, 0, 100, 10, 5) // Start at 30/100
	InsertView(window, vScroll)

	// Create horizontal scrollbar for drag testing
	hScroll := NewTScrollBar(TRect{A: TPoint{X: 25, Y: 10}, B: TPoint{X: 50, Y: 11}})
	hScroll.SetParams(40, 0, 100, 15, 3) // Start at 40/100
	InsertView(window, hScroll)

	DrawView(app)
	
	vt.AssertSnapshot("drag/01_before_drag", "Before dragging (vertical=30, horizontal=40)")

	// Test dragging vertical scrollbar indicator
	// Drag from initial position (around y=7) to new position (y=10)
	vt.Drag(20, 7, 20, 10)
	DrawView(app)
	
	vt.AssertSnapshot("drag/02_vertical_drag_down", "Dragged vertical indicator down - value should have changed")

	// Test dragging horizontal scrollbar indicator
	// Drag from initial position (around x=35) to new position (x=42)
	vt.Drag(35, 10, 42, 10)
	DrawView(app)
	
	vt.AssertSnapshot("drag/03_horizontal_drag_right", "Dragged horizontal indicator right - value should have changed")

	// Test dragging to extremes

	// Drag vertical to top
	vt.Drag(20, 10, 20, 4) // Drag to top area
	DrawView(app)
	
	vt.AssertSnapshot("drag/04_vertical_drag_top", "Dragged vertical to top (should be near minimum)")

	// Drag vertical to bottom
	vt.Drag(20, 5, 20, 14) // Drag to bottom area
	DrawView(app)
	
	vt.AssertSnapshot("drag/05_vertical_drag_bottom", "Dragged vertical to bottom (should be near maximum)")

	// Drag horizontal to left
	vt.Drag(42, 10, 26, 10) // Drag to left area
	DrawView(app)
	
	vt.AssertSnapshot("drag/06_horizontal_drag_left", "Dragged horizontal to left (should be near minimum)")

	// Drag horizontal to right
	vt.Drag(30, 10, 49, 10) // Drag to right area
	DrawView(app)
	
	vt.AssertSnapshot("drag/07_horizontal_drag_right", "Dragged horizontal to right (should be near maximum)")
}

// TestTScrollBarEdgeCasesVisual tests edge cases and error conditions
func TestTScrollBarEdgeCasesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold our edge case tests
	window := NewTWindow(TRect{A: TPoint{X: 5, Y: 2}, B: TPoint{X: 75, Y: 20}}, "ScrollBar Edge Cases", WnNoNumber)
	InsertView(desktop, window)

	// Test minimum size scrollbars
	minVertical := NewTScrollBar(TRect{A: TPoint{X: 10, Y: 4}, B: TPoint{X: 11, Y: 6}}) // 2 high
	minHorizontal := NewTScrollBar(TRect{A: TPoint{X: 15, Y: 5}, B: TPoint{X: 18, Y: 6}}) // 3 wide
	minVertical.SetParams(1, 0, 2, 1, 1)
	minHorizontal.SetParams(1, 0, 2, 1, 1)
	InsertView(window, minVertical)
	InsertView(window, minHorizontal)
	DrawView(app)
	
	vt.AssertSnapshot("edge/01_minimum_sizes", "Minimum size scrollbars (2x1 vertical, 3x1 horizontal)")

	// Test single pixel scrollbars
	singleV := NewTScrollBar(TRect{A: TPoint{X: 25, Y: 4}, B: TPoint{X: 26, Y: 5}}) // 1x1
	singleH := NewTScrollBar(TRect{A: TPoint{X: 30, Y: 4}, B: TPoint{X: 32, Y: 5}}) // 2x1
	singleV.SetParams(0, 0, 1, 1, 1)
	singleH.SetParams(0, 0, 1, 1, 1)
	InsertView(window, singleV)
	InsertView(window, singleH)
	DrawView(app)
	
	vt.AssertSnapshot("edge/02_single_pixel", "Single pixel scrollbars")

	// Test zero range scrollbars (should be inactive)
	zeroV := NewTScrollBar(TRect{A: TPoint{X: 40, Y: 4}, B: TPoint{X: 41, Y: 10}})
	zeroH := NewTScrollBar(TRect{A: TPoint{X: 45, Y: 6}, B: TPoint{X: 55, Y: 7}})
	zeroV.SetParams(0, 0, 0, 5, 1) // No range
	zeroH.SetParams(5, 5, 5, 2, 1) // Single value range
	InsertView(window, zeroV)
	InsertView(window, zeroH)
	DrawView(app)
	
	vt.AssertSnapshot("edge/03_zero_ranges", "Zero range scrollbars (should show inactive)")

	// Test negative ranges (should be handled gracefully)
	negV := NewTScrollBar(TRect{A: TPoint{X: 60, Y: 4}, B: TPoint{X: 61, Y: 10}})
	negV.SetParams(-10, -20, 20, 5, 1) // Range from -20 to 20
	InsertView(window, negV)
	DrawView(app)
	
	vt.AssertSnapshot("edge/04_negative_range", "Negative range scrollbar (-10 in range -20 to 20)")

	// Test very large ranges
	largeV := NewTScrollBar(TRect{A: TPoint{X: 10, Y: 12}, B: TPoint{X: 11, Y: 18}})
	largeH := NewTScrollBar(TRect{A: TPoint{X: 15, Y: 15}, B: TPoint{X: 35, Y: 16}})
	largeV.SetParams(50000, 0, 1000000, 10000, 1000) // Very large range
	largeH.SetParams(500, 0, 10000, 1000, 100)
	InsertView(window, largeV)
	InsertView(window, largeH)
	DrawView(app)
	
	vt.AssertSnapshot("edge/05_large_ranges", "Very large range scrollbars")

	// Test fractional positioning (mid-range odd numbers)
	fracV := NewTScrollBar(TRect{A: TPoint{X: 45, Y: 12}, B: TPoint{X: 46, Y: 18}})
	fracH := NewTScrollBar(TRect{A: TPoint{X: 50, Y: 15}, B: TPoint{X: 65, Y: 16}})
	fracV.SetParams(7, 0, 13, 3, 1) // Odd range, value not evenly divisible
	fracH.SetParams(11, 0, 17, 4, 1)
	InsertView(window, fracV)
	InsertView(window, fracH)
	DrawView(app)
	
	vt.AssertSnapshot("edge/06_fractional_positioning", "Scrollbars with fractional positioning")
}