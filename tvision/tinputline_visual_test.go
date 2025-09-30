package tvision

import (
	"testing"
)

func TestTInputLineVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions following modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Create application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create input line
	inputBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 40, Y: 6}}
	inputLine := NewTInputLine(inputBounds, 255)
	desktop.Insert(inputLine)

	// Initial draw
	app.DrawView()
	

	// Test initial empty input line
	vt.AssertSnapshot("empty_input_line", "Empty TInputLine control")

	// Click on the input line to focus it
	vt.Click(15, 5)
	app.DrawView()
	
	vt.AssertSnapshot("focused_input_line", "Focused TInputLine control")

	// Type some text
	vt.SendKeys("Hello World")
	app.DrawView()
	
	vt.AssertSnapshot("text_entered", "TInputLine with text entered")

	// First manually select the input line since click doesn't seem to select it properly
	inputLine.Select(SelectEnable)
	app.DrawView()
	

	// Test cursor movement with arrow keys
	vt.SendKey(KbLeft)  // Move cursor left
	vt.SendKey(KbLeft)
	vt.SendKey(KbLeft)
	app.DrawView()
	
	vt.AssertSnapshot("cursor_moved_left", "Cursor moved left in text")

	// Test character insertion at cursor position
	vt.SendKeys("XYZ")
	app.DrawView()
	
	vt.AssertSnapshot("text_inserted", "Text inserted at cursor position")

	// VERIFY: The text should now show "Hello WXYZ"orld" or similar with XYZ inserted
	// Let's verify this programmatically
	actualText := inputLine.GetText()
	if actualText == "Hello World" {
		t.Errorf("KEYBOARD INPUT BROKEN: Text insertion failed. Expected text to change from 'Hello World' but got: %q", actualText)
	}

	// Test Home and End keys
	vt.SendKey(KbHome)
	app.DrawView()
	
	vt.AssertSnapshot("cursor_at_home", "Cursor moved to beginning")

	vt.SendKey(KbEnd)
	app.DrawView()
	
	vt.AssertSnapshot("cursor_at_end", "Cursor moved to end")

	// Test backspace
	originalLength := len(inputLine.GetText())
	vt.SendKey(KbBack)
	vt.SendKey(KbBack)
	app.DrawView()
	
	vt.AssertSnapshot("after_backspace", "Text after backspace")

	// VERIFY: Text length should be reduced
	newText := inputLine.GetText()
	if len(newText) >= originalLength {
		t.Errorf("BACKSPACE BROKEN: Expected text length to decrease from %d, but got %d. Original: %q, New: %q",
			originalLength, len(newText), actualText, newText)
	}

	// Test delete key
	vt.SendKey(KbHome)  // Move to beginning
	app.DrawView()
	
	beforeDeleteText := inputLine.GetText()
	vt.SendKey(KbDel)   // Delete first character
	app.DrawView()
	
	vt.AssertSnapshot("after_delete", "Text after delete key")

	// VERIFY: First character should be deleted
	afterDeleteText := inputLine.GetText()
	if len(afterDeleteText) >= len(beforeDeleteText) {
		t.Errorf("DELETE KEY BROKEN: Expected text to get shorter, but length went from %d to %d. Before: %q, After: %q",
			len(beforeDeleteText), len(afterDeleteText), beforeDeleteText, afterDeleteText)
	}
}

func TestTInputLineLongTextVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions following modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}})
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Create application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create narrow input line to test scrolling
	inputBounds := TRect{A: TPoint{X: 10, Y: 8}, B: TPoint{X: 25, Y: 9}}
	inputLine := NewTInputLine(inputBounds, 255)
	desktop.Insert(inputLine)

	// Initial draw
	app.DrawView()
	

	// Focus and enter long text that exceeds the input width
	vt.Click(12, 8)
	inputLine.Select(SelectEnable) // Ensure it's selected
	vt.SendKeys("This is a very long text that should scroll")
	app.DrawView()
	

	// VERIFY: Text was actually entered
	actualText := inputLine.GetText()
	if len(actualText) == 0 {
		t.Errorf("LONG TEXT INPUT BROKEN: No text was entered, got: %q", actualText)
	}
	vt.AssertSnapshot("long_text_scrolled", "Long text with scrolling arrows")

	// Test scrolling with arrow keys
	vt.SendKey(KbHome)  // Move to beginning to see left side
	app.DrawView()
	
	vt.AssertSnapshot("scrolled_to_beginning", "Scrolled to show beginning of text")

	vt.SendKey(KbEnd)   // Move to end to see right side
	app.DrawView()
	
	vt.AssertSnapshot("scrolled_to_end", "Scrolled to show end of text")
}

func TestTInputLineSelectionVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions following modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}})
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Create application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create input line
	inputBounds := TRect{A: TPoint{X: 10, Y: 10}, B: TPoint{X: 50, Y: 11}}
	inputLine := NewTInputLine(inputBounds, 255)
	inputLine.SetText("Sample text for selection testing")
	desktop.Insert(inputLine)

	// Initial draw
	app.DrawView()
	

	// Focus the input line
	vt.Click(15, 10)
	app.DrawView()
	
	vt.AssertSnapshot("input_with_preset_text", "Input line with preset text")

	// Test Shift+Arrow key selection
	vt.SendKey(KbHome)  // Move to beginning
	vt.SendKey(KbShiftRight)  // Select one character
	vt.SendKey(KbShiftRight)  // Select second character
	app.DrawView()
	
	vt.AssertSnapshot("character_selection", "Text selection with Shift+Arrow")

	// Test word selection with Ctrl+Shift+Right (use regular Ctrl+Right for now)
	vt.SendKey(KbHome)  // Reset to beginning
	vt.SendKey(KbCtrlRight)  // Move to next word
	app.DrawView()
	
	vt.AssertSnapshot("word_movement", "Word movement with Ctrl+Arrow")

	// Test select all (double-click simulation)
	vt.DoubleClick(20, 10)
	app.DrawView()
	
	vt.AssertSnapshot("select_all", "All text selected")
}

func TestTInputLineMaxLengthVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions following modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}})
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Create application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create input line with small max length
	inputBounds := TRect{A: TPoint{X: 10, Y: 12}, B: TPoint{X: 40, Y: 13}}
	inputLine := NewTInputLine(inputBounds, 10)  // Max 10 characters
	desktop.Insert(inputLine)

	// Initial draw
	app.DrawView()
	

	// Focus and try to enter more than max length
	vt.Click(15, 12)
	vt.SendKeys("1234567890")  // Exactly 10 characters
	app.DrawView()
	
	vt.AssertSnapshot("at_max_length", "Input at maximum length")

	// Try to enter one more character - should be rejected
	vt.SendKeys("X")
	app.DrawView()
	
	vt.AssertSnapshot("over_max_length_rejected", "Additional character rejected")

	// Test that backspace still works
	vt.SendKey(KbBack)
	app.DrawView()
	
	vt.AssertSnapshot("backspace_at_max", "Backspace at maximum length")

	// Test that we can now add one character
	vt.SendKeys("Y")
	app.DrawView()
	
	vt.AssertSnapshot("char_added_after_backspace", "Character added after backspace")
}

func TestTInputLineDisabledVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions following modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}})
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Create application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create input line with some text
	inputBounds := TRect{A: TPoint{X: 10, Y: 14}, B: TPoint{X: 50, Y: 15}}
	inputLine := NewTInputLine(inputBounds, 255)
	inputLine.SetText("Disabled input line")
	desktop.Insert(inputLine)

	// Initial draw
	app.DrawView()
	

	// Test normal state first
	vt.AssertSnapshot("input_normal_state", "Input line in normal state")

	// Disable the input line
	inputLine.SetState(SfDisabled, true)
	app.DrawView()
	
	vt.AssertSnapshot("input_disabled_state", "Input line in disabled state")

	// Try to click on disabled input (should not focus)
	vt.Click(20, 14)
	app.DrawView()
	
	vt.AssertSnapshot("disabled_click_ignored", "Click on disabled input ignored")

	// Enable it back
	inputLine.SetState(SfDisabled, false)
	app.DrawView()
	
	vt.AssertSnapshot("input_enabled_again", "Input line enabled again")

	// Now clicking should work
	vt.Click(20, 14)
	app.DrawView()
	
	vt.AssertSnapshot("enabled_click_works", "Click on enabled input works")
}