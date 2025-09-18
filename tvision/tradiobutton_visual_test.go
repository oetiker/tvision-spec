package tvision

import (
	"testing"
)

func TestTRadioButtonBasicVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create single radio button
	radioBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 35, Y: 6}}
	radio := NewTRadioButton(radioBounds, "Enable ~O~ption", 1)

	// Get desktop and insert radio button
	desktop := GetDeskTop(app)
	InsertView(desktop, radio)

	// Initial draw
	DrawView(app)
	

	// Test initial unselected state
	vt.AssertSnapshot("initial_unselected", "Radio button initially unselected with ( ) display")

	// VERIFY: Should be unselected initially
	if radio.IsSelected() {
		t.Errorf("RADIO INIT BROKEN: Expected radio button to be unselected initially, but IsSelected()=%v", radio.IsSelected())
	}
	if radio.GetValue() {
		t.Errorf("RADIO INIT BROKEN: Expected GetValue() to be false initially, but got %v", radio.GetValue())
	}
	if radio.Value {
		t.Errorf("RADIO INIT BROKEN: Expected Value field to be false initially, but got %v", radio.Value)
	}

	// Click on radio button to select it
	vt.Click(11, 5) // Click on the radio button area ( )
	vt.AssertSnapshot("after_click_selected", "Radio button selected after click with (*) display")

	// VERIFY: Should be selected now
	if !radio.IsSelected() {
		t.Errorf("RADIO CLICK BROKEN: Expected radio button to be selected after click, but IsSelected()=%v", radio.IsSelected())
	}
	if !radio.GetValue() {
		t.Errorf("RADIO CLICK BROKEN: Expected GetValue() to be true after click, but got %v", radio.GetValue())
	}
	if !radio.Value {
		t.Errorf("RADIO CLICK BROKEN: Expected Value field to be true after click, but got %v", radio.Value)
	}

	// Click again - should remain selected (radio buttons don't toggle off)
	vt.Click(11, 5)
	vt.AssertSnapshot("after_second_click_still_selected", "Radio button still selected after second click")

	// VERIFY: Should still be selected (radio buttons don't toggle off when clicked)
	if !radio.IsSelected() {
		t.Errorf("RADIO TOGGLE BROKEN: Radio button should stay selected when clicked again, but IsSelected()=%v", radio.IsSelected())
	}

	// Test keyboard input - space key should select if not already selected
	// First deselect programmatically
	radio.Deselect()
	DrawView(app)
	
	vt.AssertSnapshot("after_deselect", "Radio button after programmatic deselection")

	// VERIFY: Should be deselected
	if radio.IsSelected() {
		t.Errorf("RADIO DESELECT BROKEN: Expected radio button to be deselected, but IsSelected()=%v", radio.IsSelected())
	}

	// Focus and use space key
	vt.Click(11, 5) // Focus the radio button
	vt.SendKey(' ')  // Space key should select
	vt.AssertSnapshot("after_space_key_selected", "Radio button selected with space key")

	// VERIFY: Space key should have selected it
	if !radio.IsSelected() {
		t.Errorf("RADIO SPACE KEY BROKEN: Expected radio button to be selected after space key, but IsSelected()=%v", radio.IsSelected())
	}

	// Test space key when already selected - should do nothing
	vt.SendKey(' ')
	vt.AssertSnapshot("after_space_key_already_selected", "Radio button unchanged when space pressed while selected")

	// VERIFY: Should still be selected
	if !radio.IsSelected() {
		t.Errorf("RADIO SPACE KEY REDUNDANT BROKEN: Radio button should stay selected when space pressed while already selected, but IsSelected()=%v", radio.IsSelected())
	}
}

func TestTRadioButtonGroupMutualExclusionVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create multiple radio buttons in the same group
	groupId := 100
	radio1 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 30, Y: 6}}, "Option ~1~", groupId)
	radio2 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 7}, B: TPoint{X: 30, Y: 8}}, "Option ~2~", groupId)
	radio3 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 9}, B: TPoint{X: 30, Y: 10}}, "Option ~3~", groupId)

	// Get desktop and insert radio buttons
	desktop := GetDeskTop(app)
	InsertView(desktop, radio1)
	InsertView(desktop, radio2)
	InsertView(desktop, radio3)

	// Initial draw
	DrawView(app)
	

	// Test initial state - all unselected
	vt.AssertSnapshot("group_initial_none_selected", "All radio buttons initially unselected")

	// VERIFY: All should be unselected initially
	if radio1.IsSelected() || radio2.IsSelected() || radio3.IsSelected() {
		t.Errorf("GROUP INIT BROKEN: All radio buttons should be unselected initially, but got r1=%v, r2=%v, r3=%v",
			radio1.IsSelected(), radio2.IsSelected(), radio3.IsSelected())
	}

	// Select first radio button
	vt.Click(11, 5) // Click radio1
	vt.AssertSnapshot("group_first_selected", "First radio button selected")

	// VERIFY: Only first should be selected
	if !radio1.IsSelected() || radio2.IsSelected() || radio3.IsSelected() {
		t.Errorf("GROUP FIRST SELECT BROKEN: Expected only first radio to be selected, but got r1=%v, r2=%v, r3=%v",
			radio1.IsSelected(), radio2.IsSelected(), radio3.IsSelected())
	}

	// Select second radio button - first should deselect
	vt.Click(11, 7) // Click radio2
	vt.AssertSnapshot("group_second_selected", "Second radio button selected, first deselected")

	// VERIFY: Only second should be selected
	if radio1.IsSelected() || !radio2.IsSelected() || radio3.IsSelected() {
		t.Errorf("GROUP SECOND SELECT BROKEN: Expected only second radio to be selected, but got r1=%v, r2=%v, r3=%v",
			radio1.IsSelected(), radio2.IsSelected(), radio3.IsSelected())
	}

	// Select third radio button using space key
	vt.Click(11, 9) // Focus radio3
	vt.SendKey(' ')   // Select with space
	vt.AssertSnapshot("group_third_selected_with_space", "Third radio button selected with space key")

	// VERIFY: Only third should be selected
	if radio1.IsSelected() || radio2.IsSelected() || !radio3.IsSelected() {
		t.Errorf("GROUP THIRD SELECT BROKEN: Expected only third radio to be selected, but got r1=%v, r2=%v, r3=%v",
			radio1.IsSelected(), radio2.IsSelected(), radio3.IsSelected())
	}

	// Test programmatic selection
	radio1.SelectRadio()
	DrawView(app)
	
	vt.AssertSnapshot("group_programmatic_select", "First radio selected programmatically")

	// VERIFY: Only first should be selected after programmatic selection
	if !radio1.IsSelected() || radio2.IsSelected() || radio3.IsSelected() {
		t.Errorf("GROUP PROGRAMMATIC SELECT BROKEN: Expected only first radio to be selected, but got r1=%v, r2=%v, r3=%v",
			radio1.IsSelected(), radio2.IsSelected(), radio3.IsSelected())
	}
}

func TestTRadioButtonDifferentGroupsVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create radio buttons in different groups
	groupA := 200
	groupB := 201

	radioA1 := NewTRadioButton(TRect{A: TPoint{X: 5, Y: 5}, B: TPoint{X: 25, Y: 6}}, "Group A Option 1", groupA)
	radioA2 := NewTRadioButton(TRect{A: TPoint{X: 5, Y: 7}, B: TPoint{X: 25, Y: 8}}, "Group A Option 2", groupA)

	radioB1 := NewTRadioButton(TRect{A: TPoint{X: 35, Y: 5}, B: TPoint{X: 55, Y: 6}}, "Group B Option 1", groupB)
	radioB2 := NewTRadioButton(TRect{A: TPoint{X: 35, Y: 7}, B: TPoint{X: 55, Y: 8}}, "Group B Option 2", groupB)

	// Get desktop and insert radio buttons
	desktop := GetDeskTop(app)
	InsertView(desktop, radioA1)
	InsertView(desktop, radioA2)
	InsertView(desktop, radioB1)
	InsertView(desktop, radioB2)

	// Initial draw
	DrawView(app)
	

	// Test initial state
	vt.AssertSnapshot("different_groups_initial", "Radio buttons in different groups initially")

	// Select one from each group - both should be selected
	vt.Click(6, 5)  // Select radioA1
	vt.Click(36, 5) // Select radioB1
	vt.AssertSnapshot("different_groups_both_selected", "One selected from each group")

	// VERIFY: One from each group should be selected
	if !radioA1.IsSelected() || radioA2.IsSelected() || !radioB1.IsSelected() || radioB2.IsSelected() {
		t.Errorf("DIFFERENT GROUPS BROKEN: Expected one from each group selected, but got A1=%v, A2=%v, B1=%v, B2=%v",
			radioA1.IsSelected(), radioA2.IsSelected(), radioB1.IsSelected(), radioB2.IsSelected())
	}

	// Select different ones in each group
	vt.Click(6, 7)  // Select radioA2 (should deselect A1)
	vt.Click(36, 7) // Select radioB2 (should deselect B1)
	vt.AssertSnapshot("different_groups_others_selected", "Different options selected in each group")

	// VERIFY: New selections should be active
	if radioA1.IsSelected() || !radioA2.IsSelected() || radioB1.IsSelected() || !radioB2.IsSelected() {
		t.Errorf("DIFFERENT GROUPS SWITCH BROKEN: Expected new selections, but got A1=%v, A2=%v, B1=%v, B2=%v",
			radioA1.IsSelected(), radioA2.IsSelected(), radioB1.IsSelected(), radioB2.IsSelected())
	}
}

func TestTRadioButtonProgrammaticMethodsVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create radio buttons for testing programmatic methods
	groupId := 300
	radio1 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 30, Y: 6}}, "Test Radio 1", groupId)
	radio2 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 7}, B: TPoint{X: 30, Y: 8}}, "Test Radio 2", groupId)

	// Get desktop and insert radio buttons
	desktop := GetDeskTop(app)
	InsertView(desktop, radio1)
	InsertView(desktop, radio2)

	// Initial draw
	DrawView(app)
	

	// Test SetValue method
	radio1.SetValue(true)
	DrawView(app)
	
	vt.AssertSnapshot("set_value_true", "Radio button selected using SetValue(true)")

	// VERIFY: Should be selected
	if !radio1.IsSelected() || !radio1.GetValue() {
		t.Errorf("SET_VALUE BROKEN: Expected radio to be selected with SetValue(true), but IsSelected()=%v, GetValue()=%v",
			radio1.IsSelected(), radio1.GetValue())
	}

	// Test SetData method with boolean pointer
	var testValue bool = true
	radio2.SetData(&testValue)
	DrawView(app)
	
	vt.AssertSnapshot("set_data_true", "Second radio selected using SetData, first deselected")

	// VERIFY: Second should be selected, first deselected
	if radio1.IsSelected() || !radio2.IsSelected() {
		t.Errorf("SET_DATA BROKEN: Expected second radio selected, first deselected, but r1=%v, r2=%v",
			radio1.IsSelected(), radio2.IsSelected())
	}

	// Test GetData method
	var retrievedValue bool
	radio2.GetData(&retrievedValue)
	if !retrievedValue {
		t.Errorf("GET_DATA BROKEN: Expected GetData to retrieve true, but got %v", retrievedValue)
	}

	// Test SetValue(false) - should deselect
	radio2.SetValue(false)
	DrawView(app)
	
	vt.AssertSnapshot("set_value_false", "Radio button deselected using SetValue(false)")

	// VERIFY: Should be deselected
	if radio2.IsSelected() || radio2.GetValue() {
		t.Errorf("SET_VALUE_FALSE BROKEN: Expected radio to be deselected with SetValue(false), but IsSelected()=%v, GetValue()=%v",
			radio2.IsSelected(), radio2.GetValue())
	}

	// Test direct Value field manipulation (should work but not recommended)
	radio1.Value = true
	DrawView(radio1) // Need to redraw manually since we bypassed proper methods
	
	vt.AssertSnapshot("direct_value_field", "Radio button selected by direct Value field access")

	// VERIFY: Should show as selected visually, but this bypasses group coordination
	if !radio1.Value {
		t.Errorf("DIRECT_VALUE BROKEN: Expected Value field to be true, but got %v", radio1.Value)
	}
}

func TestTRadioButtonDisabledStateVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create radio button and disable it
	radioBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 35, Y: 6}}
	radio := NewTRadioButton(radioBounds, "Disabled Option", 400)
	radio.SetState(SfDisabled, true)

	// Get desktop and insert radio button
	desktop := GetDeskTop(app)
	InsertView(desktop, radio)

	// Initial draw
	DrawView(app)
	

	// Test disabled appearance
	vt.AssertSnapshot("disabled_initial", "Disabled radio button appearance")

	// Try to click disabled radio - should not respond
	vt.Click(11, 5)
	vt.AssertSnapshot("disabled_after_click", "Disabled radio button after click attempt")

	// VERIFY: Should remain unselected
	if radio.IsSelected() {
		t.Errorf("DISABLED CLICK BROKEN: Disabled radio button should not respond to clicks, but IsSelected()=%v", radio.IsSelected())
	}

	// Try space key on disabled radio - should not respond
	vt.SendKey(' ')
	vt.AssertSnapshot("disabled_after_space", "Disabled radio button after space key attempt")

	// VERIFY: Should remain unselected
	if radio.IsSelected() {
		t.Errorf("DISABLED SPACE BROKEN: Disabled radio button should not respond to space key, but IsSelected()=%v", radio.IsSelected())
	}

	// Programmatic methods should still work on disabled radio buttons
	radio.SelectRadio()
	DrawView(app)
	
	vt.AssertSnapshot("disabled_programmatic_select", "Disabled radio button selected programmatically")

	// VERIFY: Should be selected even when disabled
	if !radio.IsSelected() {
		t.Errorf("DISABLED PROGRAMMATIC BROKEN: Programmatic selection should work on disabled radio, but IsSelected()=%v", radio.IsSelected())
	}
}

func TestTRadioButtonsGroupContainerVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create TRadioButtons group container
	groupBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 40, Y: 10}}
	items := []string{"First Option", "Second Option", "Third Option", "Fourth Option"}
	radioGroup := NewTRadioButtons(groupBounds, items)

	// Get desktop and insert radio group
	desktop := GetDeskTop(app)
	InsertView(desktop, radioGroup)

	// Initial draw
	DrawView(app)
	

	// Test initial state - first item should be selected by default
	vt.AssertSnapshot("group_container_initial", "TRadioButtons container with first option selected by default")

	// VERIFY: First button should be selected by default
	if radioGroup.GetSelection() != 0 {
		t.Errorf("GROUP_CONTAINER INIT BROKEN: Expected first button (index 0) selected, but got %d", radioGroup.GetSelection())
	}
	if len(radioGroup.Buttons) != 4 {
		t.Errorf("GROUP_CONTAINER INIT BROKEN: Expected 4 buttons, but got %d", len(radioGroup.Buttons))
	}
	if !radioGroup.Buttons[0].IsSelected() {
		t.Errorf("GROUP_CONTAINER INIT BROKEN: Expected first button to be selected, but IsSelected()=%v", radioGroup.Buttons[0].IsSelected())
	}

	// Test programmatic selection methods - these should work reliably
	radioGroup.SetSelection(1)
	DrawView(app)
	
	vt.AssertSnapshot("group_container_set_selection", "Second option selected programmatically")

	// VERIFY: Second button should be selected
	if radioGroup.GetSelection() != 1 {
		t.Errorf("GROUP_CONTAINER SET_SELECTION BROKEN: Expected second button (index 1) selected, but got %d", radioGroup.GetSelection())
	}
	if !radioGroup.Buttons[1].IsSelected() || radioGroup.Buttons[0].IsSelected() {
		t.Errorf("GROUP_CONTAINER SET_SELECTION BROKEN: Expected only second button selected, but b0=%v, b1=%v",
			radioGroup.Buttons[0].IsSelected(), radioGroup.Buttons[1].IsSelected())
	}

	// Test SetData/GetData methods
	var selectionIndex int = 2
	radioGroup.SetData(&selectionIndex)
	DrawView(app)
	
	vt.AssertSnapshot("group_container_set_data", "Third option selected via SetData")

	// VERIFY: Third button should be selected
	if radioGroup.GetSelection() != 2 {
		t.Errorf("GROUP_CONTAINER SET_DATA BROKEN: Expected third button (index 2) selected, but got %d", radioGroup.GetSelection())
	}
	if !radioGroup.Buttons[2].IsSelected() {
		t.Errorf("GROUP_CONTAINER SET_DATA BROKEN: Expected third button to be selected, but IsSelected()=%v", radioGroup.Buttons[2].IsSelected())
	}

	var retrievedIndex int
	radioGroup.GetData(&retrievedIndex)
	if retrievedIndex != 2 {
		t.Errorf("GROUP_CONTAINER GET_DATA BROKEN: Expected GetData to return 2, but got %d", retrievedIndex)
	}

	// Test SelectButton method
	radioGroup.SelectButton(3)
	DrawView(app)
	
	vt.AssertSnapshot("group_container_select_button", "Fourth option selected via SelectButton")

	// VERIFY: Fourth button should be selected
	if radioGroup.GetSelection() != 3 {
		t.Errorf("GROUP_CONTAINER SELECT_BUTTON BROKEN: Expected fourth button (index 3) selected, but got %d", radioGroup.GetSelection())
	}
	if !radioGroup.Buttons[3].IsSelected() {
		t.Errorf("GROUP_CONTAINER SELECT_BUTTON BROKEN: Expected fourth button to be selected, but IsSelected()=%v", radioGroup.Buttons[3].IsSelected())
	}
}

func TestTRadioButtonKeyboardNavigationVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create TRadioButtons group for testing keyboard navigation
	groupBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 35, Y: 8}}
	items := []string{"First", "Second", "Third"}
	radioGroup := NewTRadioButtons(groupBounds, items)

	// Get desktop and insert radio group
	desktop := GetDeskTop(app)
	InsertView(desktop, radioGroup)

	// Initial draw
	DrawView(app)
	

	// Test initial state
	vt.AssertSnapshot("keyboard_nav_initial", "Initial state for keyboard navigation test")

	// Focus the radio group by clicking on it
	vt.Click(10, 5) // Click on the group area to focus it
	vt.AssertSnapshot("keyboard_nav_focused", "Radio group focused")

	// Note: Keyboard navigation testing may be limited by the current event handling system
	// This test primarily verifies the visual layout and that the controls are properly set up
	// Full keyboard navigation testing may require more sophisticated event simulation

	// Test that programmatic navigation works
	radioGroup.SelectButton(1)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard_nav_second_selected", "Second button selected programmatically")

	radioGroup.SelectButton(2)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard_nav_third_selected", "Third button selected programmatically")

	radioGroup.SelectButton(0)
	DrawView(app)
	
	vt.AssertSnapshot("keyboard_nav_first_selected", "Back to first button selected")
}

func TestTRadioButtonHotkeyVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create radio buttons with hotkey markers
	groupId := 500
	radio1 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 35, Y: 6}}, "~F~irst Option", groupId)
	radio2 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 7}, B: TPoint{X: 35, Y: 8}}, "~S~econd Option", groupId)
	radio3 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 9}, B: TPoint{X: 35, Y: 10}}, "~T~hird Option", groupId)

	// Get desktop and insert radio buttons
	desktop := GetDeskTop(app)
	InsertView(desktop, radio1)
	InsertView(desktop, radio2)
	InsertView(desktop, radio3)

	// Initial draw
	DrawView(app)
	

	// Test hotkey display - tildes should be processed to show underlined letters
	vt.AssertSnapshot("hotkey_display", "Radio buttons with hotkey markers showing underlined letters")

	// Note: Testing actual hotkey functionality would require simulating Alt+key combinations
	// which depends on the application's hotkey handling system. For now, we verify
	// the visual display of hotkeys.

	// The hotkey processing is done in the MoveCStr function during drawing,
	// so we mainly test that the text is displayed correctly with the hotkey highlighting.
}

func TestTRadioButtonFocusStatesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create init functions for modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(bounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for this test
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for this test
	}

	// Setup the application with init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Create multiple radio buttons to test focus states
	groupId := 600
	radio1 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 30, Y: 6}}, "Option 1", groupId)
	radio2 := NewTRadioButton(TRect{A: TPoint{X: 10, Y: 7}, B: TPoint{X: 30, Y: 8}}, "Option 2", groupId)

	// Get desktop and insert radio buttons
	desktop := GetDeskTop(app)
	InsertView(desktop, radio1)
	InsertView(desktop, radio2)

	// Initial draw
	DrawView(app)
	

	// Test unfocused state
	vt.AssertSnapshot("focus_none", "Radio buttons without focus")

	// Focus first radio button
	vt.Click(11, 5) // This should focus and select radio1
	vt.AssertSnapshot("focus_first", "First radio button focused and selected")

	// VERIFY: First radio should be focused and selected
	if !radio1.GetState(SfFocused) {
		t.Errorf("FOCUS BROKEN: Expected first radio to be focused, but GetState(SfFocused)=%v", radio1.GetState(SfFocused))
	}
	if !radio1.IsSelected() {
		t.Errorf("FOCUS BROKEN: Expected first radio to be selected, but IsSelected()=%v", radio1.IsSelected())
	}

	// Focus second radio button
	vt.Click(11, 7) // This should focus and select radio2
	vt.AssertSnapshot("focus_second", "Second radio button focused and selected, first unfocused")

	// VERIFY: Second radio should be focused and selected, first should be unfocused and unselected
	if !radio2.GetState(SfFocused) {
		t.Errorf("FOCUS SWITCH BROKEN: Expected second radio to be focused, but GetState(SfFocused)=%v", radio2.GetState(SfFocused))
	}
	if !radio2.IsSelected() {
		t.Errorf("FOCUS SWITCH BROKEN: Expected second radio to be selected, but IsSelected()=%v", radio2.IsSelected())
	}
	if radio1.GetState(SfFocused) {
		t.Errorf("FOCUS SWITCH BROKEN: Expected first radio to be unfocused, but GetState(SfFocused)=%v", radio1.GetState(SfFocused))
	}
	if radio1.IsSelected() {
		t.Errorf("FOCUS SWITCH BROKEN: Expected first radio to be unselected, but IsSelected()=%v", radio1.IsSelected())
	}
}