package platform

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"os"
	"github.com/gdamore/tcell/v2"
)

// logDebug logs debug messages if TVISION_DEBUG is set
func logDebug(format string, args ...interface{}) {
	if os.Getenv("TVISION_DEBUG") != "" {
		fmt.Printf("[DEBUG] " + format + "\n", args...)
	}
}

// Cell represents a single character cell on the terminal
type Cell struct {
	Rune       rune
	Foreground Color
	Background Color
	Attributes uint32
}

// Event types for the test terminal
type EventType int

const (
	EventKey EventType = iota
	EventMouse
	EventResize
)

// Event represents a terminal event
type Event struct {
	Type      EventType
	Key       KeyEvent
	Mouse     MouseEvent
	NewWidth  int
	NewHeight int
}

// KeyEvent represents a keyboard event
type KeyEvent struct {
	Code uint16
	Rune rune
	Alt  bool
	Ctrl bool
}

// MouseEvent represents a mouse event
type MouseEvent struct {
	X, Y    int
	Buttons uint8
	Type    MouseEventType
}

type MouseEventType int

const (
	MousePress MouseEventType = iota
	MouseRelease
	MouseDrag
	MouseMove
)

// Snapshot represents a captured state of the terminal
type Snapshot struct {
	TestName   string
	StepName   string
	Width      int
	Height     int
	Content    [][]Cell
	CursorX    int
	CursorY    int
	CursorVisible bool
	Timestamp  time.Time
}

// TestTerminal implements a mock terminal for testing
type TestTerminal struct {
	mu sync.Mutex
	
	// Screen state
	buffer        [][]Cell
	width         int
	height        int
	cursorX       int
	cursorY       int
	cursorVisible bool
	
	// Event simulation
	eventQueue    []tcell.Event  // Store tcell events directly
	eventIndex    int
	eventWaitChan chan struct{}
	lastEventTime time.Time  // Track when last event was delivered
	eventThrottle time.Duration // Minimum time between events (simulates real input rate)
	
	// Snapshot management
	snapshots     []Snapshot
	
	// State tracking
	running       bool
	updateChan    chan struct{}
}

// NewTestTerminal creates a new test terminal
func NewTestTerminal(width, height int) *TestTerminal {
	t := &TestTerminal{
		width:         width,
		height:        height,
		buffer:        make([][]Cell, height),
		cursorVisible: true,
		eventQueue:    make([]tcell.Event, 0),
		eventWaitChan: make(chan struct{}, 1),
		snapshots:     make([]Snapshot, 0),
		updateChan:    make(chan struct{}, 1),
		running:       true,
		eventThrottle: 20 * time.Millisecond, // Realistic human input rate
		lastEventTime: time.Now().Add(-100 * time.Millisecond), // Start with no throttle
	}
	
	// Initialize buffer with empty cells
	for y := 0; y < height; y++ {
		t.buffer[y] = make([]Cell, width)
		for x := 0; x < width; x++ {
			t.buffer[y][x] = Cell{Rune: ' '}
		}
	}
	
	return t
}

// Size returns the terminal dimensions
func (t *TestTerminal) Size() (width, height int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.width, t.height
}

// SetSize changes the terminal dimensions
func (t *TestTerminal) SetSize(width, height int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	// Create new buffer
	newBuffer := make([][]Cell, height)
	for y := 0; y < height; y++ {
		newBuffer[y] = make([]Cell, width)
		for x := 0; x < width; x++ {
			// Copy existing content if within bounds
			if y < t.height && x < t.width {
				newBuffer[y][x] = t.buffer[y][x]
			} else {
				newBuffer[y][x] = Cell{Rune: ' '}
			}
		}
	}
	
	t.width = width
	t.height = height
	t.buffer = newBuffer
	
	// Queue resize event
	resizeEvent := tcell.NewEventResize(width, height)
	t.eventQueue = append(t.eventQueue, resizeEvent)
	
	// Signal event available
	select {
	case t.eventWaitChan <- struct{}{}:
	default:
	}
}

// SetCell sets a cell at the given position
func (t *TestTerminal) SetCell(x, y int, r rune, fg, bg Color, attr uint32) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if x >= 0 && x < t.width && y >= 0 && y < t.height {
		t.buffer[y][x] = Cell{
			Rune:       r,
			Foreground: fg,
			Background: bg,
			Attributes: attr,
		}
	}
}

// GetCell returns the cell at the given position
func (t *TestTerminal) GetCell(x, y int) (Cell, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if x >= 0 && x < t.width && y >= 0 && y < t.height {
		return t.buffer[y][x], true
	}
	return Cell{}, false
}

// Clear clears the terminal screen
func (t *TestTerminal) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	for y := 0; y < t.height; y++ {
		for x := 0; x < t.width; x++ {
			t.buffer[y][x] = Cell{Rune: ' '}
		}
	}
}

// SetCursor sets the cursor position
func (t *TestTerminal) SetCursor(x, y int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	t.cursorX = x
	t.cursorY = y
}

// GetCursor returns the cursor position
func (t *TestTerminal) GetCursor() (x, y int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cursorX, t.cursorY
}

// ShowCursor shows or hides the cursor
func (t *TestTerminal) ShowCursor(visible bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cursorVisible = visible
}

// Flush simulates flushing the screen buffer (no-op for test terminal)
func (t *TestTerminal) Flush() {
	// Trigger update notification
	select {
	case t.updateChan <- struct{}{}:
	default:
	}
}

// QueueKeyEvent adds a keyboard event to the queue
func (t *TestTerminal) QueueKeyEvent(code uint32, r rune, alt, ctrl bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	logDebug("TestTerminal.QueueKeyEvent: Queuing key event code=%d, rune=%c", code, r)
	
	// Create tcell key event
	var key tcell.Key
	var mods tcell.ModMask
	
	// Handle tvision's new encoding: modifiers in upper 16 bits
	if code&0xFFFF0000 != 0 {
		// Extract modifiers from upper 16 bits
		if code&0x00010000 != 0 { // KbModShift
			mods |= tcell.ModShift
		}
		if code&0x00020000 != 0 { // KbModCtrl
			mods |= tcell.ModCtrl
		}
		if code&0x00040000 != 0 { // KbModAlt
			mods |= tcell.ModAlt
		}
		if code&0x00080000 != 0 { // KbModMeta
			mods |= tcell.ModMeta
		}
		// Extract base key from lower 16 bits
		key = tcell.Key(code & 0xFFFF)
	} else {
		// Regular key or tcell key code, just cast
		key = tcell.Key(code)
	}
	
	// Add any additional modifiers passed as parameters
	if alt {
		mods |= tcell.ModAlt
	}
	if ctrl {
		mods |= tcell.ModCtrl
	}
	
	// Create the tcell event
	// If we have a character key but no rune, set the rune and use KeyRune
	if r == 0 && key >= 0 && key <= 127 && key != tcell.KeyRune {
		r = rune(key)
		key = tcell.KeyRune // Character keys should use KeyRune
	}
	keyEvent := tcell.NewEventKey(key, r, mods)
	t.eventQueue = append(t.eventQueue, keyEvent)
	
	logDebug("TestTerminal.QueueKeyEvent: Queue now has %d events", len(t.eventQueue))
	
	// Signal event available
	select {
	case t.eventWaitChan <- struct{}{}:
	default:
	}
}

// QueueMouseEvent adds a mouse event to the queue
func (t *TestTerminal) QueueMouseEvent(x, y int, buttons uint8, eventType MouseEventType) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	logDebug("TestTerminal.QueueMouseEvent: Queuing mouse event at (%d,%d), buttons=%d, type=%v", x, y, buttons, eventType)
	
	// Convert our mouse event to tcell mouse event
	var tcellButtons tcell.ButtonMask
	
	// Map button flags 
	if buttons&1 != 0 {  // Left button
		tcellButtons |= tcell.Button1
	}
	if buttons&2 != 0 {  // Right button  
		tcellButtons |= tcell.Button2
	}
	if buttons&4 != 0 {  // Middle button
		tcellButtons |= tcell.Button3
	}
	
	// Note: tcell handles motion differently - drag events are just 
	// regular mouse events with buttons pressed during movement
	
	// Create the tcell mouse event
	mouseEvent := tcell.NewEventMouse(x, y, tcellButtons, tcell.ModNone)
	t.eventQueue = append(t.eventQueue, mouseEvent)
	
	logDebug("TestTerminal.QueueMouseEvent: Queue now has %d events", len(t.eventQueue))
	
	// Signal event available
	select {
	case t.eventWaitChan <- struct{}{}:
	default:
	}
}

// PollEvent returns the next tcell event if available, or nil
// Events are throttled to simulate realistic input timing
func (t *TestTerminal) PollEvent() tcell.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	logDebug("TestTerminal.PollEvent: Called, eventIndex=%d, queueLen=%d", t.eventIndex, len(t.eventQueue))
	
	if t.eventIndex < len(t.eventQueue) {
		// Check if enough time has passed since last event
		timeSinceLastEvent := time.Since(t.lastEventTime)
		logDebug("TestTerminal.PollEvent: timeSinceLastEvent=%v, eventThrottle=%v", timeSinceLastEvent, t.eventThrottle)
		if timeSinceLastEvent < t.eventThrottle {
			// Not enough time has passed, don't deliver event yet
			logDebug("TestTerminal.PollEvent: Event throttled, need to wait %v more", t.eventThrottle - timeSinceLastEvent)
			return nil
		}
		
		event := t.eventQueue[t.eventIndex]
		t.eventIndex++
		t.lastEventTime = time.Now()
		logDebug("TestTerminal.PollEvent: Delivering event %d of %d: Type=%T", t.eventIndex, len(t.eventQueue), event)
		return event
	}
	logDebug("TestTerminal.PollEvent: No events in queue")
	return nil
}

// WaitForEvent waits for the next event or timeout
func (t *TestTerminal) WaitForEvent(timeout time.Duration) tcell.Event {
	// First check if we have an event already (respecting throttle)
	if event := t.PollEvent(); event != nil {
		return event
	}
	
	// Calculate how long to wait for throttle
	t.mu.Lock()
	timeSinceLastEvent := time.Since(t.lastEventTime)
	throttleWait := t.eventThrottle - timeSinceLastEvent
	hasEvents := t.eventIndex < len(t.eventQueue)
	t.mu.Unlock()
	
	// If we have events but need to wait for throttle
	if hasEvents && throttleWait > 0 {
		if throttleWait > timeout {
			throttleWait = timeout
		}
		time.Sleep(throttleWait)
		return t.PollEvent()
	}
	
	// Wait for new event or timeout
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	
	select {
	case <-t.eventWaitChan:
		return t.PollEvent()
	case <-timer.C:
		// Try one more time in case an event arrived
		return t.PollEvent()
	}
}

// HasPendingEvents returns true if there are events waiting to be delivered
func (t *TestTerminal) HasPendingEvents() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.eventIndex < len(t.eventQueue)
}

// ClearEventQueue removes all pending events
func (t *TestTerminal) ClearEventQueue() {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	t.eventQueue = t.eventQueue[:0]
	t.eventIndex = 0
}

// CaptureSnapshot captures the current terminal state
func (t *TestTerminal) CaptureSnapshot(testName, stepName string) Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	// Deep copy the buffer
	content := make([][]Cell, t.height)
	for y := 0; y < t.height; y++ {
		content[y] = make([]Cell, t.width)
		copy(content[y], t.buffer[y])
	}
	
	snapshot := Snapshot{
		TestName:      testName,
		StepName:      stepName,
		Width:         t.width,
		Height:        t.height,
		Content:       content,
		CursorX:       t.cursorX,
		CursorY:       t.cursorY,
		CursorVisible: t.cursorVisible,
		Timestamp:     time.Now(),
	}
	
	t.snapshots = append(t.snapshots, snapshot)
	return snapshot
}

// GetScreenText returns the screen content as text lines
func (t *TestTerminal) GetScreenText() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	lines := make([]string, t.height)
	for y := 0; y < t.height; y++ {
		var sb strings.Builder
		for x := 0; x < t.width; x++ {
			r := t.buffer[y][x].Rune
			if r == 0 {
				r = ' '
			}
			sb.WriteRune(r)
		}
		lines[y] = strings.TrimRight(sb.String(), " ")
	}
	return lines
}

// GetScreenLine returns a specific line of screen content
func (t *TestTerminal) GetScreenLine(y int) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if y < 0 || y >= t.height {
		return ""
	}
	
	var sb strings.Builder
	for x := 0; x < t.width; x++ {
		r := t.buffer[y][x].Rune
		if r == 0 {
			r = ' '
		}
		sb.WriteRune(r)
	}
	return strings.TrimRight(sb.String(), " ")
}

// FindText searches for text on the screen
func (t *TestTerminal) FindText(text string) (x, y int, found bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	for y := 0; y < t.height; y++ {
		line := ""
		for x := 0; x < t.width; x++ {
			r := t.buffer[y][x].Rune
			if r == 0 {
				r = ' '
			}
			line += string(r)
		}
		if idx := strings.Index(line, text); idx >= 0 {
			return idx, y, true
		}
	}
	return -1, -1, false
}

// Close shuts down the test terminal
func (t *TestTerminal) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if !t.running {
		return // Already closed
	}
	
	t.running = false
	close(t.eventWaitChan)
	close(t.updateChan)
}

// ToText converts a snapshot to text representation
func (s *Snapshot) ToText() string {
	var sb strings.Builder
	
	sb.WriteString("=== SNAPSHOT ===\n")
	sb.WriteString(fmt.Sprintf("Test: %s\n", s.TestName))
	sb.WriteString(fmt.Sprintf("Step: %s\n", s.StepName))
	sb.WriteString(fmt.Sprintf("Size: %dx%d\n", s.Width, s.Height))
	if s.CursorVisible {
		sb.WriteString(fmt.Sprintf("Cursor: %d,%d\n", s.CursorX, s.CursorY))
	} else {
		sb.WriteString("Cursor: hidden\n")
	}
	sb.WriteString("---\n")
	
	for y := 0; y < s.Height; y++ {
		for x := 0; x < s.Width; x++ {
			r := s.Content[y][x].Rune
			if r == 0 {
				r = ' '
			}
			sb.WriteRune(r)
		}
		// Don't add newline on last line
		if y < s.Height-1 {
			sb.WriteRune('\n')
		}
	}
	
	sb.WriteString("\n---\n")
	return sb.String()
}

// CompareContent compares this snapshot with another
func (s *Snapshot) CompareContent(other *Snapshot) (equal bool, diffs []string) {
	if s.Width != other.Width || s.Height != other.Height {
		return false, []string{fmt.Sprintf("Size mismatch: %dx%d vs %dx%d", 
			s.Width, s.Height, other.Width, other.Height)}
	}
	
	equal = true
	for y := 0; y < s.Height; y++ {
		lineEqual := true
		for x := 0; x < s.Width; x++ {
			if s.Content[y][x].Rune != other.Content[y][x].Rune {
				lineEqual = false
				equal = false
			}
		}
		
		if !lineEqual {
			// Build the diff for this line
			expected := ""
			actual := ""
			for x := 0; x < s.Width; x++ {
				r1 := s.Content[y][x].Rune
				r2 := other.Content[y][x].Rune
				if r1 == 0 {
					r1 = ' '
				}
				if r2 == 0 {
					r2 = ' '
				}
				expected += string(r1)
				actual += string(r2)
			}
			diffs = append(diffs, fmt.Sprintf("Line %d:\n  Expected: %s\n  Actual:   %s", 
				y+1, strings.TrimRight(expected, " "), strings.TrimRight(actual, " ")))
		}
	}
	
	return equal, diffs
}

// GetScreenText returns the screen content as text lines
func (s *Snapshot) GetScreenText() []string {
	lines := make([]string, s.Height)
	for y := 0; y < s.Height; y++ {
		var sb strings.Builder
		for x := 0; x < s.Width; x++ {
			r := s.Content[y][x].Rune
			if r == 0 {
				r = ' '
			}
			sb.WriteRune(r)
		}
		lines[y] = strings.TrimRight(sb.String(), " ")
	}
	return lines
}