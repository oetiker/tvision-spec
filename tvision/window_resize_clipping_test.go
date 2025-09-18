package tvision

import (
	"testing"
)

// TestWindowResizeClipping tests that window content is properly clipped during resize
func TestWindowResizeClipping(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Create init functions following the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Simple menu bar for this test
		bounds.B.Y = bounds.A.Y + 1
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Simple status line for this test
		bounds.A.Y = bounds.B.Y - 1
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create a window with some buttons that might overflow when resized
	window := NewTWindow(NewTRect(5, 2, 55, 12), "Resize Test", WnNoNumber)

	// Add buttons near the edges
	button1 := NewTButton(NewTRect(2, 2, 15, 4), "~L~eft", CmOK, BfNormal)
	button2 := NewTButton(NewTRect(20, 2, 33, 4), "~M~iddle", CmOK, BfNormal)
	button3 := NewTButton(NewTRect(35, 2, 48, 4), "~R~ight", CmOK, BfNormal)

	// Add static text that will be near bottom edge
	staticText := NewTStaticText(NewTRect(2, 6, 48, 7), "This is some text that should be clipped at window edges")

	InsertView(window, button1)
	InsertView(window, button2)
	InsertView(window, button3)
	InsertView(window, staticText)

	// Get desktop from app and insert window
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Draw and flush to render
	DrawView(app)
	

	vt.AssertSnapshot("window_resize_clip/01_initial", "Initial window with buttons and text")

	// Resize window to be smaller - buttons should be clipped
	newBounds := NewTRect(5, 2, 30, 10)
	window.SetBounds(newBounds)
	DrawView(app)
	
	vt.AssertSnapshot("window_resize_clip/02_smaller", "Window resized smaller - right button should be clipped")

	// Resize window even smaller
	newBounds = NewTRect(5, 2, 20, 8)
	window.SetBounds(newBounds)

	// Debug: Log the window's clip rectangle
	clip := window.GetClipRect()
	t.Logf("Window bounds: (%d,%d)-(%d,%d)", newBounds.A.X, newBounds.A.Y, newBounds.B.X, newBounds.B.Y)
	t.Logf("Window clip rect: (%d,%d)-(%d,%d)", clip.A.X, clip.A.Y, clip.B.X, clip.B.Y)

	DrawView(app)
	
	vt.AssertSnapshot("window_resize_clip/03_very_small", "Very small window - most content clipped")

	// Resize back to larger
	newBounds = NewTRect(5, 2, 60, 15)
	window.SetBounds(newBounds)
	DrawView(app)
	
	vt.AssertSnapshot("window_resize_clip/04_enlarged", "Window enlarged - all content visible again")
}