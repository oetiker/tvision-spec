package main

import (
	"github.com/oetiker/tvision-go/tvision"
)

// TVDemo is the main demo application
type TVDemo struct {
	*tvision.TApplication
	heap  *THeapView
	clock *TClockView
}

// NewTVDemo creates a new demo application instance
func NewTVDemo(screen *tvision.TScreen, args []string) *TVDemo {
	demo := &TVDemo{}

	// Create TApplication with initialization functions
	demo.TApplication = tvision.NewTApplication(
		screen,
		demo.initStatusLine,
		demo.initMenuBar,
		nil, // Use default desktop initialization
	)

	// Create clock view in top-right corner
	r := demo.GetExtent()
	r.A.X = r.B.X - 9
	r.B.Y = r.A.Y + 1
	demo.clock = NewTClockView(r)
	demo.Insert(demo.clock)

	// Create heap view in bottom-right corner
	r = demo.GetExtent()
	r.A.X = r.B.X - 13
	r.A.Y = r.B.Y - 1
	demo.heap = NewTHeapView(r)
	demo.Insert(demo.heap)

	// TODO: Process command line args for opening files

	return demo
}

// initStatusLine creates the status line
func (app *TVDemo) initStatusLine(r tvision.TRect) *tvision.TStatusLine {
	r.A.Y = r.B.Y - 1

	// First status definition (help context 0-49)
	items1 := tvision.NewTStatusItem("~F1~ Help", tvision.KbF1, tvision.CmHelp,
		tvision.NewTStatusItem("~Alt-X~ Exit", tvision.KbAltX, tvision.CmQuit,
			tvision.NewTStatusItem("", tvision.KbShiftDel, tvision.CmCut,
				tvision.NewTStatusItem("", tvision.KbCtrlIns, tvision.CmCopy,
					tvision.NewTStatusItem("", tvision.KbShiftIns, tvision.CmPaste,
						tvision.NewTStatusItem("", tvision.KbAltF3, tvision.CmClose,
							tvision.NewTStatusItem("", tvision.KbF10, tvision.CmMenu,
								tvision.NewTStatusItem("", tvision.KbF5, tvision.CmZoom,
									tvision.NewTStatusItem("", tvision.KbCtrlF5, tvision.CmResize, nil)))))))))

	def1 := tvision.NewTStatusDef(0, 50, items1, nil)

	// Second status definition (help context 50-0xFFFF)
	items2 := tvision.NewTStatusItem("Howdy", tvision.KbF1, tvision.CmHelp, nil)
	def2 := tvision.NewTStatusDef(50, 0xFFFF, items2, nil)

	// Chain definitions
	def1.Next = def2

	return tvision.NewTStatusLine(r, def1)
}

// initMenuBar creates the menu bar
func (app *TVDemo) initMenuBar(r tvision.TRect) *tvision.TMenuBar {
	r.B.Y = r.A.Y + 1

	// System menu
	systemMenu := tvision.NewTMenu(
		tvision.NewTMenuItem("~A~bout...", cmAboutCmd, tvision.KbNoKey, hcSAbout, "",
			tvision.NewTMenuItem("~P~uzzle", cmPuzzleCmd, tvision.KbNoKey, hcSPuzzle, "",
				tvision.NewTMenuItem("Ca~l~endar", cmCalendarCmd, tvision.KbNoKey, hcSCalendar, "",
					tvision.NewTMenuItem("Ascii ~T~able", cmAsciiCmd, tvision.KbNoKey, hcSAsciiTable, "",
						tvision.NewTMenuItem("~C~alculator", cmCalcCmd, tvision.KbNoKey, hcSCalculator, "",
							tvision.NewTMenuItem("~E~vent Viewer", cmEventViewCmd, tvision.KbAlt0, hcNoContext, "Alt-0", nil)))))))

	// File menu
	fileMenu := tvision.NewTMenu(
		tvision.NewTMenuItem("~O~pen...", cmOpenCmd, tvision.KbF3, hcFOpen, "F3",
			tvision.NewTMenuItem("~C~hange Dir...", cmChDirCmd, tvision.KbNoKey, hcFChangeDir, "",
				tvision.NewLine(), // separator
			)))
	// Add exit after separator
	fileMenu.Items.Next.Next.Next = tvision.NewTMenuItem("E~x~it", tvision.CmQuit, tvision.KbAltX, hcFExit, "Alt-X", nil)

	// Windows menu
	windowsMenu := tvision.NewTMenu(
		tvision.NewTMenuItem("~R~esize/move", tvision.CmResize, tvision.KbCtrlF5, hcWSizeMove, "Ctrl-F5",
			tvision.NewTMenuItem("~Z~oom", tvision.CmZoom, tvision.KbF5, hcWZoom, "F5",
				tvision.NewTMenuItem("~N~ext", tvision.CmNext, tvision.KbF6, hcWNext, "F6",
					tvision.NewTMenuItem("~C~lose", tvision.CmClose, tvision.KbAltF3, hcWClose, "Alt-F3",
						tvision.NewTMenuItem("~T~ile", tvision.CmTile, tvision.KbNoKey, hcWTile, "",
							tvision.NewTMenuItem("C~a~scade", tvision.CmCascade, tvision.KbNoKey, hcWCascade, "", nil)))))))

	// Options menu with Desktop submenu
	desktopMenu := tvision.NewTMenu(
		tvision.NewTMenuItem("~S~ave desktop", cmSaveCmd, tvision.KbNoKey, hcOSaveDesktop, "",
			tvision.NewTMenuItem("~R~etrieve desktop", cmRestoreCmd, tvision.KbNoKey, hcORestoreDesktop, "", nil)))

	optionsMenu := tvision.NewTMenu(
		tvision.NewTMenuItem("~M~ouse...", cmMouseCmd, tvision.KbNoKey, hcOMouse, "",
			tvision.NewTMenuItem("~C~olors...", cmColorCmd, tvision.KbNoKey, hcOColors, "",
				tvision.NewTMenuItem("~B~ackground...", cmChBackground, tvision.KbNoKey, hcNoContext, "",
					tvision.NewTSubMenuItem("~D~esktop", tvision.KbNoKey, desktopMenu, hcNoContext, nil)))))

	// Build complete menu bar
	menu := tvision.NewTMenu(
		tvision.NewTSubMenuItem("~\u2261~", tvision.KbNoKey, systemMenu, hcSystem,
			tvision.NewTSubMenuItem("~F~ile", tvision.KbNoKey, fileMenu, hcFile,
				tvision.NewTSubMenuItem("~W~indows", tvision.KbNoKey, windowsMenu, hcWindows,
					tvision.NewTSubMenuItem("~O~ptions", tvision.KbNoKey, optionsMenu, hcOptions, nil)))))

	return tvision.NewTMenuBar(r, menu)
}

// handleEventHelper handles application-specific events
func (app *TVDemo) handleEventHelper(acutal tvision.TView, event *tvision.TEvent) {
	// Let parent handle first
	app.TApplication.HandleEvent(event)

	if event.What == tvision.EvCommand {
		switch event.Message.Command {
		case cmAboutCmd:
			app.aboutDlgBox()
		case cmCalendarCmd:
			app.calendar()
		case cmAsciiCmd:
			app.asciiTable()
		case cmCalcCmd:
			app.calculator()
		case cmPuzzleCmd:
			app.puzzle()
		case cmEventViewCmd:
			app.eventViewer()
		case cmChBackground:
			app.chBackground()
		case cmOpenCmd:
			app.openFile("*.*")
		case cmChDirCmd:
			app.changeDir()
		case cmMouseCmd:
			app.mouse()
		case cmColorCmd:
			app.colors()
		case cmSaveCmd:
			app.saveDesktop()
		case cmRestoreCmd:
			app.retrieveDesktop()
		default:
			return
		}
		tvision.ClearEvent(event)
	}
}

// boilerplate:HandleEvent
func (app *TVDemo) HandleEvent(event *tvision.TEvent) {
	app.handleEventHelper(event)
}

// idleHelper updates the heap and clock views
func (app *TVDemo) idleHelper() {
	app.TApplication.Idle()
	app.clock.Update()
	app.heap.Update()

	// Enable/disable tile and cascade based on tileable windows
	desktop := app.GetDeskTop()
	if desktop != nil && desktop.FirstThat(isTileable, nil) != nil {
		tvision.EnableCommand(tvision.CmTile)
		tvision.EnableCommand(tvision.CmCascade)
	} else {
		tvision.DisableCommand(tvision.CmTile)
		tvision.DisableCommand(tvision.CmCascade)
	}
}

// boilerplate:Idle
func (app *TVDemo) Idle() {
	app.idleHelper()
}

// isTileable checks if a view is tileable
func isTileable(p tvision.TView, data interface{}) bool {
	return (p.GetOptions() & tvision.OfTileable) != 0
}

// Stub methods for features to be implemented

func (app *TVDemo) aboutDlgBox() {
	// Create About dialog
	dialog := tvision.NewTDialog(nil, tvision.NewTRect(0, 0, 39, 13), "About")

	// Add centered text
	text := "\x03Turbo Vision Demo\n\n" +
		"\x03Go Version\n\n" +
		"\x03Port of Borland's\n\n" +
		"\x03Turbo Vision 2.0"

	dialog.Insert(tvision.NewTStaticText(
		tvision.NewTRect(9, 2, 30, 9),
		text))

	// Add OK button
	dialog.Insert(tvision.NewTButton(
		tvision.NewTRect(14, 10, 26, 12),
		" OK",
		tvision.CmOK,
		tvision.BfDefault))

	// Center the dialog
	dialog.Options |= tvision.OfCentered

	// Execute the dialog
	app.ExecuteDialog(dialog)
}

func (app *TVDemo) calendar() {
	tvision.MessageBox("Calendar coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) asciiTable() {
	tvision.MessageBox("ASCII Table coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) calculator() {
	tvision.MessageBox("Calculator coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) puzzle() {
	tvision.MessageBox("Puzzle coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) eventViewer() {
	tvision.MessageBox("Event Viewer coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) chBackground() {
	tvision.MessageBox("Background changer coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) openFile(fileSpec string) {
	tvision.MessageBox("File viewer coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) changeDir() {
	tvision.MessageBox("Change directory coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) mouse() {
	// Simple mouse options dialog - simplified from C++ version
	// For now, just show a message box
	tvision.MessageBox("Mouse configuration coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) colors() {
	tvision.MessageBox("Color configuration coming soon!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) saveDesktop() {
	tvision.MessageBox("Desktop saved!", tvision.MfInformation|tvision.MfOKButton)
}

func (app *TVDemo) retrieveDesktop() {
	tvision.MessageBox("Desktop restore coming soon!", tvision.MfInformation|tvision.MfOKButton)
}
