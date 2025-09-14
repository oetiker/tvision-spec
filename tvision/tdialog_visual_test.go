package tvision

import (
	"testing"
)

// TestTDialogVisual comprehensively tests TDialog rendering and behavior
func TestTDialogVisual(t *testing.T) {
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

	// Test 1: Basic empty dialog
	dialog1 := NewTDialog(desktop, NewTRect(20, 5, 50, 12), "Basic Dialog")
	InsertView(desktop, dialog1)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/01_empty_dialog", "Empty dialog window with title 'Basic Dialog'")

	// Test 2: Dialog with OK and Cancel buttons
	desktop.Remove(dialog1)
	dialog2 := NewTDialog(desktop, NewTRect(15, 4, 55, 13), "Confirm Action")

	okBtn := NewTButton(NewTRect(8, 5, 18, 7), "~O~K", CmOK, BfDefault)
	cancelBtn := NewTButton(NewTRect(20, 5, 32, 7), "~C~ancel", CmCancel, BfNormal)

	InsertView(dialog2, okBtn)
	InsertView(dialog2, cancelBtn)
	InsertView(desktop, dialog2)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/02_ok_cancel_buttons", "Dialog with OK (default) and Cancel buttons")

	// Test 3: Dialog with message text
	desktop.Remove(dialog2)
	dialog3 := NewTDialog(desktop, NewTRect(10, 3, 60, 15), "Message Dialog")

	msg := NewTStaticText(NewTRect(2, 2, 48, 4), "This is an important message that\nrequires your attention.")
	yesBtn := NewTButton(NewTRect(10, 7, 20, 9), "~Y~es", CmYes, BfDefault)
	noBtn := NewTButton(NewTRect(22, 7, 32, 9), "~N~o", CmNo, BfNormal)
	helpBtn := NewTButton(NewTRect(34, 7, 44, 9), "~H~elp", CmHelp, BfNormal)

	InsertView(dialog3, msg)
	InsertView(dialog3, yesBtn)
	InsertView(dialog3, noBtn)
	InsertView(dialog3, helpBtn)
	InsertView(desktop, dialog3)
	DrawView(app)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/03_message_dialog", "Dialog with multi-line message and Yes/No/Help buttons")

	// Test 4: Dialog focus and keyboard navigation
	vt.SendKey(KbTab)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/04_after_tab", "Focus moved to No button after Tab key")

	vt.SendKey(KbTab)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/05_after_second_tab", "Focus moved to Help button after second Tab")

	// Test 5: ESC key handling (should trigger cancel)
	vt.SendKey(KbEsc)
	app.screen.Flush()
	vt.AssertSnapshot("tdialog/06_after_escape", "State after pressing ESC key (should close/cancel)")
}

// TestTDialogSizesVisual tests different dialog sizes and layouts
func TestTDialogSizesVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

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

	// Test 1: Small dialog
	smallDialog := NewTDialog(desktop, NewTRect(25, 8, 55, 16), "Small")
	smallBtn := NewTButton(NewTRect(10, 4, 20, 6), "OK", CmOK, BfDefault)
	InsertView(smallDialog, smallBtn)
	InsertView(desktop, smallDialog)
	DrawView(app)
	vt.AssertSnapshot("tdialog_sizes/01_small_dialog", "Small dialog window with single OK button")

	// Test 2: Large dialog with multiple elements
	desktop.Remove(smallDialog)
	largeDialog := NewTDialog(desktop, NewTRect(5, 2, 75, 22), "Large Dialog Window")

	title := NewTStaticText(NewTRect(2, 2, 68, 3), "Large Dialog with Multiple Controls")
	desc := NewTStaticText(NewTRect(2, 4, 68, 8), "This dialog demonstrates various sizes and layouts.\nIt contains multiple lines of text to show how\nlarge dialogs handle content wrapping and\nmultiple UI elements arranged in rows.")

	btn1 := NewTButton(NewTRect(5, 12, 18, 14), "Button 1", CmOK, BfDefault)
	btn2 := NewTButton(NewTRect(20, 12, 33, 14), "Button 2", CmCancel, BfNormal)
	btn3 := NewTButton(NewTRect(35, 12, 48, 14), "Button 3", CmHelp, BfNormal)
	btn4 := NewTButton(NewTRect(50, 12, 63, 14), "Button 4", CmClose, BfNormal)

	InsertView(largeDialog, title)
	InsertView(largeDialog, desc)
	InsertView(largeDialog, btn1)
	InsertView(largeDialog, btn2)
	InsertView(largeDialog, btn3)
	InsertView(largeDialog, btn4)
	InsertView(desktop, largeDialog)
	DrawView(app)
	vt.AssertSnapshot("tdialog_sizes/02_large_dialog", "Large dialog with title, description text, and four buttons")
}

// TestTDialogModalVisual tests modal dialog behavior
func TestTDialogModalVisual(t *testing.T) {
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

	// Create a background window
	bgWindow := NewTWindow(NewTRect(5, 2, 35, 10), "Background Window", 1)
	bgText := NewTStaticText(NewTRect(2, 2, 28, 4), "This window is in\nthe background.")
	InsertView(bgWindow, bgText)
	InsertView(desktop, bgWindow)

	// Create modal dialog on top
	modalDialog := NewTDialog(desktop, NewTRect(20, 6, 50, 13), "Modal Dialog")
	modalDialog.SetState(SfModal, true)

	modalText := NewTStaticText(NewTRect(2, 1, 28, 2), "Modal dialog on top")
	okBtn := NewTButton(NewTRect(8, 3, 18, 5), "OK", CmOK, BfDefault)

	InsertView(modalDialog, modalText)
	InsertView(modalDialog, okBtn)
	InsertView(desktop, modalDialog)
	DrawView(app)

	vt.AssertSnapshot("tdialog_modal/01_modal_over_window", "Modal dialog displayed over background window")

	// Test clicking on modal dialog
	vt.Click(13, 9) // Click on OK button
	vt.AssertSnapshot("tdialog_modal/02_ok_clicked", "State after clicking OK button in modal dialog")
}

// TestTDialogCommandsVisual tests dialog command handling
func TestTDialogCommandsVisual(t *testing.T) {
	vt := NewVisualTest(t, 50, 12)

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

	// Create dialog with various command buttons
	cmdDialog := NewTDialog(desktop, NewTRect(10, 3, 40, 9), "Commands")

	btn1 := NewTButton(NewTRect(2, 2, 12, 4), "OK", CmOK, BfDefault)
	btn2 := NewTButton(NewTRect(14, 2, 26, 4), "Cancel", CmCancel, BfNormal)

	InsertView(cmdDialog, btn1)
	InsertView(cmdDialog, btn2)
	InsertView(desktop, cmdDialog)

	// Ensure we draw before taking snapshot
	DrawView(app)
	app.screen.Flush()

	vt.AssertSnapshot("tdialog_commands/01_command_buttons", "Dialog with OK and Cancel command buttons")

	// Test Enter key (should trigger default button)
	vt.SendKey(KbEnter)
	vt.AssertSnapshot("tdialog_commands/02_enter_pressed", "State after pressing Enter key (default command)")

	// Reset and test with different dialog
	desktop.Remove(cmdDialog)
	yesNoDialog := NewTDialog(desktop, NewTRect(12, 4, 38, 8), "Yes/No")

	yesBtn := NewTButton(NewTRect(2, 1, 12, 3), "Yes", CmYes, BfDefault)
	noBtn := NewTButton(NewTRect(14, 1, 22, 3), "No", CmNo, BfNormal)

	InsertView(yesNoDialog, yesBtn)
	InsertView(yesNoDialog, noBtn)
	InsertView(desktop, yesNoDialog)

	// Ensure we draw before taking snapshot
	DrawView(app)
	app.screen.Flush()

	vt.AssertSnapshot("tdialog_commands/03_yes_no_dialog", "Dialog with Yes (default) and No buttons")
}

// TestTDialogPaletteVisual tests dialog color palette
func TestTDialogPaletteVisual(t *testing.T) {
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

	// Create dialog to test palette rendering
	paletteDialog := NewTDialog(desktop, NewTRect(10, 3, 50, 11), "Palette Test")

	text := NewTStaticText(NewTRect(2, 2, 38, 4), "Dialog with default palette\nshowing colors and borders")
	okBtn := NewTButton(NewTRect(15, 5, 25, 7), "OK", CmOK, BfDefault)

	InsertView(paletteDialog, text)
	InsertView(paletteDialog, okBtn)
	InsertView(desktop, paletteDialog)
	DrawView(app)

	vt.AssertSnapshot("tdialog_palette/01_default_colors", "Dialog showing default color palette and styling")
}