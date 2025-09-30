package tvision

import (
	"testing"
)

// TestMenuSystemVisual tests the complete menu system from demo/main.go
func TestMenuSystemVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)
	
	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
	desktop := NewTDeskTop(bounds)
	
	// Setup the application with custom init functions
	// We need to create our own init functions that build our custom UI
	initDeskTop := func(bounds TRect) *TDeskTop {
		return desktop
	}

	initMenuBar := func(bounds TRect) *TMenuBar {
		// Adjust bounds like C++ does
		bounds.B.Y = bounds.A.Y + 1

		// Build menu structure - Create submenu items first, then top-level items
		// Recent files submenu (nested submenu)
		recentItems := NewTMenuItem("project1.go", CmOpen, 0, HcNoContext, "",
			NewTMenuItem("project2.go", CmOpen, 0, HcNoContext, "",
				NewTMenuItem("document.txt", CmOpen, 0, HcNoContext, "",
					NewTMenuItem("", 0, 0, 0, "", // separator line
						NewTMenuItem("Clear Recent", CmClear, 0, HcNoContext, "", nil)))))

		// Create Recent Files menu item with submenu
		recentFilesItem := NewTMenuItem("~R~ecent Files", 0, 0, HcNoContext, "", nil)
		recentFilesItem.SubMenu = NewTMenu(recentItems)

		// File submenu items - need to set Next field manually for the Recent Files item
		fileItems := NewTMenuItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "",
			NewTMenuItem("~O~pen...", CmOpen, KbCtrlO, HcNoContext, "",
				NewTMenuItem("~S~ave", CmSave, KbCtrlS, HcNoContext, "",
					NewTMenuItem("Save ~A~s...", CmSaveAs, KbF2, HcNoContext, "",
						NewTMenuItem("", 0, 0, 0, "", // separator line
							nil)))))

		// Manually insert Recent Files item and Exit item into the chain
		recentFilesItem.Next = NewTMenuItem("", 0, 0, 0, "", // separator line
			NewTMenuItem("E~x~it", CmQuit, KbAltX, HcNoContext, "", nil))

		// Find the last separator and connect Recent Files
		lastSeparator := fileItems.Next.Next.Next.Next // Navigate to the separator after Save As
		lastSeparator.Next = recentFilesItem

		// Edit submenu items
		editItems := NewTMenuItem("~U~ndo", CmUndo, KbCtrlZ, HcNoContext, "",
			NewTMenuItem("~C~ut", CmCut, KbShiftDel, HcNoContext, "",
				NewTMenuItem("C~o~py", CmCopy, KbCtrlIns, HcNoContext, "",
					NewTMenuItem("~P~aste", CmPaste, KbShiftIns, HcNoContext, "",
						NewTMenuItem("C~l~ear", CmClear, KbCtrlDel, HcNoContext, "", nil)))))

		// Window submenu items
		windowItems := NewTMenuItem("~T~ile", CmTile, 0, HcNoContext, "",
			NewTMenuItem("C~a~scade", CmCascade, 0, HcNoContext, "",
				NewTMenuItem("Cl~o~se all", CmCloseAll, 0, HcNoContext, "",
					NewTMenuItem("", 0, 0, 0, "", // separator line
						NewTMenuItem("~S~ize/Move", CmResize, KbCtrlF5, HcNoContext, "",
							NewTMenuItem("~Z~oom", CmZoom, KbF5, HcNoContext, "",
								NewTMenuItem("~N~ext", CmNext, KbF6, HcNoContext, "",
									NewTMenuItem("~P~revious", CmPrev, KbShiftF6, HcNoContext, "",
										NewTMenuItem("~C~lose", CmClose, KbAltF3, HcNoContext, "", nil)))))))))

		// Help submenu items
		helpItems := NewTMenuItem("~A~bout...", CmHelp, 0, HcNoContext, "", nil)

		// Create top-level menu items (no submenu items in Next chain)
		fileMenu := NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)
		editMenu := NewTMenuItem("~E~dit", 0, 0, HcNoContext, "", nil)
		windowMenu := NewTMenuItem("~W~indow", 0, 0, HcNoContext, "", nil)
		helpMenu := NewTMenuItem("~H~elp", 0, 0, HcNoContext, "", nil)

		// Set SubMenu field for each top-level item
		fileMenu.SubMenu = NewTMenu(fileItems)
		editMenu.SubMenu = NewTMenu(editItems)
		windowMenu.SubMenu = NewTMenu(windowItems)
		helpMenu.SubMenu = NewTMenu(helpItems)

		// Link menus together
		fileMenu.Next = editMenu
		editMenu.Next = windowMenu
		windowMenu.Next = helpMenu

		// Create menu bar with all menus - NewTMenuBar needs a TMenu
		menu := NewTMenu(fileMenu)
		return NewTMenuBar(bounds, menu)
	}

	initStatusLine := func(bounds TRect) *TStatusLine {
		// Adjust bounds like C++ does
		bounds.A.Y = bounds.B.Y - 1
		return NewTStatusLine(bounds,
			NewTStatusDef(0, 0xFFFF,
				NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
					NewTStatusItem("~F1~ Help", KbF1, CmHelp,
						NewTStatusItem("~F3~ Open", KbF3, CmOpen,
							NewTStatusItem("~Alt-F3~ Close", KbAltF3, CmClose,
								NewTStatusItem("", KbF10, CmMenu, nil))))),
				nil))
	}

	// Setup the application with our custom init functions
	app := vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
	
	// These menu and status line will be created by init functions

	// Create a sample window to display
	sampleWindow := NewTWindow(
		NewTRect(10, 5, 70, 20),
		"Demo Window",
		0)

	LogDebug("TestMenuSystemVisual: sampleWindow created: %v", sampleWindow != nil)
	// Add some text to the window
	staticText := NewTStaticText(
		NewTRect(5, 2, 50, 10),
		"Welcome to TVision Go Demo!\n\n"+
			"This is a test window to verify\n"+
			"that rendering is working correctly.\n\n"+
			"Menu bar should be at the top.\n"+
			"Status line should be at the bottom.\n"+
			"Desktop background should be visible.")

	sampleWindow.Insert(staticText)

	// Get desktop from app and insert window
	desktop = GetDeskTop(app)
	LogDebug("TestMenuSystemVisual: Inserting window into desktop")
	desktop.Insert(sampleWindow)

	// Check if window was actually inserted
	childCount := 0
	desktop.ForEach(func(child TView) {
		childCount++
		LogDebug("TestMenuSystemVisual: Desktop child %d: %T", childCount, child)
	})
	LogDebug("TestMenuSystemVisual: Desktop has %d children after insert", childCount)

	// The background event loop handles drawing automatically
	// No need for manual DrawView call

	// Test 1: Initial state with menu bar and window
	vt.AssertSnapshot("menu_system/01_initial", "Initial state with menu bar, window, and status line")

	// Test 2: Press F10 to activate menu
	vt.SendKey(KbF10)
	vt.AssertSnapshot("menu_system/02_f10_activated", "Menu bar activated with F10, File menu highlighted")

	// Test 3: Press Down arrow to open File menu
	vt.SendKey(KbDown)
	vt.AssertSnapshot("menu_system/03_file_menu_open", "File menu dropdown is open")
	
	// Test 4: Navigate down in File menu
	vt.SendKey(KbDown)
	vt.AssertSnapshot("menu_system/04_file_open_selected", "Open item selected in File menu")
	
	// Test 5: Navigate to Recent Files submenu
	vt.SendKey(KbDown)  // Save
	vt.SendKey(KbDown)  // Save As
	vt.SendKey(KbDown)  // Separator (should skip)
	vt.SendKey(KbDown)  // Recent Files
	vt.AssertSnapshot("menu_system/05_recent_files_highlighted", "Recent Files item highlighted")
	
	// Test 6: Open Recent Files submenu with Right arrow
	vt.SendKey(KbRight)
	vt.AssertSnapshot("menu_system/06_recent_submenu_open", "Recent Files submenu is open")
	
	// Test 7: Navigate in submenu
	vt.SendKey(KbDown)
	vt.AssertSnapshot("menu_system/07_submenu_navigation", "project2.go selected in submenu")
	
	// Test 8: Close submenu with Left arrow
	vt.SendKey(KbLeft)
	vt.AssertSnapshot("menu_system/08_submenu_closed", "Back to File menu, Recent Files still highlighted")
	
	// Test 9: Navigate to next menu with Right arrow
	vt.SendKey(KbUp)    // Move up to better position
	vt.SendKey(KbUp)
	vt.SendKey(KbRight)  // Go to Edit menu
	vt.AssertSnapshot("menu_system/09_edit_menu_open", "Edit menu is now open")

	// Test 10: Navigate left back to File menu
	LogDebug("TEST: About to send KbLeft for Test 10")
	vt.SendKey(KbLeft)
	LogDebug("TEST: KbLeft sent, about to assert snapshot")
	vt.AssertSnapshot("menu_system/10_back_to_file", "Back to File menu")
	LogDebug("TEST: Test 10 completed")
	
	// Test 11: Press Escape to close menu
	LogDebug("TEST: About to send KbEsc for Test 11")
	vt.SendKey(KbEsc)
	LogDebug("TEST: KbEsc sent, about to assert snapshot")
	vt.AssertSnapshot("menu_system/11_menu_closed", "Menu closed, back to normal state")
	LogDebug("TEST: Test 11 completed")

	// Test 12: Test mouse click on menu
	LogDebug("TEST: About to click for Test 12")
	vt.Click(5, 0)  // Click on File menu
	LogDebug("TEST: Click done, about to assert snapshot")
	vt.AssertSnapshot("menu_system/12_mouse_click_file", "File menu opened with mouse click")
	LogDebug("TEST: Test 12 completed")
	
	// Test 13: Click on Edit menu while File is open
	vt.Click(15, 0)  // Click on Edit menu
	vt.AssertSnapshot("menu_system/13_mouse_switch_menu", "Switched to Edit menu with mouse")
	
	// Test 14: Click outside to close menu
	vt.Click(40, 10)  // Click in the window area
	vt.AssertSnapshot("menu_system/14_click_outside_closed", "Menu closed by clicking outside")
	
	// Test 15: Test Alt+F shortcut
	vt.SendKey(KbAltF)  // Alt+F
	vt.AssertSnapshot("menu_system/15_alt_f_file_menu", "File menu opened with Alt+F")

	// Close menu
	vt.SendKey(KbEsc)

	// Test 16: Test Alt+E shortcut
	vt.SendKey(KbAltE)  // Alt+E
	vt.AssertSnapshot("menu_system/16_alt_e_edit_menu", "Edit menu opened with Alt+E")
}