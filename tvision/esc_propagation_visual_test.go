package tvision

import (
	"testing"
)

// User command constants for testing
const (
	CmUser      uint16 = 2000  // Base user command
)

// TestESCPropagationVisual tests ESC key propagation through capture stack
// This tests the critical behavior of ESC closing handlers in proper order
func TestESCPropagationVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1

		// Create simple menu for testing
		fileItems := NewTMenuItem("~S~ave", CmSave, 0, HcNoContext, "",
			NewTMenuItem("~L~oad", CmFileOpen, 0, HcNoContext, "", nil))

		fileMenuItem := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenuItem.SubMenu = NewTMenu(fileItems)

		return NewTMenuBar(bounds, NewTMenu(fileMenuItem))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~F1~ Help", KbF1, CmHelp,
						NewTStatusItem("~Esc~ Close", KbEsc, CmClose, nil))),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// This test will verify complete ESC propagation scenario:
	// 1. Main window
	// 2. Open modal dialog
	// 3. Open menu inside dialog
	// 4. First ESC closes menu
	// 5. Second ESC closes dialog
	// 6. Third ESC does nothing (no more handlers)

	// Create main window with some content
	mainWindow := NewTWindow(NewTRect(5, 2, 55, 18), "Main Window", WnNoNumber)
	staticText := NewTStaticText(NewTRect(2, 2, 48, 3), "Main window content")
	InsertView(mainWindow, staticText)

	desktop = GetDeskTop(app)
	InsertView(desktop, mainWindow)

	DrawView(app)
	

	vt.AssertSnapshot("esc_main_window", "Main window only")

	// Open modal dialog
	dialog := NewTDialog(desktop, NewTRect(15, 5, 45, 15), "Settings")

	okButton := NewTButton(NewTRect(5, 2, 15, 4), "~O~K", CmOK, BfDefault)
	cancelButton := NewTButton(NewTRect(15, 2, 25, 4), "~C~ancel", CmCancel, BfNormal)
	InsertView(dialog, okButton)
	InsertView(dialog, cancelButton)

	// Add menu bar to dialog
	dialogFileItems := NewTMenuItem("~S~ave", CmSave, 0, HcNoContext, "",
		NewTMenuItem("~L~oad", CmFileOpen, 0, HcNoContext, "", nil))

	dialogFileMenuItem := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
	dialogFileMenuItem.SubMenu = NewTMenu(dialogFileItems)

	dialogMenuBar := NewTMenuBar(NewTRect(0, 0, 30, 1), NewTMenu(dialogFileMenuItem))
	InsertView(dialog, dialogMenuBar)

	InsertView(desktop, dialog)

	DrawView(app)
	

	vt.AssertSnapshot("esc_dialog_open", "Modal dialog over main window")

	// Open menu in dialog with Alt+F
	vt.SendKeyWithModifiers('f', true, false)  // Alt+F

	vt.AssertSnapshot("esc_menu_in_dialog", "Menu open inside dialog")

	// First ESC - should close menu only
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_menu_closed", "Menu closed, dialog still open")

	// Second ESC - should close dialog
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_dialog_closed", "Dialog closed, back to main window")

	// Third ESC - should do nothing
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_no_effect", "ESC has no effect on main window")
}

// TestESCInNestedDialogsVisual tests ESC in nested modal dialogs
func TestESCInNestedDialogsVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1
		return NewTMenuBar(bounds, NewTMenu(NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~Esc~ Close", KbEsc, CmClose, nil)),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// This test will verify:
	// 1. Open first modal dialog
	// 2. Open second modal dialog from first
	// 3. First ESC closes second dialog
	// 4. Second ESC closes first dialog
	// 5. Back to main application

	desktop = GetDeskTop(app)

	// First dialog
	dialog1 := NewTDialog(desktop, NewTRect(10, 3, 50, 17), "First Dialog")
	openButton := NewTButton(NewTRect(5, 2, 20, 4), "~O~pen Second", CmUser, BfNormal)
	closeButton := NewTButton(NewTRect(5, 5, 15, 7), "~C~lose", CmCancel, BfNormal)
	InsertView(dialog1, openButton)
	InsertView(dialog1, closeButton)

	InsertView(desktop, dialog1)

	DrawView(app)
	

	vt.AssertSnapshot("esc_first_dialog", "First modal dialog")

	// Open second dialog
	dialog2 := NewTDialog(desktop, NewTRect(20, 7, 40, 13), "Second Dialog")
	okButton := NewTButton(NewTRect(2, 2, 12, 4), "~O~K", CmOK, BfDefault)
	InsertView(dialog2, okButton)

	InsertView(desktop, dialog2)

	DrawView(app)
	

	vt.AssertSnapshot("esc_nested_dialogs", "Second dialog over first")

	// First ESC closes second dialog
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_second_closed", "Second dialog closed")

	// Second ESC closes first dialog
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_all_closed", "All dialogs closed")
}

// TestESCDuringDragVisual tests ESC during drag operation
func TestESCDuringDragVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1
		return NewTMenuBar(bounds, NewTMenu(NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~Esc~ Cancel", KbEsc, CmCancel, nil)),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// This test will verify:
	// 1. Start drag operation
	// 2. ESC cancels drag
	// 3. Visual feedback shows drag cancelled
	// 4. Object returns to original position

	desktop = GetDeskTop(app)

	// Create draggable window
	window := NewTWindow(NewTRect(10, 5, 30, 15), "Draggable", WnNoNumber)
	InsertView(desktop, window)

	DrawView(app)
	

	vt.AssertSnapshot("esc_drag_initial", "Window in initial position")

	// Start drag on title bar
	vt.Click(15, 5)  // Click on title bar to start drag

	vt.AssertSnapshot("esc_drag_active", "Window being dragged")

	// ESC cancels drag
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_drag_cancelled", "Drag cancelled, window returned")
}

// TestESCInMenuSubmenuVisual tests ESC closing submenus level by level
func TestESCInMenuSubmenuVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1

		// Create menu with nested submenus
		subSubMenu := NewTMenu(
			NewTMenuItem("Option 1", CmUser+1, 0, HcNoContext, "",
				NewTMenuItem("Option 2", CmUser+2, 0, HcNoContext, "", nil)))

		// Create submenu item with sub-submenu
		moreItem := NewTMenuItem("More ►", 0, 0, HcNoContext, "", nil)
		moreItem.SubMenu = subSubMenu

		// Build submenu items chain
		subMenuItems := NewTMenuItem("Item 1", CmUser+10, 0, HcNoContext, "", moreItem)
		moreItem.Next = NewTMenuItem("Item 2", CmUser+11, 0, HcNoContext, "", nil)

		// Create submenu item with submenu
		recentItem := NewTMenuItem("~R~ecent ►", 0, 0, HcNoContext, "", nil)
		recentItem.SubMenu = NewTMenu(subMenuItems)

		// Build file menu items chain
		fileMenuItems := NewTMenuItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "", recentItem)
		recentItem.Next = NewTMenuItem("~E~xit", CmQuit, KbAltX, HcNoContext, "", nil)

		fileMenuItem := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		fileMenuItem.SubMenu = NewTMenu(fileMenuItems)

		return NewTMenuBar(bounds, NewTMenu(fileMenuItem))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~Esc~ Close", KbEsc, CmClose, nil)),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// This test will verify:
	// 1. Open menu
	// 2. Open submenu
	// 3. Open sub-submenu
	// 4. First ESC closes sub-submenu
	// 5. Second ESC closes submenu
	// 6. Third ESC closes main menu

	DrawView(app)
	

	// Open File menu
	vt.SendKeyWithModifiers('f', true, false)  // Alt+F

	vt.AssertSnapshot("esc_menu_open", "File menu open")

	// Navigate to Recent submenu
	vt.SendKey(KbDown)

	// Open submenu with Right arrow
	vt.SendKey(KbRight)

	vt.AssertSnapshot("esc_submenu_open", "Recent submenu open")

	// Navigate to More sub-submenu
	vt.SendKey(KbDown)

	// Open sub-submenu
	vt.SendKey(KbRight)

	vt.AssertSnapshot("esc_subsubmenu_open", "Sub-submenu open")

	// First ESC - close sub-submenu
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_subsubmenu_closed", "Sub-submenu closed")

	// Second ESC - close submenu
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_submenu_closed", "Submenu closed")

	// Third ESC - close main menu
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_all_menus_closed", "All menus closed")
}

// TestESCBlockedByModalVisual tests ESC blocked by modal dialog
func TestESCBlockedByModalVisual(t *testing.T) {
	vt := NewVisualTest(t, 60, 20)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 60, Y: 19}}
	desktop := NewTDeskTop(bounds)

	// Setup the application with custom init functions
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1
		return NewTMenuBar(bounds, NewTMenu(NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)))
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~Esc~ Close", KbEsc, CmClose, nil)),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)

	// This test will verify:
	// 1. Open non-modal window
	// 2. Open modal dialog
	// 3. ESC closes modal dialog
	// 4. ESC should NOT close non-modal window (it doesn't handle ESC)

	desktop = GetDeskTop(app)

	// Open non-modal window
	window := NewTWindow(NewTRect(5, 2, 35, 12), "Non-Modal Window", WnNoNumber)
	InsertView(desktop, window)

	DrawView(app)
	

	vt.AssertSnapshot("esc_nonmodal_window", "Non-modal window open")

	// Open modal dialog
	dialog := NewTDialog(desktop, NewTRect(20, 6, 50, 16), "Modal Dialog")
	okButton := NewTButton(NewTRect(5, 2, 15, 4), "~O~K", CmOK, BfDefault)
	InsertView(dialog, okButton)

	InsertView(desktop, dialog)

	DrawView(app)
	

	vt.AssertSnapshot("esc_modal_over_nonmodal", "Modal dialog over non-modal window")

	// ESC closes modal dialog
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_modal_closed", "Modal dialog closed, non-modal window remains")

	// ESC should NOT close non-modal window (it doesn't handle ESC)
	vt.SendKey(KbEsc)

	vt.AssertSnapshot("esc_nonmodal_unaffected", "ESC has no effect on non-modal window")
}