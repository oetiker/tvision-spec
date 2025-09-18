package tvision

import (
	"testing"
)

// TestTLabelVisual comprehensively tests TLabel rendering and behavior
func TestTLabelVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup the application with custom init functions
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

	// Create a window to hold our label tests
	window := NewTWindow(NewTRect(5, 2, 75, 22), "TLabel Test", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Simple label without hotkey
	label1 := NewTLabel(NewTRect(2, 1, 25, 2), "Simple label text", nil)
	InsertView(window, label1)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/01_simple_label", "Simple label displaying 'Simple label text' without hotkey")

	// Test 2: Label with hotkey marker
	label2 := NewTLabel(NewTRect(2, 3, 25, 4), "~O~pen File", nil)
	InsertView(window, label2)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/02_label_with_hotkey", "Label with hotkey showing 'Open File' with 'O' highlighted")

	// Test 3: Label with hotkey at end
	label3 := NewTLabel(NewTRect(2, 5, 25, 6), "Save A~s~", nil)
	InsertView(window, label3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/03_hotkey_at_end", "Label with hotkey at end showing 'Save As' with 's' highlighted")

	// Test 4: Label with multiple tildes (only first should be hotkey)
	label4 := NewTLabel(NewTRect(2, 7, 35, 8), "~F~ile with ~more~ tildes", nil)
	InsertView(window, label4)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/04_multiple_tildes", "Label with multiple tildes, only first 'F' as hotkey")

	// Test 5: Empty label
	label5 := NewTLabel(NewTRect(2, 9, 20, 10), "", nil)
	InsertView(window, label5)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/05_empty_label", "Empty label showing just background")

	// Test 6: Label with special characters
	label6 := NewTLabel(NewTRect(2, 11, 30, 12), "Symbols: !@#$%^&*()", nil)
	InsertView(window, label6)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/06_special_chars", "Label containing special symbols and characters")

	// Test 7: Very long label text
	label7 := NewTLabel(NewTRect(40, 1, 68, 2), "This is a very long label text that should be truncated", nil)
	InsertView(window, label7)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel/07_long_text", "Long label text that gets truncated to fit bounds")

	// Test 8: All labels together
	vt.AssertSnapshot("tlabel/08_all_labels", "All test labels displayed together")
}

// TestTLabelWithLinkedControlsVisual tests TLabel association with other controls
func TestTLabelWithLinkedControlsVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Setup the application with custom init functions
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

	// Create a simple window for label tests
	window := NewTWindow(NewTRect(10, 3, 60, 16), "Label Linking", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Simple labels without linking (to verify rendering first)
	label1 := NewTLabel(NewTRect(2, 2, 20, 3), "~N~ame:", nil)
	label2 := NewTLabel(NewTRect(2, 4, 20, 5), "~E~nable:", nil)
	label3 := NewTLabel(NewTRect(2, 6, 20, 7), "~A~ge:", nil)
	InsertView(window, label1)
	InsertView(window, label2)
	InsertView(window, label3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_linked/01_simple_labels", "Multiple labels without linking to verify basic rendering")

	// Test 2: Create a new dialog for actual linked controls
	dialog := NewTDialog(desktop, NewTRect(5, 8, 65, 18), "Form with Linked Labels")

	// Add labels with simulated linked controls for now
	formLabel1 := NewTLabel(NewTRect(2, 1, 15, 2), "File ~N~ame:", nil)
	formLabel2 := NewTLabel(NewTRect(2, 3, 15, 4), "~T~ype:", nil)
	formLabel3 := NewTLabel(NewTRect(2, 5, 15, 6), "~O~ptions:", nil)

	// Add some static text to simulate the form fields
	field1 := NewTStaticText(NewTRect(16, 1, 45, 2), "[input field placeholder]")
	field2 := NewTStaticText(NewTRect(16, 3, 35, 4), "[type field]")
	field3 := NewTStaticText(NewTRect(16, 5, 40, 6), "[checkbox placeholder]")

	InsertView(dialog, formLabel1)
	InsertView(dialog, formLabel2)
	InsertView(dialog, formLabel3)
	InsertView(dialog, field1)
	InsertView(dialog, field2)
	InsertView(dialog, field3)

	InsertView(desktop, dialog)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_linked/02_form_layout", "Form-style layout with labels and placeholder fields")
}

// TestTLabelHotkeyInteractionVisual tests hotkey activation behavior
func TestTLabelHotkeyInteractionVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Setup the application with custom init functions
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

	window := NewTWindow(NewTRect(8, 3, 52, 12), "Hotkey Test", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Create labels with different hotkeys
	label1 := NewTLabel(NewTRect(2, 1, 14, 2), "~F~irst:", nil)
	label2 := NewTLabel(NewTRect(2, 3, 14, 4), "~S~econd:", nil)
	label3 := NewTLabel(NewTRect(2, 5, 14, 6), "~T~hird:", nil)

	InsertView(window, label1)
	InsertView(window, label2)
	InsertView(window, label3)

	DrawView(app)
	
	vt.AssertSnapshot("tlabel_hotkey/01_initial_state", "Three labels with hotkeys F, S, T")

	// Test highlighting states
	label1.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_hotkey/02_first_highlighted", "First label highlighted")

	label1.Light = false
	label2.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_hotkey/03_second_highlighted", "Second label highlighted")

	label2.Light = false
	label3.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_hotkey/04_third_highlighted", "Third label highlighted")
}

// TestTLabelColorStatesVisual tests label color variations
func TestTLabelColorStatesVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 18)

	// Setup the application with custom init functions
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

	window := NewTWindow(NewTRect(5, 2, 65, 15), "Label Color States", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Normal labels
	normal1 := NewTLabel(NewTRect(2, 1, 25, 2), "Normal label", nil)
	normal2 := NewTLabel(NewTRect(2, 3, 25, 4), "~N~ormal hotkey", nil)
	InsertView(window, normal1)
	InsertView(window, normal2)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_colors/01_normal_state", "Labels in normal state")

	// Test 2: Highlighted labels (simulate Light=true state)
	highlighted1 := NewTLabel(NewTRect(30, 1, 55, 2), "Highlighted", nil)
	highlighted1.Light = true
	highlighted2 := NewTLabel(NewTRect(30, 3, 55, 4), "~H~ighlighted key", nil)
	highlighted2.Light = true
	InsertView(window, highlighted1)
	InsertView(window, highlighted2)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_colors/02_highlighted_state", "Labels in highlighted state (Light=true)")

	// Test 3: Mix of normal and highlighted
	mixed1 := NewTLabel(NewTRect(2, 6, 20, 7), "~M~ixed", nil)
	mixed2 := NewTLabel(NewTRect(22, 6, 40, 7), "~S~tates", nil)
	mixed2.Light = true
	mixed3 := NewTLabel(NewTRect(42, 6, 58, 7), "~T~ogether", nil)
	InsertView(window, mixed1)
	InsertView(window, mixed2)
	InsertView(window, mixed3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_colors/03_mixed_states", "Mix of normal and highlighted labels")
}

// TestTLabelTextVariationsVisual tests different text content scenarios
func TestTLabelTextVariationsVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 22)

	// Setup the application with custom init functions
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

	window := NewTWindow(NewTRect(3, 1, 77, 20), "Text Variations", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Single character labels
	char1 := NewTLabel(NewTRect(2, 1, 5, 2), "A", nil)
	char2 := NewTLabel(NewTRect(7, 1, 10, 2), "~B~", nil)
	char3 := NewTLabel(NewTRect(12, 1, 15, 2), "X", nil)
	InsertView(window, char1)
	InsertView(window, char2)
	InsertView(window, char3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/01_single_chars", "Single character labels, including hotkey 'B'")

	// Test 2: Numbers and digits
	num1 := NewTLabel(NewTRect(2, 3, 10, 4), "123", nil)
	num2 := NewTLabel(NewTRect(12, 3, 25, 4), "~4~56.78", nil)
	num3 := NewTLabel(NewTRect(27, 3, 35, 4), "90%", nil)
	InsertView(window, num1)
	InsertView(window, num2)
	InsertView(window, num3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/02_numbers", "Numeric labels with percentage and hotkey on '4'")

	// Test 3: Unicode and extended characters
	unicode1 := NewTLabel(NewTRect(2, 5, 20, 6), "Файл", nil)  // Cyrillic
	unicode2 := NewTLabel(NewTRect(22, 5, 35, 6), "ファイル", nil)  // Japanese
	unicode3 := NewTLabel(NewTRect(37, 5, 50, 6), "文件", nil)   // Chinese
	InsertView(window, unicode1)
	InsertView(window, unicode2)
	InsertView(window, unicode3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/03_unicode", "Unicode text in different scripts")

	// Test 4: Punctuation and symbols
	punct1 := NewTLabel(NewTRect(2, 7, 25, 8), "Hello, World!", nil)
	punct2 := NewTLabel(NewTRect(27, 7, 45, 8), "~@~#$%^&*()", nil)
	punct3 := NewTLabel(NewTRect(47, 7, 65, 8), "[brackets]", nil)
	InsertView(window, punct1)
	InsertView(window, punct2)
	InsertView(window, punct3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/04_punctuation", "Labels with punctuation marks and symbols")

	// Test 5: Whitespace variations
	space1 := NewTLabel(NewTRect(2, 9, 15, 10), "  spaces  ", nil)
	space2 := NewTLabel(NewTRect(17, 9, 30, 10), "tabs\there", nil)
	space3 := NewTLabel(NewTRect(32, 9, 45, 10), "mixed \t space", nil)
	InsertView(window, space1)
	InsertView(window, space2)
	InsertView(window, space3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/05_whitespace", "Labels with leading/trailing spaces and tabs")

	// Test 6: Boundary cases
	boundary1 := NewTLabel(NewTRect(2, 11, 3, 12), "X", nil)      // Single char in single-width area
	boundary2 := NewTLabel(NewTRect(5, 11, 35, 12), "Exactly fits this space perfectly", nil)
	boundary3 := NewTLabel(NewTRect(37, 11, 42, 12), "Overflow", nil)  // Text longer than area
	InsertView(window, boundary1)
	InsertView(window, boundary2)
	InsertView(window, boundary3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/06_boundary_cases", "Boundary cases: exact fit, overflow, minimal space")

	// Test 7: Hotkey edge cases
	edge1 := NewTLabel(NewTRect(2, 13, 20, 14), "~~double~tilde", nil)    // Double tilde
	edge2 := NewTLabel(NewTRect(22, 13, 40, 14), "end~", nil)             // Tilde at end
	edge3 := NewTLabel(NewTRect(42, 13, 60, 14), "~", nil)                // Single tilde
	InsertView(window, edge1)
	InsertView(window, edge2)
	InsertView(window, edge3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_text/07_hotkey_edge_cases", "Hotkey edge cases: double tilde, end tilde, single tilde")
}

// TestTLabelInDialogContextVisual tests labels within realistic dialog scenarios
func TestTLabelInDialogContextVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Setup the application with custom init functions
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

	// Test 1: Simple dialog with labels and placeholder controls
	openDialog := NewTDialog(desktop, NewTRect(10, 3, 60, 16), "Open File")

	// Create labels and static text as placeholders
	pathLabel := NewTLabel(NewTRect(2, 2, 11, 3), "~P~ath:", nil)
	pathField := NewTStaticText(NewTRect(12, 2, 45, 3), "[path input field]")

	typeLabel := NewTLabel(NewTRect(2, 4, 11, 5), "~T~ype:", nil)
	typeField := NewTStaticText(NewTRect(12, 4, 30, 5), "[*.txt]")

	optionsLabel := NewTLabel(NewTRect(2, 6, 11, 7), "~O~ptions:", nil)
	optionsField := NewTStaticText(NewTRect(12, 6, 30, 7), "[ ] Read only")

	// Buttons
	openBtn := NewTButton(NewTRect(15, 9, 25, 11), "~O~pen", CmOK, BfDefault)
	cancelBtn := NewTButton(NewTRect(27, 9, 37, 11), "Cancel", CmCancel, BfNormal)

	InsertView(openDialog, pathLabel)
	InsertView(openDialog, pathField)
	InsertView(openDialog, typeLabel)
	InsertView(openDialog, typeField)
	InsertView(openDialog, optionsLabel)
	InsertView(openDialog, optionsField)
	InsertView(openDialog, openBtn)
	InsertView(openDialog, cancelBtn)

	InsertView(desktop, openDialog)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_dialog/01_file_dialog", "File open dialog with labels and placeholder controls")

	// Test highlighting different labels
	pathLabel.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_dialog/02_path_highlighted", "Path label highlighted")

	pathLabel.Light = false
	typeLabel.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_dialog/03_type_highlighted", "Type label highlighted")

	typeLabel.Light = false
	optionsLabel.Light = true
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_dialog/04_options_highlighted", "Options label highlighted")
}

// TestTLabelSizingAndLayoutVisual tests label sizing and positioning
func TestTLabelSizingAndLayoutVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 18)

	// Setup the application with custom init functions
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

	window := NewTWindow(NewTRect(5, 2, 75, 15), "Label Sizing and Layout", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Various label widths with same text
	text := "Sample Text"
	narrow := NewTLabel(NewTRect(2, 1, 8, 2), text, nil)      // Narrower than text
	exact := NewTLabel(NewTRect(10, 1, 21, 2), text, nil)     // Exact width
	wide := NewTLabel(NewTRect(23, 1, 40, 2), text, nil)      // Wider than text
	veryWide := NewTLabel(NewTRect(42, 1, 65, 2), text, nil)  // Much wider

	InsertView(window, narrow)
	InsertView(window, exact)
	InsertView(window, wide)
	InsertView(window, veryWide)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_sizing/01_width_variations", "Same text in labels of different widths")

	// Test 2: Height variations (all single line)
	single1 := NewTLabel(NewTRect(2, 4, 20, 5), "Height 1", nil)
	single2 := NewTLabel(NewTRect(22, 4, 40, 6), "Height 2", nil)  // 2 rows high
	single3 := NewTLabel(NewTRect(42, 4, 60, 7), "Height 3", nil)  // 3 rows high

	InsertView(window, single1)
	InsertView(window, single2)
	InsertView(window, single3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_sizing/02_height_variations", "Single-line labels with different heights")

	// Test 3: Alignment within different sized areas
	left1 := NewTLabel(NewTRect(2, 9, 15, 10), "Left", nil)
	left2 := NewTLabel(NewTRect(17, 9, 35, 10), "Left in wide", nil)
	left3 := NewTLabel(NewTRect(37, 9, 65, 10), "Left in very wide area", nil)

	InsertView(window, left1)
	InsertView(window, left2)
	InsertView(window, left3)
	DrawView(app)
	
	vt.AssertSnapshot("tlabel_sizing/03_alignment_demo", "Text alignment in different sized label areas")
}