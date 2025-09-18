// Package contracts defines the application controller contract
package contracts

// TApplication defines the main application contract
type TApplication interface {
	// Lifecycle
	Init() error              // Initialize application
	Run() error               // Run main event loop
	Suspend()                 // Suspend to shell
	Resume()                  // Resume from shell
	Shutdown()                // Clean shutdown
	
	// View management
	GetDesktop() TGroup       // Get desktop container
	GetMenuBar() TView        // Get menu bar
	GetStatusLine() TView     // Get status line
	SetMenuBar(menu TView)    // Set menu bar
	SetStatusLine(status TView) // Set status line
	
	// Event management
	GetEvent() *TEvent        // Get next event (blocking)
	PutEvent(event *TEvent)   // Put event in queue
	ClearEvents()             // Clear event queue
	Idle()                    // Called when no events
	
	// Capture management (implements CaptureManager)
	PushCapture(view TView) error
	PopCapture() (TView, error)
	PeekCapture() TView
	ClearCaptures()
	GetCaptureDepth() int
	IsCapturing(view TView) bool
	GetCaptureStack() []TView
	RouteToCapture(event *TEvent) bool
	
	// Modal execution
	ExecuteModal(dialog TView) uint16 // Show modal, return result
	
	// Drawing
	Redraw()                  // Force full redraw
	UpdateScreen()            // Update changed regions
}

// ApplicationState tracks application state
type ApplicationState int

const (
	StateInitializing ApplicationState = iota
	StateRunning
	StateSuspended
	StateShuttingDown
)

// ModalResult standard modal dialog results  
type ModalResult uint16

const (
	ModalOK ModalResult = iota
	ModalCancel
	ModalYes
	ModalNo
	ModalAbort
	ModalRetry
	ModalIgnore
)

// ApplicationConfig configures application behavior
type ApplicationConfig struct {
	DoubleClickTime   int  // Milliseconds for double-click
	AutoScreenUpdate  bool // Auto update after events
	MouseEnabled      bool // Enable mouse support
	ColorMode         int  // Color mode (mono, 16, 256, true)
	ShadowsEnabled    bool // Draw shadows for windows
}