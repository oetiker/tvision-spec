package tvision

// TSubsystemsInit initializes subsystems before TProgram initialization
type TSubsystemsInit struct {
	// Subsystem initialization logic
	initialized bool
}

// NewTSubsystemsInit creates a new subsystems initializer
func NewTSubsystemsInit() *TSubsystemsInit {
	s := &TSubsystemsInit{
		initialized: true,
	}
	// Initialize platform subsystems here
	// This includes terminal setup, signal handlers, etc.
	return s
}

// TApplication is the main application class
type TApplication struct {
	TProgramCore     // Value embedding for consistency with TViewCore pattern (MUST be first for inheritance)
	*TSubsystemsInit // Pointer embedding for subsystems (can stay as pointer)
}

// NewTApplication creates a new application instance with init functions
// This matches the C++ TProgInit constructor pattern where functions are passed directly
func NewTApplication(
	screen *TScreen,
	initStatusLine func(bounds TRect) *TStatusLine,
	initMenuBar func(bounds TRect) *TMenuBar,
	initDeskTop func(bounds TRect) *TDeskTop,
) *TApplication {
	// Initialize subsystems first (matches C++ order)
	subsystems := NewTSubsystemsInit()

	// Create application with value embedding
	app := &TApplication{
		TProgramCore:    *NewTProgramCore(screen, initStatusLine, initMenuBar, initDeskTop),
		TSubsystemsInit: subsystems,
	}

	// Now initialize the program with the actual TApplication
	initializeProgram(app, &app.TProgramCore)

	return app
}

// suspendHelper suspends the application (switches away from terminal)
// Overrides TProgramCore.suspendHelper to handle terminal state
func (app *TApplication) suspendHelper(actual TProgram) {
	// Save terminal state
	// Clear screen
	// Restore original terminal mode
	// This will be implemented with platform layer

	// Base implementation is empty (no need to call)
}

// resumeHelper resumes the application (switches back to terminal)
// Overrides TProgramCore.resumeHelper to handle terminal state
func (app *TApplication) resumeHelper(actual TProgram) {
	// Restore terminal state
	// Redraw screen
	// This will be implemented with platform layer

	// Redraw everything
	if app.deskTop != nil {
		app.deskTop.DrawView()
	}

	// Base implementation is empty (no need to call)
}

// Cascade arranges windows in cascade layout
func (app *TApplication) Cascade() {
	if app.deskTop != nil {
		cascadeBounds := app.GetTileRect()
		app.deskTop.Cascade(cascadeBounds)
	}
}

// DosShell temporarily exits to shell
func (app *TApplication) DosShell() {
	// Suspend application
	app.Suspend()

	// Write shell message
	app.WriteShellMsg()

	// Execute shell
	// This would spawn a shell process in a real implementation

	// Resume application
	app.Resume()
}

// GetTileRect returns the rectangle for tiling windows
func (app *TApplication) GetTileRect() TRect {
	// Get desktop bounds for tiling
	if app.deskTop != nil {
		return app.deskTop.GetExtent()
	}

	// Default to screen bounds minus menu and status line
	r := app.GetBounds()
	r.A.Y = 1         // Skip menu bar
	r.B.Y = r.B.Y - 1 // Skip status line
	return r
}

// HandleEvent handles application-level events
func (app *TApplication) handleEventHelper(actual TView, event *TEvent) bool {
	LogDebug("TApplication.HandleEvent: Got event What=%d", event.What)
	if event.What == EvKeyDown {
		LogDebug("TApplication.HandleEvent: EvKeyDown, KeyCode=%d, about to call handleEventHelper",
			event.KeyDown.KeyCode)
	}

	// First handle application-specific commands
	if event.What == EvCommand {
		switch event.Message.Command {
		case HcTile:
			app.Tile()
			event.Clear()
			return true

		case HcCascade:
			app.Cascade()
			event.Clear()
			return true

		case HcDosShell:
			app.DosShell()
			event.Clear()
			return true

		case HcCloseAll:
			if app.deskTop != nil {
				// Close all windows
				app.deskTop.ForEach(func(view TView) {
					if window, ok := view.(*TWindow); ok {
						message := NewMessage(CmClose, window)
						window.PutEvent(&message)
					}
				})
			}
			event.Clear()
			return true
		}
	}

	// Delegate to TProgramCore for remaining events
	return app.TProgramCore.handleEventHelper(app, event)
}

// Tile arranges windows in tile layout
func (app *TApplication) Tile() {
	if app.deskTop != nil {
		tileBounds := app.GetTileRect()
		app.deskTop.Tile(tileBounds)
	}
}

// WriteShellMsg writes the shell exit message
func (app *TApplication) WriteShellMsg() {
	// Write message about returning to application
	// This would write to stdout in a real implementation
	// For example: "Type EXIT to return to application..."
}

// ============ TApplication Helper Functions ============
// These functions help access TApplication-specific components

// GetApplication traverses the owner chain to find the TApplication instance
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

// GetScreen traverses the owner chain to find the screen
// This is TApplication-specific
func GetScreen(v TView) *TScreen {
	app := GetApplication(v)
	if app != nil {
		return app.screen
	}
	return nil
}

// Helper function to create a message event
func NewMessage(command uint16, infoPtr interface{}) TEvent {
	event := TEvent{
		What: EvCommand,
		Message: MessageEvent{
			Command: command,
			InfoPtr: infoPtr,
		},
	}
	return event
}

// ShutDown implements TView interface
func (app *TApplication) shutDownHelper(actual TView) {
	// Remove components in reverse order
	if app.statusLine != nil {
		app.Remove(app.statusLine)
	}
	if app.menuBar != nil {
		app.Remove(app.menuBar)
	}
	if app.deskTop != nil {
		app.Remove(app.deskTop)
	}

	// Perform core shutdown
	app.shutDownCore()

	// Call helper
	app.TViewCore.shutDownHelper(app)
}
