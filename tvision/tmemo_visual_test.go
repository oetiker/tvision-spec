package tvision

import (
	"fmt"
	"testing"
)

// TestTMemoBasicVisual tests basic TMemo rendering and display
func TestTMemoBasicVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create a window to hold the memo
	window := NewTWindow(NewTRect(5, 2, 65, 17), "TMemo Basic Tests", WnNoNumber)
	InsertView(desktop, window)

	// Test 1: Empty memo with scrollbars
	vScrollBar := NewTScrollBar(NewTRect(53, 1, 54, 12))
	hScrollBar := NewTScrollBar(NewTRect(2, 12, 53, 13))
	indicator := NewTIndicator(NewTRect(2, 13, 15, 14))

	memo := NewTMemo(NewTRect(2, 1, 53, 12), hScrollBar, vScrollBar, indicator, 0)
	InsertView(window, vScrollBar)
	InsertView(window, hScrollBar)
	InsertView(window, indicator)
	InsertView(window, memo)

	DrawView(app)
	
	vt.AssertSnapshot("tmemo/01_empty_memo", "Empty TMemo with scrollbars and indicator showing position 1:1")

	// Test 2: Set simple text
	memo.SetText("Hello, World!\nThis is TMemo.\nMultiple lines work.")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo/02_simple_text", "TMemo with 3 lines of simple text")

	// Test 3: Clear and set longer text
	memo.clear()
	memo.SetText("Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6\nLine 7\nLine 8\nLine 9\nLine 10\nLine 11\nLine 12\nLine 13\nLine 14\nLine 15")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo/03_long_text", "TMemo with 15 lines requiring vertical scrolling")

	// Test 4: Long horizontal line
	memo.clear()
	memo.SetText("This is a very long line that should trigger horizontal scrolling in the TMemo control when displayed")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo/04_long_line", "TMemo with a long line requiring horizontal scrolling")
}

// TestTMemoNavigationVisual tests cursor movement and navigation
func TestTMemoNavigationVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 18)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 55, 15), "Navigation Test", WnNoNumber)
	InsertView(desktop, window)

	// Create memo with text
	vScrollBar := NewTScrollBar(NewTRect(46, 1, 47, 10))
	hScrollBar := NewTScrollBar(NewTRect(2, 10, 46, 11))
	memo := NewTMemo(NewTRect(2, 1, 46, 10), hScrollBar, vScrollBar, nil, 0)

	InsertView(window, vScrollBar)
	InsertView(window, hScrollBar)
	InsertView(window, memo)

	memo.SetText("First line\nSecond line\nThird line\nFourth line\nFifth line")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_nav/01_initial", "TMemo with 5 lines, cursor at start")

	// Test keyboard navigation (note: may not work based on TInputLine issues)
	// We'll test the programmatic methods instead

	// Move cursor to different positions
	memo.cursorX = 5
	memo.cursorY = 1
	memo.makeCursorVisible()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_nav/02_cursor_moved", "Cursor moved to position (5,1) - middle of 'Second'")

	// Move to end of line
	memo.cursorY = 2
	memo.cursorX = len(memo.lines[2])
	memo.makeCursorVisible()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_nav/03_end_of_line", "Cursor at end of third line")

	// Test clicking to position cursor
	vt.Click(15, 5) // Click in the middle of second line
	vt.AssertSnapshot("tmemo_nav/04_after_click", "Cursor positioned by mouse click")
}

// TestTMemoScrollingVisual tests scrolling behavior with large content
func TestTMemoScrollingVisual(t *testing.T) {
	vt := NewVisualTest(t, 65, 20)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 60, 17), "Scrolling Test", WnNoNumber)
	InsertView(desktop, window)

	// Create memo with scrollbars
	vScrollBar := NewTScrollBar(NewTRect(50, 1, 51, 12))
	hScrollBar := NewTScrollBar(NewTRect(2, 12, 50, 13))
	indicator := NewTIndicator(NewTRect(35, 13, 50, 14))

	memo := NewTMemo(NewTRect(2, 1, 50, 12), hScrollBar, vScrollBar, indicator, 0)
	InsertView(window, vScrollBar)
	InsertView(window, hScrollBar)
	InsertView(window, indicator)
	InsertView(window, memo)

	// Set large content
	largeText := ""
	for i := 1; i <= 30; i++ {
		if i > 1 {
			largeText += "\n"
		}
		largeText += fmt.Sprintf("Line %02d: This is line number %d with some text content", i, i)
	}
	memo.SetText(largeText)

	DrawView(app)
	
	vt.AssertSnapshot("tmemo_scroll/01_large_content", "TMemo with 30 lines - showing first page")

	// Scroll down programmatically
	memo.ScrollTo(0, 10)
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_scroll/02_scrolled_down", "TMemo scrolled to line 10")

	// Scroll to the right
	memo.ScrollTo(20, 10)
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_scroll/03_scrolled_right", "TMemo scrolled horizontally by 20 characters")

	// Scroll to end
	size := memo.GetBounds().Size()
	memo.ScrollTo(0, len(memo.lines)-size.Y)
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_scroll/04_scrolled_end", "TMemo scrolled to show last lines")
}

// TestTMemoEditingVisual tests text editing operations
func TestTMemoEditingVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 16)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 55, 13), "Editing Test", WnNoNumber)
	InsertView(desktop, window)

	// Create memo
	vScrollBar := NewTScrollBar(NewTRect(46, 1, 47, 8))
	memo := NewTMemo(NewTRect(2, 1, 46, 8), nil, vScrollBar, nil, 0)
	InsertView(window, vScrollBar)
	InsertView(window, memo)

	// Start with initial text
	memo.SetText("Line 1\nLine 2\nLine 3")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/01_initial", "Initial text with 3 lines")

	// Test programmatic insertion
	memo.cursorY = 1
	memo.cursorX = 5
	memo.insertChar('X')
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/02_char_inserted", "Character 'X' inserted in Line 2")

	// Test line insertion
	memo.cursorY = 1
	memo.cursorX = len(memo.lines[1])
	memo.insertNewLine()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/03_new_line", "New line inserted after Line 2")

	// Test backspace
	memo.cursorY = 2
	memo.cursorX = 0
	memo.backspace()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/04_after_backspace", "Lines joined after backspace at start of line")

	// Test delete character
	memo.cursorY = 0
	memo.cursorX = 5
	memo.deleteChar()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/05_char_deleted", "Character deleted from Line 1")

	// Test clear
	memo.clear()
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_edit/06_cleared", "TMemo cleared to empty state")
}

// TestTMemoMultiWindowVisual tests multiple memo instances
func TestTMemoMultiWindowVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 24)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create first window with memo
	window1 := NewTWindow(NewTRect(5, 2, 40, 12), "Memo 1", WnNoNumber)
	memo1 := NewTMemo(NewTRect(2, 1, 32, 7), nil, nil, nil, 100)
	memo1.SetText("This is the first memo.\nIt contains some text.\nMultiple lines.")
	InsertView(window1, memo1)
	InsertView(desktop, window1)

	// Create second window with memo
	window2 := NewTWindow(NewTRect(42, 5, 77, 15), "Memo 2", WnNoNumber)
	memo2 := NewTMemo(NewTRect(2, 1, 32, 7), nil, nil, nil, 100)
	memo2.SetText("Second memo here.\nDifferent content.\nAlso multiple lines.")
	InsertView(window2, memo2)
	InsertView(desktop, window2)

	DrawView(app)
	
	vt.AssertSnapshot("tmemo_multi/01_two_memos", "Two TMemo instances in separate windows")

	// Click on first memo to activate it
	vt.Click(20, 5)
	vt.AssertSnapshot("tmemo_multi/02_first_active", "First memo window activated")
}

// TestTMemoWithIndicatorVisual tests TMemo with position indicator
func TestTMemoWithIndicatorVisual(t *testing.T) {
	vt := NewVisualTest(t, 65, 18)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 60, 15), "Memo with Indicator", WnNoNumber)
	InsertView(desktop, window)

	// Create indicator and memo
	indicator := NewTIndicator(NewTRect(40, 10, 52, 11))
	memo := NewTMemo(NewTRect(2, 1, 50, 10), nil, nil, indicator, 0)

	InsertView(window, indicator)
	InsertView(window, memo)

	// Set text and test indicator updates
	memo.SetText("Line 1\nLine 2\nLine 3\nLine 4\nLine 5")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_indicator/01_initial", "TMemo with indicator showing 1:1")

	// Move cursor and check indicator
	memo.cursorX = 5
	memo.cursorY = 2
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_indicator/02_cursor_moved", "Indicator showing 6:3 (1-based)")

	// Move to end of last line
	memo.cursorY = 4
	memo.cursorX = len(memo.lines[4])
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_indicator/03_last_line", "Indicator at end of last line")
}

// TestTMemoModifiedFlagVisual tests the modified flag behavior
func TestTMemoModifiedFlagVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(10, 3, 50, 11), "Modified Test", WnNoNumber)
	InsertView(desktop, window)

	memo := NewTMemo(NewTRect(2, 1, 37, 6), nil, nil, nil, 0)
	InsertView(window, memo)

	// Add status text to show modified state
	statusText := NewTStaticText(NewTRect(2, 6, 37, 7), "Modified: false")
	InsertView(window, statusText)

	memo.SetText("Initial text")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_modified/01_initial", "Initial state - not modified")

	// Make a change
	memo.insertChar('X')
	if memo.IsModified() {
		statusText.Text = "Modified: true"
		DrawView(app)
		
	}
	vt.AssertSnapshot("tmemo_modified/02_after_edit", "Modified flag set after edit")

	// Reset modified flag
	memo.SetModified(false)
	statusText.Text = "Modified: false"
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_modified/03_flag_reset", "Modified flag manually reset")
}

// TestTMemoBoundsVisual tests TMemo with different sizes
func TestTMemoBoundsVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Create window with multiple memos of different sizes
	window := NewTWindow(NewTRect(5, 2, 65, 17), "Various Sizes", WnNoNumber)
	InsertView(desktop, window)

	// Small memo (narrow)
	memo1 := NewTMemo(NewTRect(2, 1, 12, 4), nil, nil, nil, 50)
	memo1.SetText("Narrow\nmemo\nhere")
	InsertView(window, memo1)

	// Wide memo (single line height)
	memo2 := NewTMemo(NewTRect(14, 1, 55, 3), nil, nil, nil, 100)
	memo2.SetText("Wide but short memo - single line display area")
	InsertView(window, memo2)

	// Square memo
	memo3 := NewTMemo(NewTRect(2, 5, 20, 12), nil, nil, nil, 200)
	memo3.SetText("Square\nshape\nmemo\nwith\nmultiple\nlines\nof text")
	InsertView(window, memo3)

	// Tall narrow memo
	memo4 := NewTMemo(NewTRect(22, 5, 32, 12), nil, nil, nil, 100)
	memo4.SetText("Tall\nand\nnarrow\nmemo\nshape")
	InsertView(window, memo4)

	// Wide memo
	memo5 := NewTMemo(NewTRect(34, 5, 55, 12), nil, nil, nil, 200)
	memo5.SetText("Wider memo\nwith more\nhorizontal\nspace for\ntext content")
	InsertView(window, memo5)

	DrawView(app)
	
	vt.AssertSnapshot("tmemo_bounds/01_various_sizes", "TMemos with various dimensions")
}

// TestTMemoMaxLengthVisual tests buffer size limits
func TestTMemoMaxLengthVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 14)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(10, 2, 50, 10), "Max Length Test", WnNoNumber)
	InsertView(desktop, window)

	// Create memo with small buffer limit
	memo := NewTMemo(NewTRect(2, 1, 37, 5), nil, nil, nil, 30) // 30 character limit
	InsertView(window, memo)

	// Add length indicator
	lengthText := NewTStaticText(NewTRect(2, 5, 37, 6), "Length: 0/30")
	InsertView(window, lengthText)

	// Set text within limit
	memo.SetText("Short text")
	lengthText.Text = fmt.Sprintf("Length: %d/30", memo.getTextLength())
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_maxlen/01_within_limit", "Text within buffer limit")

	// Try to set text exceeding limit (should be truncated or rejected)
	memo.SetText("This is a much longer text that exceeds the limit")
	lengthText.Text = fmt.Sprintf("Length: %d/30", memo.getTextLength())
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_maxlen/02_at_limit", "Text at or near buffer limit")
}

// TestTMemoEmptyLinesVisual tests empty lines and whitespace handling
func TestTMemoEmptyLinesVisual(t *testing.T) {
	vt := NewVisualTest(t, 55, 15)

	// Create desktop init function
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 50, 12), "Empty Lines Test", WnNoNumber)
	InsertView(desktop, window)

	memo := NewTMemo(NewTRect(2, 1, 42, 8), nil, nil, nil, 0)
	InsertView(window, memo)

	// Text with empty lines
	memo.SetText("Line 1\n\nLine 3\n\n\nLine 6\nLine 7")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_empty/01_empty_lines", "Text with multiple empty lines")

	// Text with leading/trailing spaces
	memo.SetText("  Leading spaces\nTrailing spaces  \n\t\tTabs here\n   Mixed   ")
	DrawView(app)
	
	vt.AssertSnapshot("tmemo_empty/02_whitespace", "Text with various whitespace")
}