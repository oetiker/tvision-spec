package tvision

import (
	"testing"
)

func TestTFileDialogVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup the application with init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Test 1: File dialog at default size
	dialog1 := NewTFileDialog(desktop, "*.*", "Open File", "~N~ame",
		FdOkButton|FdCancelButton|FdHelpButton, 0)
	InsertView(desktop, dialog1)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog/01_default_size", "File dialog at default size (49x19)")
	desktop.Remove(dialog1)

	// Test 2: File dialog at minimum size (49x19)
	dialog2 := NewTFileDialog(desktop, "*.*", "Select File", "~F~ile",
		FdOkButton|FdCancelButton, 0)
	// Force to minimum size
	minBounds := NewTRect(15, 3, 64, 22)  // 49x19
	dialog2.ChangeBounds(minBounds)
	InsertView(desktop, dialog2)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog/02_minimum_size", "File dialog at minimum size - components should be clipped properly")
	desktop.Remove(dialog2)

	// Test 3: File dialog resized larger
	dialog3 := NewTFileDialog(desktop, "*.go", "Open Go File", "~S~ource",
		FdOkButton|FdCancelButton|FdHelpButton, 0)
	largeBounds := NewTRect(5, 2, 75, 22)  // 70x20
	dialog3.ChangeBounds(largeBounds)
	InsertView(desktop, dialog3)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog/03_large_size", "File dialog resized larger - components should grow")
	desktop.Remove(dialog3)

	// Test 4: Try to resize below minimum (should clamp to minimum)
	dialog4 := NewTFileDialog(desktop, "*.txt", "Small Dialog", "~T~ext",
		FdOkButton, 0)
	tooSmallBounds := NewTRect(20, 5, 40, 12)  // 20x7 - way too small
	dialog4.ChangeBounds(tooSmallBounds)

	// Check that size was clamped to minimum
	actualBounds := dialog4.GetBounds()
	actualSize := TPoint{
		X: actualBounds.B.X - actualBounds.A.X,
		Y: actualBounds.B.Y - actualBounds.A.Y,
	}

	InsertView(desktop, dialog4)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog/04_clamped_to_minimum",
		"File dialog resize attempt below minimum - should be clamped to 49x19")

	// Verify the size was actually clamped
	if actualSize.X < 49 || actualSize.Y < 19 {
		t.Errorf("File dialog size not properly clamped: got %dx%d, expected at least 49x19",
			actualSize.X, actualSize.Y)
	}
}

func TestTFileDialogResizingVisual(t *testing.T) {
	vt := NewVisualTest(t, 90, 30)

	// Setup the application with init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a file dialog
	dialog := NewTFileDialog(desktop, "*.*", "Resizable File Dialog", "~F~ilename",
		FdOkButton|FdCancelButton|FdHelpButton, 0)

	// Start at a medium size
	bounds := NewTRect(10, 3, 70, 23)  // 60x20
	dialog.ChangeBounds(bounds)
	InsertView(desktop, dialog)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_resize/01_medium", "File dialog at medium size (60x20)")

	// Resize to minimum
	minBounds := NewTRect(10, 3, 59, 22)  // 49x19 - minimum
	dialog.ChangeBounds(minBounds)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_resize/02_minimum",
		"File dialog at minimum size (49x19) - all components visible and clipped")

	// Resize to very large
	largeBounds := NewTRect(5, 2, 85, 27)  // 80x25
	dialog.ChangeBounds(largeBounds)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_resize/03_large",
		"File dialog at large size (80x25) - components expanded")

	// Try to resize below minimum (should clamp)
	tinyBounds := NewTRect(30, 10, 45, 15)  // 15x5 - way too small
	dialog.ChangeBounds(tinyBounds)
	DrawView(app)
	

	// Verify it was clamped
	actualBounds := dialog.GetBounds()
	actualSize := TPoint{
		X: actualBounds.B.X - actualBounds.A.X,
		Y: actualBounds.B.Y - actualBounds.A.Y,
	}

	vt.AssertSnapshot("tfiledialog_resize/04_clamped",
		"Attempt to resize to 15x5 - should be clamped to minimum 49x19")

	if actualSize.X != 49 || actualSize.Y != 19 {
		t.Errorf("File dialog not clamped correctly: got %dx%d, expected 49x19",
			actualSize.X, actualSize.Y)
	}
}

func TestTFileDialogBorderIntegrity(t *testing.T) {
	vt := NewVisualTest(t, 60, 25)

	// Setup the application with init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create file dialog at minimum size with long filenames
	dialog := NewTFileDialog(desktop, "*.*", "Border Test", "~F~ile",
		FdOkButton|FdCancelButton, 0)

	// Set to minimum size
	minBounds := NewTRect(5, 3, 54, 22)  // 49x19
	dialog.ChangeBounds(minBounds)

	// Add some test files with long names that might overflow
	// Note: This would normally come from ReadDirectory() but we'll simulate it
	// by directly accessing the file list if possible

	InsertView(desktop, dialog)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_border/01_minimum_with_content",
		"File dialog at minimum size - borders should be intact, content clipped")

	// Now position at edge of screen to test edge clipping
	edgeBounds := NewTRect(0, 0, 49, 19)  // At top-left corner
	dialog.ChangeBounds(edgeBounds)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_border/02_at_screen_edge",
		"File dialog at screen edge - borders visible and intact")

	// Position partially off-screen (if bounds allow)
	cornerBounds := NewTRect(11, 5, 60, 24)  // 49x19 but extends past desktop
	dialog.ChangeBounds(cornerBounds)
	DrawView(app)
	
	vt.AssertSnapshot("tfiledialog_border/03_at_desktop_edge",
		"File dialog at desktop edge - should be fully visible within desktop bounds")
}