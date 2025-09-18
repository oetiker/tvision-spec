package main

import (
	"log"

	tvision "github.com/oetiker/tvision-go/tvision"
)

// initMenuBar creates and returns the menu bar
func initMenuBar(bounds tvision.TRect) *tvision.TMenuBar {
	// Build menu structure - Create submenu items first, then top-level items
	// Recent files submenu (nested submenu)
	recentItems := tvision.NewTMenuItem("project1.go", tvision.CmOpen, 0, tvision.HcNoContext, "",
		tvision.NewTMenuItem("project2.go", tvision.CmOpen, 0, tvision.HcNoContext, "",
			tvision.NewTMenuItem("document.txt", tvision.CmOpen, 0, tvision.HcNoContext, "",
				tvision.NewTMenuItem("", 0, 0, 0, "", // separator line
					tvision.NewTMenuItem("Clear Recent", tvision.CmClear, 0, tvision.HcNoContext, "", nil)))))

	// Create Recent Files menu item with submenu
	recentFilesItem := tvision.NewTMenuItem("~R~ecent Files", 0, 0, tvision.HcNoContext, "", nil)
	recentFilesItem.SubMenu = tvision.NewTMenu(recentItems)

	// File submenu items - need to set Next field manually for the Recent Files item
	fileItems := tvision.NewTMenuItem("~N~ew", tvision.CmNew, tvision.KbCtrlN, tvision.HcNoContext, "",
		tvision.NewTMenuItem("~O~pen...", tvision.CmOpen, tvision.KbCtrlO, tvision.HcNoContext, "",
			tvision.NewTMenuItem("~S~ave", tvision.CmSave, tvision.KbCtrlS, tvision.HcNoContext, "",
				tvision.NewTMenuItem("Save ~A~s...", tvision.CmSaveAs, tvision.KbF2, tvision.HcNoContext, "",
					tvision.NewTMenuItem("", 0, 0, 0, "", // separator line
						nil)))))

	// Manually insert Recent Files item and Exit item into the chain
	recentFilesItem.Next = tvision.NewTMenuItem("", 0, 0, 0, "", // separator line
		tvision.NewTMenuItem("E~x~it", tvision.CmQuit, tvision.KbAltX, tvision.HcNoContext, "", nil))

	// Find the last separator and connect Recent Files
	lastSeparator := fileItems.Next.Next.Next.Next // Navigate to the separator after Save As
	lastSeparator.Next = recentFilesItem

	// Edit submenu items
	editItems := tvision.NewTMenuItem("~U~ndo", tvision.CmUndo, tvision.KbCtrlZ, tvision.HcNoContext, "",
		tvision.NewTMenuItem("~C~ut", tvision.CmCut, tvision.KbShiftDel, tvision.HcNoContext, "",
			tvision.NewTMenuItem("C~o~py", tvision.CmCopy, tvision.KbCtrlIns, tvision.HcNoContext, "",
				tvision.NewTMenuItem("~P~aste", tvision.CmPaste, tvision.KbShiftIns, tvision.HcNoContext, "",
					tvision.NewTMenuItem("C~l~ear", tvision.CmClear, tvision.KbCtrlDel, tvision.HcNoContext, "", nil)))))

	// Window submenu items
	windowItems := tvision.NewTMenuItem("~T~ile", tvision.CmTile, 0, tvision.HcNoContext, "",
		tvision.NewTMenuItem("C~a~scade", tvision.CmCascade, 0, tvision.HcNoContext, "",
			tvision.NewTMenuItem("Cl~o~se all", tvision.CmCloseAll, 0, tvision.HcNoContext, "",
				tvision.NewTMenuItem("", 0, 0, 0, "", // separator line
					tvision.NewTMenuItem("~S~ize/Move", tvision.CmResize, tvision.KbCtrlF5, tvision.HcNoContext, "",
						tvision.NewTMenuItem("~Z~oom", tvision.CmZoom, tvision.KbF5, tvision.HcNoContext, "",
							tvision.NewTMenuItem("~N~ext", tvision.CmNext, tvision.KbF6, tvision.HcNoContext, "",
								tvision.NewTMenuItem("~P~revious", tvision.CmPrev, tvision.KbShiftF6, tvision.HcNoContext, "",
									tvision.NewTMenuItem("~C~lose", tvision.CmClose, tvision.KbAltF3, tvision.HcNoContext, "", nil)))))))))

	// Help submenu items
	helpItems := tvision.NewTMenuItem("~A~bout...", tvision.CmHelp, 0, tvision.HcNoContext, "", nil)

	// Create top-level menu items (no submenu items in Next chain)
	fileMenu := tvision.NewTMenuItem("~F~ile", 0, 0, tvision.HcNoContext, "", nil)
	editMenu := tvision.NewTMenuItem("~E~dit", 0, 0, tvision.HcNoContext, "", nil)
	windowMenu := tvision.NewTMenuItem("~W~indow", 0, 0, tvision.HcNoContext, "", nil)
	helpMenu := tvision.NewTMenuItem("~H~elp", 0, 0, tvision.HcNoContext, "", nil)

	// Set SubMenu field for each top-level item
	fileMenu.SubMenu = tvision.NewTMenu(fileItems)
	editMenu.SubMenu = tvision.NewTMenu(editItems)
	windowMenu.SubMenu = tvision.NewTMenu(windowItems)
	helpMenu.SubMenu = tvision.NewTMenu(helpItems)

	// Link menus together
	fileMenu.Next = editMenu
	editMenu.Next = windowMenu
	windowMenu.Next = helpMenu

	// Create menu bar with all menus
	menu := tvision.NewTMenu(fileMenu)
	// Adjust bounds like C++ does
	bounds.B.Y = bounds.A.Y + 1
	return tvision.NewTMenuBar(bounds, menu)
}

// initStatusLine creates and returns the status line
func initStatusLine(bounds tvision.TRect) *tvision.TStatusLine {
	// Adjust bounds like C++ does
	bounds.A.Y = bounds.B.Y - 1

	return tvision.NewTStatusLine(bounds,
		tvision.NewTStatusDef(0, 0xFFFF,
			tvision.NewTStatusItem("~Alt-X~ Exit", tvision.KbAltX, tvision.CmQuit,
				tvision.NewTStatusItem("~F1~ Help", tvision.KbF1, tvision.CmHelp,
					tvision.NewTStatusItem("~F3~ Open", tvision.KbF3, tvision.CmOpen,
						tvision.NewTStatusItem("~Alt-F3~ Close", tvision.KbAltF3, tvision.CmClose,
							tvision.NewTStatusItem("", tvision.KbF10, tvision.CmMenu, nil))))),
			nil))
}

func main() {
	// Create screen interface
	screen := tvision.NewTScreen()

	// Create application with custom initialization functions
	app := tvision.NewTApplication(
		screen,
		initStatusLine,
		initMenuBar,
		tvision.InitDeskTop, // Use default desktop initialization
	)
	if app == nil {
		log.Fatal("Failed to create TApplication")
	}

	// Create a sample window to display
	sampleWindow := tvision.NewTWindow(
		tvision.NewTRect(10, 5, 70, 20),
		"Demo Window",
		0)

	if sampleWindow != nil {
		// Add some text to the window
		staticText := tvision.NewTStaticText(
			tvision.NewTRect(5, 2, 50, 10),
			"Welcome to TVision Go Demo!\n\n"+
				"This is a test window to verify\n"+
				"that rendering is working correctly.\n\n"+
				"Menu bar should be at the top.\n"+
				"Status line should be at the bottom.\n"+
				"Desktop background should be visible.")

		if staticText != nil {
			tvision.InsertView(sampleWindow, staticText)
		}

		// Get desktop from application and insert window
		deskTop := tvision.GetDeskTop(app)
		if deskTop != nil {
			tvision.InsertView(deskTop, sampleWindow)
		}
	}

	// Run the application
	// Note: ESC key handling would need to be added by overriding HandleEvent
	// For now, use Alt-X to exit as shown in the status line
	app.Run()
}