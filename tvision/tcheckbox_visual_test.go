package tvision

import (
	"testing"
)

func TestTCheckBoxVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)
	
	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)
	
	// Setup the application - starts real event loop in background
	vt.SetupApp(desktop)
	
	// Create checkbox
	checkboxBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 30, Y: 6}}
	checkbox := NewTCheckBox(checkboxBounds, "Enable ~F~eature")
	InsertView(desktop, checkbox)
	
	// Test initial unchecked state
	vt.AssertSnapshot("initial_unchecked", "Checkbox initially unchecked")
	
	// VERIFY: Should be unchecked initially
	if checkbox.IsChecked() {
		t.Errorf("CHECKBOX INIT BROKEN: Expected checkbox to be unchecked initially, but IsChecked()=%v", checkbox.IsChecked())
	}
	if checkbox.GetValue() != CbUnchecked {
		t.Errorf("CHECKBOX INIT BROKEN: Expected value to be CbUnchecked (%d), but got %d", CbUnchecked, checkbox.GetValue())
	}
	
	// Click on checkbox to check it
	vt.Click(12, 5) // Click on the checkbox area [ ]
	vt.AssertSnapshot("after_click_checked", "Checkbox checked after click")
	
	// VERIFY: Should be checked now
	if !checkbox.IsChecked() {
		t.Errorf("CHECKBOX CLICK BROKEN: Expected checkbox to be checked after click, but IsChecked()=%v", checkbox.IsChecked())
	}
	if checkbox.GetValue() != CbChecked {
		t.Errorf("CHECKBOX CLICK BROKEN: Expected value to be CbChecked (%d), but got %d", CbChecked, checkbox.GetValue())
	}
	
	// Click again to uncheck
	vt.Click(12, 5)
	vt.AssertSnapshot("after_second_click_unchecked", "Checkbox unchecked after second click")
	
	// VERIFY: Should be unchecked again
	if checkbox.IsChecked() {
		t.Errorf("CHECKBOX TOGGLE BROKEN: Expected checkbox to be unchecked after second click, but IsChecked()=%v", checkbox.IsChecked())
	}
	if checkbox.GetValue() != CbUnchecked {
		t.Errorf("CHECKBOX TOGGLE BROKEN: Expected value to be CbUnchecked (%d), but got %d", CbUnchecked, checkbox.GetValue())
	}
	
	// Test keyboard input - focus and use space key
	vt.Click(12, 5) // Focus the checkbox
	vt.SendKey(' ')  // Space key should toggle
	vt.AssertSnapshot("after_space_key", "Checkbox toggled with space key")
	
	// VERIFY: Space key should have toggled it to checked
	if !checkbox.IsChecked() {
		t.Errorf("CHECKBOX SPACE KEY BROKEN: Expected checkbox to be checked after space key, but IsChecked()=%v", checkbox.IsChecked())
	}
}

func TestTCheckBoxTriStateVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)
	
	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)
	
	// Setup the application - starts real event loop in background
	vt.SetupApp(desktop)
	
	// Create tri-state checkbox
	checkboxBounds := TRect{A: TPoint{X: 10, Y: 8}, B: TPoint{X: 35, Y: 9}}
	triCheckbox := NewTCheckBoxTriState(checkboxBounds, "Tri-state Option")
	InsertView(desktop, triCheckbox)
	
	// Test initial state
	vt.AssertSnapshot("tristate_initial", "Tri-state checkbox initial state")
	
	// VERIFY: Initial state should be unchecked
	if triCheckbox.GetValue() != CbUnchecked {
		t.Errorf("TRISTATE INIT BROKEN: Expected CbUnchecked (%d), got %d", CbUnchecked, triCheckbox.GetValue())
	}
	
	// First click: unchecked → checked
	vt.Click(12, 8)
	vt.AssertSnapshot("tristate_checked", "Tri-state checkbox checked")
	
	// VERIFY: Should be checked
	if triCheckbox.GetValue() != CbChecked {
		t.Errorf("TRISTATE FIRST CLICK BROKEN: Expected CbChecked (%d), got %d", CbChecked, triCheckbox.GetValue())
	}
	
	// Second click: checked → partial
	vt.Click(12, 8)
	vt.AssertSnapshot("tristate_partial", "Tri-state checkbox partial")
	
	// VERIFY: Should be partial
	if triCheckbox.GetValue() != CbPartial {
		t.Errorf("TRISTATE SECOND CLICK BROKEN: Expected CbPartial (%d), got %d", CbPartial, triCheckbox.GetValue())
	}
	if !triCheckbox.IsPartial() {
		t.Errorf("TRISTATE PARTIAL CHECK BROKEN: IsPartial() should return true")
	}
	
	// Third click: partial → unchecked (cycle complete)
	vt.Click(12, 8)
	vt.AssertSnapshot("tristate_back_to_unchecked", "Tri-state checkbox back to unchecked")
	
	// VERIFY: Should be unchecked again
	if triCheckbox.GetValue() != CbUnchecked {
		t.Errorf("TRISTATE THIRD CLICK BROKEN: Expected CbUnchecked (%d), got %d", CbUnchecked, triCheckbox.GetValue())
	}
}

func TestTCheckBoxProgrammaticVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)
	
	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)
	
	// Setup the application - starts real event loop in background
	vt.SetupApp(desktop)
	
	// Create checkbox
	checkboxBounds := TRect{A: TPoint{X: 10, Y: 10}, B: TPoint{X: 40, Y: 11}}
	checkbox := NewTCheckBox(checkboxBounds, "Programmatic Test")
	InsertView(desktop, checkbox)
	
	// Test programmatic methods
	vt.AssertSnapshot("programmatic_initial", "Before programmatic changes")
	
	// Programmatically check
	checkbox.Check()
	vt.AssertSnapshot("programmatic_checked", "After programmatic Check()")
	
	// VERIFY: Should be checked
	if !checkbox.IsChecked() {
		t.Errorf("PROGRAMMATIC CHECK BROKEN: Check() method didn't work")
	}
	
	// Programmatically uncheck
	checkbox.Uncheck()
	vt.AssertSnapshot("programmatic_unchecked", "After programmatic Uncheck()")
	
	// VERIFY: Should be unchecked
	if checkbox.IsChecked() {
		t.Errorf("PROGRAMMATIC UNCHECK BROKEN: Uncheck() method didn't work")
	}
	
	// Test SetValue
	checkbox.SetValue(CbChecked)
	vt.AssertSnapshot("programmatic_setvalue", "After SetValue(CbChecked)")
	
	// VERIFY: Should be checked
	if checkbox.GetValue() != CbChecked {
		t.Errorf("SETVALUE BROKEN: SetValue(CbChecked) didn't work, got %d", checkbox.GetValue())
	}
}

func TestTCheckBoxDisabledVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)
	
	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)
	
	// Setup the application - starts real event loop in background
	vt.SetupApp(desktop)
	
	// Create checkbox
	checkboxBounds := TRect{A: TPoint{X: 10, Y: 12}, B: TPoint{X: 35, Y: 13}}
	checkbox := NewTCheckBox(checkboxBounds, "Disabled Test")
	InsertView(desktop, checkbox)
	
	// Test normal state first
	vt.AssertSnapshot("disabled_normal", "Checkbox in normal state")
	
	// Disable the checkbox
	checkbox.SetState(SfDisabled, true)
	vt.AssertSnapshot("disabled_state", "Checkbox in disabled state")
	
	// Try to click on disabled checkbox (should not change state)
	originalValue := checkbox.GetValue()
	vt.Click(12, 12)
	vt.AssertSnapshot("disabled_after_click", "Disabled checkbox after click (should be unchanged)")
	
	// VERIFY: Disabled checkbox should not change state when clicked
	if checkbox.GetValue() != originalValue {
		t.Errorf("DISABLED CHECKBOX BROKEN: Click on disabled checkbox changed value from %d to %d", 
			originalValue, checkbox.GetValue())
	}
	
	// Re-enable and test that it works again
	checkbox.SetState(SfDisabled, false)
	vt.AssertSnapshot("disabled_re_enabled", "Checkbox re-enabled")
	
	// Now clicking should work
	vt.Click(12, 12)
	vt.AssertSnapshot("disabled_working_after_enable", "Checkbox working after re-enable")
	
	// VERIFY: Should have changed state now
	if checkbox.GetValue() == originalValue {
		t.Errorf("RE-ENABLED CHECKBOX BROKEN: Click after re-enabling didn't change state")
	}
}