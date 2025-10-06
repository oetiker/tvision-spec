// Package tvision provides terminal user interface components
package tvision

import "github.com/gdamore/tcell/v2"

// This file consolidates all constants from the C++ Turbo Vision library
// organized by category to match the original header files structure

// Command codes (from views.h)
const (
	// Standard command codes
	CmValid  uint16 = 0
	CmQuit   uint16 = 1
	CmError  uint16 = 2
	CmMenu   uint16 = 3
	CmClose  uint16 = 4
	CmZoom   uint16 = 5
	CmResize uint16 = 6
	CmNext   uint16 = 7
	CmPrev   uint16 = 8
	CmHelp   uint16 = 9

	// TDialog standard commands
	CmOK      uint16 = 10
	CmCancel  uint16 = 11
	CmYes     uint16 = 12
	CmNo      uint16 = 13
	CmDefault uint16 = 14

	// Edit commands
	CmCut   uint16 = 20
	CmCopy  uint16 = 21
	CmPaste uint16 = 22
	CmUndo  uint16 = 23
	CmClear uint16 = 24
	CmTile    uint16 = 25
	CmCascade uint16 = 26
	CmRedo  uint16 = 27

	// Standard application commands
	CmNew      uint16 = 30
	CmOpen     uint16 = 31
	CmSave     uint16 = 32
	CmSaveAs   uint16 = 33
	CmSaveAll  uint16 = 34
	CmChDir    uint16 = 35
	CmDosShell uint16 = 36
	CmCloseAll uint16 = 37

	// Standard messages
	CmReceivedFocus     uint16 = 50
	CmReleasedFocus     uint16 = 51
	
	// Test-specific commands (not from C++, for testing framework only)
	CmTestExit          uint16 = 9999  // Special command to exit test event loops
	CmCommandSetChanged uint16 = 52
	CmScrollBarChanged  uint16 = 53
	CmScrollBarClicked  uint16 = 54
	CmSelectWindowNum   uint16 = 55
	CmListItemSelected  uint16 = 56
	CmScreenChanged     uint16 = 57
	CmTimerExpired      uint16 = 58

	// Dialog history command
	CmRecordHistory uint16 = 60

	// File dialog commands (from stddlg.h)
	CmFileOpen          uint16 = 1001
	CmFileReplace       uint16 = 1002
	CmFileClear         uint16 = 1003
	CmFileInit          uint16 = 1004
	CmChangeDir         uint16 = 1005
	CmRevert            uint16 = 1006
	
	// File dialog messages (from stddlg.h)
	CmFileFocused       uint16 = 102
	CmFileDoubleClicked uint16 = 103
	
	// Additional UI commands
	CmDelete              uint16 = 23
	CmEdit                uint16 = 24
	CmGrabDefault         uint16 = 201
	CmReleaseDefault      uint16 = 202
	CmCheckBoxChanged     uint16 = 208
	CmRadioButtonSelected uint16 = 209
)

// TView State masks (from views.h)
const (
	SfVisible    uint16 = 0x001
	SfCursorVis  uint16 = 0x002
	SfCursorIns  uint16 = 0x004
	SfShadow     uint16 = 0x008
	SfActive     uint16 = 0x010
	SfSelected   uint16 = 0x020
	SfFocused    uint16 = 0x040
	SfDragging   uint16 = 0x080
	SfDisabled   uint16 = 0x100
	SfModal      uint16 = 0x200
	SfDefault    uint16 = 0x400
	SfExposed    uint16 = 0x800
	SfMaximized  uint16 = 0x1000
)

// TView Option masks (from views.h)
const (
	OfSelectable  uint16 = 0x001
	OfTopSelect   uint16 = 0x002
	OfFirstClick  uint16 = 0x004
	OfFramed      uint16 = 0x008
	OfPreProcess  uint16 = 0x010
	OfPostProcess uint16 = 0x020
	OfBuffered    uint16 = 0x040
	OfTileable    uint16 = 0x080
	OfCenterX     uint16 = 0x100
	OfCenterY     uint16 = 0x200
	OfCentered    uint16 = 0x300
	OfValidate    uint16 = 0x400
)

// TView GrowMode masks (from views.h)
const (
	GfGrowLoX uint16 = 0x01
	GfGrowLoY uint16 = 0x02
	GfGrowHiX uint16 = 0x04
	GfGrowHiY uint16 = 0x08
	GfGrowAll uint16 = 0x0f
	GfGrowRel uint16 = 0x10
	GfFixed   uint16 = 0x20
)

// TView DragMode masks (from views.h)
const (
	DmDragMove     uint8 = 0x01
	DmDragGrow     uint8 = 0x02
	DmDragGrowLeft uint8 = 0x04
	DmLimitLoX     uint8 = 0x10
	DmLimitLoY     uint8 = 0x20
	DmLimitHiX     uint8 = 0x40
	DmLimitHiY     uint8 = 0x80
	DmLimitAll     uint8 = DmLimitLoX | DmLimitLoY | DmLimitHiX | DmLimitHiY
)

// TView Help context codes (from views.h)
const (
	HcNoContext uint16 = 0
	HcDragging  uint16 = 1
)

// TScrollBar part codes (from views.h)
const (
	SbLeftArrow  int = 0
	SbRightArrow int = 1
	SbPageLeft   int = 2
	SbPageRight  int = 3
	SbUpArrow    int = 4
	SbDownArrow  int = 5
	SbPageUp     int = 6
	SbPageDown   int = 7
	SbIndicator  int = 8
)

// TScrollBar options for TWindow.StandardScrollBar (from views.h)
const (
	SbHorizontal      uint16 = 0x000
	SbVertical        uint16 = 0x001
	SbHandleKeyboard  uint16 = 0x002
)

// TWindow Flags masks (from views.h)
const (
	WfMove  uint8 = 0x01
	WfGrow  uint8 = 0x02
	WfClose uint8 = 0x04
	WfZoom  uint8 = 0x08
)

// NOTE: TView inhibit flags from C++ views.h were defined but never used in the original
// C++ implementation. They have been removed from this Go port since they provided no
// functionality. Our Go implementation uses ProgramInitFuncs instead for component control.

// TWindow number constants (from views.h)
const (
	WnNoNumber int = 0  // Changed to int to match NewTWindow signature
)

// TWindow palette entries (from views.h)
const (
	WpBlueWindow int = 0
	WpCyanWindow int = 1
	WpGrayWindow int = 2
)

// Event masks (from views.h and internal/events.h)
const (
	EvNothing   uint16 = 0x0000
	EvMouse     uint16 = 0x0001
	EvKeyboard  uint16 = 0x0010  // Same as evKeyDown in C++ (they're aliases)
	EvCommand   uint16 = 0x0100
	EvBroadcast uint16 = 0x0200
	
	// Specific event types
	EvMouseDown  uint16 = 0x0001
	EvMouseUp    uint16 = 0x0002
	EvMouseMove  uint16 = 0x0004
	EvMouseAuto  uint16 = 0x0008
	EvMouseWheel uint16 = 0x0020
	EvKeyDown    uint16 = 0x0010
	EvMessage    uint16 = 0xFF00
	
	// Composite event masks
	PositionalEvents uint16 = EvMouseDown | EvMouseUp | EvMouseMove | EvMouseAuto | EvMouseWheel
	FocusedEvents    uint16 = EvKeyboard | EvCommand
)

// Mouse button masks (from views.h)
const (
	MbLeftButton   uint8 = 0x01
	MbRightButton  uint8 = 0x02
	MbMiddleButton uint8 = 0x04
)

// Mouse wheel directions
const (
	MwUp    uint8 = 0x01
	MwDown  uint8 = 0x02
	MwLeft  uint8 = 0x04
	MwRight uint8 = 0x08
)

// Mouse event flags
const (
	MeMouseMoved  uint16 = 0x01
	MeDoubleClick uint16 = 0x02
	MeTripleClick uint16 = 0x04
)

// Button flags (from dialogs.h)
const (
	BfNormal    uint16 = 0x00
	BfDefault   uint16 = 0x01
	BfLeftJust  uint16 = 0x02
	BfBroadcast uint16 = 0x04
	BfGrabFocus uint16 = 0x08
)

// Message box constants (from msgbox.h)
const (
	MfWarning      uint16 = 0x0000
	MfError        uint16 = 0x0001
	MfInformation  uint16 = 0x0002
	MfConfirmation uint16 = 0x0003

	MfYesButton    uint16 = 0x0100
	MfNoButton     uint16 = 0x0200
	MfOKButton     uint16 = 0x0400
	MfCancelButton uint16 = 0x0800

	MfYesNoCancel  uint16 = MfYesButton | MfNoButton | MfCancelButton
	MfOKCancel     uint16 = MfOKButton | MfCancelButton
)

// File dialog options (from stddlg.h lines 378-388)
const (
	FdOkButton      uint16 = 0x0001
	FdOpenButton    uint16 = 0x0002
	FdReplaceButton uint16 = 0x0004
	FdClearButton   uint16 = 0x0008
	FdHelpButton    uint16 = 0x0010
	FdNoLoadDir     uint16 = 0x0100
)

// File attribute constants (from dos.h lines 40-46)
const (
	FaNormal uint8 = 0x00 // Normal file, no attributes
	FaRdonly uint8 = 0x01 // Read only attribute
	FaHidden uint8 = 0x02 // Hidden file
	FaSystem uint8 = 0x04 // System file
	FaLabel  uint8 = 0x08 // Volume label
	FaDirec  uint8 = 0x10 // Directory
	FaArch   uint8 = 0x20 // Archive
)

// Keyboard constants
// Encoding: bits 31-24 reserved, bits 23-16 modifiers, bits 15-0 base key
const (
	// Modifier bits (in upper 16 bits)
	KbModShift uint32 = 0x00010000
	KbModCtrl  uint32 = 0x00020000
	KbModAlt   uint32 = 0x00040000
	KbModMeta  uint32 = 0x00080000

	// Control keys (these are actual tcell control character codes)
	KbCtrlA uint32 = uint32(tcell.KeyCtrlA)
	KbCtrlB uint32 = uint32(tcell.KeyCtrlB)
	KbCtrlC uint32 = uint32(tcell.KeyCtrlC)
	KbCtrlD uint32 = uint32(tcell.KeyCtrlD)
	KbCtrlE uint32 = uint32(tcell.KeyCtrlE)
	KbCtrlF uint32 = uint32(tcell.KeyCtrlF)
	KbCtrlG uint32 = uint32(tcell.KeyCtrlG)
	KbCtrlH uint32 = uint32(tcell.KeyCtrlH)
	KbCtrlI uint32 = uint32(tcell.KeyCtrlI)
	KbCtrlJ uint32 = uint32(tcell.KeyCtrlJ)
	KbCtrlK uint32 = uint32(tcell.KeyCtrlK)
	KbCtrlL uint32 = uint32(tcell.KeyCtrlL)
	KbCtrlM uint32 = uint32(tcell.KeyCtrlM)
	KbCtrlN uint32 = uint32(tcell.KeyCtrlN)
	KbCtrlO uint32 = uint32(tcell.KeyCtrlO)
	KbCtrlP uint32 = uint32(tcell.KeyCtrlP)
	KbCtrlQ uint32 = uint32(tcell.KeyCtrlQ)
	KbCtrlR uint32 = uint32(tcell.KeyCtrlR)
	KbCtrlS uint32 = uint32(tcell.KeyCtrlS)
	KbCtrlT uint32 = uint32(tcell.KeyCtrlT)
	KbCtrlU uint32 = uint32(tcell.KeyCtrlU)
	KbCtrlV uint32 = uint32(tcell.KeyCtrlV)
	KbCtrlW uint32 = uint32(tcell.KeyCtrlW)
	KbCtrlX uint32 = uint32(tcell.KeyCtrlX)
	KbCtrlY uint32 = uint32(tcell.KeyCtrlY)
	KbCtrlZ uint32 = uint32(tcell.KeyCtrlZ)

	// Basic keys
	KbEsc       uint32 = uint32(tcell.KeyEsc)
	KbEnter     uint32 = uint32(tcell.KeyEnter)
	KbTab       uint32 = uint32(tcell.KeyTab)
	KbBack      uint32 = uint32(tcell.KeyBackspace)
	
	// Modified basic keys
	KbShiftTab  uint32 = uint32(tcell.KeyBacktab)
	KbCtrlBack  uint32 = uint32(tcell.KeyBackspace) | KbModCtrl
	KbAltBack   uint32 = uint32(tcell.KeyBackspace) | KbModAlt
	KbCtrlEnter uint32 = uint32(tcell.KeyEnter) | KbModCtrl
	KbAltEnter  uint32 = uint32(tcell.KeyEnter) | KbModAlt
	KbAltSpace  uint32 = uint32(' ') | KbModAlt
	KbCtrlTab   uint32 = uint32(tcell.KeyTab) | KbModCtrl
	KbAltTab    uint32 = uint32(tcell.KeyTab) | KbModAlt
	KbAltEsc    uint32 = uint32(tcell.KeyEsc) | KbModAlt
	
	// Alt + letter keys (using lowercase ASCII with Alt modifier)
	KbAltA uint32 = uint32('a') | KbModAlt
	KbAltB uint32 = uint32('b') | KbModAlt
	KbAltC uint32 = uint32('c') | KbModAlt
	KbAltD uint32 = uint32('d') | KbModAlt
	KbAltE uint32 = uint32('e') | KbModAlt
	KbAltF uint32 = uint32('f') | KbModAlt
	KbAltG uint32 = uint32('g') | KbModAlt
	KbAltH uint32 = uint32('h') | KbModAlt
	KbAltI uint32 = uint32('i') | KbModAlt
	KbAltJ uint32 = uint32('j') | KbModAlt
	KbAltK uint32 = uint32('k') | KbModAlt
	KbAltL uint32 = uint32('l') | KbModAlt
	KbAltM uint32 = uint32('m') | KbModAlt
	KbAltN uint32 = uint32('n') | KbModAlt
	KbAltO uint32 = uint32('o') | KbModAlt
	KbAltP uint32 = uint32('p') | KbModAlt
	KbAltQ uint32 = uint32('q') | KbModAlt
	KbAltR uint32 = uint32('r') | KbModAlt
	KbAltS uint32 = uint32('s') | KbModAlt
	KbAltT uint32 = uint32('t') | KbModAlt
	KbAltU uint32 = uint32('u') | KbModAlt
	KbAltV uint32 = uint32('v') | KbModAlt
	KbAltW uint32 = uint32('w') | KbModAlt
	KbAltX uint32 = uint32('x') | KbModAlt
	KbAltY uint32 = uint32('y') | KbModAlt
	KbAltZ uint32 = uint32('z') | KbModAlt
	
	// Function keys
	KbF1  uint32 = uint32(tcell.KeyF1)
	KbF2  uint32 = uint32(tcell.KeyF2)
	KbF3  uint32 = uint32(tcell.KeyF3)
	KbF4  uint32 = uint32(tcell.KeyF4)
	KbF5  uint32 = uint32(tcell.KeyF5)
	KbF6  uint32 = uint32(tcell.KeyF6)
	KbF7  uint32 = uint32(tcell.KeyF7)
	KbF8  uint32 = uint32(tcell.KeyF8)
	KbF9  uint32 = uint32(tcell.KeyF9)
	KbF10 uint32 = uint32(tcell.KeyF10)
	KbF11 uint32 = uint32(tcell.KeyF11)
	KbF12 uint32 = uint32(tcell.KeyF12)
	
	// Shift + Function keys
	KbShiftF1  uint32 = uint32(tcell.KeyF1) | KbModShift
	KbShiftF2  uint32 = uint32(tcell.KeyF2) | KbModShift
	KbShiftF3  uint32 = uint32(tcell.KeyF3) | KbModShift
	KbShiftF4  uint32 = uint32(tcell.KeyF4) | KbModShift
	KbShiftF5  uint32 = uint32(tcell.KeyF5) | KbModShift
	KbShiftF6  uint32 = uint32(tcell.KeyF6) | KbModShift
	KbShiftF7  uint32 = uint32(tcell.KeyF7) | KbModShift
	KbShiftF8  uint32 = uint32(tcell.KeyF8) | KbModShift
	KbShiftF9  uint32 = uint32(tcell.KeyF9) | KbModShift
	KbShiftF10 uint32 = uint32(tcell.KeyF10) | KbModShift
	KbShiftF11 uint32 = uint32(tcell.KeyF11) | KbModShift
	KbShiftF12 uint32 = uint32(tcell.KeyF12) | KbModShift
	
	// Ctrl + Function keys
	KbCtrlF1  uint32 = uint32(tcell.KeyF1) | KbModCtrl
	KbCtrlF2  uint32 = uint32(tcell.KeyF2) | KbModCtrl
	KbCtrlF3  uint32 = uint32(tcell.KeyF3) | KbModCtrl
	KbCtrlF4  uint32 = uint32(tcell.KeyF4) | KbModCtrl
	KbCtrlF5  uint32 = uint32(tcell.KeyF5) | KbModCtrl
	KbCtrlF6  uint32 = uint32(tcell.KeyF6) | KbModCtrl
	KbCtrlF7  uint32 = uint32(tcell.KeyF7) | KbModCtrl
	KbCtrlF8  uint32 = uint32(tcell.KeyF8) | KbModCtrl
	KbCtrlF9  uint32 = uint32(tcell.KeyF9) | KbModCtrl
	KbCtrlF10 uint32 = uint32(tcell.KeyF10) | KbModCtrl
	KbCtrlF11 uint32 = uint32(tcell.KeyF11) | KbModCtrl
	KbCtrlF12 uint32 = uint32(tcell.KeyF12) | KbModCtrl
	
	// Alt + Function keys
	KbAltF1  uint32 = uint32(tcell.KeyF1) | KbModAlt
	KbAltF2  uint32 = uint32(tcell.KeyF2) | KbModAlt
	KbAltF3  uint32 = uint32(tcell.KeyF3) | KbModAlt
	KbAltF4  uint32 = uint32(tcell.KeyF4) | KbModAlt
	KbAltF5  uint32 = uint32(tcell.KeyF5) | KbModAlt
	KbAltF6  uint32 = uint32(tcell.KeyF6) | KbModAlt
	KbAltF7  uint32 = uint32(tcell.KeyF7) | KbModAlt
	KbAltF8  uint32 = uint32(tcell.KeyF8) | KbModAlt
	KbAltF9  uint32 = uint32(tcell.KeyF9) | KbModAlt
	KbAltF10 uint32 = uint32(tcell.KeyF10) | KbModAlt
	KbAltF11 uint32 = uint32(tcell.KeyF11) | KbModAlt
	KbAltF12 uint32 = uint32(tcell.KeyF12) | KbModAlt
	
	// Navigation keys
	KbHome  uint32 = uint32(tcell.KeyHome)
	KbUp    uint32 = uint32(tcell.KeyUp)
	KbPgUp  uint32 = uint32(tcell.KeyPgUp)
	KbLeft  uint32 = uint32(tcell.KeyLeft)
	KbRight uint32 = uint32(tcell.KeyRight)
	KbEnd   uint32 = uint32(tcell.KeyEnd)
	KbDown  uint32 = uint32(tcell.KeyDown)
	KbPgDn  uint32 = uint32(tcell.KeyPgDn)
	KbIns   uint32 = uint32(tcell.KeyInsert)
	KbDel   uint32 = uint32(tcell.KeyDelete)
	
	// Shift + Navigation keys
	KbShiftLeft  uint32 = uint32(tcell.KeyLeft) | KbModShift
	KbShiftRight uint32 = uint32(tcell.KeyRight) | KbModShift
	KbShiftUp    uint32 = uint32(tcell.KeyUp) | KbModShift
	KbShiftDown  uint32 = uint32(tcell.KeyDown) | KbModShift
	KbShiftIns   uint32 = uint32(tcell.KeyInsert) | KbModShift
	KbShiftDel   uint32 = uint32(tcell.KeyDelete) | KbModShift
	
	// Gray keys
	KbGrayMinus uint32 = uint32('-')
	KbGrayPlus  uint32 = uint32('+')
	
	// Ctrl + Navigation keys
	KbCtrlLeft  uint32 = uint32(tcell.KeyLeft) | KbModCtrl
	KbCtrlRight uint32 = uint32(tcell.KeyRight) | KbModCtrl
	KbCtrlUp    uint32 = uint32(tcell.KeyUp) | KbModCtrl
	KbCtrlDown  uint32 = uint32(tcell.KeyDown) | KbModCtrl
	KbCtrlHome  uint32 = uint32(tcell.KeyHome) | KbModCtrl
	KbCtrlEnd   uint32 = uint32(tcell.KeyEnd) | KbModCtrl
	KbCtrlPgUp  uint32 = uint32(tcell.KeyPgUp) | KbModCtrl
	KbCtrlPgDn  uint32 = uint32(tcell.KeyPgDn) | KbModCtrl
	KbCtrlIns   uint32 = uint32(tcell.KeyInsert) | KbModCtrl
	KbCtrlDel   uint32 = uint32(tcell.KeyDelete) | KbModCtrl
	KbCtrlPrtSc uint32 = uint32(tcell.KeyPrint) | KbModCtrl
	
	// Alt + Navigation keys
	KbAltLeft  uint32 = uint32(tcell.KeyLeft) | KbModAlt
	KbAltRight uint32 = uint32(tcell.KeyRight) | KbModAlt
	KbAltUp    uint32 = uint32(tcell.KeyUp) | KbModAlt
	KbAltDown  uint32 = uint32(tcell.KeyDown) | KbModAlt
	KbAltHome  uint32 = uint32(tcell.KeyHome) | KbModAlt
	KbAltEnd   uint32 = uint32(tcell.KeyEnd) | KbModAlt
	KbAltPgUp  uint32 = uint32(tcell.KeyPgUp) | KbModAlt
	KbAltPgDn  uint32 = uint32(tcell.KeyPgDn) | KbModAlt
	KbAltIns   uint32 = uint32(tcell.KeyInsert) | KbModAlt
	KbAltDel   uint32 = uint32(tcell.KeyDelete) | KbModAlt
	
	// Alt + Digit keys
	KbAlt0 uint32 = uint32('0') | KbModAlt
	KbAlt1 uint32 = uint32('1') | KbModAlt
	KbAlt2 uint32 = uint32('2') | KbModAlt
	KbAlt3 uint32 = uint32('3') | KbModAlt
	KbAlt4 uint32 = uint32('4') | KbModAlt
	KbAlt5 uint32 = uint32('5') | KbModAlt
	KbAlt6 uint32 = uint32('6') | KbModAlt
	KbAlt7 uint32 = uint32('7') | KbModAlt
	KbAlt8 uint32 = uint32('8') | KbModAlt
	KbAlt9 uint32 = uint32('9') | KbModAlt
	
	// Alt + Special keys
	KbAltMinus  uint32 = uint32('-') | KbModAlt
	KbAltEqual  uint32 = uint32('=') | KbModAlt
	
	// Special key
	KbNoKey uint32 = 0x0000
	
	// Additional keyboard constants
	KbSpace     uint32 = uint32(' ')
	KbBackSpace uint32 = uint32(tcell.KeyBackspace)  // Alias for KbBack
	
	// Keyboard state masks (for ShiftState field)
	KbLeftShift   uint8 = 0x01
	KbRightShift  uint8 = 0x02
	KbLeftCtrl    uint8 = 0x04
	KbRightCtrl   uint8 = 0x08
	KbLeftAlt     uint8 = 0x10
	KbRightAlt    uint8 = 0x20
	KbScrollState uint8 = 0x10
	KbNumState    uint8 = 0x20
	KbCapsState   uint8 = 0x40
	KbInsState    uint8 = 0x80
	
	// Legacy compatibility (now use KbMod* for modifiers)
	KbShift     uint16 = 0x0100  // DEPRECATED: Use KbModShift
	KbCtrlShift uint16 = 0x0200  // DEPRECATED: Use KbModCtrl | KbModShift
	KbAltShift  uint16 = 0x0400  // DEPRECATED: Use KbModAlt | KbModShift
	KbPaste     uint16 = 0x0100
)

// Color constants are now handled through the TColorAttr type
// using NewColorAttr, NewColorBIOS, NewColorRGB, etc.

// TListViewer constants
const (
	CsItem     = 0
	CsNormal   = 1
	CsSelected = 2
	CsDivider  = 3
)

// TOutline constants
const (
	CsActiveNode   = 0
	CsInactiveNode = 1
	CsSelectedNode = 2
	CsActiveGraph  = 3
	CsInactiveGraph = 4
)

// CharScan union type flags
const (
	CharScanCharCode uint8 = 0
	CharScanScanCode uint8 = 1
)

// Dialog palette types (from dialogs.h)
const (
	DpBlueDialog int = 0
	DpCyanDialog int = 1
	DpGrayDialog int = 2
)

// Screen mode constants (from system.h)
// In DOS, these controlled actual video modes. In modern terminals:
// - SmUpdate is the only meaningful flag (indicates terminal resize)
// - Other flags are kept for API compatibility but ignored
const (
	SmCO80    uint16 = 0x0003  // 80 column mode (DOS only, ignored in modern terminals)
	SmMono    uint16 = 0x0007  // Monochrome mode (DOS only, ignored in modern terminals)
	SmFont8x8 uint16 = 0x0100  // 8x8 font (DOS only, ignored in modern terminals)
	SmUpdate  uint16 = 0x8000  // Terminal resize flag - triggers buffer reallocation and redraw
)

// View size limits
const (
	MaxViewWidth  = 132
	MaxViewHeight = 60
)


// Menu action states (from C++ TMenuView)
const (
	MenuDoNothing = iota // Continue processing
	MenuDoSelect         // Item selected
	MenuDoReturn         // Exit menu
)

// Global shadow configuration
// These match the C++ defaults from tview.cpp:35-36
var (
	// ShadowAttr is the color attribute used for shadow areas
	// Default is 0x08 (dark gray on black) matching C++ shadowAttr
	// Note: ShadowSize is already defined in globals.go
	ShadowAttr uint8 = 0x08
)

