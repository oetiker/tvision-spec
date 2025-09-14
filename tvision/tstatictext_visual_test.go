package tvision

import (
	"testing"
)

// TestTStaticTextVisual comprehensively tests TStaticText rendering and behavior
func TestTStaticTextVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Create application with desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a window to hold our static text tests
	window := NewTWindow(NewTRect(5, 2, 65, 17), "TStaticText Test", WnNoNumber)
	InsertView(desktop, window)

	// Test 1: Simple single-line text
	text1 := NewTStaticText(NewTRect(2, 1, 30, 2), "Simple static text")
	InsertView(window, text1)
	DrawView(app)
	vt.AssertSnapshot("tstatictext/01_simple_text", "Single line of static text reading 'Simple static text'")

	// Test 2: Multi-line text with explicit newlines
	text2 := NewTStaticText(NewTRect(2, 3, 40, 6), "Line one\nLine two\nLine three")
	InsertView(window, text2)
	DrawView(app)
	vt.AssertSnapshot("tstatictext/02_multiline_text", "Three lines of text with explicit newline characters")

	// Test 3: Text with tildes (should NOT be processed as hotkeys)
	text3 := NewTStaticText(NewTRect(2, 7, 35, 9), "Text ~with~ tildes ~here~")
	InsertView(window, text3)
	DrawView(app)
	vt.AssertSnapshot("tstatictext/03_tildes_literal", "Text with tildes displayed literally (not as hotkey markers)")

	// Test 4: Long text that gets wrapped
	text4 := NewTStaticText(NewTRect(32, 1, 56, 6), "This is a very long line of text that should wrap across multiple lines automatically when displayed in the static text control")
	InsertView(window, text4)
	DrawView(app)
	vt.AssertSnapshot("tstatictext/04_wrapped_text", "Long text automatically wrapped across multiple lines")
}

// TestTStaticTextSizesVisual tests different text sizes and boundaries
func TestTStaticTextSizesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create application with desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(2, 1, 78, 23), "Text Sizes and Boundaries", WnNoNumber)
	InsertView(desktop, window)

	// Test 1: Very short text in large area
	short := NewTStaticText(NewTRect(2, 1, 20, 3), "Hi")
	InsertView(window, short)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/01_short_text_large_area", "Short text 'Hi' in large text area with padding")

	// Test 2: Text exactly fitting the width
	exact := NewTStaticText(NewTRect(2, 4, 22, 5), "Exactly twenty chars")  // 20 chars exactly
	InsertView(window, exact)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/02_exact_fit", "Text exactly fitting the available width")

	// Test 3: Text longer than width (should be truncated)
	overflow := NewTStaticText(NewTRect(2, 6, 12, 7), "This text is way too long")
	InsertView(window, overflow)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/03_text_overflow", "Long text truncated to fit narrow width")

	// Test 4: Empty text
	empty := NewTStaticText(NewTRect(2, 8, 25, 9), "")
	InsertView(window, empty)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/04_empty_text", "Empty static text showing just the background fill")

	// Test 5: Single character
	single := NewTStaticText(NewTRect(2, 10, 15, 11), "X")
	InsertView(window, single)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/05_single_char", "Single character 'X' with padding")

	// Test 6: Text with spaces and special chars
	special := NewTStaticText(NewTRect(2, 12, 35, 14), "Spaces  and\ttabs\tand  symbols: !@#$%")
	InsertView(window, special)
	DrawView(app)
	vt.AssertSnapshot("tstatictext_sizes/06_special_chars", "Text with spaces, tabs, and special symbols")
}

// TestTStaticTextInDialogVisual tests TStaticText within dialogs
func TestTStaticTextInDialogVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Create application with desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a typical message dialog
	dialog := NewTDialog(desktop, NewTRect(10, 3, 50, 12), "Information")

	// Add informational text
	title := NewTStaticText(NewTRect(2, 1, 38, 2), "File Operation Complete")
	message := NewTStaticText(NewTRect(2, 3, 38, 6), "The file has been successfully\nsaved to disk. You may now\ncontinue with other tasks.")

	// Add OK button
	okBtn := NewTButton(NewTRect(15, 7, 25, 9), "OK", CmOK, BfDefault)

	InsertView(dialog, title)
	InsertView(dialog, message)
	InsertView(dialog, okBtn)
	InsertView(desktop, dialog)

	DrawView(app)
	vt.AssertSnapshot("tstatictext_dialog/01_info_dialog", "Dialog with title and multi-line message using TStaticText")
}

// TestTParamTextVisual tests TParamText formatting functionality
func TestTParamTextVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 12)

	// Create application with desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 55, 10), "TParamText Test", WnNoNumber)
	InsertView(desktop, window)

	// Test 1: Basic parameter formatting
	param1 := NewTParamText(NewTRect(2, 1, 45, 2))
	param1.SetFormat("Hello %s, you have %s messages", "User", "5")
	InsertView(window, param1)
	DrawView(app)
	vt.AssertSnapshot("tparamtext/01_basic_format", "Formatted text with string parameters substituted")

	// Test 2: Format with no parameters
	param2 := NewTParamText(NewTRect(2, 3, 40, 4))
	param2.SetFormat("No parameters in this text")
	InsertView(window, param2)
	DrawView(app)
	vt.AssertSnapshot("tparamtext/02_no_params", "TParamText with format string but no parameter substitution")

	// Test 3: Update parameters
	param3 := NewTParamText(NewTRect(2, 5, 45, 6))
	param3.SetFormat("Status: %s, Progress: %s%%", "Running", "75")
	InsertView(window, param3)
	DrawView(app)
	vt.AssertSnapshot("tparamtext/03_status_format", "TParamText showing status and progress with percentage")
}

// TestTStaticTextAlignmentVisual tests text alignment and positioning
func TestTStaticTextAlignmentVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 18)

	// Create application with desktop
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	app := vt.NewTApplication(nil, nil, initDeskTop)
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 65, 15), "Text Alignment", WnNoNumber)
	InsertView(desktop, window)

	// Test different text lengths in same-sized areas
	area1 := NewTStaticText(NewTRect(2, 1, 25, 2), "Short")
	area2 := NewTStaticText(NewTRect(2, 3, 25, 4), "Medium length text")
	area3 := NewTStaticText(NewTRect(2, 5, 25, 6), "Very long text content here")

	InsertView(window, area1)
	InsertView(window, area2)
	InsertView(window, area3)

	// Test multiple lines in different heights
	multi1 := NewTStaticText(NewTRect(27, 1, 55, 2), "Single height multi") // Only 1 line height
	multi2 := NewTStaticText(NewTRect(27, 3, 55, 5), "Two line\nheight area") // 2 lines height
	multi3 := NewTStaticText(NewTRect(27, 6, 55, 10), "Three\nline\nheight\narea") // 4 lines height

	InsertView(window, multi1)
	InsertView(window, multi2)
	InsertView(window, multi3)

	DrawView(app)
	vt.AssertSnapshot("tstatictext_alignment/01_various_alignments", "Different text lengths and heights showing alignment behavior")
}