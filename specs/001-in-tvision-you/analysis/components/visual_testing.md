# Visual Testing Framework - Core Testing Infrastructure

## Overview
The `visual_testing.go` file implements a comprehensive visual testing framework that has no equivalent in the original C++ TVision. This modernization component enables automated visual regression testing, ensuring UI consistency across changes and platforms.

## Core Architecture

### VisualTest Structure
```go
type VisualTest struct {
    t            *testing.T          // Go test framework integration
    terminal     *platform.TestTerminal  // Isolated test terminal
    app          *TProgram           // Application under test
    testName     string              // Test identifier
    stepNum      int                 // Current test step
    debug        bool                // Interactive debugging mode
    updateMode   bool                // Snapshot update mode
    appRunning   bool                // Application lifecycle tracking
    appDone      chan struct{}       // Application termination channel
}
```

### Global Test Coordination
```go
var (
    updateSnapshots = flag.Bool("update-snapshots", false, "Update snapshots")
    debugMode       = flag.Bool("debug", false, "Enable interactive debug mode")
    visualTestMutex sync.Mutex  // Global test isolation
)
```

**Key Features:**
- **Test Isolation**: Global mutex prevents test interference
- **Command Line Integration**: Standard Go testing flags
- **Clean State Management**: Ensures fresh state between tests

## Test Environment Management

### Isolated Test Setup
```go
func NewVisualTest(t *testing.T, width, height int) *VisualTest {
    // Acquire global test lock
    visualTestMutex.Lock()

    // Clean global state
    if Screen != nil {
        time.Sleep(50 * time.Millisecond)
        Screen = nil
    }
    if ProgramInstance != nil {
        ProgramInstance = nil
    }

    // Create isolated test terminal
    terminal := platform.NewTestTerminal(width, height)

    // Register automatic cleanup
    t.Cleanup(func() {
        vt.Cleanup()
        visualTestMutex.Unlock()
    })
}
```

**Isolation Benefits:**
- **State Independence**: Each test starts with clean state
- **Parallel Safety**: Mutex prevents concurrent test conflicts
- **Automatic Cleanup**: Go's t.Cleanup ensures resource cleanup
- **Deterministic Environment**: Fixed terminal dimensions

### Application Lifecycle Management
```go
func (vt *VisualTest) SetupApp(desktop *TDeskTop) *TProgram {
    // Create test-specific screen
    Screen = vt.createTestScreen(adapter)

    // Initialize program without interfering components
    initFuncs := &ProgramInitFuncs{
        StatusLine: NoStatusLine,  // Clean test environment
        MenuBar:    NoMenuBar,     // No menu interference
        DeskTop:    InitDeskTop,   // Standard desktop
    }

    // Start app in goroutine (production-like)
    go func() {
        defer close(vt.appDone)
        vt.app.Run()
    }()

    return vt.app
}
```

**Production Fidelity:**
- **Real Event Loop**: App runs in goroutine like production
- **Clean Environment**: No status line or menu bar interference
- **Proper Initialization**: Uses standard program initialization
- **Automatic Cleanup**: Lifecycle management built-in

## Event Simulation System

### Keyboard Event Simulation
```go
func (vt *VisualTest) SendKey(keyCode uint32) {
    vt.terminal.QueueKeyEvent(keyCode, 0, false, false)
    vt.WaitForIdle()
}

func (vt *VisualTest) SendKeys(text string) {
    for _, r := range text {
        vt.terminal.QueueKeyEvent(0, r, false, false)
    }
    vt.WaitForIdle()
}
```

### Mouse Event Simulation
```go
func (vt *VisualTest) Drag(x1, y1, x2, y2 int) {
    // Queue complete drag sequence
    vt.terminal.QueueMouseEvent(x1, y1, 1, platform.MousePress)

    // Intermediate positions for realistic drag
    steps := 5
    for i := 1; i <= steps; i++ {
        x := x1 + (x2-x1)*i/steps
        y := y1 + (y2-y1)*i/steps
        vt.terminal.QueueMouseEvent(x, y, 1, platform.MouseDrag)
    }

    vt.terminal.QueueMouseEvent(x2, y2, 0, platform.MouseRelease)
    vt.WaitForIdle()
}
```

**Advanced Features:**
- **Realistic Event Timing**: Multi-step drag simulation
- **Complete Event Sequences**: Press/drag/release simulation
- **Synchronization**: WaitForIdle() ensures event processing
- **Modifier Support**: Alt/Ctrl key combinations

### Event Synchronization
```go
func (vt *VisualTest) WaitForIdle() {
    // Wait for pending events
    for vt.terminal.HasPendingEvents() {
        time.Sleep(5 * time.Millisecond)
    }
    // Allow event loop processing time
    time.Sleep(10 * time.Millisecond)
}
```

**Synchronization Strategy:**
- **Queue Emptying**: Waits for all queued events
- **Processing Time**: Allows event loop to complete
- **Deterministic Testing**: Ensures consistent state before assertions

## Visual Assertion System

### Snapshot-Based Testing
```go
func (vt *VisualTest) AssertSnapshot(name string, expectedVisual string) {
    vt.t.Helper() // Skip in stack traces

    vt.WaitForIdle()
    vt.stepNum++

    // Capture current state
    yamlSnapshot := vt.captureYAMLSnapshot(name)
    yamlSnapshot.Metadata.ExpectedVisual = expectedVisual

    // Debug mode support
    if vt.debug {
        vt.showDebugYAMLScreen(yamlSnapshot)
    }

    // Update mode handling
    if vt.updateMode {
        return vt.saveYAMLSnapshot(name, yamlSnapshot)
    }

    // Load and compare expected snapshot
    expected := vt.loadYAMLSnapshot(name)
    equal, diffs := expected.Compare(yamlSnapshot)

    if !equal {
        vt.reportVisualMismatch(name, diffs, yamlSnapshot)
    }
}
```

**Testing Workflow:**
1. **Capture**: Take snapshot of current UI state
2. **Compare**: Diff against expected snapshot
3. **Report**: Detailed mismatch information
4. **Debug**: Interactive debugging support
5. **Update**: Easy snapshot updating workflow

### Content Assertions
```go
func (vt *VisualTest) AssertScreenContains(text string) {
    vt.WaitForIdle()
    Screen.Flush()

    lines := vt.terminal.GetScreenText()
    found := false

    for _, line := range lines {
        if strings.Contains(line, text) {
            found = true
            break
        }
    }

    if !found {
        vt.reportScreenContentMismatch(text, lines)
    }
}
```

**Content Testing:**
- **Text Verification**: Checks for specific text content
- **Screen Dumping**: Full screen content available for debugging
- **Line-by-Line Analysis**: Detailed content inspection

## Snapshot Management System

### Intelligent Snapshot Location
```go
func (vt *VisualTest) determineSnapshotDir() string {
    // Find test file in call stack
    testFile := vt.findTestFile()
    if testFile == "" {
        return filepath.Join("testdata", "snapshots", ...)
    }

    // Create co-located snapshot directory
    dir := filepath.Dir(testFile)
    base := strings.TrimSuffix(filepath.Base(testFile), ".go")
    snapshotDir := filepath.Join(dir, base+".snapshots")

    return snapshotDir
}
```

**Smart Organization:**
- **Co-location**: Snapshots stored next to test files
- **Automatic Discovery**: Uses call stack to find test file
- **Standard Structure**: `test_file.snapshots/` directory pattern
- **Fallback Handling**: Graceful fallback for edge cases

### Failure Analysis
```go
func (vt *VisualTest) saveYAMLFailureOutput(name string, snapshot *UnifiedSnapshot) {
    failureDir := filepath.Join(vt.determineSnapshotDir(), "failures")
    os.MkdirAll(failureDir, 0755)

    fileName := fmt.Sprintf("%s.actual.yaml", name)
    failurePath := filepath.Join(failureDir, fileName)

    snapshot.SaveYAML(failurePath)
    vt.t.Logf("Actual output saved to: %s", failurePath)
}
```

**Debugging Support:**
- **Failure Artifacts**: Saves actual output for comparison
- **Organized Storage**: Separate failures directory
- **Easy Review**: YAML format for human inspection
- **Integration**: Works with diff tools

## Terminal Adaptation

### Resize Testing
```go
func (vt *VisualTest) ResizeTerminal(width, height int) {
    // Resize test terminal
    vt.terminal.SetSize(width, height)

    // Update screen and application
    Screen = vt.createTestScreen(adapter)

    if vt.app != nil && vt.app.DeskTop != nil {
        newBounds := NewTRect(0, 0, width, height-1)
        vt.app.DeskTop.SetBounds(newBounds)
        DrawView(vt.app.DeskTop)
    }

    vt.WaitForIdle()
}
```

**Responsive Testing:**
- **Dynamic Resizing**: Change terminal size during tests
- **Layout Validation**: Ensures proper responsive behavior
- **Bounds Updates**: Automatic view bounds adjustment
- **Redraw Handling**: Forces proper screen updates

## Debug and Development Features

### Interactive Debug Mode
```go
func (vt *VisualTest) showDebugYAMLScreen(snapshot *UnifiedSnapshot) {
    fmt.Println("\n=== DEBUG: Current Screen ===")
    fmt.Printf("Test: %s, Step: %s\n", ...)

    // Display screen content
    for i, line := range snapshot.Content.ScreenLines {
        fmt.Printf("%2d: %s\n", i+1, line)
    }

    fmt.Println("Press Enter to continue...")
    var input string
    fmt.Scanln(&input)
}
```

**Development Support:**
- **Interactive Mode**: Pause tests for manual inspection
- **Visual Display**: Shows actual screen content
- **Step-by-Step**: Examine each test step individually
- **Human Readable**: Text format for easy review

## Integration Benefits

### Go Testing Integration
- **Standard Flags**: Uses Go's flag package
- **t.Helper()**: Proper test helper marking
- **t.Cleanup()**: Automatic resource cleanup
- **t.Logf()**: Structured test output

### CI/CD Integration
- **Update Mode**: `go test -update-snapshots`
- **Exit Codes**: Standard Go test exit codes
- **Artifact Management**: Organized snapshot storage
- **Diff Output**: Machine-readable diff information

## Modernization Impact

### Original TVision Limitations
- **No Automated Testing**: Manual testing only
- **No Visual Regression**: No way to catch visual changes
- **Limited Reproducibility**: Environment-dependent testing
- **No Event Simulation**: Manual event generation only

### Modern Testing Framework
- **Automated Regression Testing**: Catches visual regressions automatically
- **Deterministic Environment**: Isolated, reproducible tests
- **Event Simulation**: Complete keyboard/mouse event simulation
- **Visual Debugging**: Interactive debugging and inspection
- **CI/CD Integration**: Seamless integration with modern development workflows
- **Snapshot Management**: Organized, version-controlled visual expectations

This visual testing framework represents a fundamental modernization that enables reliable, automated testing of TVision applications, ensuring visual consistency and catching regressions that would be impossible to detect with traditional unit tests alone.