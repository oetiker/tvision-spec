package tvision

import (
	"time"
	"github.com/gdamore/tcell/v2"
)

// Standard application help contexts
// Note: range 0xFF00 - 0xFFFF of help contexts are reserved by Borland
const (
	HcNew       uint16 = 0xFF01
	HcOpen      uint16 = 0xFF02
	HcSave      uint16 = 0xFF03
	HcSaveAs    uint16 = 0xFF04
	HcSaveAll   uint16 = 0xFF05
	HcChangeDir uint16 = 0xFF06
	HcDosShell  uint16 = 0xFF07
	HcExit      uint16 = 0xFF08

	HcUndo  uint16 = 0xFF10
	HcCut   uint16 = 0xFF11
	HcCopy  uint16 = 0xFF12
	HcPaste uint16 = 0xFF13
	HcClear uint16 = 0xFF14

	HcTile     uint16 = 0xFF20
	HcCascade  uint16 = 0xFF21
	HcCloseAll uint16 = 0xFF22
	HcResize   uint16 = 0xFF23
	HcZoom     uint16 = 0xFF24
	HcNext     uint16 = 0xFF25
	HcPrev     uint16 = 0xFF26
	HcClose    uint16 = 0xFF27
)

// TApplication palette entries are now defined in globals.go

// Color palette variables are defined in palette.go

// TTimerId represents a timer identifier
type TTimerId int

// TTimerQueue manages timers
type TTimerQueue struct {
	// Implementation details for timer management
}

// TProgInit provides initialization callbacks for TProgram
type TProgInit struct {
	CreateStatusLine func(bounds TRect) *TStatusLine
	CreateMenuBar    func(bounds TRect) *TMenuBar
	CreateDeskTop    func(bounds TRect) *TDeskTop
}

// ModalDialogHandler captures events for modal dialogs
// It intercepts dialog-ending commands and sends result via channel
type ModalDialogHandler struct {
	TViewCore      // Minimal view implementation
	dialog         TView
	program        *TProgram
	resultChan     chan CommandCode
	validCommands  []CommandCode
}

// NewModalDialogHandler creates a handler for modal dialogs
func NewModalDialogHandler(dialog TView, program *TProgram) *ModalDialogHandler {
	return &ModalDialogHandler{
		TViewCore:  NewTViewCore(dialog.GetBounds()),
		dialog:     dialog,
		program:    program,
		resultChan: make(chan CommandCode, 1), // Buffered to avoid blocking
		validCommands: []CommandCode{
			CmOK, CmCancel, CmYes, CmNo, 
			CmFileOpen, CmFileReplace,
		},
	}
}

// HandleEvent intercepts commands that should end the modal dialog
func (m *ModalDialogHandler) HandleEvent(event *TEvent) bool {
	// Check for modal ending commands
	if event.What == EvCommand {
		for _, cmd := range m.validCommands {
			if event.Message.Command == cmd && m.dialog.Valid(cmd) {
				// Send result and close channel
				select {
				case m.resultChan <- cmd:
					close(m.resultChan)
				default:
					// Channel already has a value or is closed
				}
				
				// Remove ourselves from capture stack
				m.program.PopCapture() // Remove handler
				m.program.PopCapture() // Remove dialog
				
				// Clean up the dialog
				if m.program.DeskTop != nil {
					m.program.DeskTop.Remove(m.dialog)
				}
				
				return true // Event handled
			}
		}
	}
	
	// Let the dialog handle the event
	return m.dialog.HandleEvent(event)
}

// Result returns the channel to wait for dialog result
func (m *ModalDialogHandler) Result() <-chan CommandCode {
	return m.resultChan
}

// TProgram is the base application class
type TProgram struct {
	TGroupCore  // Embed by value, not pointer
	*TProgInit
	
	// Static-like fields (would be class static in C++)
	Application     *TProgram
	StatusLine      *TStatusLine
	MenuBar         *TMenuBar
	DeskTop         *TDeskTop
	AppPalette      int
	EventTimeoutMs  int
	
	// Private fields
	pending       TEvent
	exitText      string
	timerQueue    TTimerQueue
	eventQueue    *TEventQueue        // Event queue for proper event handling
	keyFallback   *KeyFallbackHandler // ESC+X fallback handler
	pasteDetector *PasteDetector      // Paste detection
	
	// Event capture stack for modal operations (replaces local event loops)
	captureStack  *TCaptureStack       // New unified capture stack system
}

// Global instance pointer (mimicking C++ static member)
var ProgramInstance *TProgram

// ProgramInitFuncs holds the initialization functions for TProgram components
// This matches the C++ TProgInit pattern where functions are passed positionally
type ProgramInitFuncs struct {
	StatusLine func(bounds TRect) *TStatusLine
	MenuBar    func(bounds TRect) *TMenuBar
	DeskTop    func(bounds TRect) *TDeskTop
}

// NewTProgram creates a new program instance with optional custom init functions
// Pass nil to use defaults, or provide a ProgramInitFuncs struct with custom functions
// This mimics the C++ TProgInit constructor pattern where derived classes pass
// their init functions through the constructor chain
func NewTProgram(customInit *ProgramInitFuncs) *TProgram {
	// Use provided functions or defaults
	var initFuncs ProgramInitFuncs
	if customInit != nil {
		initFuncs = *customInit
	}
	
	// Set defaults for any nil functions
	if initFuncs.StatusLine == nil {
		initFuncs.StatusLine = InitStatusLine
	}
	if initFuncs.MenuBar == nil {
		initFuncs.MenuBar = InitMenuBar
	}
	if initFuncs.DeskTop == nil {
		initFuncs.DeskTop = InitDeskTop
	}
	
	// Start with a default size, will be updated after screen init
	screenBounds := NewTRect(0, 0, 80, 25)
	
	p := &TProgram{
		TGroupCore: NewTGroupCore(screenBounds),
		TProgInit: &TProgInit{
			CreateStatusLine: initFuncs.StatusLine,
			CreateMenuBar:    initFuncs.MenuBar,
			CreateDeskTop:    initFuncs.DeskTop,
		},
		eventQueue:     NewTEventQueue(),
		keyFallback:    NewKeyFallbackHandler(),
		pasteDetector:  NewPasteDetector(),
		AppPalette:     ApColor,
		EventTimeoutMs: 1000, // Default timeout
		exitText:       "",
		captureStack:   nil, // Will be initialized after p is created
	}
	
	// Continue with normal initialization
	return initializeProgram(p)
}

// initializeProgram completes the initialization of a TProgram
func initializeProgram(p *TProgram) *TProgram {
	
	// Set the global instance
	ProgramInstance = p
	p.Application = p
	
	// Initialize the new capture stack
	p.captureStack = NewTCaptureStack(p)
	
	// No Self pointer needed with idiomatic Go approach
	
	// Initialize screen - this will update screenBounds
	p.InitScreen()
	
	// Initialize display mode (color vs monochrome)
	InitDisplayMode()
	
	// CRITICAL: Follow C++ initialization order exactly (tprogram.cpp lines 67-80)
	// The C++ code passes getExtent() to all init functions and they adjust bounds internally
	// Order MUST be: DeskTop -> StatusLine -> MenuBar
	
	// 1. Create and insert DeskTop first (C++ lines 67-70)
	if p.CreateDeskTop != nil {
		p.DeskTop = p.CreateDeskTop(p.GetExtent())
		if p.DeskTop != nil {
			InsertView(p, p.DeskTop)
		}
	}
	
	// 2. Create and insert StatusLine second (C++ lines 72-75)
	if p.CreateStatusLine != nil {
		p.StatusLine = p.CreateStatusLine(p.GetExtent())
	}
	// Insert StatusLine if it exists (either created or pre-set)
	if p.StatusLine != nil {
		InsertView(p, p.StatusLine)
	}
	
	// 3. Create and insert MenuBar last (C++ lines 77-80)
	if p.CreateMenuBar != nil {
		p.MenuBar = p.CreateMenuBar(p.GetExtent())
	}
	// Insert MenuBar if it exists (either created or pre-set)
	if p.MenuBar != nil {
		InsertView(p, p.MenuBar)
	}
	
	// Set the program state flags exactly as C++ does (tprogram.cpp line 63)
	// state = sfVisible | sfSelected | sfFocused | sfModal | sfExposed;
	p.SetState(SfVisible|SfSelected|SfFocused|SfModal|SfExposed, true)
	// TGroupCore.SetState will now properly expose all visible children
	
	// Do an initial draw and flush
	DrawView(p)
	if Screen != nil {
		Screen.Flush()
	}
	
	return p
}

// CanMoveFocus checks if focus can be moved
func (p *TProgram) CanMoveFocus() bool {
	return p.DeskTop != nil && p.DeskTop.GetCurrent() != nil
}

// ExecuteDialog executes a modal dialog without blocking
// Returns a channel that will receive the result when dialog closes
// This is the idiomatic Go approach - no local event loops!
func (p *TProgram) ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode {
	// Create result channel even if dialog is nil
	if p.DeskTop == nil || dialog == nil {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}
	
	// Set modal state
	dialog.SetState(SfModal, true)
	
	// Center the dialog on screen
	bounds := dialog.GetBounds()
	screenBounds := p.GetBounds()
	width := bounds.B.X - bounds.A.X
	height := bounds.B.Y - bounds.A.Y
	x := (screenBounds.B.X - width) / 2
	y := (screenBounds.B.Y - height) / 2
	dialog.MoveTo(x, y)
	
	// Insert dialog into desktop
	InsertView(p.DeskTop, dialog)
	
	// Make it active and visible
	dialog.SetState(SfVisible, true)
	dialog.SetState(SfExposed, true)
	p.DeskTop.SetCurrent(dialog)
	
	// Create dialog capture handler using new system
	if dialogView, ok := dialog.(*TDialog); ok {
		// Use new DialogCaptureHandler for TDialog types
		dialogHandler := NewTDialogCaptureHandler(dialogView)
		p.PushCaptureHandler(dialogHandler)
		return dialogHandler.GetResult()
	} else {
		// Fall back to old handler for other view types
		handler := NewModalDialogHandler(dialog, p)
		p.PushCapture(dialog)
		p.PushCapture(handler)
		return handler.Result()
	}
}

// GetEvent gets the next event
func (p *TProgram) GetEvent(event *TEvent) {
	// LogDebug("TProgram.GetEvent: Called") // Too verbose
	// Check for pending events first
	if p.pending.What != EvNothing {
		LogDebug("TProgram.GetEvent: Found pending event What=%d", p.pending.What)
		*event = p.pending
		p.pending.What = EvNothing
		return
	}
	
	// Poll for platform events
	if Screen != nil && Screen.terminal != nil {
		// Flush screen buffer before potentially blocking for input
		// This ensures all drawing operations are visible before we wait
		// This matches the C++ Turbo Vision behavior
		Screen.Flush()
		
		// Check if there's a pending event first
		hasPending := Screen.terminal.HasPendingEvent()
		// LogDebug("TProgram.GetEvent: Screen.terminal.HasPendingEvent()=%v", hasPending)
		if hasPending {
			// Get the event (this will block but we know one is available)
			// LogDebug("TProgram.GetEvent: Calling Screen.terminal.PollEvent()")
			if platformEvent := Screen.terminal.PollEvent(); platformEvent != nil {
				// LogDebug("TProgram.GetEvent: Got platform event: %T", platformEvent)
				p.translatePlatformEvent(platformEvent, event)
				if event.What != EvNothing {
					LogDebug("TProgram.GetEvent: Got event What=%d", event.What)
				}
				
				// Apply ESC+X fallback if enabled
				if p.keyFallback != nil && event.What == EvKeyDown {
					p.keyFallback.Process(event)
				}
				
				// Route keyboard events to menu bar and status line first (matching C++ behavior)
				// They get first chance at keyboard shortcuts
				if event.What == EvKeyDown {
					// Give menu bar first chance at keyboard shortcuts
					// Especially important for Alt+letter keys
					if p.MenuBar != nil {
						// Create a copy of the event for the menubar
						menuEvent := *event
						p.MenuBar.HandleEvent(&menuEvent)
						// If menu bar consumed the event, clear the original and return
						if menuEvent.What == EvNothing {
							ClearEvent(event)
							return
						}
					}
					
					// Then give status line a chance at keyboard events
					if p.StatusLine != nil {
						p.StatusLine.HandleEvent(event)
						// If status line consumed the event, return nothing
						if event.What == EvNothing {
							return
						}
					}
				} else if event.What == EvMouseDown {
					// Check if mouse is in status line
					if p.StatusLine != nil {
						mouse := MakeLocal(event.Mouse.Where, p.StatusLine.origin)
						if mouse.X >= 0 && mouse.X < p.StatusLine.size.X &&
						   mouse.Y >= 0 && mouse.Y < p.StatusLine.size.Y {
							p.StatusLine.HandleEvent(event)
							// If status line consumed the event, return nothing
							if event.What == EvNothing {
								return
							}
						}
					}
				}
				
				// Handle screen resize command here
				if event.What == EvCommand && event.Message.Command == CmScreenChanged {
					p.SetScreenMode(SmUpdate)
					ClearEvent(event)
				}
				
				return
			} else {
				LogDebug("TProgram.GetEvent: PollEvent() returned nil")
			}
		}
	} else {
		LogDebug("TProgram.GetEvent: Screen or terminal is nil (Screen=%v)", Screen != nil)
	}
	
	// No events available, return nothing after small delay
	// In C++, this would call idle() but not generate an event
	// LogDebug("TProgram.GetEvent: No events available, returning EvNothing") // Too verbose
	time.Sleep(10 * time.Millisecond)
	event.What = EvNothing
}

// translatePlatformEvent converts platform events to TEvent
func (p *TProgram) translatePlatformEvent(platformEvent interface{}, event *TEvent) {
	switch e := platformEvent.(type) {
	case *tcell.EventKey:
		// Use the improved keyboard mapping
		keyDown := MapTcellKeyEvent(e)
		
		// Debug logging for F10
		if keyDown.KeyCode == KbF10 {
			LogDebug("TProgram: Got F10 key event, KeyCode=%d (KbF10=%d)", keyDown.KeyCode, KbF10)
		}
		
		// Apply paste detection
		if p.pasteDetector != nil {
			keyDown = p.pasteDetector.Process(keyDown)
		}
		
		event.What = EvKeyDown
		event.KeyDown = keyDown
	case *tcell.EventMouse:
		// Use the event queue to properly process mouse events
		p.eventQueue.GetMouseEvent(e, event)
	case *tcell.EventResize:
		// Terminal was resized - generate CmScreenChanged command
		// This will trigger TProgram.SetScreenMode(SmUpdate) which handles:
		// - Buffer reallocation
		// - View hierarchy resizing via GrowMode
		// - Complete redraw
		event.What = EvCommand
		event.Message = MessageEvent{
			Command: CmScreenChanged,
		}
	default:
		event.What = EvNothing
	}
}

// mapTcellKey and mapTcellModifiers have been replaced by MapTcellKeyEvent in tkeyboard.go
// which provides more comprehensive keyboard mapping with proper modifier support

// mapTcellButtons maps tcell mouse buttons

// PushCapture adds a view to the capture stack (DEPRECATED - use PushCaptureHandler)
// Views on the capture stack get first chance at handling events
func (p *TProgram) PushCapture(view TView) {
	if view != nil && p.captureStack != nil {
		// Create a simple capture handler for backward compatibility
		handler := NewTSimpleCaptureHandler(view, PriorityNormal, false, func(e *TEvent) bool {
			// Let the view handle the event
			return view.HandleEvent(e)
		})
		p.captureStack.Push(handler)
	}
}

// PopCapture removes the top view from the capture stack (DEPRECATED - use PopCaptureHandler)
// Returns the removed view, or nil if stack was empty
func (p *TProgram) PopCapture() TView {
	if p.captureStack == nil {
		return nil
	}
	handler := p.captureStack.Pop()
	if handler != nil {
		return handler.GetView()
	}
	return nil
}

// RouteToCapture routes an event to the capture stack
// Returns true if the event was handled by a captured view
func (p *TProgram) RouteToCapture(event *TEvent) bool {
	if p.captureStack == nil {
		LogDebug("TProgram.RouteToCapture: No capture stack")
		return false
	}
	handled := p.captureStack.RouteEvent(event)
	LogDebug("TProgram.RouteToCapture: Event What=%d handled=%v", event.What, handled)
	return handled
}

// PeekCapture returns the top view on the capture stack without removing it
// Returns nil if the stack is empty
func (p *TProgram) PeekCapture() TView {
	if p.captureStack == nil {
		return nil
	}
	handler := p.captureStack.Peek()
	if handler != nil {
		return handler.GetView()
	}
	return nil
}

// PushCaptureHandler pushes a capture handler onto the stack
// This is the new preferred method for capture management
func (p *TProgram) PushCaptureHandler(handler TCaptureHandler) {
	if p.captureStack != nil && handler != nil {
		p.captureStack.Push(handler)
	}
}

// PopCaptureHandler pops a capture handler from the stack
// Returns the removed handler, or nil if stack was empty
func (p *TProgram) PopCaptureHandler() TCaptureHandler {
	if p.captureStack == nil {
		return nil
	}
	return p.captureStack.Pop()
}

// GetCaptureStack returns the capture stack for direct manipulation
func (p *TProgram) GetCaptureStack() *TCaptureStack {
	return p.captureStack
}

// HasModalCapture returns true if there's a modal handler on the stack
func (p *TProgram) HasModalCapture() bool {
	if p.captureStack == nil {
		return false
	}
	return p.captureStack.HasModal()
}

// ExecuteModal executes a dialog modally using the new capture system
// This replaces the old blocking modal loop with capture-based approach
func (p *TProgram) ExecuteModal(dialog *TDialog) CommandCode {
	if dialog == nil {
		return CmCancel
	}
	
	// Insert dialog into desktop
	InsertView(p.DeskTop, dialog)
	
	// Create and push dialog capture handler
	dialogHandler := NewTDialogCaptureHandler(dialog)
	p.PushCaptureHandler(dialogHandler)
	
	// Return immediately - the dialog will handle its own events
	// The result will be available through the handler's result channel
	return CmOK // Placeholder - actual result comes through channel
}

// ClearCapture removes all views from the capture stack
func (p *TProgram) ClearCapture() {
	p.captureStack = nil
}

// HandleEvent handles events for the program
func (p *TProgram) HandleEvent(event *TEvent) bool {
	if event.What == EvCommand {
		LogDebug("TProgram.HandleEvent: Got command %d", event.Message.Command)
		switch event.Message.Command {
		case CmQuit:
			LogDebug("TProgram.HandleEvent: Processing CmQuit command")
			event.What = EvNothing
			p.EndModal(CmQuit)
			return true
		case CmTestExit:
			// Special test command to cleanly exit modal state
			event.What = EvNothing
			p.EndModal(CmTestExit)
			return true
		case CmScreenChanged:
			// Handle terminal resize
			p.SetScreenMode(SmUpdate)
			ClearEvent(event)
			return true
		case CmMenu:
			// Route CmMenu to the menu bar if present
			LogDebug("TProgram.HandleEvent: Routing CmMenu to menu bar")
			if p.MenuBar != nil {
				p.MenuBar.HandleEvent(event)
				if event.What == EvNothing {
					return true
				}
			}
		}
	}
	
	// Pass to base group
	return p.TGroupCore.HandleEvent(event)
}

// Idle is called when no events are pending
func (p *TProgram) Idle() {
	// Override in derived classes for idle processing
	// Check timers, update status, etc.
}

// InitScreen initializes the screen
func (p *TProgram) InitScreen() {
	// Initialize the global screen
	if err := InitScreen(); err != nil {
		// Handle initialization error
		panic(err) // For now, panic on error
	}
	
	// Get actual screen size and update bounds
	if Screen != nil {
		width, height := Screen.GetSize()
		screenBounds := NewTRect(0, 0, width, height)
		p.SetBounds(screenBounds)
		
		// Theme system handles colors, no palette needed
	}
}

// ChangeBounds handles resizing of the program and updates standard components
func (p *TProgram) ChangeBounds(bounds TRect) {
	// First update our own bounds
	p.TGroupCore.ChangeBounds(bounds)
	
	// Now update the bounds of our standard components
	// These have fixed positions relative to the screen edges
	
	if p.MenuBar != nil {
		// Menu bar is always at the top, full width
		menuBounds := NewTRect(0, 0, bounds.B.X, 1)
		p.MenuBar.ChangeBounds(menuBounds)
	}
	
	if p.StatusLine != nil {
		// Status line is always at the bottom, full width
		statusBounds := NewTRect(0, bounds.B.Y-1, bounds.B.X, bounds.B.Y)
		p.StatusLine.ChangeBounds(statusBounds)
	}
	
	if p.DeskTop != nil {
		// Desktop fills the space between menu bar and status line
		desktopBounds := NewTRect(0, 1, bounds.B.X, bounds.B.Y-1)
		p.DeskTop.ChangeBounds(desktopBounds)
	}
}

// SetScreenMode sets the screen mode
// In the original DOS Turbo Vision, this would change video modes (80x25, 80x50, etc.)
// In modern terminals, we can't control the video mode - the terminal emulator does.
// However, this function is critical for handling terminal resize events:
// - SmUpdate flag means "terminal was resized, update everything"
// - Other mode flags are ignored in modern systems
func (p *TProgram) SetScreenMode(mode uint16) {
	if Screen == nil {
		return
	}
	
	// Hide mouse cursor during resize
	// TODO: Implement mouse hide/show when mouse support is added
	
	// Update video mode (reallocates buffer if SmUpdate)
	Screen.SetVideoMode(mode)
	
	// Re-initialize screen parameters
	p.InitScreen()
	
	// Update application bounds to new screen size
	width, height := Screen.GetSize()
	newBounds := NewTRect(0, 0, width, height)
	p.ChangeBounds(newBounds)
	
	// Force complete redraw by toggling exposed state
	p.SetState(SfExposed, false)
	p.SetState(SfExposed, true)
	
	// Redraw the entire application (TProgram embeds TGroupCore which has Redraw)
	p.Redraw()
	
	// Show mouse cursor
	// TODO: Implement mouse hide/show when mouse support is added
}

// OutOfMemory handles out of memory conditions
func (p *TProgram) OutOfMemory() {
	// Handle out of memory error
	// In Go, this is less common due to GC, but we keep it for compatibility
}

// Insert inserts a view into the program's view tree
// Override to ensure proper Owner setup for event routing
// PutEvent puts an event into the event queue
func (p *TProgram) PutEvent(event *TEvent) {
	LogDebug("TProgram.PutEvent: Setting pending event What=%d, Command=%d", event.What, event.Message.Command)
	p.pending = *event
}

// EventAvail checks if an event is available
func (p *TProgram) EventAvail() bool {
	// Check if we have a pending event
	if p.pending.What != EvNothing {
		return true
	}
	// Could also check if system events are available
	// For now, just return false if no pending
	return false
}

// Run runs the main event loop
func (p *TProgram) Run() {
	defer p.ShutDown()
	p.Execute()
}

// Execute runs the modal event loop
func (p *TProgram) Execute() uint16 {
	var event TEvent
	needsRedraw := true  // Force initial draw
	
	for p.EndState == 0 {
		p.GetEvent(&event)
		
		if event.What != EvNothing {
			// Route to capture stack first (modal dialogs, menus, etc.)
			if !p.RouteToCapture(&event) {
				// If not handled by capture stack, use normal routing
				p.HandleEvent(&event)
			}
			// Non-nothing events might have changed something
			// Don't redraw for mouse events as views handle their own drawing
			if event.What != EvNothing && event.What != EvMouseMove && 
			   event.What != EvMouseDown && event.What != EvMouseUp {
				needsRedraw = true
			}
		}
		
		// Handle idle processing when no events
		if event.What == EvNothing {
			p.Idle()
			
			// Redraw if needed
			if Screen != nil && needsRedraw {
				DrawView(p)
				needsRedraw = false
				// Screen will be flushed automatically in next GetEvent
			}
		}
	}
	
	return p.EndState
}

// EndModal ends the modal state
func (p *TProgram) EndModal(command uint16) {
	p.EndState = command
}

// InsertWindow inserts a window into the desktop
func (p *TProgram) InsertWindow(window *TWindow) *TWindow {
	if p.DeskTop != nil {
		InsertView(p.DeskTop, window)
		return window
	}
	return nil
}

// ValidView validates a view
func (p *TProgram) ValidView(view TView) TView {
	if view == nil {
		return nil
	}
	
	// Check if view is valid
	if !view.Valid(CmValid) {
		return nil
	}
	
	return view
}

// ShutDown shuts down the program
func (p *TProgram) ShutDown() {
	// Shutdown in reverse order of initialization
	if p.StatusLine != nil {
		p.Remove(p.StatusLine)
		p.StatusLine = nil
	}
	
	if p.MenuBar != nil {
		p.Remove(p.MenuBar)
		p.MenuBar = nil
	}
	
	if p.DeskTop != nil {
		p.Remove(p.DeskTop)
		p.DeskTop = nil
	}
	
	// Shutdown screen
	ShutdownScreen()
}

// SetTimer sets a timer
func (p *TProgram) SetTimer(timeoutMs uint, periodMs int) TTimerId {
	// Timer implementation
	// This will be properly implemented with timer support
	return 0
}

// KillTimer kills a timer
func (p *TProgram) KillTimer(id TTimerId) {
	// Timer implementation
	// This will be properly implemented with timer support
}

// Suspend suspends the program (for terminal switching)
func (p *TProgram) Suspend() {
	// Override in TApplication
}

// Resume resumes the program (after terminal switching)
func (p *TProgram) Resume() {
	// Override in TApplication
}

// Default initialization functions (can be overridden)

// InitStatusLine creates the default status line
// This matches the C++ default with Alt-X for quit
func InitStatusLine(bounds TRect) *TStatusLine {
	// Adjust bounds like C++ (tprogram.cpp line 271): r.a.y = r.b.y - 1
	bounds.A.Y = bounds.B.Y - 1
	
	// Create status items as a linked list (matching C++ structure)
	// The C++ code chains items using operator+:
	// *new TStatusItem( exitText, kbAltX, cmQuit ) +
	// *new TStatusItem( 0, kbF10, cmMenu ) +
	// *new TStatusItem( 0, kbAltF3, cmClose ) +
	// *new TStatusItem( 0, kbF5, cmZoom ) +
	// *new TStatusItem( 0, kbCtrlF5, cmResize )
	
	// Build the linked list chain
	items := NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
		NewTStatusItem("", KbF10, CmMenu,
			NewTStatusItem("", KbAltF3, CmClose,
				NewTStatusItem("", KbF5, CmZoom,
					NewTStatusItem("", KbCtrlF5, CmResize, nil)))))
	
	// Create status definition for all help contexts (0 to 0xFFFF)
	statusDef := NewTStatusDef(0, 0xFFFF, items, nil)
	
	return NewTStatusLine(bounds, statusDef)
}

// InitMenuBar creates the default menu bar
func InitMenuBar(bounds TRect) *TMenuBar {
	// Adjust bounds like C++ (tprogram.cpp line 240): r.b.y = r.a.y + 1
	bounds.B.Y = bounds.A.Y + 1
	
	// Return nil for now - will be implemented when TMenuBar is available
	return nil
}

// InitDeskTop creates the default desktop
func InitDeskTop(bounds TRect) *TDeskTop {
	// Adjust bounds like C++ (tprogram.cpp lines 233-234):
	// r.a.y++; r.b.y--;
	bounds.A.Y++
	bounds.B.Y--
	
	return NewTDeskTop(bounds)
}

// NoStatusLine is an initialization function that returns nil (creates no status line)
// Unlike C++, where inhibit flags were defined but never implemented, 
// this Go function provides actual functionality to omit the status line.
func NoStatusLine(bounds TRect) *TStatusLine {
	return nil
}

// NoMenuBar is an initialization function that returns nil (creates no menu bar)
// Unlike C++, where inhibit flags were defined but never implemented,
// this Go function provides actual functionality to omit the menu bar.
func NoMenuBar(bounds TRect) *TMenuBar {
	return nil
}

// NoDeskTop is an initialization function that returns nil (creates no desktop - rarely used)
// Unlike C++, where inhibit flags were defined but never implemented,
// this Go function provides actual functionality to omit the desktop.
func NoDeskTop(bounds TRect) *TDeskTop {
	return nil
}