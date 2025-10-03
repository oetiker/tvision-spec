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
	program        TProgram  // Changed to interface to work with any TProgram implementation
	resultChan     chan CommandCode
	validCommands  []CommandCode
}

// NewModalDialogHandler creates a handler for modal dialogs
func NewModalDialogHandler(dialog TView, program TProgram) *ModalDialogHandler {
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
	m.setStateViewHelper(m, flags, enable)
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

// Draw implements TView interface
func (m *ModalDialogHandler) Draw() {
	// ModalDialogHandler rendering logic would go here
	// For now, this is a placeholder
}


// MakeFirst implements TView interface
func (m *ModalDialogHandler) MakeFirst() {
	m.makeFirstHelper(m)
}

// PutInFrontOf implements TView interface
func (m *ModalDialogHandler) PutInFrontOf(target TView) {
	m.putInFrontOfHelper(m, target)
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
				if desktop := m.program.GetDeskTop(); desktop != nil {
					desktop.Remove(m.dialog)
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
	m map[TView]TProgram
}{m: make(map[TView]TProgram)}

// updateProgramCache updates the cache entry for a view
func updateProgramCache(v TView, prog TProgram) {
	programCache.Lock()
	programCache.m[v] = prog
	programCache.Unlock()
}

// extractProgram extracts the TProgram interface from various view types
func extractProgram(v TView) TProgram {
	if v == nil {
		panic("extractProgram called with nil view")
	}

	// Check if the view itself implements TProgram
	if prog, ok := v.(TProgram); ok {
		return prog
	}

	return nil
}

// extractProgramCore extracts the TProgramCore from various view types
// This is kept for internal use where we need the core directly
func extractProgramCore(v TView) *TProgramCore {
	if v == nil {
		panic("extractProgramCore called with nil view")
	}

	switch t := v.(type) {
	case *TApplication:
		return &t.TProgramCore
	default:
		return nil
	}
}

// findProgramWithCaching walks the owner chain to find a program, updating cache along the way
// Returns nil if no program found. If buildChain is true, also builds an owner chain for debugging.
// Internal helper - assumes v is not nil (caller's responsibility)
func findProgramWithCaching(v TView, buildChain bool) (TProgram, []string) {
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
		if prog := extractProgram(current); prog != nil {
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

// GetMenuBar traverses the owner chain to find the menu bar
func GetMenuBar(v TView) *TMenuBar {
	prog := GetProgram(v)
	if prog != nil {
		return prog.GetMenuBar()
	}
	return nil
}

// GetStatusLine traverses the owner chain to find the status line
func GetStatusLine(v TView) *TStatusLine {
	prog := GetProgram(v)
	if prog != nil {
		return prog.GetStatusLine()
	}
	return nil
}

// GetDeskTop traverses the owner chain to find the desktop
func GetDeskTop(v TView) *TDeskTop {
	prog := GetProgram(v)
	if prog != nil {
		return prog.GetDeskTop()
	}
	return nil
}

// GetProgram traverses the owner chain to find the TProgram instance
// Results are cached for performance. Panics if no program is found.
// Smart caching: caches all items walked during the chain traversal
func GetProgram(v TView) TProgram {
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


// TProgramCore is the core application class with all functionality
// This uses the same pattern as TViewCore - embedding and helper methods
//
// Boilerplate templates for types that embed TProgramCore
// These templates are used by gen_boilerplate_auto.go to generate interface methods
//
// boilerplate:Run
// func (receiver *Type) Run() {
//     receiver.runHelper(receiver)
// }
//
// boilerplate:Execute
// func (receiver *Type) Execute() uint16 {
//     return receiver.executeHelper(receiver)
// }
//
// boilerplate:HandleEvent
// func (receiver *Type) HandleEvent(event *TEvent) bool {
//     return receiver.handleEventHelper(receiver, event)
// }
//
// boilerplate:GetEvent
// func (receiver *Type) GetEvent(event *TEvent) {
//     receiver.getEventHelper(receiver, event)
// }
//
// boilerplate:PutEvent
// func (receiver *Type) PutEvent(event *TEvent) {
//     receiver.putEventHelper(receiver, event)
// }
//
// boilerplate:RouteToCapture
// func (receiver *Type) RouteToCapture(event *TEvent) bool {
//     return receiver.routeToCaptureHelper(receiver, event)
// }
//
// boilerplate:PushCapture
// func (receiver *Type) PushCapture(view TView) {
//     receiver.pushCaptureHelper(receiver, view)
// }
//
// boilerplate:PopCapture
// func (receiver *Type) PopCapture() TView {
//     return receiver.popCaptureHelper(receiver)
// }
//
// boilerplate:PeekCapture
// func (receiver *Type) PeekCapture() TView {
//     return receiver.peekCaptureHelper(receiver)
// }
//
// boilerplate:ClearCapture
// func (receiver *Type) ClearCapture() {
//     receiver.clearCaptureHelper(receiver)
// }
//
// boilerplate:HasModalCapture
// func (receiver *Type) HasModalCapture() bool {
//     return receiver.hasModalCaptureHelper(receiver)
// }
//
// boilerplate:PushCaptureHandler
// func (receiver *Type) PushCaptureHandler(handler TCaptureHandler) {
//     receiver.pushCaptureHandlerHelper(receiver, handler)
// }
//
// boilerplate:PopCaptureHandler
// func (receiver *Type) PopCaptureHandler() TCaptureHandler {
//     return receiver.popCaptureHandlerHelper(receiver)
// }
//
// boilerplate:GetCaptureStack
// func (receiver *Type) GetCaptureStack() *TCaptureStack {
//     return receiver.getCaptureStackHelper(receiver)
// }
//
// boilerplate:GetScreen
// func (receiver *Type) GetScreen() *TScreen {
//     return receiver.getScreenHelper(receiver)
// }
//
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

	// Event queue system - replaces single pending field
	// WHY: Single pending field loses events when multiple PutEvent calls happen
	// before GetEvent. A proper queue preserves all events and their order.
	// This is critical for event cascades where user actions trigger internal events.
	eventQueueMu         sync.Mutex      // Protects eventQueue modifications
	eventQueue           []QueuedEvent   // FIFO queue of events to process

	// Visual update registry for animation coordination
	// WHY: Components need to schedule future visual changes without blocking.
	// Testing framework needs to know about pending animations to wait for stability.
	pendingVisualUpdates map[uint64]PendingVisualUpdate
	visualUpdateMu       sync.Mutex
	nextVisualUpdateID   uint64

	// Event source tracking for diagnostics
	// WHY: Tests need to know when all consequences of user input are complete.
	// Tracking whether we're processing user vs internal events enables this.
	userEventActive    bool      // Currently processing user-initiated event
	userEventTime      time.Time // When current user event started
	internalEventCount int       // Internal events in current cascade

	exitText       string
	timerQueue     TTimerQueue
	eventQueueOld  *TEventQueue        // Old event queue for tcell translation (rename to clarify)
	keyFallback    *KeyFallbackHandler // ESC+X fallback handler
	pasteDetector  *PasteDetector      // Paste detection

	// Event capture stack for modal operations (replaces local event loops)
	captureStack *TCaptureStack // New unified capture stack system

	// EndState for modal execution
	EndState CommandCode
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

		// Event queue system
		eventQueue:           make([]QueuedEvent, 0, 16), // Pre-allocate reasonable capacity
		pendingVisualUpdates: make(map[uint64]PendingVisualUpdate),
		nextVisualUpdateID:   1, // Start at 1 so 0 can be "invalid"

		eventQueueOld:  NewTEventQueue(), // For tcell event translation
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
			actual.Insert(p.deskTop)
		}
	}

	// 2. Create and insert StatusLine second (C++ lines 72-75)
	if p.initStatusLine != nil {
		p.statusLine = p.initStatusLine(p.GetExtent())
		if p.statusLine != nil {
			actual.Insert(p.statusLine)
		}
	}

	// 3. Create and insert MenuBar last (C++ lines 77-80)
	if p.initMenuBar != nil {
		p.menuBar = p.initMenuBar(p.GetExtent())
		if p.menuBar != nil {
			actual.Insert(p.menuBar)
		}
	}

	// Set the program state flags exactly as C++ does (tprogram.cpp line 63)
	// state = sfVisible | sfSelected | sfFocused | sfModal | sfExposed;
	// CRITICAL: Must set state BEFORE the first DrawView() call so children are exposed!
	LogDebug("initializeProgram: Setting initial state flags on program: SfVisible|SfSelected|SfFocused|SfModal|SfExposed")
	actual.SetState(SfVisible|SfSelected|SfFocused|SfModal|SfExposed, true)
	// TGroupCore.SetState will now properly expose all visible children

	// Do an initial draw and flush (children should now be exposed)
	LogDebug("initializeProgram: Calling initial DrawView() - children should now be exposed")
	actual.DrawView()
	if p.screen != nil {
		p.screen.Flush()
	}

	return p
}


// CanMoveFocus checks if focus can be moved
func (p *TProgramCore) CanMoveFocus() bool {
	return p.deskTop != nil && p.deskTop.GetCurrent() != nil
}


// boilerplate:ExecuteDialog
// func (receiver *Type) ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode {
//     return receiver.executeDialogHelper(receiver, dialog, data)
// }

// ExecuteDialog executes a modal dialog without blocking
// Returns a channel that will receive the result when dialog closes
// This is the idiomatic Go approach - no local event loops!
func (p *TProgramCore) executeDialogHelper(actual TProgram, dialog TView, data interface{}) <-chan CommandCode {
	// Create result channel even if dialog is nil
	if p.deskTop == nil || dialog == nil {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// Set dialog data BEFORE execution (C++ pattern: pD->setData(data))
	if data != nil {
		if dataEx, ok := dialog.(DataExchange); ok {
			dataEx.SetData(data)
		}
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
	p.deskTop.Insert(dialog)

	// Make it active and visible
	dialog.SetState(SfVisible, true)
	dialog.SetState(SfExposed, true)
	p.deskTop.SetCurrent(dialog)

	// Create dialog capture handler using new system
	resultChan := make(chan CommandCode, 1)

	if dialogView, ok := dialog.(*TDialog); ok {
		// Use new DialogCaptureHandler for TDialog types
		dialogHandler := NewTDialogCaptureHandler(p.deskTop, dialogView)
		actual.PushCaptureHandler(dialogHandler)

		// Listen for result and extract data on success
		go func() {
			result := <-dialogHandler.GetResult()

			// Get dialog data AFTER execution if not cancelled (C++ pattern: pD->getData(data))
			if result != CmCancel && data != nil {
				if dataEx, ok := dialog.(DataExchange); ok {
					dataEx.GetData(data)
				}
			}

			// Automatic dialog destruction (C++ pattern: destroy(pD))
			p.deskTop.Remove(dialog)

			// Send result
			resultChan <- result
			close(resultChan)
		}()

		return resultChan
	} else {
		// Fall back to old handler for other view types
		handler := NewModalDialogHandler(dialog, actual)
		actual.PushCapture(dialog)
		actual.PushCapture(handler)

		// Listen for result and extract data on success
		go func() {
			result := <-handler.Result()

			// Get dialog data AFTER execution if not cancelled
			if result != CmCancel && data != nil {
				if dataEx, ok := dialog.(DataExchange); ok {
					dataEx.GetData(data)
				}
			}

			// Automatic dialog destruction
			p.deskTop.Remove(dialog)

			// Send result
			resultChan <- result
			close(resultChan)
		}()

		return resultChan
	}
}

// GetEvent gets the next event
// WHY: Event-driven architecture requires retrieving events in order.
// The queue ensures FIFO processing and prevents event loss.
// HOW: First checks internal queue, then polls platform for new events.
func (p *TProgramCore) getEventHelper(actual TProgram, event *TEvent) {
	// LogDebug("TProgram.GetEvent: Called") // Too verbose

	// Check for queued events first (internal events have priority)
	p.eventQueueMu.Lock()
	if len(p.eventQueue) > 0 {
		// Dequeue from front (FIFO)
		queued := p.eventQueue[0]
		p.eventQueue = p.eventQueue[1:]
		p.eventQueueMu.Unlock()

		LogDebug("TProgram.GetEvent: Found queued event What=%d (source=%v)", queued.Event.What, queued.Source)
		*event = queued.Event
		return
	}
	p.eventQueueMu.Unlock()
	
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

					// Track user events for cascade detection
					// WHY: Tests need to know when all consequences of user input complete
					if isUserEvent(event) {
						p.userEventActive = true
						p.userEventTime = time.Now()
						p.internalEventCount = 0
					}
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
		p.eventQueueOld.GetMouseEvent(e, event)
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
func (p *TProgramCore) pushCaptureHelper(actual TProgram, view TView) {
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
func (p *TProgramCore) popCaptureHelper(actual TProgram) TView {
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
func (p *TProgramCore) routeToCaptureHelper(actual TProgram, event *TEvent) bool {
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
func (p *TProgramCore) peekCaptureHelper(actual TProgram) TView {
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
func (p *TProgramCore) pushCaptureHandlerHelper(actual TProgram, handler TCaptureHandler) {
	if p.captureStack != nil && handler != nil {
		p.captureStack.Push(handler)
	}
}

// PopCaptureHandler pops a capture handler from the stack
// Returns the removed handler, or nil if stack was empty
func (p *TProgramCore) popCaptureHandlerHelper(actual TProgram) TCaptureHandler {
	if p.captureStack == nil {
		return nil
	}
	return p.captureStack.Pop()
}

// GetCaptureStack returns the capture stack for direct manipulation
func (p *TProgramCore) getCaptureStackHelper(actual TProgram) *TCaptureStack {
	return p.captureStack
}

// GetScreen returns the screen instance
func (p *TProgramCore) getScreenHelper(actual TProgram) *TScreen {
	return p.screen
}

// boilerplate:GetMenuBar
// func (receiver *Type) GetMenuBar() *TMenuBar {
//     return receiver.getMenuBarHelper(receiver)
// }

func (p *TProgramCore) getMenuBarHelper(actual TProgram) *TMenuBar {
	return p.menuBar
}

// boilerplate:GetStatusLine
// func (receiver *Type) GetStatusLine() *TStatusLine {
//     return receiver.getStatusLineHelper(receiver)
// }

func (p *TProgramCore) getStatusLineHelper(actual TProgram) *TStatusLine {
	return p.statusLine
}

// boilerplate:GetDeskTop
// func (receiver *Type) GetDeskTop() *TDeskTop {
//     return receiver.getDeskTopHelper(receiver)
// }

func (p *TProgramCore) getDeskTopHelper(actual TProgram) *TDeskTop {
	return p.deskTop
}

// HasModalCapture returns true if there's a modal handler on the stack
// Note: With simplified capture stack, modality is handled by the dialog itself
func (p *TProgramCore) hasModalCaptureHelper(actual TProgram) bool {
	// For now, just check if there's any capture handler
	// In future, might want to check for dialog handlers specifically
	if p.captureStack == nil {
		return false
	}
	return p.captureStack.Depth() > 0
}

// boilerplate:ExecuteModal
// func (receiver *Type) ExecuteModal(dialog *TDialog) CommandCode {
//     return receiver.executeModalHelper(receiver, dialog)
// }

// ExecuteModal executes a dialog modally using the new capture system
// This replaces the old blocking modal loop with capture-based approach
func (p *TProgramCore) executeModalHelper(actual TProgram, dialog *TDialog) CommandCode {
	if dialog == nil {
		return CmCancel
	}

	// Insert dialog into desktop
	p.deskTop.Insert(dialog)

	// Create and push dialog capture handler
	dialogHandler := NewTDialogCaptureHandler(p.deskTop, dialog)
	actual.PushCaptureHandler(dialogHandler)

	// Return immediately - the dialog will handle its own events
	// The result will be available through the handler's result channel
	return CmOK // Placeholder - actual result comes through channel
}

// ClearCapture removes all views from the capture stack
func (p *TProgramCore) clearCaptureHelper(actual TProgram) {
	p.captureStack = nil
}

// HandleEvent handles events for the program
func (p *TProgramCore) handleEventHelper(actual TProgram, event *TEvent) bool {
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

		// Route unhandled EvCommand events to desktop
		// WHY: Commands like CmZoom, CmClose, etc. from status line need to reach active window
		// This matches C++ TProgram behavior where commands flow to focused view
		if p.deskTop != nil {
			LogDebug("TProgram.HandleEvent: Routing EvCommand %d to desktop", event.Message.Command)
			if p.deskTop.HandleEvent(event) {
				return true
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

		// Route other EvKeyDown events to desktop hierarchy
		// WHY: Keyboard events should reach focused controls (buttons, inputs, etc.)
		// This matches C++ TProgram behavior where unhandled events flow to children
		if p.deskTop != nil {
			LogDebug("TProgram.HandleEvent: Routing EvKeyDown to desktop")
			if p.deskTop.HandleEvent(event) {
				return true
			}
		}
	}

	// Handle positional events (mouse events) - route to child views
	// WHY: C++ TProgram delegates to TGroup::handleEvent which routes to views under mouse
	// This is critical for menubar mouse interaction after capture stack is empty
	if event.What&PositionalEvents != 0 {
		LogDebug("TProgram.HandleEvent: Routing positional event (What=%d) to TGroupCore", event.What)
		// Check menubar first if mouse is over it (similar to C++ statusLine handling)
		if p.menuBar != nil && p.menuBar.MouseInView(event.Mouse.Where) {
			LogDebug("TProgram.HandleEvent: Mouse over menubar, routing to menubar")
			if p.menuBar.HandleEvent(event) {
				return true
			}
		}
		// Then check desktop for windows/views
		if p.deskTop != nil {
			LogDebug("TProgram.HandleEvent: Routing to desktop")
			if p.deskTop.HandleEvent(event) {
				return true
			}
		}
	}

	// Default handling - override in derived classes
	return false
}

// Idle is called when no events are pending
// WHY: Components need regular chances to update animations and the registry
// needs maintenance to prevent memory leaks from expired entries.
// HOW: Called from Execute loop when event.What == EvNothing
func (p *TProgramCore) Idle() {
	// Clean expired visual update registrations
	// WHY: Prevents memory leak from entries whose time has passed
	p.cleanExpiredVisualUpdates()

	// Mark user event complete if queue is empty
	// WHY: Event cascades are done when no more internal events queued
	if p.userEventActive && !p.hasQueuedEvents() {
		p.userEventActive = false
	}

	// Note: Components handle their own animations using goroutines/timers.
	// The screen will be flushed automatically on the next GetEvent() call.

	// Application-specific idle processing
	// Override in TApplication for additional idle tasks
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
func (p *TProgramCore) changeBoundsHelper(bounds TRect) {
	LogDebug("TProgram.ChangeBounds: Called with bounds (%d,%d)-(%d,%d)",
		bounds.A.X, bounds.A.Y, bounds.B.X, bounds.B.Y)

	// First update our own bounds
	p.TGroupCore.changeBoundsHelper(bounds)
	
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
	p.changeBoundsHelper(newBounds)
	
	// Note: The embedding type should handle state changes and redraw
	// This core method just handles the layout changes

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
// WHY: Components generate internal events via PutEvent to communicate.
// Using a queue prevents event loss when multiple events are generated
// before the event loop can process them.
// HOW: Events are appended to queue with metadata about their source.
// GOTCHA: Always pass events by pointer to avoid unnecessary copies.
func (p *TProgramCore) putEventHelper(actual TProgram, event *TEvent) {
	LogDebug("TProgram.PutEvent: Queueing event What=%d, Command=%d", event.What, event.Message.Command)

	p.eventQueueMu.Lock()
	defer p.eventQueueMu.Unlock()

	// Determine event source - if we're processing a user event,
	// this is an internal event generated as part of that cascade
	source := EventFromInternal
	if p.userEventActive {
		p.internalEventCount++
	}

	// Add to queue with metadata
	p.eventQueue = append(p.eventQueue, QueuedEvent{
		Event:    *event,
		QueuedAt: time.Now(),
		Source:   source,
	})
}

// isUserEvent determines if an event came from user input (terminal/test)
// WHY: Distinguishing user vs internal events enables tracking event cascades
func isUserEvent(event *TEvent) bool {
	switch event.What {
	case EvKeyDown, EvMouseDown, EvMouseUp, EvMouseMove, EvMouseWheel:
		return true
	default:
		return false
	}
}

// hasQueuedEvents checks if there are events in the queue (thread-safe)
func (p *TProgramCore) hasQueuedEvents() bool {
	p.eventQueueMu.Lock()
	defer p.eventQueueMu.Unlock()
	return len(p.eventQueue) > 0
}

// EventAvail checks if an event is available
func (p *TProgramCore) EventAvail() bool {
	// Check if we have events in the queue
	p.eventQueueMu.Lock()
	hasEvents := len(p.eventQueue) > 0
	p.eventQueueMu.Unlock()

	if hasEvents {
		return true
	}

	// Also check if platform has events
	if p.screen != nil && p.screen.HasPendingEvent() {
		return true
	}

	return false
}

// Run runs the main event loop
func (p *TProgramCore) runHelper(actual TProgram) {
	defer p.shutDownCore()
	actual.Execute()
}

// Execute runs the modal event loop
func (p *TProgramCore) executeHelper(actual TProgram) uint16 {
	var event TEvent

	for p.EndState == 0 {
		LogDebug("TProgramCore.executeHelper: calling GetEvent")
		actual.GetEvent(&event)
		LogDebug("TProgramCore.executeHelper: got event What=%d", event.What)

		if event.What != EvNothing {
			// Route to capture stack first (modal dialogs, menus, etc.)
			LogDebug("TProgramCore.executeHelper: routing event What=%d", event.What)
			if !actual.RouteToCapture(&event) {
				// If not handled by capture stack, use normal routing
				LogDebug("TProgramCore.executeHelper: event not captured, routing to HandleEvent")
				actual.HandleEvent(&event)
			} else {
				LogDebug("TProgramCore.executeHelper: event was handled by capture")
			}
		}

		// Handle idle processing when no events
		if event.What == EvNothing {
			LogDebug("TProgramCore.executeHelper: no events, calling Idle()")
			actual.Idle()
			// Add small delay to prevent busy loop when no events
			// This prevents continuous redrawing
			time.Sleep(10 * time.Millisecond)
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
		p.deskTop.Insert(window)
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

// ============================================================================
// Visual Update Registry - Animation Coordination System
// ============================================================================

// RegisterPendingVisualUpdate registers that a visual update will occur after a delay.
//
// WHY: Components need to schedule future visual changes (e.g., button release animation)
// without blocking the event loop. The registry allows the testing framework to know
// when all visual consequences of user input are complete.
//
// HOW: Updates are tracked by ID with scheduled times. Components receive a handle
// to cancel if destroyed. The event loop cleans expired entries automatically.
//
// GOTCHA: Handles become invalid if component is destroyed - always cancel in Destroy()
//
// TODO: Consider batching multiple updates scheduled for the same time
func (p *TProgramCore) RegisterPendingVisualUpdate(delay time.Duration, description string) VisualUpdateHandle {
	p.visualUpdateMu.Lock()
	defer p.visualUpdateMu.Unlock()

	id := p.nextVisualUpdateID
	p.nextVisualUpdateID++

	scheduledTime := time.Now().Add(delay)
	update := PendingVisualUpdate{
		ID:           id,
		ScheduledFor: scheduledTime,
		Description:  description,
		Component:    getCallerInfo(), // For debugging
	}

	p.pendingVisualUpdates[id] = update

	return VisualUpdateHandle{
		id:         id,
		expireTime: scheduledTime,
	}
}

// CancelVisualUpdate cancels a pending visual update
// WHY: Components may be destroyed before their animations complete
func (p *TProgramCore) CancelVisualUpdate(handle VisualUpdateHandle) {
	p.visualUpdateMu.Lock()
	defer p.visualUpdateMu.Unlock()
	delete(p.pendingVisualUpdates, handle.id)
}

// HasPendingVisualUpdates checks if any visual updates are pending
// WHY: Testing framework needs to know if animations are still running
func (p *TProgramCore) HasPendingVisualUpdates() bool {
	p.visualUpdateMu.Lock()
	defer p.visualUpdateMu.Unlock()

	now := time.Now()
	for _, update := range p.pendingVisualUpdates {
		if update.ScheduledFor.After(now) {
			return true
		}
	}
	return false
}

// GetNextVisualUpdateTime returns when the next visual update is scheduled
// WHY: Tests can wait exactly until the next update instead of arbitrary sleeps
func (p *TProgramCore) GetNextVisualUpdateTime() (time.Time, bool) {
	p.visualUpdateMu.Lock()
	defer p.visualUpdateMu.Unlock()

	var earliest time.Time
	found := false
	now := time.Now()

	for _, update := range p.pendingVisualUpdates {
		if update.ScheduledFor.After(now) {
			if !found || update.ScheduledFor.Before(earliest) {
				earliest = update.ScheduledFor
				found = true
			}
		}
	}

	return earliest, found
}

// cleanExpiredVisualUpdates removes visual updates whose time has passed
// WHY: Prevents memory leak from accumulating expired entries
// HOW: Called during idle processing to maintain the registry
func (p *TProgramCore) cleanExpiredVisualUpdates() {
	p.visualUpdateMu.Lock()
	defer p.visualUpdateMu.Unlock()

	now := time.Now()
	for id, update := range p.pendingVisualUpdates {
		if update.ScheduledFor.Before(now) {
			delete(p.pendingVisualUpdates, id)
		}
	}
}

// GetEventDiagnostics returns comprehensive event system state for testing
// WHY: Visual tests need all this information to determine true application stability
func (p *TProgramCore) GetEventDiagnostics() EventDiagnostics {
	nextUpdate, hasUpdate := p.GetNextVisualUpdateTime()

	// Calculate capture stack depth
	captureDepth := 0
	modalActive := false
	if p.captureStack != nil {
		captureDepth = p.captureStack.Depth()
		modalActive = captureDepth > 0
	}

	return EventDiagnostics{
		UserEventActive:      p.userEventActive,
		TimeSinceUserEvent:   time.Since(p.userEventTime),
		InternalEventCount:   p.internalEventCount,
		EventQueueDepth:      len(p.eventQueue), // Note: not thread-safe but ok for diagnostics
		PendingVisualUpdates: hasUpdate,
		NextVisualUpdateTime: nextUpdate,
		VisualUpdateCount:    len(p.pendingVisualUpdates),
		CaptureStackDepth:    captureDepth,
		ModalActive:          modalActive,
	}
}

// getCallerInfo returns information about the calling component for debugging
func getCallerInfo() string {
	// Simple implementation - could be enhanced with runtime.Caller
	return "component"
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