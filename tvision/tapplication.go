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
	*TSubsystemsInit // Pointer embedding
	*TProgramCore    // Embed the core directly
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

	// Create program core with init functions
	progCore := NewTProgramCore(screen, initStatusLine, initMenuBar, initDeskTop)

	// Create application with pointer embedding
	app := &TApplication{
		TSubsystemsInit: subsystems,
		TProgramCore:    progCore,
	}

	return app
}

// Suspend suspends the application (switches away from terminal)
func (app *TApplication) Suspend() {
	// Save terminal state
	// Clear screen
	// Restore original terminal mode
	// This will be implemented with platform layer
	
	// Call base implementation
	app.TProgramCore.Suspend()
}

// Resume resumes the application (switches back to terminal)
func (app *TApplication) Resume() {
	// Restore terminal state
	// Redraw screen
	// This will be implemented with platform layer
	
	// Call base implementation
	app.TProgramCore.Resume()
	
	// Redraw everything
	if app.deskTop != nil {
		DrawView(app.deskTop)
	}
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
	r.A.Y = 1                  // Skip menu bar
	r.B.Y = r.B.Y - 1          // Skip status line
	return r
}

// HandleEvent handles application-level events
func (app *TApplication) HandleEvent(event *TEvent) bool {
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
	
	// Pass to base program
	return app.TProgramCore.HandleEvent(event)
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