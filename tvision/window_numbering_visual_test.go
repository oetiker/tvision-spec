package tvision

import (
	"testing"
)

func TestWindowNumberingVisual(t *testing.T) {
	vt := NewVisualTest(t, 80, 25)

	// Create desktop with proper bounds
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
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

	// Create three numbered windows
	window1 := NewTWindow(NewTRect(5, 2, 35, 10), "Window 1", 1)
	InsertView(desktop, window1)

	window2 := NewTWindow(NewTRect(15, 5, 45, 13), "Window 2", 2)
	InsertView(desktop, window2)

	window3 := NewTWindow(NewTRect(25, 8, 55, 16), "Window 3", 3)
	InsertView(desktop, window3)

	// Also create a window with WnNoNumber to ensure it doesn't get selected
	windowNoNum := NewTWindow(NewTRect(35, 11, 65, 19), "No Number", WnNoNumber)
	InsertView(desktop, windowNoNum)

	// Select window3 initially to make it active
	window3.Select(SelectEnable)

	DrawView(app)
	vt.AssertSnapshot("window_numbering/01_initial", "Three numbered windows + one unnumbered window, window 3 active")

	// Test Alt+1 - should select window 1
	vt.SendKey(KbAlt1)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/02_alt1_pressed", "After Alt+1: Window 1 should be active and on top")

	// Test Alt+2 - should select window 2
	vt.SendKey(KbAlt2)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/03_alt2_pressed", "After Alt+2: Window 2 should be active and on top")

	// Test Alt+3 - should select window 3
	vt.SendKey(KbAlt3)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/04_alt3_pressed", "After Alt+3: Window 3 should be active and on top")

	// Test Alt+0 - should select window with number 0 (the unnumbered window should NOT be selected)
	vt.SendKey(KbAlt0)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/05_alt0_pressed", "After Alt+0: Should have no effect (no window with number 0)")

	// Test Alt+4 - should have no effect (no window with number 4)
	vt.SendKey(KbAlt4)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/06_alt4_pressed", "After Alt+4: Should have no effect (no window with number 4)")

	// Verify that we can still cycle through windows with Alt+1, Alt+2, Alt+3
	vt.SendKey(KbAlt1)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/07_back_to_alt1", "After Alt+1 again: Window 1 should be active")

	vt.SendKey(KbAlt2)
	DrawView(app)
	vt.AssertSnapshot("window_numbering/08_back_to_alt2", "After Alt+2 again: Window 2 should be active")

	app.EndModal(CmQuit)
}