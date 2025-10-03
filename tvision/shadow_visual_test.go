package tvision

import (
	"testing"
)

// TestShadowBasic tests basic shadow rendering for a single window
func TestShadowBasic(t *testing.T) {
	// Create visual test with 80x25 terminal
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

	// Setup TApplication
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a simple window with shadow
	window := NewTWindow(NewTRect(5, 3, 35, 15), "Shadow Test", 1)
	desktop.Insert(window)
	vt.AssertSnapshot("shadow_basic/01_window_with_shadow", "Window with shadow")

	// Move window to see shadow in different position
	window.MoveTo(10, 6)
	vt.AssertSnapshot("shadow_basic/02_window_moved", "Window moved")

	// Add a second window
	window2 := NewTWindow(NewTRect(20, 8, 50, 18), "Second Window", 2)
	desktop.Insert(window2)
	vt.AssertSnapshot("shadow_basic/03_two_windows_shadows", "Two windows with shadows")
}

// TestShadowOverlapping tests shadows with overlapping windows
func TestShadowOverlapping(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create three overlapping windows
	window1 := NewTWindow(NewTRect(5, 3, 30, 12), "Window 1", 1)
	window2 := NewTWindow(NewTRect(15, 7, 40, 16), "Window 2", 2)
	window3 := NewTWindow(NewTRect(25, 11, 50, 20), "Window 3", 3)

	desktop.Insert(window1)
	desktop.Insert(window2)
	desktop.Insert(window3)
	vt.AssertSnapshot("shadow_overlapping/01_three_overlapping", "Three overlapping windows")

	// Bring first window to front
	window1.Select(SelectEnable)
	vt.AssertSnapshot("shadow_overlapping/02_window1_front", "Window 1 to front")

	// Bring second window to front
	window2.Select(SelectEnable)
	vt.AssertSnapshot("shadow_overlapping/03_window2_front", "Window 2 to front")
}

// TestShadowZOrder tests shadow rendering with z-order changes
func TestShadowZOrder(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create three windows in a stack
	window1 := NewTWindow(NewTRect(5, 3, 30, 12), "Bottom", 1)
	window2 := NewTWindow(NewTRect(12, 6, 37, 15), "Middle", 2)
	window3 := NewTWindow(NewTRect(19, 9, 44, 18), "Top", 3)

	desktop.Insert(window1)
	desktop.Insert(window2)
	desktop.Insert(window3)
	vt.AssertSnapshot("shadow_zorder/01_initial_stack", "Initial window stack")

	// Move bottom to front
	window1.Select(SelectEnable)
	vt.AssertSnapshot("shadow_zorder/02_bottom_to_front", "Bottom window to front")

	// Move middle to front
	window2.Select(SelectEnable)
	vt.AssertSnapshot("shadow_zorder/03_middle_to_front", "Middle window to front")
}

// TestShadowSizeVariations tests shadows on different window sizes
func TestShadowSizeVariations(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Tiny window
	tiny := NewTWindow(NewTRect(5, 3, 15, 7), "Tiny", 1)
	desktop.Insert(tiny)

	// Small window
	small := NewTWindow(NewTRect(20, 4, 38, 11), "Small", 2)
	desktop.Insert(small)

	// Medium window
	medium := NewTWindow(NewTRect(42, 5, 72, 18), "Medium", 3)
	desktop.Insert(medium)
	vt.AssertSnapshot("shadow_size_variations/01_various_sizes", "Various window sizes")
}

// TestShadowWithoutFlag tests that windows without SfShadow don't have shadows
func TestShadowWithoutFlag(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create window with shadow
	withShadow := NewTWindow(NewTRect(5, 3, 35, 12), "With Shadow", 1)
	desktop.Insert(withShadow)

	// Create window without shadow
	withoutShadow := NewTWindow(NewTRect(25, 8, 55, 17), "Without Shadow", 2)
	withoutShadow.state &^= SfShadow // Clear shadow flag
	desktop.Insert(withoutShadow)
	vt.AssertSnapshot("shadow_without_flag/01_with_and_without", "With and without shadow")
}

// TestShadowDesktopPattern tests shadows over desktop pattern
func TestShadowDesktopPattern(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Desktop has a pattern by default
	// Just create a few windows to see shadows over the pattern

	window1 := NewTWindow(NewTRect(10, 5, 40, 12), "Window 1", 1)
	window2 := NewTWindow(NewTRect(30, 10, 60, 18), "Window 2", 2)

	desktop.Insert(window1)
	desktop.Insert(window2)
	vt.AssertSnapshot("shadow_desktop/01_shadows_on_desktop", "Shadows on desktop pattern")
}
