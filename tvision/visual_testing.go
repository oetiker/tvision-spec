package tvision

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	
	"github.com/oetiker/tvision-go/internal/platform"
)

// Visual test flags
var (
	updateSnapshots = flag.Bool("update-snapshots", false, "Update snapshots instead of comparing")
	debugMode       = flag.Bool("debug", false, "Enable interactive debug mode")
	
	// Global test mutex to ensure visual tests don't interfere with each other
	visualTestMutex sync.Mutex
)

// VisualTest provides high-level API for visual testing
type VisualTest struct {
	t            *testing.T
	terminal     *platform.TestTerminal
	app          *TProgram
	testName     string
	stepNum      int
	debug        bool
	updateMode   bool
	appRunning   bool
	appDone      chan struct{}
}

// NewVisualTest creates a new visual test instance
func NewVisualTest(t *testing.T, width, height int) *VisualTest {
	// Acquire global test lock to ensure test isolation
	visualTestMutex.Lock()
	
	// Parse flags if not already done
	if !flag.Parsed() {
		flag.Parse()
	}
	
	// Ensure clean global state before starting test
	// This prevents interference from previous tests
	if Screen != nil {
		// Wait a bit for any lingering operations to complete
		time.Sleep(50 * time.Millisecond)
		Screen = nil
	}
	if ProgramInstance != nil {
		ProgramInstance = nil
	}
	
	// Create test terminal
	terminal := platform.NewTestTerminal(width, height)
	
	vt := &VisualTest{
		t:          t,
		terminal:   terminal,
		testName:   t.Name(),
		debug:      *debugMode,
		updateMode: *updateSnapshots,
	}
	
	// Register cleanup for terminal and global state
	t.Cleanup(func() {
		// Clean up the visual test
		vt.Cleanup()
		// Release the global test lock
		visualTestMutex.Unlock()
	})
	
	return vt
}

// SetupApp sets up the TProgram with the test terminal
func (vt *VisualTest) SetupApp(desktop *TDeskTop) *TProgram {
	// Create test adapter
	width, height := vt.terminal.Size()
	adapter := platform.NewTestTerminalAdapter(width, height)
	adapter.TestTerminal = vt.terminal
	
	// Override Screen with test terminal BEFORE creating TProgram
	Screen = vt.createTestScreen(adapter)
	
	// Create a properly initialized TProgram without status line for tests
	initFuncs := &ProgramInitFuncs{
		StatusLine: NoStatusLine,  // Use NoStatusLine to avoid status line in tests
		MenuBar:    NoMenuBar,     // Also skip menu bar for cleaner tests
		DeskTop:    InitDeskTop,   // Use default desktop initialization
	}
	vt.app = NewTProgram(initFuncs)
	
	// Replace the desktop with our test desktop
	if vt.app.DeskTop != nil {
		vt.app.Remove(vt.app.DeskTop)
	}
	vt.app.DeskTop = desktop
	InsertView(vt.app, desktop)
	
	// Set initial desktop bounds
	screenWidth, screenHeight := Screen.GetSize()
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: screenWidth, Y: screenHeight - 1}}
	desktop.ChangeBounds(bounds)
	
	// Focus the desktop so it can focus its children
	desktop.SetState(SfFocused, true)
	
	// Initial draw
	DrawView(desktop)
	Screen.Flush()
	
	// Start the real app event loop in a goroutine (production-like flow)
	vt.appDone = make(chan struct{})
	vt.appRunning = true
	go func() {
		defer close(vt.appDone)
		vt.app.Run()
	}()
	
	// Register automatic cleanup when test ends
	vt.t.Cleanup(func() {
		if vt.appRunning {
			vt.StopApp()
		}
	})
	
	// Give the event loop time to start
	time.Sleep(10 * time.Millisecond)
	
	return vt.app
}

// WaitForIdle waits until the event queue is empty and the app is idle
func (vt *VisualTest) WaitForIdle() {
	// Wait for any pending events to be processed
	for vt.terminal.HasPendingEvents() {
		time.Sleep(5 * time.Millisecond)
	}
	// Give the event loop a bit more time to process the last event
	time.Sleep(10 * time.Millisecond)
}

// createTestScreen creates a TScreen that uses a test terminal
func (vt *VisualTest) createTestScreen(terminal platform.TerminalInterface) *TScreen {
	width, height := terminal.GetScreenSize()
	
	screen := &TScreen{
		terminal:      terminal,
		width:         width,
		height:        height,
		dirty:         make(map[TPoint]bool),
		doubleClickMs: 500,
	}
	
	// Allocate screen buffer
	screen.buffer = make([][]TScreenCell, height)
	for y := 0; y < height; y++ {
		screen.buffer[y] = make([]TScreenCell, width)
		for x := 0; x < width; x++ {
			screen.buffer[y][x] = TScreenCell{
				Ch:   ' ',
				Attr: NewColorAttrBIOS(0x07),
			}
		}
	}
	
	screen.ShowCursor(false)
	terminal.Clear()
	
	return screen
}

// Cleanup cleans up the visual test (optional - cleanup happens automatically)
func (vt *VisualTest) Cleanup() {
	// Stop the app if it's running
	if vt.appRunning {
		vt.StopApp()
	}
	
	// Additional wait to ensure all goroutines have stopped
	time.Sleep(50 * time.Millisecond)
	
	// Clear global state to ensure clean state for next test
	Screen = nil
	ProgramInstance = nil
	
	if vt.terminal != nil {
		vt.terminal.Close()
		vt.terminal = nil
	}
}

// StopApp cleanly stops the running application
func (vt *VisualTest) StopApp() {
	if !vt.appRunning {
		return
	}
	
	// Send test exit command to cleanly stop the app
	event := TEvent{
		What: EvCommand,
		Message: MessageEvent{
			Command: CmTestExit,
		},
	}
	vt.app.PutEvent(&event)
	
	// Wait for app to finish
	select {
	case <-vt.appDone:
		// App exited cleanly
	case <-time.After(1 * time.Second):
		// Timeout - force exit
		vt.app.EndModal(CmTestExit)
	}
	
	vt.appRunning = false
}

// SendKey sends a key event
func (vt *VisualTest) SendKey(keyCode uint32) {
	vt.terminal.QueueKeyEvent(keyCode, 0, false, false)
	vt.WaitForIdle()
}

// SendKeyWithModifiers sends a key event with modifiers
func (vt *VisualTest) SendKeyWithModifiers(keyCode uint32, alt, ctrl bool) {
	vt.terminal.QueueKeyEvent(keyCode, 0, alt, ctrl)
	vt.WaitForIdle()
}

// SendKeys sends a string of characters as key events
func (vt *VisualTest) SendKeys(text string) {
	for _, r := range text {
		vt.terminal.QueueKeyEvent(0, r, false, false)
	}
	vt.WaitForIdle()
}

// SendKeyChar sends a single character as a key event
func (vt *VisualTest) SendKeyChar(char rune) {
	vt.terminal.QueueKeyEvent(0, char, false, false)
	vt.WaitForIdle()
}

// Click simulates a mouse click at the given position
func (vt *VisualTest) Click(x, y int) {
	// Queue mouse press and release
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
	vt.WaitForIdle()
}

// DoubleClick simulates a double click at the given position
func (vt *VisualTest) DoubleClick(x, y int) {
	// Queue both clicks with small delay between
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
	time.Sleep(50 * time.Millisecond)
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
	vt.WaitForIdle()
}

// Drag simulates dragging from one position to another
func (vt *VisualTest) Drag(x1, y1, x2, y2 int) {
	LogDebug("VisualTest.Drag: Queueing drag from (%d,%d) to (%d,%d)", x1, y1, x2, y2)
	
	// Queue all drag events at once
	vt.terminal.QueueMouseEvent(x1, y1, 1, platform.MousePress)
	
	// Queue intermediate drag positions  
	steps := 5
	for i := 1; i <= steps; i++ {
		x := x1 + (x2-x1)*i/steps
		y := y1 + (y2-y1)*i/steps
		vt.terminal.QueueMouseEvent(x, y, 1, platform.MouseDrag)
	}
	
	// Queue final release
	vt.terminal.QueueMouseEvent(x2, y2, 0, platform.MouseRelease)
	
	// Wait for all events to be processed
	vt.WaitForIdle()
}

// ResizeTerminal changes the terminal size and notifies the application
func (vt *VisualTest) ResizeTerminal(width, height int) {
	// Resize the test terminal
	vt.terminal.SetSize(width, height)
	
	// Update the screen size
	if Screen != nil {
		// Create new adapter with new size
		adapter := platform.NewTestTerminalAdapter(width, height)
		adapter.TestTerminal = vt.terminal
		Screen = vt.createTestScreen(adapter)
	}
	
	// Notify the application about the resize
	if vt.app != nil {
		// Update the desktop bounds to match new size
		if vt.app.DeskTop != nil {
			newBounds := NewTRect(0, 0, width, height-1) // -1 for status line space
			vt.app.DeskTop.SetBounds(newBounds)
			DrawView(vt.app.DeskTop)
		}
	}
	
	// Wait for redraw
	vt.WaitForIdle()
}

// Wait waits for the app to become idle and ensures screen is flushed
func (vt *VisualTest) Wait() {
	vt.WaitForIdle()
	
	// In production, Screen.Flush() happens automatically in the event loop (GetEvent)
	// In tests, we need to ensure any pending draws are flushed before taking snapshots
	// This handles the case where views are inserted but no events trigger a redraw
	if vt.app != nil && vt.app.DeskTop != nil {
		DrawView(vt.app.DeskTop)
		if Screen != nil {
			Screen.Flush()
		}
	}
}



// AssertSnapshot compares the current screen with a saved snapshot
// This captures both text and color/style information in a layered format
// The expectedVisual parameter describes what should be visible in this snapshot
func (vt *VisualTest) AssertSnapshot(name string, expectedVisual string) {
	vt.t.Helper() // Mark this as a test helper to skip it in stack traces
	
	// Always wait for pending events to be processed before capturing
	vt.WaitForIdle()
	
	vt.stepNum++
	
	// Capture current state as layered RGB snapshot
	yamlSnapshot := vt.captureYAMLSnapshot(name)
	yamlSnapshot.Metadata.ExpectedVisual = expectedVisual
	
	// If in debug mode, show the screen
	if vt.debug {
		vt.showDebugYAMLScreen(yamlSnapshot)
	}
	
	// In update mode, just save the snapshot
	if vt.updateMode {
		if err := vt.saveYAMLSnapshot(name, yamlSnapshot); err != nil {
			vt.t.Fatalf("Failed to save YAML snapshot: %v", err)
		}
		vt.t.Logf("✓ Updated YAML snapshot: %s", name)
		return
	}
	
	// Load expected YAML snapshot
	expected, err := vt.loadYAMLSnapshot(name)
	if err != nil {
		vt.t.Fatalf("Failed to load YAML snapshot: %v", err)
	}
	
	// Compare YAML snapshots
	if expected == nil {
		// No snapshot exists yet
		vt.t.Errorf("✗ No YAML snapshot found: %s", name)
		vt.t.Logf("Run with -update-snapshots to create the YAML snapshot")
		
		// Save actual output for review
		vt.saveYAMLFailureOutput(name, yamlSnapshot)
		return
	}
	
	// Check if they match
	equal, diffs, err := expected.Compare(yamlSnapshot)
	if err != nil {
		vt.t.Fatalf("Failed to compare snapshots: %v", err)
	}
	
	if equal {
		vt.t.Logf("✓ YAML snapshot matches: %s", name)
	} else {
		vt.t.Errorf("✗ Visual mismatch in YAML snapshot: %s", name)
		
		// Print differences
		for i, diff := range diffs {
			if i > 5 { // Limit output
				vt.t.Logf("  ... and %d more differences", len(diffs)-i)
				break
			}
			vt.t.Logf("  %s", diff)
		}
		
		// Save actual output for debugging
		vt.saveYAMLFailureOutput(name, yamlSnapshot)
		
		vt.t.Logf("\nRun with -update-snapshots to accept these changes")
	}
}

// AssertScreenContains checks if the screen contains the given text
func (vt *VisualTest) AssertScreenContains(text string) {
	// Wait for any pending events to be processed
	vt.WaitForIdle()
	
	// Ensure screen buffer is flushed before reading
	if Screen != nil {
		Screen.Flush()
	}
	
	lines := vt.terminal.GetScreenText()
	found := false
	
	for _, line := range lines {
		if strings.Contains(line, text) {
			found = true
			break
		}
	}
	
	if !found {
		vt.t.Errorf("Screen does not contain text: %q", text)
		vt.t.Log("Current screen content:")
		for i, line := range lines {
			if line != "" {
				vt.t.Logf("  Line %2d: %s", i+1, line)
			}
		}
	}
}

// AssertWindowCount checks the number of windows
func (vt *VisualTest) AssertWindowCount(expected int) {
	if vt.app == nil || vt.app.DeskTop == nil {
		vt.t.Fatal("App or desktop not initialized")
	}
	
	// Count windows in desktop
	count := 0
	// Manual counting
	vt.app.DeskTop.ForEach(func(v TView) {
		if _, ok := v.(*TWindow); ok {
			count++
		}
	})
	
	if count != expected {
		vt.t.Errorf("Expected %d windows, found %d", expected, count)
	}
}

// DumpScreen returns the current screen content as text
func (vt *VisualTest) DumpScreen() string {
	// Wait for any pending events to be processed before dumping
	vt.WaitForIdle()
	
	// Ensure screen buffer is flushed before reading
	if Screen != nil {
		Screen.Flush()
	}
	
	lines := vt.terminal.GetScreenText()
	return strings.Join(lines, "\n")
}


// showDebugYAMLScreen displays the current screen in debug mode for YAML snapshots
func (vt *VisualTest) showDebugYAMLScreen(snapshot *UnifiedSnapshot) {
	fmt.Println("\n=== DEBUG: Current Screen ===")
	fmt.Printf("Test: %s, Step: %s\n", snapshot.Metadata.TestName, snapshot.Metadata.StepName)
	fmt.Printf("Type: %s, Size: %dx%d\n", snapshot.Metadata.SnapshotType, 
		snapshot.Metadata.Dimensions.Width, snapshot.Metadata.Dimensions.Height)
	fmt.Println("---")
	
	if snapshot.Content.Type == "text" {
		for i, line := range snapshot.Content.ScreenLines {
			if line != "" || i == 0 || i == len(snapshot.Content.ScreenLines)-1 {
				fmt.Printf("%2d: %s\n", i+1, line)
			}
		}
	} else {
		// For RGB content, convert to text for display
		for y, row := range snapshot.Content.ScreenCells {
			line := ""
			for _, cell := range row {
				line += cell.Char
			}
			if line != "" || y == 0 || y == len(snapshot.Content.ScreenCells)-1 {
				fmt.Printf("%2d: %s\n", y+1, line)
			}
		}
	}
	
	fmt.Println("---")
	fmt.Println("Press Enter to continue...")
	var input string
	fmt.Scanln(&input)
}

// determineSnapshotDir creates a snapshot directory co-located with the test file
// For a test file like "window_test.go", creates "window_test.snapshots/"
func (vt *VisualTest) determineSnapshotDir() string {
	// Try to find the test file by walking the call stack
	testFile := vt.findTestFile()
	if testFile == "" {
		// Fallback to old behavior if we can't determine the file
		return filepath.Join("testdata", "snapshots", strings.ReplaceAll(vt.t.Name(), "/", "_"))
	}
	
	// Create directory name: test_file.snapshots/
	dir := filepath.Dir(testFile)
	base := strings.TrimSuffix(filepath.Base(testFile), ".go")
	snapshotDir := filepath.Join(dir, base+".snapshots")
	
	return snapshotDir
}

// findTestFile walks the call stack to find a file ending with _test.go
func (vt *VisualTest) findTestFile() string {
	for i := 0; i < 10; i++ { // Check up to 10 stack frames
		_, file, _, ok := runtime.Caller(i)
		if !ok {
			break
		}
		
		// Look for _test.go files
		if strings.HasSuffix(file, "_test.go") {
			return file
		}
	}
	
	return "" // Not found
}

// captureYAMLSnapshot captures the current screen as a unified YAML snapshot
func (vt *VisualTest) captureYAMLSnapshot(name string) *UnifiedSnapshot {
	// Ensure screen is synced
	if Screen != nil {
		Screen.Flush()
	}
	
	// Check if screen is available
	if Screen == nil {
		vt.t.Fatal("Screen is nil - visual test not properly initialized")
		return nil
	}
	
	// Always use the layered RGB format
	return captureRGBLayered(Screen, vt.testName, name)
}

// colorToString converts a TColorDesired to string format
func (vt *VisualTest) colorToString(color TColorDesired) string {
	switch color.Type() {
	case ColorTypeDefault:
		return "default"
	case ColorTypeBIOS:
		bios := color.AsBIOS()
		return fmt.Sprintf("b%d", bios.Value)
	case ColorTypeRGB:
		rgb := color.AsRGB()
		return fmt.Sprintf("#%02X%02X%02X", rgb.R, rgb.G, rgb.B)
	case ColorTypeXTerm:
		xterm := color.AsXTerm()
		return fmt.Sprintf("x%d", xterm.Index)
	default:
		return "default"
	}
}

// saveYAMLSnapshot saves a YAML snapshot to disk
func (vt *VisualTest) saveYAMLSnapshot(name string, snapshot *UnifiedSnapshot) error {
	snapshotDir := vt.determineSnapshotDir()
	os.MkdirAll(snapshotDir, 0755)
	
	fileName := fmt.Sprintf("%s.yaml", name)
	filePath := filepath.Join(snapshotDir, fileName)
	
	return snapshot.SaveYAML(filePath)
}

// loadYAMLSnapshot loads a YAML snapshot from disk
func (vt *VisualTest) loadYAMLSnapshot(name string) (*UnifiedSnapshot, error) {
	snapshotDir := vt.determineSnapshotDir()
	
	// Always use the layered format
	fileName := fmt.Sprintf("%s.yaml", name)
	
	filePath := filepath.Join(snapshotDir, fileName)
	return LoadYAML(filePath)
}

// saveYAMLFailureOutput saves the actual YAML output for debugging
func (vt *VisualTest) saveYAMLFailureOutput(name string, snapshot *UnifiedSnapshot) {
	failureDir := filepath.Join(vt.determineSnapshotDir(), "failures")
	os.MkdirAll(failureDir, 0755)
	
	fileName := fmt.Sprintf("%s.actual.yaml", name)
	failurePath := filepath.Join(failureDir, fileName)
	
	if err := snapshot.SaveYAML(failurePath); err == nil {
		vt.t.Logf("Actual YAML output saved to: %s", failurePath)
	}
}