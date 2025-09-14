package platform

import "time"

// TerminalInterface defines the common interface for both real and test terminals
type TerminalInterface interface {
	// Initialization
	Init() error
	Shutdown()
	
	// Screen operations
	Clear()
	Refresh()
	GetScreenSize() (width, height int)
	
	// Drawing operations
	DrawCell(x, y int, ch rune, fg, bg Color)
	
	// Cursor operations
	SetCursorPos(x, y int)
	SetCursorStyle(style CursorStyle)
	
	// Input operations
	PollEvent() interface{}
	HasPendingEvent() bool
	
	// For test terminals only (will return nil for real terminals)
	AsTestTerminal() *TestTerminal
}

// CursorStyle is already defined in platform.go

// TestTerminalAdapter adapts TestTerminal to TerminalInterface
type TestTerminalAdapter struct {
	*TestTerminal
}

// Init initializes the test terminal (no-op)
func (t *TestTerminalAdapter) Init() error {
	return nil
}

// Shutdown shuts down the test terminal
func (t *TestTerminalAdapter) Shutdown() {
	t.Close()
}

// Clear clears the terminal
func (t *TestTerminalAdapter) Clear() {
	t.TestTerminal.Clear()
}

// Refresh refreshes the display
func (t *TestTerminalAdapter) Refresh() {
	t.Flush()
}

// GetScreenSize returns the terminal size
func (t *TestTerminalAdapter) GetScreenSize() (width, height int) {
	return t.Size()
}

// DrawCell draws a cell at the given position
func (t *TestTerminalAdapter) DrawCell(x, y int, ch rune, fg, bg Color) {
	t.SetCell(x, y, ch, fg, bg, 0)
}

// SetCursorPos sets the cursor position
func (t *TestTerminalAdapter) SetCursorPos(x, y int) {
	t.SetCursor(x, y)
}

// SetCursorStyle sets the cursor style
func (t *TestTerminalAdapter) SetCursorStyle(style CursorStyle) {
	t.ShowCursor(style != CursorNone)
}

// PollEvent polls for events (adapter to match interface)
func (t *TestTerminalAdapter) PollEvent() interface{} {
	// Use a longer timeout for test terminals to allow async event delivery
	// This is needed for modal operations like DragView that expect events
	// to arrive asynchronously (like from a real terminal)
	return t.WaitForEvent(100 * time.Millisecond)
}

// HasPendingEvent checks if there are pending events
func (t *TestTerminalAdapter) HasPendingEvent() bool {
	// Check if we have events in the queue
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.eventIndex < len(t.eventQueue)
}

// AsTestTerminal returns the underlying TestTerminal
func (t *TestTerminalAdapter) AsTestTerminal() *TestTerminal {
	return t.TestTerminal
}

// NewTestTerminalAdapter creates a new test terminal adapter
func NewTestTerminalAdapter(width, height int) *TestTerminalAdapter {
	return &TestTerminalAdapter{
		TestTerminal: NewTestTerminal(width, height),
	}
}

// AsTestTerminal returns nil for real terminals
func (t *Terminal) AsTestTerminal() *TestTerminal {
	return nil
}

// Note: Terminal already implements HasPendingEvent() in platform.go