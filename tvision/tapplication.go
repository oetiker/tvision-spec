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
		app.deskTop.DrawView()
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

// ============ TApplication forced implementations ============

// SetState implements TView interface
func (app *TApplication) SetState(flags StateFlags, enable bool) {
	app.setStateGroupHelper(app, flags, enable)
}

// Focus implements TView interface
func (app *TApplication) Focus() bool {
	return app.focusHelper(app)
}

// Locate implements TView interface
func (app *TApplication) Locate(bounds TRect) {
	app.locateHelper(app, bounds)
}

// DragView implements TView interface
func (app *TApplication) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	app.dragViewHelper(app, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (app *TApplication) Show() {
	app.showHelper(app)
}

// Hide implements TView interface
func (app *TApplication) Hide() {
	app.hideHelper(app)
}

// BlockCursor implements TView interface
func (app *TApplication) BlockCursor() {
	app.blockCursorHelper(app)
}

// NormalCursor implements TView interface
func (app *TApplication) NormalCursor() {
	app.normalCursorHelper(app)
}

// ShutDown implements TView interface
func (app *TApplication) ShutDown() {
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
	app.shutDownHelper(app)
}

// Remove implements TGroup interface
func (app *TApplication) Remove(view TView) {
	app.removeHelper(app, view)
}

// InsertBefore implements TGroup interface
func (app *TApplication) InsertBefore(view, before TView) {
	app.insertBeforeHelper(app, view, before)
}

// Unlock implements TGroup interface
func (app *TApplication) Unlock() {
	app.unlockHelper(app)
}


// MakeFirst implements TView interface
func (app *TApplication) MakeFirst() {
	app.makeFirstHelper(app)
}

// PutInFrontOf implements TView interface
func (app *TApplication) PutInFrontOf(target TView) {
	app.putInFrontOfHelper(app, target)
}

// Insert implements TGroup interface
func (app *TApplication) Insert(view TView) {
	app.insertHelper(app, view)
}

// Select implements TView interface
func (app *TApplication) Select(mode SelectMode) {
	app.selectWithHierarchy(app, mode)
}

// Draw implements TView interface
func (app *TApplication) Draw() {
	app.drawHelper(app)
}

// DrawSubViews implements TGroup interface
func (app *TApplication) DrawSubViews(start, end TView) {
	app.drawSubViewsHelper(app, start, end)
}

// Redraw implements TGroup interface
func (app *TApplication) Redraw() {
	app.redrawHelper(app)
}

// ResetCurrent implements TGroup interface
func (app *TApplication) ResetCurrent() {
	app.resetCurrentHelper(app)
}

// PrevView implements TView interface
func (app *TApplication) PrevView() TView {
	return app.prevViewHelper(app)
}