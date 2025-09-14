package tvision

import (
	"testing"
)

// TestTWindowVisual comprehensively tests TWindow rendering and behavior
func TestTWindowVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 80, 24))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Basic window with title
	window1 := NewTWindow(NewTRect(10, 3, 50, 12), "Basic Window", 1)
	InsertView(desktop, window1)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow/01_basic_window", "Single window with title 'Basic Window' and number 1")

	// Test 2: Window without number
	window2 := NewTWindow(NewTRect(25, 8, 70, 18), "No Number Window", WnNoNumber)
	InsertView(desktop, window2)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow/02_no_number_window", "Two windows, second one without window number")

	// Test 3: Window activation by clicking
	vt.Click(35, 13) // Click on second window
	vt.AssertSnapshot("twindow/03_second_window_active", "Second window activated after clicking")

	// Test 4: Click back on first window
	vt.Click(30, 7) // Click on first window
	vt.AssertSnapshot("twindow/04_first_window_active", "First window reactivated after clicking")
}

// TestTWindowFlagsVisual tests different window flag combinations
func TestTWindowFlagsVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 20)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 80, 19))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Window with all flags (default)
	allFlags := NewTWindow(NewTRect(5, 2, 35, 10), "All Flags", 1)
	InsertView(desktop, allFlags)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_flags/01_all_flags", "Window with all flags: move, grow, close, zoom")

	// Test 2: Window with only move and close flags
	moveClose := NewTWindow(NewTRect(40, 2, 70, 8), "Move+Close", 2)
	moveClose.Flags = WfMove | WfClose
	InsertView(desktop, moveClose)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_flags/02_move_close_only", "Window with only move and close flags")

	// Test 3: Window with only move flag
	moveOnly := NewTWindow(NewTRect(10, 12, 40, 18), "Move Only", 3)
	moveOnly.Flags = WfMove
	InsertView(desktop, moveOnly)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_flags/03_move_only", "Window with only move flag (no close or zoom buttons)")
}

// TestTWindowPalettesVisual tests different window color palettes
func TestTWindowPalettesVisual(t *testing.T) {
	vt := NewVisualTest(t, 90, 25)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 90, 24))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Blue window (default)
	blueWindow := NewTWindow(NewTRect(5, 2, 35, 10), "Blue Window", 1)
	blueWindow.Palette = WpBlueWindow
	InsertView(desktop, blueWindow)

	// Test 2: Cyan window
	cyanWindow := NewTWindow(NewTRect(30, 6, 60, 14), "Cyan Window", 2)
	cyanWindow.Palette = WpCyanWindow
	InsertView(desktop, cyanWindow)

	// Test 3: Gray window
	grayWindow := NewTWindow(NewTRect(55, 10, 85, 18), "Gray Window", 3)
	grayWindow.Palette = WpGrayWindow
	InsertView(desktop, grayWindow)

	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_palettes/01_all_palettes", "Three windows showing blue, cyan, and gray color palettes")
}

// TestTWindowContentVisual tests windows with various content
func TestTWindowContentVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 18)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 70, 17))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Window with text content
	textWindow := NewTWindow(NewTRect(5, 2, 35, 12), "Text Window", 1)
	text := NewTStaticText(NewTRect(2, 1, 28, 4), "This window contains\nstatic text content\nspanning multiple lines")
	InsertView(textWindow, text)
	InsertView(desktop, textWindow)

	// Test 2: Window with buttons
	buttonWindow := NewTWindow(NewTRect(35, 2, 65, 10), "Button Window", 2)
	btn1 := NewTButton(NewTRect(2, 1, 12, 3), "Button 1", CmOK, BfDefault)
	btn2 := NewTButton(NewTRect(2, 4, 12, 6), "Button 2", CmCancel, BfNormal)
	InsertView(buttonWindow, btn1)
	InsertView(buttonWindow, btn2)
	InsertView(desktop, buttonWindow)

	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_content/01_windows_with_content", "Two windows with different content types")

	// Test 3: Empty window
	emptyWindow := NewTWindow(NewTRect(10, 10, 50, 15), "Empty Window", 3)
	InsertView(desktop, emptyWindow)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_content/02_empty_window_added", "Empty window added showing just the frame")
}

// TestTWindowSizesVisual tests different window sizes
func TestTWindowSizesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 22)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 80, 21))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Minimum size window
	minWindow := NewTWindow(NewTRect(5, 2, 21, 8), "Min Size", 1)
	InsertView(desktop, minWindow)

	// Test 2: Medium size window
	medWindow := NewTWindow(NewTRect(25, 4, 55, 14), "Medium Window", 2)
	InsertView(desktop, medWindow)

	// Test 3: Large window
	largeWindow := NewTWindow(NewTRect(35, 8, 75, 20), "Large Window", 3)
	InsertView(desktop, largeWindow)

	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_sizes/01_various_sizes", "Windows of different sizes: minimum, medium, and large")

	// Test 4: Very small window (near minimum)
	desktop.Remove(minWindow)
	desktop.Remove(medWindow)
	desktop.Remove(largeWindow)

	tinyWindow := NewTWindow(NewTRect(20, 5, 36, 11), "Tiny", WnNoNumber)
	InsertView(desktop, tinyWindow)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_sizes/02_tiny_window", "Very small window showing minimum viable size")
}

// TestTWindowInteractionVisual tests window mouse interactions
func TestTWindowInteractionVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create two windows for interaction testing
	window1 := NewTWindow(NewTRect(5, 2, 35, 10), "First Window", 1)
	content1 := NewTStaticText(NewTRect(2, 2, 25, 4), "Content of first\nwindow for testing")
	InsertView(window1, content1)
	InsertView(desktop, window1)

	window2 := NewTWindow(NewTRect(25, 6, 55, 13), "Second Window", 2)
	content2 := NewTStaticText(NewTRect(2, 1, 25, 3), "Second window\ncontent here")
	InsertView(window2, content2)
	InsertView(desktop, window2)

	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_interaction/01_two_windows", "Two overlapping windows before interaction")

	// Test clicking on first window to bring it forward
	vt.Click(20, 6) // Click on first window
	vt.AssertSnapshot("twindow_interaction/02_first_activated", "First window brought to front after click")

	// Test clicking on title bar
	vt.Click(40, 6) // Click on second window's title bar
	vt.AssertSnapshot("twindow_interaction/03_title_bar_click", "Second window activated by clicking title bar")
}

// TestTWindowTitleVisual tests window title functionality
func TestTWindowTitleVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 12)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 70, 11))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: Window with normal title
	normalTitle := NewTWindow(NewTRect(5, 2, 35, 8), "Normal Title", 1)
	InsertView(desktop, normalTitle)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_title/01_normal_title", "Window with standard title text")

	// Test 2: Window with long title
	longTitle := NewTWindow(NewTRect(35, 2, 65, 6), "Very Long Window Title That May Truncate", 2)
	InsertView(desktop, longTitle)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_title/02_long_title", "Window with long title text that may be truncated")

	// Test 3: Window with short title
	desktop.Remove(normalTitle)
	shortTitle := NewTWindow(NewTRect(10, 6, 50, 10), "Hi", WnNoNumber)
	InsertView(desktop, shortTitle)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_title/03_short_title", "Window with very short title")

	// Test 4: Dynamic title update
	shortTitle.SetTitle("Updated Title")
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_title/04_title_updated", "Window title updated dynamically")
}

// TestTWindowZOrderVisual tests window Z-order and layering
func TestTWindowZOrderVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 18)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 17))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create multiple overlapping windows
	window1 := NewTWindow(NewTRect(5, 2, 25, 8), "Window 1", 1)
	InsertView(window1, NewTStaticText(NewTRect(2, 2, 15, 3), "First"))
	InsertView(desktop, window1)

	window2 := NewTWindow(NewTRect(15, 5, 35, 11), "Window 2", 2)
	InsertView(window2, NewTStaticText(NewTRect(2, 2, 15, 3), "Second"))
	InsertView(desktop, window2)

	window3 := NewTWindow(NewTRect(25, 8, 45, 14), "Window 3", 3)
	InsertView(window3, NewTStaticText(NewTRect(2, 2, 15, 3), "Third"))
	InsertView(desktop, window3)

	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("twindow_zorder/01_three_windows", "Three overlapping windows in insertion order")

	// Click on first window to bring it to front
	vt.Click(15, 6) // Click on window1
	vt.AssertSnapshot("twindow_zorder/02_first_to_front", "First window brought to front, changing Z-order")
}