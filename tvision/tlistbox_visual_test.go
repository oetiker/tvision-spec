package tvision

import (
	"testing"
)

// TestTListBoxBasicVisual tests basic TListBox display and functionality
func TestTListBoxBasicVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create a window to hold our listbox tests
	window := NewTWindow(NewTRect(10, 3, 70, 20), "TListBox Tests", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Empty listbox
	listbox := NewTListBox(NewTRect(2, 2, 40, 12), 1, nil)
	InsertView(window, listbox)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox/01_empty_list", "Empty TListBox with no items")

	// Test 2: Add some items to the listbox
	items := []string{
		"Apple",
		"Banana",
		"Cherry",
		"Date",
		"Elderberry",
		"Fig",
		"Grape",
		"Honeydew",
		"Ice Cream Bean",
		"Jackfruit",
	}
	listbox.SetItems(items)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox/02_with_items", "TListBox with 10 fruit items, first item focused")

	// Test 3: Focus the listbox and verify highlighting
	listbox.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox/03_focused", "TListBox focused, first item highlighted")
}

// TestTListBoxSelectionVisual tests item selection functionality
func TestTListBoxSelectionVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Selection Tests", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	listbox := NewTListBox(NewTRect(2, 2, 30, 12), 1, nil)
	items := []string{"Item 1", "Item 2", "Item 3", "Item 4", "Item 5", "Item 6", "Item 7"}
	listbox.SetItems(items)
	InsertView(window, listbox)
	listbox.Select(SelectEnable)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_selection/01_initial", "Initial state with first item focused")

	// Test keyboard navigation - down arrow
	vt.SendKey(KbDown)
	vt.AssertSnapshot("tlistbox_selection/02_down_arrow", "After pressing down arrow - Item 2 focused")

	vt.SendKey(KbDown)
	vt.AssertSnapshot("tlistbox_selection/03_second_down", "After second down arrow - Item 3 focused")

	// Test up arrow
	vt.SendKey(KbUp)
	vt.AssertSnapshot("tlistbox_selection/04_up_arrow", "After up arrow - back to Item 2")

	// Test Home key
	vt.SendKey(KbHome)
	vt.AssertSnapshot("tlistbox_selection/05_home_key", "After Home key - first item focused")

	// Test End key
	vt.SendKey(KbEnd)
	vt.AssertSnapshot("tlistbox_selection/06_end_key", "After End key - last item focused")

	// Test mouse selection
	vt.Click(12, 7) // Click on Item 3 (approximate position)
	vt.AssertSnapshot("tlistbox_selection/07_mouse_click", "After clicking on Item 3")
}

// TestTListBoxScrollingVisual tests scrolling behavior
func TestTListBoxScrollingVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Scrolling Tests", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Create a vertical scrollbar
	vScrollBar := NewTScrollBar(NewTRect(30, 2, 31, 12))
	InsertView(window, vScrollBar)

	// Create listbox with scrollbar and many items
	listbox := NewTListBox(NewTRect(2, 2, 30, 12), 1, vScrollBar)

	// Generate many items to force scrolling
	items := make([]string, 20)
	for i := 0; i < 20; i++ {
		items[i] = "Long Item Name " + formatInt(i+1)
	}
	listbox.SetItems(items)
	InsertView(window, listbox)
	listbox.Select(SelectEnable)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_scroll/01_many_items", "TListBox with 20 items and scrollbar")

	// Test Page Down
	vt.SendKey(KbPgDn)
	vt.AssertSnapshot("tlistbox_scroll/02_page_down", "After Page Down - scrolled down by page")

	// Test Page Down again
	vt.SendKey(KbPgDn)
	vt.AssertSnapshot("tlistbox_scroll/03_second_page_down", "After second Page Down")

	// Test Page Up
	vt.SendKey(KbPgUp)
	vt.AssertSnapshot("tlistbox_scroll/04_page_up", "After Page Up - scrolled back up")

	// Test End to go to bottom
	vt.SendKey(KbEnd)
	vt.AssertSnapshot("tlistbox_scroll/05_end_scroll", "After End key - last item visible and focused")

	// Test Home to go to top
	vt.SendKey(KbHome)
	vt.AssertSnapshot("tlistbox_scroll/06_home_scroll", "After Home key - back to top")
}

// TestTListBoxProgrammaticVisual tests programmatic manipulation
func TestTListBoxProgrammaticVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Programmatic Tests", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	listbox := NewTListBox(NewTRect(2, 2, 35, 12), 1, nil)
	InsertView(window, listbox)

	// Test setting initial items programmatically
	listbox.SetItems([]string{"Alpha", "Beta", "Gamma"})
	listbox.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/01_set_items", "After SetItems with Alpha, Beta, Gamma")

	// Test setting focus to specific item
	listbox.SetFocusedIndex(1) // Focus Beta
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/02_set_focus", "After SetFocusedIndex(1) - Beta focused")

	// Test adding items
	listbox.InsertItem("Delta")
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/03_insert_item", "After InsertItem('Delta') - added at end")

	// Test inserting at specific position
	listbox.InsertItemAt(2, "Inserted")
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/04_insert_at", "After InsertItemAt(2, 'Inserted')")

	// Test removing item
	listbox.RemoveItemAt(0) // Remove Alpha
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/05_remove_item", "After RemoveItemAt(0) - Alpha removed")

	// Test clearing all items
	listbox.ClearItems()
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/06_clear_items", "After ClearItems - empty list")

	// Test repopulating
	listbox.SetItems([]string{"One", "Two", "Three", "Four", "Five"})
	listbox.SetFocusedIndex(2) // Focus "Three"
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_prog/07_repopulate", "After repopulating and focusing item 2")
}

// TestTListBoxDataManipulationVisual tests advanced data operations
func TestTListBoxDataManipulationVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(5, 2, 75, 22), "Data Manipulation", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	listbox := NewTListBox(NewTRect(2, 2, 40, 15), 1, nil)
	InsertView(window, listbox)

	// Start with some test data
	initialItems := []string{"First", "Second", "Third", "Fourth", "Fifth"}
	listbox.SetItems(initialItems)
	listbox.Select(SelectEnable)
	listbox.SetFocusedIndex(2) // Focus "Third"

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_data/01_initial_data", "Initial data with 'Third' focused")

	// Test GetFocusedItem and GetFocusedIndex
	_ = listbox.GetFocusedItem() // Just test that the method works
	focusedIndex := listbox.GetFocusedIndex()

	// Verify we can get the right values (we'll test this by manipulating based on them)
	if focusedIndex == 2 {
		listbox.RemoveItemAt(focusedIndex) // Remove "Third"
		DrawView(app)
		
		vt.AssertSnapshot("tlistbox_data/02_remove_focused", "After removing focused item ('Third')")
	}

	// Test GetItemCount
	itemCount := listbox.GetItemCount()
	if itemCount == 4 {
		// Add item at the end
		listbox.InsertItem("New Last")
		DrawView(app)
		
		vt.AssertSnapshot("tlistbox_data/03_add_at_end", "After adding item at end")
	}

	// Test RemoveItem (by value)
	listbox.RemoveItem("Second")
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_data/04_remove_by_value", "After removing 'Second' by value")

	// Test GetItems
	allItems := listbox.GetItems()
	// Add a suffix to each item
	for i, item := range allItems {
		allItems[i] = item + "_modified"
	}
	listbox.SetItems(allItems)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_data/05_modify_all", "After modifying all items with '_modified' suffix")
}

// TestTListBoxStatesVisual tests different states (focused, disabled, etc.)
func TestTListBoxStatesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "State Tests", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Create two listboxes to test focus behavior
	listbox1 := NewTListBox(NewTRect(2, 2, 25, 10), 1, nil)
	listbox2 := NewTListBox(NewTRect(27, 2, 50, 10), 1, nil)

	listbox1.SetItems([]string{"List1-A", "List1-B", "List1-C"})
	listbox2.SetItems([]string{"List2-X", "List2-Y", "List2-Z"})

	InsertView(window, listbox1)
	InsertView(window, listbox2)

	// Initially neither should be focused
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/01_no_focus", "Two listboxes, neither focused")

	// Focus the first listbox
	listbox1.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/02_first_focused", "First listbox focused")

	// Focus the second listbox
	listbox2.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/03_second_focused", "Second listbox focused, first unfocused")

	// Test disabled state
	listbox1.SetState(SfDisabled, true)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/04_first_disabled", "First listbox disabled")

	// Try to focus disabled listbox (should not work)
	listbox1.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/05_disabled_no_focus", "Disabled listbox cannot be focused")

	// Re-enable and focus
	listbox1.SetState(SfDisabled, false)
	listbox1.Select(SelectEnable)
	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_states/06_reenabled_focused", "Re-enabled listbox can be focused")
}

// TestTListBoxCharSearchVisual tests character-based search functionality
func TestTListBoxCharSearchVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Character Search", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	listbox := NewTListBox(NewTRect(2, 2, 35, 12), 1, nil)
	items := []string{
		"Apple", "Banana", "Blueberry", "Cherry", "Date",
		"Elderberry", "Fig", "Grape", "Kiwi", "Lemon",
	}
	listbox.SetItems(items)
	InsertView(window, listbox)
	listbox.Select(SelectEnable)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_search/01_initial", "Listbox ready for character search")

	// Search for 'B' - should jump to "Banana"
	vt.SendKeyChar('B')
	vt.AssertSnapshot("tlistbox_search/02_search_b", "After pressing 'B' - jumped to Banana")

	// Search for 'B' again - should jump to "Blueberry" (next B item)
	vt.SendKeyChar('B')
	vt.AssertSnapshot("tlistbox_search/03_second_b", "After second 'B' - jumped to Blueberry")

	// Search for 'C' - should jump to "Cherry"
	vt.SendKeyChar('C')
	vt.AssertSnapshot("tlistbox_search/04_search_c", "After pressing 'C' - jumped to Cherry")

	// Search for 'G' - should jump to "Grape"
	vt.SendKeyChar('G')
	vt.AssertSnapshot("tlistbox_search/05_search_g", "After pressing 'G' - jumped to Grape")

	// Search for 'A' - should wrap around to "Apple"
	vt.SendKeyChar('A')
	vt.AssertSnapshot("tlistbox_search/06_search_a_wrap", "After pressing 'A' - wrapped to Apple")
}

// TestTListBoxWithScrollbarVisual tests listbox with scrollbar integration
func TestTListBoxWithScrollbarVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Scrollbar Integration", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Create vertical scrollbar
	vScrollBar := NewTScrollBar(NewTRect(35, 2, 36, 14))
	InsertView(window, vScrollBar)

	// Create listbox with scrollbar
	listbox := NewTListBox(NewTRect(2, 2, 35, 14), 1, vScrollBar)

	// Add enough items to require scrolling
	items := make([]string, 25)
	for i := 0; i < 25; i++ {
		items[i] = "Item " + formatInt(i+1) + " of 25"
	}
	listbox.SetItems(items)
	InsertView(window, listbox)
	listbox.Select(SelectEnable)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_scrollbar/01_with_scrollbar", "TListBox with vertical scrollbar, 25 items")

	// Debug: Check what's current
	if window.GetCurrent() != nil {
		LogDebug("TEST: Current view in window is %T", window.GetCurrent())
		LogDebug("TEST: Listbox focused=%v, selected=%v",
			listbox.GetState(SfFocused), listbox.GetState(SfSelected))
	}

	// Navigate to show scrollbar changes
	for i := 0; i < 5; i++ {
		vt.SendKey(KbDown)
	}
	vt.AssertSnapshot("tlistbox_scrollbar/02_scrolled_down", "After navigating down 5 items")

	// Page down to see more scrolling
	vt.SendKey(KbPgDn)
	vt.AssertSnapshot("tlistbox_scrollbar/03_page_down_scroll", "After page down with scrollbar")

	// Go to end
	vt.SendKey(KbEnd)
	vt.AssertSnapshot("tlistbox_scrollbar/04_at_bottom", "At bottom with scrollbar at end")

	// Go back to top
	vt.SendKey(KbHome)
	vt.AssertSnapshot("tlistbox_scrollbar/05_back_to_top", "Back to top with scrollbar at start")
}

// TestTListBoxEdgeCasesVisual tests edge cases and boundary conditions
func TestTListBoxEdgeCasesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	window := NewTWindow(NewTRect(10, 3, 70, 20), "Edge Cases", WnNoNumber)
	desktop := GetDeskTop(app)
	InsertView(desktop, window)

	// Test 1: Very small listbox
	smallListbox := NewTListBox(NewTRect(2, 2, 12, 4), 1, nil)
	smallListbox.SetItems([]string{"A", "B", "C"})
	InsertView(window, smallListbox)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_edge/01_very_small", "Very small listbox (10x2)")

	// Test 2: Single item
	singleListbox := NewTListBox(NewTRect(2, 5, 25, 12), 1, nil)
	singleListbox.SetItems([]string{"Only Item"})
	InsertView(window, singleListbox)
	singleListbox.Select(SelectEnable)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_edge/02_single_item", "Listbox with single item")

	// Test navigation on single item (should not crash)
	vt.SendKey(KbDown) // Should do nothing
	vt.SendKey(KbUp)   // Should do nothing
	vt.SendKey(KbHome) // Should do nothing
	vt.SendKey(KbEnd)  // Should do nothing
	vt.AssertSnapshot("tlistbox_edge/03_single_after_nav", "Single item after navigation attempts")

	// Test 3: Long item names
	longListbox := NewTListBox(NewTRect(30, 2, 55, 10), 1, nil)
	longItems := []string{
		"This is a very long item name that exceeds width",
		"Another extremely long item name for testing",
		"Short",
		"Medium length item",
		"Yet another very very very long item name",
	}
	longListbox.SetItems(longItems)
	InsertView(window, longListbox)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_edge/04_long_items", "Listbox with long item names")

	// Test 4: Empty strings and special characters
	specialListbox := NewTListBox(NewTRect(2, 13, 35, 18), 1, nil)
	specialItems := []string{
		"",           // Empty string
		"   ",        // Spaces only
		"Tab\tItem",  // Tab character
		"Line\nBreak", // Line break (should be handled)
		"Special: !@#$%^&*()",
	}
	specialListbox.SetItems(specialItems)
	InsertView(window, specialListbox)

	DrawView(app)
	
	vt.AssertSnapshot("tlistbox_edge/05_special_chars", "Listbox with empty strings and special characters")
}