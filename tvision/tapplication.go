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
	*TSubsystemsInit
	*TProgram
}

// NewTApplication creates a new application instance with optional custom init functions
// Pass nil to use defaults, or provide a ProgramInitFuncs struct with custom functions
func NewTApplication(customInit *ProgramInitFuncs) *TApplication {
	app := &TApplication{
		TSubsystemsInit: NewTSubsystemsInit(),
		TProgram:        NewTProgram(customInit),
	}
	
	// Set the global application instance
	app.Application = app.TProgram
	
	// No Self pointer needed!
	
	return app
}

// Suspend suspends the application (switches away from terminal)
func (app *TApplication) Suspend() {
	// Save terminal state
	// Clear screen
	// Restore original terminal mode
	// This will be implemented with platform layer
	
	// Call base implementation
	app.TProgram.Suspend()
}

// Resume resumes the application (switches back to terminal)
func (app *TApplication) Resume() {
	// Restore terminal state
	// Redraw screen
	// This will be implemented with platform layer
	
	// Call base implementation
	app.TProgram.Resume()
	
	// Redraw everything
	if app.DeskTop != nil {
		DrawView(app.DeskTop)
	}
}

// Cascade arranges windows in cascade layout
func (app *TApplication) Cascade() {
	if app.DeskTop != nil {
		cascadeBounds := app.GetTileRect()
		app.DeskTop.Cascade(cascadeBounds)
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
	if app.DeskTop != nil {
		return app.DeskTop.GetExtent()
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
			if app.DeskTop != nil {
				// Close all windows
				app.DeskTop.ForEach(func(view TView) {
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
	return app.TProgram.HandleEvent(event)
}

// Tile arranges windows in tile layout
func (app *TApplication) Tile() {
	if app.DeskTop != nil {
		tileBounds := app.GetTileRect()
		app.DeskTop.Tile(tileBounds)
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