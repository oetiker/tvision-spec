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
	t          *testing.T
	terminal   *platform.TestTerminal
	app        *TApplication // Changed to TApplication
	testName   string
	stepNum    int
	debug      bool
	updateMode bool
	appRunning bool
	appDone    chan struct{}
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
	// Note: Screen global variable removed, no cleanup needed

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
		vt.cleanup()
		// Release the global test lock
		visualTestMutex.Unlock()
	})

	return vt
}

// SetupApp is deprecated and has been removed.
// Use NewTApplication instead which follows the standard API:
//   vt.NewTApplication(initStatusLine, initMenuBar, initDeskTop)
// This ensures tests use the same patterns as production code.

// NewTApplication sets up a test TApplication with custom init functions
// This mirrors the production NewTApplication API for consistency in tests
func (vt *VisualTest) NewTApplication(
	initStatusLine func(bounds TRect) *TStatusLine,
	initMenuBar func(bounds TRect) *TMenuBar,
	initDeskTop func(bounds TRect) *TDeskTop,
) *TApplication {
	// Create test adapter
	width, height := vt.terminal.Size()
	adapter := platform.NewTestTerminalAdapter(width, height)
	adapter.TestTerminal = vt.terminal

	// Create test screen
	screen := vt.createTestScreen(adapter)

	// Create TApplication directly (matching production NewTApplication)
	vt.app = NewTApplication(screen, initStatusLine, initMenuBar, initDeskTop)

	// Initial draw
	vt.app.DrawView()
	if vt.app.screen != nil {
		vt.app.screen.Flush()
	}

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
			vt.stopApp()
		}
	})

	return vt.app
}

// waitForIdle waits until the event queue is empty and the app is idle
func (vt *VisualTest) waitForIdle() {
	// Wait for any pending events to be processed
	for vt.terminal.HasPendingEvents() {
		time.Sleep(5 * time.Millisecond)
	}

	// Give the event loop time to process the last event and trigger any draws
	// This should be enough time for all drawing operations to complete
	time.Sleep(15 * time.Millisecond)

	// Ensure all drawing is complete by flushing the screen
	// This writes all dirty cells to the terminal
	if vt.app != nil && vt.app.screen != nil {
		vt.app.screen.Flush()
	}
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

	screen.HideCursor()
	terminal.Clear()

	return screen
}

// Cleanup cleans up the visual test (optional - cleanup happens automatically)
func (vt *VisualTest) cleanup() {
	// Stop the app if it's running
	if vt.appRunning {
		vt.stopApp()
	}

	// Additional wait to ensure all goroutines have stopped
	time.Sleep(50 * time.Millisecond)

	// Note: Global Screen removed, no cleanup needed

	if vt.terminal != nil {
		vt.terminal.Close()
		vt.terminal = nil
	}
}

// StopApp cleanly stops the running application
func (vt *VisualTest) stopApp() {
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
// WHY: Just queues the event without waiting - let AssertSnapshot handle waiting
// This allows tests to send multiple keys quickly or capture intermediate states
func (vt *VisualTest) SendKey(keyCode uint32) {
	vt.terminal.QueueKeyEvent(keyCode, 0, false, false)
}

// SendKeyWithModifiers sends a key event with modifiers
// WHY: Just queues the event without waiting - let AssertSnapshot handle waiting
func (vt *VisualTest) SendKeyWithModifiers(keyCode uint32, alt, ctrl bool) {
	vt.terminal.QueueKeyEvent(keyCode, 0, alt, ctrl)
}

// SendKeys sends a string of characters as key events
// WHY: Just queues the events without waiting - let AssertSnapshot handle waiting
func (vt *VisualTest) SendKeys(text string) {
	for _, r := range text {
		vt.terminal.QueueKeyEvent(0, r, false, false)
	}
}

// SendKeyChar sends a single character as a key event
// WHY: Just queues the event without waiting - let AssertSnapshot handle waiting
func (vt *VisualTest) SendKeyChar(char rune) {
	vt.terminal.QueueKeyEvent(0, char, false, false)
}

// SendMouseDown simulates pressing the mouse button down at a position
// WHY: Needed for testing proper button down/up behavior separately
func (vt *VisualTest) SendMouseDown(x, y int) {
	LogDebug("VisualTest.SendMouseDown: Mouse down at (%d,%d)", x, y)
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
}

// SendMouseUp simulates releasing the mouse button at a position
// WHY: Needed for testing proper button down/up behavior separately
func (vt *VisualTest) SendMouseUp(x, y int) {
	LogDebug("VisualTest.SendMouseUp: Mouse up at (%d,%d)", x, y)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
}

// SendMouseMove simulates moving the mouse to a position (used during drag)
// WHY: Needed for testing button tracking during mouse movement
func (vt *VisualTest) SendMouseMove(x, y int) {
	LogDebug("VisualTest.SendMouseMove: Mouse move to (%d,%d)", x, y)
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MouseDrag) // Assume button is still down during move
}

// Click simulates a mouse click at the given position
// WHY: Just queues the events without waiting - let AssertSnapshot handle waiting
func (vt *VisualTest) Click(x, y int) {
	LogDebug("VisualTest.Click: Clicking at (%d,%d)", x, y)
	// Queue mouse press and release
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
}

// MouseMove simulates moving the mouse to a position without clicking
func (vt *VisualTest) MouseMove(x, y int) {
	LogDebug("VisualTest.MouseMove: Moving mouse to (%d,%d)", x, y)
	// Queue a mouse move event (no buttons pressed)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseMove)
	// Wait for any hover effects or tooltips
	if err := vt.WaitForStable(1 * time.Second); err != nil {
		vt.t.Logf("Warning: %v", err)
	}
	LogDebug("VisualTest.MouseMove: Mouse move completed")
}

// DoubleClick simulates a double click at the given position
func (vt *VisualTest) DoubleClick(x, y int) {
	// Queue both clicks with small delay between
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
	time.Sleep(50 * time.Millisecond)
	vt.terminal.QueueMouseEvent(x, y, 1, platform.MousePress)
	vt.terminal.QueueMouseEvent(x, y, 0, platform.MouseRelease)
	// Wait for double-click action to complete
	if err := vt.WaitForStable(1 * time.Second); err != nil {
		vt.t.Logf("Warning: %v", err)
	}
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

	// Wait for drag operation and any resulting animations
	if err := vt.WaitForStable(1 * time.Second); err != nil {
		vt.t.Logf("Warning: %v", err)
	}
}

// ResizeTerminal changes the terminal size and notifies the application
func (vt *VisualTest) ResizeTerminal(width, height int) {
	// Resize the test terminal
	vt.terminal.SetSize(width, height)

	// Send a resize event to the application (simulating what tcell would do)
	if vt.app != nil {
		// Create a resize event
		var resizeEvent TEvent
		resizeEvent.What = EvCommand
		resizeEvent.Message = MessageEvent{
			Command: CmScreenChanged,
		}

		// Process the resize event through the application
		vt.app.HandleEvent(&resizeEvent)

		// Force a redraw
		vt.app.DrawView()
		if vt.app.screen != nil {
			vt.app.screen.Flush()
		}
	}

	// Wait for redraw
	vt.waitForIdle()
}

// Note: Wait() method has been removed as it was redundant.
// AssertSnapshot() automatically calls WaitForIdle() to ensure system stability
// before capturing snapshots, so explicit waits are unnecessary.

// AssertSnapshot compares the current screen with a saved snapshot
// This captures both text and color/style information in a layered format
// The expectedVisual parameter describes what should be visible in this snapshot
// This method waits for stability before capturing (animations complete, etc.)
func (vt *VisualTest) AssertSnapshot(name string, expectedVisual string) {
	vt.t.Helper() // Mark this as a test helper to skip it in stack traces

	// Validate that expectedVisual is not empty
	// WHY: Tests must document what they expect to see for maintainability
	if expectedVisual == "" {
		vt.t.Fatal("AssertSnapshot requires a non-empty description of what should be visible")
	}

	// Always wait for pending events to be processed before capturing
	vt.waitForIdle()
	vt.assertSnapshotInternal(name, expectedVisual)
}

// AssertSnapshotImmediate captures the screen immediately without waiting for stability
// WHY: Needed to capture transient states like button press animations
// Use this when you want to capture the screen during an animation or other temporary state
func (vt *VisualTest) AssertSnapshotImmediate(name string, expectedVisual string) {
	vt.t.Helper() // Mark this as a test helper to skip it in stack traces

	// Validate that expectedVisual is not empty
	// WHY: Tests must document what they expect to see for maintainability
	if expectedVisual == "" {
		vt.t.Fatal("AssertSnapshotImmediate requires a non-empty description of what should be visible")
	}

	// Wait for immediate event processing but NOT animations
	// WHY: We want the screen to be updated with the immediate consequences of user input
	// (e.g., button showing pressed state) but we don't wait for animations to complete
	// This uses WaitForEventProcessing which ignores PendingVisualUpdates
	if err := vt.WaitForEventProcessing(500 * time.Millisecond); err != nil {
		vt.t.Logf("Warning during immediate capture: %v", err)
	}

	// Capture the current state while animation may still be pending
	vt.assertSnapshotInternal(name, expectedVisual)
}

// assertSnapshotInternal is the common implementation for snapshot assertions
func (vt *VisualTest) assertSnapshotInternal(name string, expectedVisual string) {
	vt.t.Helper()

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
	vt.waitForIdle()

	// Ensure screen buffer is flushed before reading
	if vt.app != nil && vt.app.screen != nil {
		vt.app.screen.Flush()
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
	if vt.app == nil || vt.app.deskTop == nil {
		vt.t.Fatal("App or desktop not initialized")
	}

	// Count windows in desktop
	count := 0
	// Manual counting
	vt.app.deskTop.ForEach(func(v TView) {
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
	vt.waitForIdle()

	// Ensure screen buffer is flushed before reading
	if vt.app != nil && vt.app.screen != nil {
		vt.app.screen.Flush()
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
	// Get screen from the test application
	if vt.app != nil && vt.app.screen != nil {
		screen := vt.app.screen
		screen.Flush()
		// Always use the layered RGB format
		return captureRGBLayered(screen, vt.testName, name)
	} else {
		vt.t.Fatal("Screen is nil - visual test not properly initialized")
		return nil
	}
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
