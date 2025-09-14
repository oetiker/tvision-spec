package tvision

import (
	"testing"
)

// TestBasicButtonVisual tests basic button rendering and hotkey display
func TestBasicButtonVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)
	defer vt.Cleanup()

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 14}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Create minimal menu bar for this test
		bounds.B.Y = bounds.A.Y + 1
		fileItems := NewTMenuItem("~E~xit", CmQuit, KbAltX, HcNoContext, "", nil)
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenu.SubMenu = NewTMenu(fileItems)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup the application
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop = GetDeskTop(app)

	// Create a simple window with buttons
	window := NewTWindow(NewTRect(5, 2, 55, 12), "Button Test", WnNoNumber)
	InsertView(desktop, window)

	// Start with just window
	DrawView(app)
	vt.AssertSnapshot("basic_buttons/01_window", "Empty window before buttons added")

	// Test button with single-character hotkey
	button1 := NewTButton(NewTRect(2, 2, 15, 4), "~O~K", CmOK, BfDefault)
	InsertView(window, button1)
	DrawView(app)
	vt.AssertSnapshot("basic_buttons/02_ok_button", "Window with OK button showing hotkey O")

	// Test button with hotkey in middle
	button2 := NewTButton(NewTRect(17, 2, 32, 4), "~C~ancel", CmCancel, BfNormal)
	InsertView(window, button2)
	DrawView(app)
	vt.AssertSnapshot("basic_buttons/03_two_buttons", "Window with OK and Cancel buttons")

	// Test button without hotkey
	button3 := NewTButton(NewTRect(34, 2, 47, 4), "Help", CmHelp, BfNormal)
	InsertView(window, button3)
	DrawView(app)
	vt.AssertSnapshot("basic_buttons/04_three_buttons", "Window with OK, Cancel and Help buttons")

	t.Log("✓ Basic button visual test completed")
}

// TestStaticTextVisual tests static text rendering
func TestStaticTextVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)
	defer vt.Cleanup()

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 14}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		bounds.B.Y = bounds.A.Y + 1
		fileItems := NewTMenuItem("~E~xit", CmQuit, KbAltX, HcNoContext, "", nil)
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenu.SubMenu = NewTMenu(fileItems)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup the application
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop = GetDeskTop(app)

	window := NewTWindow(NewTRect(5, 2, 55, 12), "Text Display", WnNoNumber)
	InsertView(desktop, window)

	// TStaticText does NOT process hotkey markers - they appear literally
	// Only TLabel processes ~ markers for hotkeys
	text1 := NewTStaticText(NewTRect(2, 2, 48, 3), "This is static text")
	InsertView(window, text1)

	text2 := NewTStaticText(NewTRect(2, 4, 48, 5), "Tildes ~appear~ literally")
	InsertView(window, text2)

	text3 := NewTStaticText(NewTRect(2, 6, 48, 7), "Use TLabel for hotkeys")
	InsertView(window, text3)

	DrawView(app)
	vt.AssertSnapshot("static_text_display", "Window with static text showing tildes literally")
}

// TestSimpleDialogVisual tests a simple dialog with buttons
func TestSimpleDialogVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 15)
	defer vt.Cleanup()

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 14}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		bounds.B.Y = bounds.A.Y + 1
		fileItems := NewTMenuItem("~E~xit", CmQuit, KbAltX, HcNoContext, "", nil)
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenu.SubMenu = NewTMenu(fileItems)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup the application
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop = GetDeskTop(app)

	// Create a simple confirmation dialog - NewTDialog needs parent view as first parameter
	dialog := NewTDialog(desktop, NewTRect(15, 5, 45, 11), "Confirm")

	// Add message text at row 1 (client area row)
	msg := NewTStaticText(NewTRect(2, 1, 28, 2), "Are you sure?")
	InsertView(dialog, msg)

	// Add Yes button (default) at row 3 (last row of 4-row client area: 0,1,2,3)
	// Button is 2 rows tall, so it occupies rows 2-3
	yesBtn := NewTButton(NewTRect(4, 2, 14, 4), "~Y~es", CmYes, BfDefault)
	InsertView(dialog, yesBtn)

	// Add No button at same row
	noBtn := NewTButton(NewTRect(16, 2, 26, 4), "~N~o", CmNo, BfNormal)
	InsertView(dialog, noBtn)

	InsertView(desktop, dialog)

	DrawView(app)
	vt.AssertSnapshot("simple_dialog", "Dialog with message and Yes/No buttons")

	// Tab to No button
	vt.SendKey(KbTab)
	vt.AssertSnapshot("dialog_no_focused", "Dialog with No button focused after Tab")
}

// TestWindowFrameVisual tests window frame rendering
func TestWindowFrameVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 20)
	defer vt.Cleanup()

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup init functions for the application
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		bounds.B.Y = bounds.A.Y + 1
		fileItems := NewTMenuItem("~E~xit", CmQuit, KbAltX, HcNoContext, "", nil)
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenu.SubMenu = NewTMenu(fileItems)
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit, nil),
				nil))
	}

	// Setup the application
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	desktop = GetDeskTop(app)

	// Create windows with different frame styles
	window1 := NewTWindow(NewTRect(5, 2, 35, 10), "Normal Window", WnNoNumber)
	InsertView(desktop, window1)

	// Create a second window to test overlapping
	window2 := NewTWindow(NewTRect(25, 6, 55, 14), "Active Window", WnNoNumber)
	InsertView(desktop, window2)

	DrawView(app)
	vt.AssertSnapshot("window_frames", "Two overlapping windows with window2 active")

	// Click on first window to change focus
	vt.Click(15, 5)
	vt.AssertSnapshot("window1_active", "First window active after click")

	// Click on second window
	vt.Click(40, 10)
	vt.AssertSnapshot("window2_active_again", "Second window active again after click")
}