package tvision

import (
	"fmt"
	"sync"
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
	program        *TProgramCore
	resultChan     chan CommandCode
	validCommands  []CommandCode
}

// NewModalDialogHandler creates a handler for modal dialogs
func NewModalDialogHandler(dialog TView, program *TProgramCore) *ModalDialogHandler {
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

// Select implements TView interface
func (m *ModalDialogHandler) Select(mode SelectMode) {
	m.selectBasic(m, mode)
}

// SetState implements TView interface
func (m *ModalDialogHandler) SetState(flags StateFlags, enable bool) {
	m.setStateHelper(m, flags, enable)
}

// Focus implements TView interface
func (m *ModalDialogHandler) Focus() bool {
	return m.focusHelper(m)
}

// Locate implements TView interface
func (m *ModalDialogHandler) Locate(bounds TRect) {
	m.locateHelper(m, bounds)
}

// DragView implements TView interface
func (m *ModalDialogHandler) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (m *ModalDialogHandler) Show() {
	m.showHelper(m)
}

// Hide implements TView interface
func (m *ModalDialogHandler) Hide() {
	m.hideHelper(m)
}

// BlockCursor implements TView interface
func (m *ModalDialogHandler) BlockCursor() {
	m.blockCursorHelper(m)
}

// NormalCursor implements TView interface
func (m *ModalDialogHandler) NormalCursor() {
	m.normalCursorHelper(m)
}

// ShutDown implements TView interface
func (m *ModalDialogHandler) ShutDown() {
	m.shutDownHelper(m)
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
				if m.program.deskTop != nil {
					m.program.deskTop.Remove(m.dialog)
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

// programCache caches the program pointer for each view to avoid repeated traversals
var programCache = struct {
	sync.RWMutex
	m map[TView]*TProgramCore
}{m: make(map[TView]*TProgramCore)}

// updateProgramCache updates the cache entry for a view
func updateProgramCache(v TView, prog *TProgramCore) {
	programCache.Lock()
	programCache.m[v] = prog
	programCache.Unlock()
}

// extractProgramCore extracts the TProgramCore from various view types
func extractProgramCore(v TView) *TProgramCore {
	if v == nil {
		panic("extractProgramCore called with nil view")
	}

	switch t := v.(type) {
	case *TProgramCore:
		return t
	case *TProgram:
		return t.TProgramCore
	case *TApplication:
		return t.TProgramCore
	default:
		return nil
	}
}

// findProgramWithCaching walks the owner chain to find a program, updating cache along the way
// Returns nil if no program found. If buildChain is true, also builds an owner chain for debugging.
// Internal helper - assumes v is not nil (caller's responsibility)
func findProgramWithCaching(v TView, buildChain bool) (*TProgramCore, []string) {
	// Check cache first
	programCache.RLock()
	if prog, found := programCache.m[v]; found {
		programCache.RUnlock()
		return prog, nil
	}
	programCache.RUnlock()

	// Walk the owner chain, collecting views to cache
	var ownerChain []string
	var viewsToCache []TView
	viewsToCache = append(viewsToCache, v)

	current := v
	for current != nil {
		if buildChain {
			ownerChain = append(ownerChain, fmt.Sprintf("%T", current))
		}

		// Check cache for this item (might have been cached since we started)
		if current != v {
			programCache.RLock()
			if prog, found := programCache.m[current]; found {
				programCache.RUnlock()
				if prog != nil {
					// Found in cache - update all views we walked past
					for _, viewToCache := range viewsToCache {
						updateProgramCache(viewToCache, prog)
					}
				}
				return prog, ownerChain
			}
			programCache.RUnlock()
			viewsToCache = append(viewsToCache, current)
		}

		// Try to extract program from current view
		if prog := extractProgramCore(current); prog != nil {
			// Found it - cache all views we walked past
			for _, viewToCache := range viewsToCache {
				updateProgramCache(viewToCache, prog)
			}
			return prog, ownerChain
		}

		// Move up the owner chain
		current = current.GetOwner()
	}

	return nil, ownerChain
}

// IsInsertedInProgram checks if a view is connected to a program through its owner chain
// This is useful for conditional operations that should only happen after insertion
// Smart caching: caches all items walked during the chain traversal for positive results
// Does NOT cache nil to avoid stale entries when views haven't been inserted yet
func IsInsertedInProgram(v TView) bool {
	prog, _ := findProgramWithCaching(v, false)
	return prog != nil
}

// GetProgram traverses the owner chain to find the TProgramCore instance
// Results are cached for performance. Panics if no program is found.
// Smart caching: caches all items walked during the chain traversal
func GetProgram(v TView) *TProgramCore {
	if v == nil {
		panic("GetProgram called with nil view")
	}

	prog, ownerChain := findProgramWithCaching(v, true)
	if prog != nil {
		return prog
	}

	// No program found - this is a bug!
	panic(fmt.Sprintf("GetProgram: No program found in owner chain!\nStarted from: %T\nOwner chain: %v\nThis usually means a view is being drawn before being inserted into the application hierarchy.",
		v, ownerChain))
}

// ClearProgramCache clears the cache for a view when it's destroyed
func ClearProgramCache(v TView) {
	programCache.Lock()
	delete(programCache.m, v)
	programCache.Unlock()
}

// GetScreen traverses the owner chain to find the screen
func GetScreen(v TView) *TScreen {
	prog := GetProgram(v)
	if prog != nil {
		return prog.screen
	}
	return nil
}

// GetMenuBar traverses the owner chain to find the menu bar
func GetMenuBar(v TView) *TMenuBar {
	prog := GetProgram(v)
	if prog != nil {
		return prog.menuBar
	}
	return nil
}

// GetStatusLine traverses the owner chain to find the status line
func GetStatusLine(v TView) *TStatusLine {
	prog := GetProgram(v)
	if prog != nil {
		return prog.statusLine
	}
	return nil
}

// GetDeskTop traverses the owner chain to find the desktop
func GetDeskTop(v TView) *TDeskTop {
	prog := GetProgram(v)
	if prog != nil {
		return prog.deskTop
	}
	return nil
}

// GetApplication is a convenience function that returns the program as a TApplication if it is one
func GetApplication(v TView) *TApplication {
	current := v
	for current != nil {
		if app, ok := current.(*TApplication); ok {
			return app
		}
		current = current.GetOwner()
	}
	return nil
}

// TProgramCore is the core application class with all functionality
type TProgramCore struct {
	TGroupCore // Embed by value, not pointer

	// Instance fields (no globals!)
	screen     *TScreen        // Each program has its own screen
	menuBar    *TMenuBar       // Instance menu bar (can be nil)
	statusLine *TStatusLine    // Instance status line (can be nil)
	deskTop    *TDeskTop       // Instance desktop (can be nil)

	// Initialization functions (matches C++ TProgInit)
	initStatusLine func(bounds TRect) *TStatusLine
	initMenuBar    func(bounds TRect) *TMenuBar
	initDeskTop    func(bounds TRect) *TDeskTop

	// Core fields
	appPalette     int
	eventTimeoutMs int
	pending        TEvent
	exitText       string
	timerQueue     TTimerQueue
	eventQueue     *TEventQueue        // Event queue for proper event handling
	keyFallback    *KeyFallbackHandler // ESC+X fallback handler
	pasteDetector  *PasteDetector      // Paste detection

	// Event capture stack for modal operations (replaces local event loops)
	captureStack *TCaptureStack // New unified capture stack system

	// EndState for modal execution
	EndState CommandCode
}

// TProgram is a simple wrapper around TProgramCore for API compatibility
type TProgram struct {
	*TProgramCore
}

// NewTProgramCore creates a new program core instance with init functions
// This matches the C++ TProgInit constructor pattern where functions are passed directly
func NewTProgramCore(
	screen *TScreen,
	initStatusLine func(bounds TRect) *TStatusLine,
	initMenuBar func(bounds TRect) *TMenuBar,
	initDeskTop func(bounds TRect) *TDeskTop,
) *TProgramCore {
	// Use defaults for nil functions
	if initStatusLine == nil {
		initStatusLine = InitStatusLine
	}
	if initMenuBar == nil {
		initMenuBar = InitMenuBar
	}
	if initDeskTop == nil {
		initDeskTop = InitDeskTop
	}

	// Start with a default size, will be updated after screen init
	screenBounds := NewTRect(0, 0, 80, 25)

	p := &TProgramCore{
		TGroupCore:     NewTGroupCore(screenBounds),
		screen:         screen,
		initStatusLine: initStatusLine,
		initMenuBar:    initMenuBar,
		initDeskTop:    initDeskTop,
		eventQueue:     NewTEventQueue(),
		keyFallback:    NewKeyFallbackHandler(),
		pasteDetector:  NewPasteDetector(),
		appPalette:     ApColor,
		eventTimeoutMs: 1000, // Default timeout
		exitText:       "",
		captureStack:   nil, // Will be initialized after p is created
	}

	// Don't initialize here - let the embedding type do it
	return p
}

// NewTProgram creates a new TProgram wrapper for compatibility
func NewTProgram(
	screen *TScreen,
	initStatusLine func(bounds TRect) *TStatusLine,
	initMenuBar func(bounds TRect) *TMenuBar,
	initDeskTop func(bounds TRect) *TDeskTop,
) *TProgram {
	core := NewTProgramCore(screen, initStatusLine, initMenuBar, initDeskTop)
	prog := &TProgram{
		TProgramCore: core,
	}

	// Initialize with the actual TProgram
	initializeProgram(prog, core)

	return prog
}

// ============ TProgram boilerplate implementations ============

// SetState implements TView interface
func (p *TProgram) SetState(flags StateFlags, enable bool) {
	p.setStateHelper(p, flags, enable)
}

// Focus implements TView interface
func (p *TProgram) Focus() bool {
	return p.focusHelper(p)
}

// Locate implements TView interface
func (p *TProgram) Locate(bounds TRect) {
	p.locateHelper(p, bounds)
}

// DragView implements TView interface
func (p *TProgram) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	p.dragViewHelper(p, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (p *TProgram) Show() {
	p.showHelper(p)
}

// Hide implements TView interface
func (p *TProgram) Hide() {
	p.hideHelper(p)
}

// BlockCursor implements TView interface
func (p *TProgram) BlockCursor() {
	p.blockCursorHelper(p)
}

// NormalCursor implements TView interface
func (p *TProgram) NormalCursor() {
	p.normalCursorHelper(p)
}

// ShutDown implements TView interface
func (p *TProgram) ShutDown() {
	// Remove components in reverse order
	if p.statusLine != nil {
		p.Remove(p.statusLine)
	}
	if p.menuBar != nil {
		p.Remove(p.menuBar)
	}
	if p.deskTop != nil {
		p.Remove(p.deskTop)
	}

	// Perform core shutdown
	p.shutDownCore()

	// Call helper
	p.shutDownHelper(p)
}

// Remove implements TGroup interface
func (p *TProgram) Remove(view TView) {
	p.removeHelper(p, view)
}

// InsertBefore implements TGroup interface
func (p *TProgram) InsertBefore(view, before TView) {
	p.insertBeforeHelper(p, view, before)
}

// Unlock implements TGroup interface
func (p *TProgram) Unlock() {
	p.unlockHelper(p)
}

// Select implements TView interface
func (p *TProgram) Select(mode SelectMode) {
	p.selectWithHierarchy(p, mode)
}

// initializeProgram completes the initialization of a program
func initializeProgram(actual TGroup, p *TProgramCore) *TProgramCore {

	// No more globals! Each instance is independent

	// Initialize the new capture stack
	p.captureStack = NewTCaptureStack(p)

	// Initialize screen if provided
	if p.screen != nil {
		if err := p.screen.Init(); err != nil {
			// Handle error - for now just panic
			panic(err)
		}
		// Update program bounds to match actual screen size
		width, height := p.screen.GetSize()
		p.SetBounds(NewTRect(0, 0, width, height))
		LogDebug("initializeProgram: Updated bounds to actual screen size: %dx%d", width, height)
	}

	// Initialize display mode (color vs monochrome)
	InitDisplayMode()

	// CRITICAL: Follow C++ initialization order exactly (tprogram.cpp lines 67-80)
	// The C++ code passes getExtent() to all init functions and they adjust bounds internally
	// Order MUST be: DeskTop -> StatusLine -> MenuBar

	// 1. Create and insert DeskTop first (C++ lines 67-70)
	if p.initDeskTop != nil {
		p.deskTop = p.initDeskTop(p.GetExtent())
		if p.deskTop != nil {
			InsertView(actual, p.deskTop)
		}
	}

	// 2. Create and insert StatusLine second (C++ lines 72-75)
	if p.initStatusLine != nil {
		p.statusLine = p.initStatusLine(p.GetExtent())
		if p.statusLine != nil {
			InsertView(actual, p.statusLine)
		}
	}

	// 3. Create and insert MenuBar last (C++ lines 77-80)
	if p.initMenuBar != nil {
		p.menuBar = p.initMenuBar(p.GetExtent())
		if p.menuBar != nil {
			InsertView(actual, p.menuBar)
		}
	}

	// Set the program state flags exactly as C++ does (tprogram.cpp line 63)
	// state = sfVisible | sfSelected | sfFocused | sfModal | sfExposed;
	p.SetState(SfVisible|SfSelected|SfFocused|SfModal|SfExposed, true)
	// TGroupCore.SetState will now properly expose all visible children

	// Do an initial draw and flush
	DrawView(p)
	if p.screen != nil {
		p.screen.Flush()
	}

	return p
}

// Select implements TView interface for program
func (p *TProgramCore) Select(mode SelectMode) {
	p.selectWithHierarchy(p, mode)
}

// CanMoveFocus checks if focus can be moved
func (p *TProgramCore) CanMoveFocus() bool {
	return p.deskTop != nil && p.deskTop.GetCurrent() != nil
}

// ExecuteDialog executes a modal dialog without blocking
// Returns a channel that will receive the result when dialog closes
// This is the idiomatic Go approach - no local event loops!
func (p *TProgramCore) ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode {
	// Create result channel even if dialog is nil
	if p.deskTop == nil || dialog == nil {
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
	InsertView(p.deskTop, dialog)
	
	// Make it active and visible
	dialog.SetState(SfVisible, true)
	dialog.SetState(SfExposed, true)
	p.deskTop.SetCurrent(dialog)
	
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
func (p *TProgramCore) GetEvent(event *TEvent) {
	// LogDebug("TProgram.GetEvent: Called") // Too verbose
	// Check for pending events first
	if p.pending.What != EvNothing {
		LogDebug("TProgram.GetEvent: Found pending event What=%d", p.pending.What)
		*event = p.pending
		p.pending.What = EvNothing
		return
	}
	
	// Poll for platform events
	if p.screen != nil {
		// Flush screen buffer before potentially blocking for input
		// This ensures all drawing operations are visible before we wait
		// This matches the C++ Turbo Vision behavior
		p.screen.Flush()

		// Check if there's a pending event first
		if p.screen.HasPendingEvent() {
			// Get the event (this will block but we know one is available)
			if platformEvent := p.screen.PollEvent(); platformEvent != nil {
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
					if p.menuBar != nil {
						// Create a copy of the event for the menubar
						menuEvent := *event
						p.menuBar.HandleEvent(&menuEvent)
						// If menu bar consumed the event, clear the original and return
						if menuEvent.What == EvNothing {
							ClearEvent(event)
							return
						}
					}

					// Then give status line a chance at keyboard events
					if p.statusLine != nil {
						p.statusLine.HandleEvent(event)
						// If status line consumed the event, return nothing
						if event.What == EvNothing {
							return
						}
					}
				} else if event.What == EvMouseDown || event.What == EvMouseUp {
					// Check if mouse is in status line for both MouseDown and MouseUp
					if p.statusLine != nil {
						mouse := MakeLocal(event.Mouse.Where, p.statusLine.origin)
						if mouse.X >= 0 && mouse.X < p.statusLine.size.X &&
						   mouse.Y >= 0 && mouse.Y < p.statusLine.size.Y {
							p.statusLine.HandleEvent(event)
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
		LogDebug("TProgram.GetEvent: Screen is nil")
	}
	
	// No events available, return nothing after small delay
	// In C++, this would call idle() but not generate an event
	// LogDebug("TProgram.GetEvent: No events available, returning EvNothing") // Too verbose
	time.Sleep(10 * time.Millisecond)
	event.What = EvNothing
}

// translatePlatformEvent converts platform events to TEvent
func (p *TProgramCore) translatePlatformEvent(platformEvent interface{}, event *TEvent) {
	// Debug log the actual tcell event type
	LogDebug("TProgram.translatePlatformEvent: Got tcell event type: %T", platformEvent)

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
		LogDebug("TProgram.translatePlatformEvent: Got EventResize! Generating CmScreenChanged")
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
func (p *TProgramCore) PushCapture(view TView) {
	if view != nil && p.captureStack != nil {
		// Create a simple capture handler for backward compatibility
		handler := NewTSimpleCaptureHandler(view, func(e *TEvent) bool {
			// Let the view handle the event
			return view.HandleEvent(e)
		})
		p.captureStack.Push(handler)
	}
}

// PopCapture removes the top view from the capture stack (DEPRECATED - use PopCaptureHandler)
// Returns the removed view, or nil if stack was empty
func (p *TProgramCore) PopCapture() TView {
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
func (p *TProgramCore) RouteToCapture(event *TEvent) bool {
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
func (p *TProgramCore) PeekCapture() TView {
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
func (p *TProgramCore) PushCaptureHandler(handler TCaptureHandler) {
	if p.captureStack != nil && handler != nil {
		p.captureStack.Push(handler)
	}
}

// PopCaptureHandler pops a capture handler from the stack
// Returns the removed handler, or nil if stack was empty
func (p *TProgramCore) PopCaptureHandler() TCaptureHandler {
	if p.captureStack == nil {
		return nil
	}
	return p.captureStack.Pop()
}

// GetCaptureStack returns the capture stack for direct manipulation
func (p *TProgramCore) GetCaptureStack() *TCaptureStack {
	return p.captureStack
}

// HasModalCapture returns true if there's a modal handler on the stack
// Note: With simplified capture stack, modality is handled by the dialog itself
func (p *TProgramCore) HasModalCapture() bool {
	// For now, just check if there's any capture handler
	// In future, might want to check for dialog handlers specifically
	if p.captureStack == nil {
		return false
	}
	return p.captureStack.Depth() > 0
}

// ExecuteModal executes a dialog modally using the new capture system
// This replaces the old blocking modal loop with capture-based approach
func (p *TProgramCore) ExecuteModal(dialog *TDialog) CommandCode {
	if dialog == nil {
		return CmCancel
	}
	
	// Insert dialog into desktop
	InsertView(p.deskTop, dialog)
	
	// Create and push dialog capture handler
	dialogHandler := NewTDialogCaptureHandler(dialog)
	p.PushCaptureHandler(dialogHandler)
	
	// Return immediately - the dialog will handle its own events
	// The result will be available through the handler's result channel
	return CmOK // Placeholder - actual result comes through channel
}

// ClearCapture removes all views from the capture stack
func (p *TProgramCore) ClearCapture() {
	p.captureStack = nil
}

// HandleEvent handles events for the program
func (p *TProgramCore) HandleEvent(event *TEvent) bool {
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
			if p.menuBar != nil {
				p.menuBar.HandleEvent(event)
				if event.What == EvNothing {
					return true
				}
			}
		}
	}

	// Handle keyboard events for Alt+number window selection
	if event.What == EvKeyDown {
		switch event.KeyDown.KeyCode {
		case KbAlt0, KbAlt1, KbAlt2, KbAlt3, KbAlt4, KbAlt5, KbAlt6, KbAlt7, KbAlt8, KbAlt9:
			// Extract the number from the keycode
			windowNum := int(event.KeyDown.KeyCode&0xFF) - '0'
			LogDebug("TProgram.HandleEvent: Alt+%d pressed, broadcasting CmSelectWindowNum", windowNum)

			// Create broadcast event to select window with this number
			broadcastEvent := &TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmSelectWindowNum,
					InfoInt: windowNum,
				},
			}

			// Send broadcast to desktop
			if p.deskTop != nil {
				p.deskTop.HandleEvent(broadcastEvent)
				// If any window handled the broadcast, clear the original event
				if broadcastEvent.What == EvNothing {
					ClearEvent(event)
					return true
				}
			}
		}
	}

	// Pass to base group
	return p.TGroupCore.HandleEvent(event)
}

// Idle is called when no events are pending
func (p *TProgramCore) Idle() {
	// Override in derived classes for idle processing
	// Check timers, update status, etc.
}

// InitScreen initializes the screen
func (p *TProgramCore) InitScreen() {
	// Screen should already be initialized and passed to constructor
	if p.screen == nil {
		return
	}

	// Get actual screen size and update bounds
	width, height := p.screen.GetSize()
	screenBounds := NewTRect(0, 0, width, height)
	p.SetBounds(screenBounds)
}

// ChangeBounds handles resizing of the program and updates standard components
func (p *TProgramCore) ChangeBounds(bounds TRect) {
	LogDebug("TProgram.ChangeBounds: Called with bounds (%d,%d)-(%d,%d)",
		bounds.A.X, bounds.A.Y, bounds.B.X, bounds.B.Y)

	// First update our own bounds
	p.TGroupCore.ChangeBounds(bounds)
	
	// Now update the bounds of our standard components
	// These have fixed positions relative to the screen edges

	if p.menuBar != nil {
		// Menu bar is always at the top, full width
		menuBounds := NewTRect(0, 0, bounds.B.X, 1)
		p.menuBar.ChangeBounds(menuBounds)
	}

	if p.statusLine != nil {
		// Status line is always at the bottom, full width
		statusBounds := NewTRect(0, bounds.B.Y-1, bounds.B.X, bounds.B.Y)
		p.statusLine.ChangeBounds(statusBounds)
	}

	if p.deskTop != nil {
		// Desktop fills the space between menu bar and status line
		desktopBounds := NewTRect(0, 1, bounds.B.X, bounds.B.Y-1)
		LogDebug("TProgram.ChangeBounds: Updating desktop bounds to (%d,%d)-(%d,%d)",
			desktopBounds.A.X, desktopBounds.A.Y, desktopBounds.B.X, desktopBounds.B.Y)
		p.deskTop.ChangeBounds(desktopBounds)
	}
}

// SetScreenMode sets the screen mode
// In the original DOS Turbo Vision, this would change video modes (80x25, 80x50, etc.)
// In modern terminals, we can't control the video mode - the terminal emulator does.
// However, this function is critical for handling terminal resize events:
// - SmUpdate flag means "terminal was resized, update everything"
// - Other mode flags are ignored in modern systems
func (p *TProgramCore) SetScreenMode(mode uint16) {
	LogDebug("TProgram.SetScreenMode: Called with mode=0x%X (SmUpdate=0x%X)", mode, SmUpdate)
	if p.screen == nil {
		LogDebug("TProgram.SetScreenMode: Screen is nil, returning")
		return
	}

	// Hide mouse cursor during resize
	// TODO: Implement mouse hide/show when mouse support is added

	// Update video mode (reallocates buffer if SmUpdate)
	p.screen.SetVideoMode(mode)

	// Re-initialize screen parameters
	p.InitScreen()

	// Update application bounds to new screen size
	width, height := p.screen.GetSize()
	newBounds := NewTRect(0, 0, width, height)
	LogDebug("TProgram.SetScreenMode: Calling ChangeBounds with new size %dx%d", width, height)
	p.ChangeBounds(newBounds)
	
	// Force complete redraw by toggling exposed state
	p.SetState(SfExposed, false)
	p.SetState(SfExposed, true)
	
	// Redraw the entire application
	// Use DrawView instead of Redraw to ensure everything is redrawn including the desktop background
	LogDebug("TProgram.SetScreenMode: Calling DrawView()")
	DrawView(p)

	// Force a screen flush to ensure changes are visible
	if p.screen != nil {
		LogDebug("TProgram.SetScreenMode: Flushing screen")
		p.screen.Flush()
	}

	// Show mouse cursor
	// TODO: Implement mouse hide/show when mouse support is added
}

// OutOfMemory handles out of memory conditions
func (p *TProgramCore) OutOfMemory() {
	// Handle out of memory error
	// In Go, this is less common due to GC, but we keep it for compatibility
}

// Insert inserts a view into the program's view tree
// Override to ensure proper Owner setup for event routing
// PutEvent puts an event into the event queue
func (p *TProgramCore) PutEvent(event *TEvent) {
	LogDebug("TProgram.PutEvent: Setting pending event What=%d, Command=%d", event.What, event.Message.Command)
	p.pending = *event
}

// EventAvail checks if an event is available
func (p *TProgramCore) EventAvail() bool {
	// Check if we have a pending event
	if p.pending.What != EvNothing {
		return true
	}
	// Could also check if system events are available
	// For now, just return false if no pending
	return false
}

// Run runs the main event loop
func (p *TProgramCore) Run() {
	defer p.ShutDown()
	p.Execute()
}

// Execute runs the modal event loop
func (p *TProgramCore) Execute() uint16 {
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
			if p.screen != nil && needsRedraw {
				DrawView(p)
				needsRedraw = false
				// Screen will be flushed automatically in next GetEvent
			}
		}
	}
	
	return p.EndState
}

// EndModal ends the modal state
func (p *TProgramCore) EndModal(command uint16) {
	p.EndState = command
}

// InsertWindow inserts a window into the desktop
func (p *TProgramCore) InsertWindow(window *TWindow) *TWindow {
	if p.deskTop != nil {
		InsertView(p.deskTop, window)
		return window
	}
	return nil
}

// ValidView validates a view
func (p *TProgramCore) ValidView(view TView) TView {
	if view == nil {
		return nil
	}
	
	// Check if view is valid
	if !view.Valid(CmValid) {
		return nil
	}
	
	return view
}

// shutDownCore performs core shutdown tasks
func (p *TProgramCore) shutDownCore() {
	// Just clear references - actual removal is handled by the containing type
	p.statusLine = nil
	p.menuBar = nil
	p.deskTop = nil

	// Shutdown screen
	if p.screen != nil {
		p.screen.Shutdown()
		p.screen = nil
	}
}

// SetTimer sets a timer
func (p *TProgramCore) SetTimer(timeoutMs uint, periodMs int) TTimerId {
	// Timer implementation
	// This will be properly implemented with timer support
	return 0
}

// KillTimer kills a timer
func (p *TProgramCore) KillTimer(id TTimerId) {
	// Timer implementation
	// This will be properly implemented with timer support
}

// Suspend suspends the program (for terminal switching)
func (p *TProgramCore) Suspend() {
	// Override in TApplication
}

// Resume resumes the program (after terminal switching)
func (p *TProgramCore) Resume() {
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