package tvision

import (
	"testing"
)

// TestTButtonVisual comprehensively tests TButton rendering and behavior
func TestTButtonVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for button tests
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for button tests
	}

	// Setup the application with modern pattern
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a window to hold our button tests
	window := NewTWindow(NewTRect(5, 2, 55, 12), "TButton Test", WnNoNumber)
	InsertView(desktop, window)

	// Test 1: Single button with default flag
	button1 := NewTButton(NewTRect(5, 2, 20, 4), "OK", CmOK, BfDefault)
	InsertView(window, button1)
	DrawView(app)
	vt.AssertSnapshot("tbutton/01_single_default", "Single OK button with default flag (double border)")

	// Test 2: Add normal button
	button2 := NewTButton(NewTRect(22, 2, 37, 4), "Cancel", CmCancel, BfNormal)
	InsertView(window, button2)
	DrawView(app)
	vt.AssertSnapshot("tbutton/02_two_buttons", "OK button (default) and Cancel button (normal)")

	// Test 3: Button with hotkey
	window.Remove(button1)
	window.Remove(button2)
	buttonHotkey := NewTButton(NewTRect(5, 2, 20, 4), "~S~ave", CmSave, BfDefault)
	InsertView(window, buttonHotkey)
	DrawView(app)
	vt.AssertSnapshot("tbutton/03_with_hotkey", "Save button with 'S' as hotkey marker")

	// Test 4: Multiple buttons with hotkeys
	buttonOpen := NewTButton(NewTRect(22, 2, 35, 4), "~O~pen", CmOpen, BfNormal)
	buttonClose := NewTButton(NewTRect(36, 2, 49, 4), "~C~lose", CmClose, BfNormal)
	InsertView(window, buttonOpen)
	InsertView(window, buttonClose)
	DrawView(app)
	vt.AssertSnapshot("tbutton/04_multiple_hotkeys", "Three buttons with different hotkeys")

	// Test 5: Tab navigation between buttons
	vt.SendKey(KbTab)
	vt.AssertSnapshot("tbutton/05_after_tab", "Focus moved to Open button after Tab key")

	vt.SendKey(KbTab)
	vt.AssertSnapshot("tbutton/06_second_tab", "Focus moved to Close button after second Tab")
}

// TestTButtonInDialogVisual tests TButton behavior within dialogs
func TestTButtonInDialogVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for dialog tests
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for dialog tests
	}

	// Setup the application with modern pattern
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a typical dialog with buttons
	dialog := NewTDialog(desktop, NewTRect(15, 4, 45, 11), "Confirm Action")

	// Add message
	msg := NewTStaticText(NewTRect(2, 1, 28, 2), "Are you sure?")
	InsertView(dialog, msg)

	// Add Yes/No buttons
	yesBtn := NewTButton(NewTRect(5, 3, 15, 5), "~Y~es", CmYes, BfDefault)
	noBtn := NewTButton(NewTRect(17, 3, 27, 5), "~N~o", CmNo, BfNormal)

	InsertView(dialog, yesBtn)
	InsertView(dialog, noBtn)
	InsertView(desktop, dialog)
	DrawView(app)

	vt.AssertSnapshot("tbutton_dialog/01_initial", "Dialog with Yes (default) and No buttons")

	// Test tab navigation in dialog
	vt.SendKey(KbTab)
	vt.AssertSnapshot("tbutton_dialog/02_no_focused", "No button focused after Tab")

	// Test clicking Yes button
	vt.Click(10, 8) // Click on Yes button
	vt.AssertSnapshot("tbutton_dialog/03_yes_clicked", "State after Yes button clicked")
}

// TestTButtonLayoutVisual tests button layout and spacing
func TestTButtonLayoutVisual(t *testing.T) {
	vt := NewVisualTest(t, 70, 20)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 70, 19))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for layout tests
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for layout tests
	}

	// Setup the application with modern pattern
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create window with various button layouts
	window := NewTWindow(NewTRect(5, 2, 65, 17), "Button Layouts", WnNoNumber)
	InsertView(desktop, window)

	// Row 1: Small buttons
	btn1 := NewTButton(NewTRect(2, 1, 10, 3), "OK", CmOK, BfNormal)
	btn2 := NewTButton(NewTRect(12, 1, 22, 3), "Cancel", CmCancel, BfNormal)
	btn3 := NewTButton(NewTRect(24, 1, 32, 3), "Help", CmHelp, BfNormal)

	// Row 2: Medium buttons
	btn4 := NewTButton(NewTRect(2, 4, 18, 6), "Save File", CmSave, BfDefault)
	btn5 := NewTButton(NewTRect(20, 4, 36, 6), "Open File", CmOpen, BfNormal)

	// Row 3: Large button
	btn6 := NewTButton(NewTRect(2, 7, 30, 9), "Perform Long Action", CmOK, BfNormal)

	// Row 4: Buttons with hotkeys
	btn7 := NewTButton(NewTRect(2, 10, 15, 12), "~F~ind", CmOK, BfNormal)
	btn8 := NewTButton(NewTRect(17, 10, 30, 12), "~R~eplace", CmOK, BfNormal)
	btn9 := NewTButton(NewTRect(32, 10, 45, 12), "~G~o To", CmOK, BfNormal)

	InsertView(window, btn1)
	InsertView(window, btn2)
	InsertView(window, btn3)
	InsertView(window, btn4)
	InsertView(window, btn5)
	InsertView(window, btn6)
	InsertView(window, btn7)
	InsertView(window, btn8)
	InsertView(window, btn9)

	DrawView(app)
	vt.AssertSnapshot("tbutton_layout/01_various_sizes", "Buttons of various sizes and layouts")
}

// TestTButtonClickVisual tests button click interactions
func TestTButtonClickVisual(t *testing.T) {
	vt := NewVisualTest(t, 50, 12)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 50, 11))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for click tests
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for click tests
	}

	// Setup the application with modern pattern
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	// Create a simple window with clickable buttons
	window := NewTWindow(NewTRect(10, 3, 40, 9), "Click Test", WnNoNumber)

	okBtn := NewTButton(NewTRect(3, 2, 13, 4), "OK", CmOK, BfDefault)
	cancelBtn := NewTButton(NewTRect(15, 2, 27, 4), "Cancel", CmCancel, BfNormal)

	InsertView(window, okBtn)
	InsertView(window, cancelBtn)
	InsertView(desktop, window)

	DrawView(app)
	vt.AssertSnapshot("tbutton_click/01_before_click", "Two buttons before any clicks")

	// Click OK button
	vt.Click(18, 6) // Center of OK button
	vt.AssertSnapshot("tbutton_click/02_ok_clicked", "After clicking OK button")

	// Click Cancel button
	vt.Click(31, 6) // Center of Cancel button
	vt.AssertSnapshot("tbutton_click/03_cancel_clicked", "After clicking Cancel button")
}

// TestTButtonBroadcastVisual tests broadcast buttons
func TestTButtonBroadcastVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)

	// Create init functions for the modern pattern
	initDeskTop := func(bounds TRect) *TDeskTop {
		return NewTDeskTop(NewTRect(0, 0, 60, 14))
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		return nil // No menu bar needed for broadcast tests
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		return nil // No status line needed for broadcast tests
	}

	// Setup the application with modern pattern
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop := GetDeskTop(app)

	window := NewTWindow(NewTRect(10, 3, 50, 11), "Broadcast Test", WnNoNumber)

	// Create broadcast button (BfBroadcast flag)
	broadcastBtn := NewTButton(NewTRect(5, 2, 20, 4), "Broadcast", CmOK, BfBroadcast)
	normalBtn := NewTButton(NewTRect(22, 2, 35, 4), "Normal", CmCancel, BfNormal)

	InsertView(window, broadcastBtn)
	InsertView(window, normalBtn)
	InsertView(desktop, window)

	DrawView(app)
	vt.AssertSnapshot("tbutton_broadcast/01_broadcast_button", "Broadcast and normal buttons")
}