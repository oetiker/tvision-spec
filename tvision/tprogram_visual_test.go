package tvision

import (
	"testing"
)

// TestTProgramVisual tests TProgram rendering and behavior
func TestTProgramVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for NewTApplication
	initDeskTop := func(bounds TRect) *TDeskTop {
		// Desktop should use full screen area minus menu and status line
		desktopBounds := NewTRect(0, 1, 80, 24)
		return NewTDeskTop(desktopBounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1

		// Set up menu items
		menuItems := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "",
			NewTMenuItem("~N~ew", 100, KbCtrlN, HcNoContext, "",
				NewTMenuItem("~O~pen...", 101, KbCtrlO, HcNoContext, "",
					NewTMenuItem("~S~ave", 102, KbCtrlS, HcNoContext, "",
						NewTMenuItem("S~a~ve as...", 103, KbF12, HcNoContext, "",
							NewTMenuItem("~C~lose", 104, KbAltF3, HcNoContext, "",
								NewTMenuItem("E~x~it", CmQuit, KbAltX, HcNoContext, "", nil)))))))

		editItems := NewTMenuItem("~E~dit", 0, 0, HcNoContext, "",
			NewTMenuItem("~U~ndo", 200, KbAltBack, HcNoContext, "",
				NewTMenuItem("Cu~t~", 201, KbShiftDel, HcNoContext, "",
					NewTMenuItem("~C~opy", 202, KbCtrlIns, HcNoContext, "",
						NewTMenuItem("~P~aste", 203, KbShiftIns, HcNoContext, "", nil)))))

		menuItems.Next = editItems

		return NewTMenuBar(bounds, NewTMenu(menuItems))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1

		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~F10~ Menu", KbF10, CmMenu,
						NewTStatusItem("~Alt-F3~ Close", KbAltF3, CmClose, nil))),
				nil))
	}

	// Test 1: Basic TProgram with desktop, menubar and statusline
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Add a window to desktop
	window := NewTWindow(NewTRect(10, 3, 70, 20), "Main Window", 1)
	content := NewTStaticText(NewTRect(2, 2, 55, 10),
		"Welcome to TVision Go!\n\n"+
		"This is the main application window.\n"+
		"The idiomatic Go migration is complete:\n"+
		"- No more Self pointers\n"+
		"- Single event loop with capture stack\n"+
		"- Value embedding for core structures")
	InsertView(window, content)
	InsertView(desktop, window)

	// Redraw the app after adding window
	DrawView(app)
	

	vt.AssertSnapshot("tprogram/01_basic_app", "Complete TProgram with menu, desktop, window and status line")

	// Test 2: Multiple windows
	window2 := NewTWindow(NewTRect(20, 8, 60, 18), "Second Window", 2)
	content2 := NewTStaticText(NewTRect(2, 2, 35, 4),
		"This is the second window\n"+
		"It overlaps the first one")
	InsertView(window2, content2)
	InsertView(desktop, window2)

	DrawView(app)
	

	vt.AssertSnapshot("tprogram/02_multiple_windows", "TProgram with multiple overlapping windows")

	// Test 3: Dialog modal
	dialog := NewTDialog(desktop, NewTRect(25, 10, 55, 16), "Modal Dialog")
	dialogText := NewTStaticText(NewTRect(2, 2, 25, 3), "This is a modal dialog")
	okButton := NewTButton(NewTRect(10, 4, 20, 6), "~O~K", CmOK, BfDefault)
	InsertView(dialog, dialogText)
	InsertView(dialog, okButton)
	InsertView(desktop, dialog)

	// Simulate modal state
	dialog.SetState(SfModal, true)
	app.PushCapture(dialog)

	DrawView(app)
	

	vt.AssertSnapshot("tprogram/03_modal_dialog", "TProgram with modal dialog on capture stack")
}

// TestTProgramCaptureStackVisual tests capture stack behavior
func TestTProgramCaptureStackVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Setup init functions for NewTApplication
	initDeskTop := func(bounds TRect) *TDeskTop {
		// Desktop should use full screen area minus menu and status line
		desktopBounds := NewTRect(0, 1, 80, 24)
		return NewTDeskTop(desktopBounds)
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1
		return NewTMenuBar(bounds, nil)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds, nil)
	}

	// Create desktop and app with test terminal
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// Get desktop from app
	desktop := GetDeskTop(app)

	// Add base window
	window := NewTWindow(NewTRect(5, 2, 75, 22), "Base Window", 1)
	windowText := NewTStaticText(NewTRect(2, 2, 65, 4), "Base window - should be inactive when dialog is modal")
	InsertView(window, windowText)
	InsertView(desktop, window)

	DrawView(app)
	

	vt.AssertSnapshot("tprogram_capture/01_base_state", "Base state before capture")

	// Push first modal dialog
	dialog1 := NewTDialog(desktop, NewTRect(15, 5, 65, 15), "First Modal")
	dialog1Text := NewTStaticText(NewTRect(2, 2, 45, 3), "First modal dialog on capture stack")
	dialog1Button := NewTButton(NewTRect(20, 7, 30, 9), "~O~K", CmOK, BfDefault)
	InsertView(dialog1, dialog1Text)
	InsertView(dialog1, dialog1Button)
	InsertView(desktop, dialog1)
	dialog1.SetState(SfModal, true)
	app.PushCapture(dialog1)

	DrawView(app)
	

	vt.AssertSnapshot("tprogram_capture/02_first_modal", "First modal dialog captured")

	// Push nested modal dialog
	dialog2 := NewTDialog(desktop, NewTRect(25, 8, 55, 14), "Nested Modal")
	dialog2Text := NewTStaticText(NewTRect(2, 2, 25, 3), "Nested modal")
	dialog2Button := NewTButton(NewTRect(10, 4, 20, 6), "~O~K", CmOK, BfDefault)
	InsertView(dialog2, dialog2Text)
	InsertView(dialog2, dialog2Button)
	InsertView(desktop, dialog2)
	dialog2.SetState(SfModal, true)
	app.PushCapture(dialog2)

	DrawView(app)
	

	vt.AssertSnapshot("tprogram_capture/03_nested_modal", "Nested modal dialogs on capture stack")
}