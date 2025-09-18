# Visual Testing Guide for tvision-go

## Overview

The visual testing framework allows you to write automated tests that verify the visual output of TUI components. Tests simulate user interactions, capture the terminal screen as YAML snapshots (text-only or with full RGB color information), and compare them against expected outputs using JSON Schema validation.

## Table of Contents

1. [Getting Started](#getting-started)
2. [Writing Your First Visual Test](#writing-your-first-visual-test)
3. [Test Structure](#test-structure)
4. [Available Actions](#available-actions)
5. [Assertions](#assertions)
6. [Snapshot Management](#snapshot-management)
7. [Best Practices](#best-practices)
8. [RGB Color Snapshots](#rgb-color-snapshots)
9. [Debugging Tests](#debugging-tests)
10. [Examples](#examples)

## Getting Started

### Prerequisites

- Go 1.19 or later
- tvision-go with visual testing framework

### Test File Structure

Visual tests should be placed in files with the `_test.go` suffix:

```go
package tvision

import (
    "testing"
)
```

### Running Visual Tests

```bash
# Run all visual tests
go test ./tvision

# Run specific test
go test -run TestWindowBasicVisual ./tvision

# Update snapshots when UI changes are intentional
# NOTE: -update-snapshots flag must come LAST on the command line
go test -run TestWindowBasicVisual ./tvision -update-snapshots

# Debug mode with environment variable for detailed logging
TVISION_DEBUG=1 go test -run TestWindowBasicVisual ./tvision -v
```

## Writing Your First Visual Test

Here's a simple test that creates a window and verifies its appearance:

```go
func TestVisualSimpleWindow(t *testing.T) {
    // Create visual test with 80x25 terminal
    vt := NewVisualTest(t, 80, 25)
    
    // Create desktop
    bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 24}}
    desktop := NewTDeskTop(bounds)
    
    // Setup the application - starts real event loop in background
    vt.SetupApp(desktop)
    
    // Create and insert a window
    windowBounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 50, Y: 15}}
    window := NewTWindow(windowBounds, "Test Window", wnNoNumber)
    desktop.Insert(window)
    
    // Assert the visual output matches snapshot
    vt.AssertSnapshot("simple_window", "Window with title bar and active border")
}
```

## Test Structure

### 1. Setup Phase

```go
// Create visual test environment
vt := NewVisualTest(t, width, height)

// Create desktop and components
desktop := NewTDeskTop(bounds)

// Setup application - starts real event loop
vt.SetupApp(desktop)
```

### 2. Action Phase

```go
// Create UI components
window := NewTWindow(bounds, "Title", flags)
desktop.Insert(window)

// Simulate user interactions
vt.SendKey(kbF10)        // Open menu
vt.Click(30, 10)         // Click at position
vt.Drag(10, 5, 30, 5)    // Drag window
```

### 3. Assertion Phase

```go
// Verify visual output
vt.AssertSnapshot("test_step_name", "Description of what should be visible")

// Check for specific text
vt.AssertScreenContains("Expected Text")

// Verify window count
vt.AssertWindowCount(2)
```

## Available Actions

### Keyboard Input

```go
// Send single key
vt.SendKey(kbEsc)           // Escape key
vt.SendKey(kbF10)           // F10 key
vt.SendKey(kbEnter)         // Enter key
vt.SendKey(kbTab)           // Tab key

// Send key with modifiers
vt.SendKeyWithModifiers(kbN, true, true)  // Alt+Ctrl+N

// Send text string
vt.SendKeys("Hello World")  // Types each character
```

### Mouse Input

```go
// Click at position
vt.Click(x, y)

// Double-click
vt.DoubleClick(x, y)

// Drag from one position to another
vt.Drag(startX, startY, endX, endY)

// Right-click (when implemented)
vt.RightClick(x, y)
```

### Terminal Resizing

```go
// Resize the terminal to simulate window size changes
vt.ResizeTerminal(100, 30)  // Resize to 100x30

// The desktop and application will automatically adjust
// to the new terminal size
```

### Timing

```go
// Custom delay (use sparingly)
time.Sleep(100 * time.Millisecond)
```

## Assertions

### Snapshot Comparison

```go
// Compare entire screen with saved snapshot
vt.AssertSnapshot("snapshot_name", "Expected visual description")
```

Snapshots are stored in `test_file.snapshots/` directories next to test files:
- `window_visual_test.go` → `window_visual_test.snapshots/`
- Text snapshots: `snapshot_name_text.yaml`
- RGB snapshots: `snapshot_name_rgb.yaml`

### Content Verification

```go
// Check if text appears anywhere on screen
vt.AssertScreenContains("File")
vt.AssertScreenContains("┌──────")

// Verify number of windows
vt.AssertWindowCount(3)

// Get screen content for custom assertions
content := vt.DumpScreen()
if !strings.Contains(content, "Expected") {
    t.Error("Missing expected content")
}
```

## Snapshot Management

### Snapshot Format

Snapshots use YAML format with JSON Schema validation:

```yaml
version: "1.0"
metadata:
  test_name: TestWindowBasicVisual
  step_name: single_window
  snapshot_type: text  # or "rgb" for color snapshots
  created_at: 2025-09-03T19:12:53Z
  dimensions:
    width: 80
    height: 25
  cursor:
    x: 0
    y: 0
    visible: false
content:
  type: text
  screen_lines:
    - "╔═[✕]════════ Test Window ═════════[△]═╗"
    - "║                                      ║"
    # ... more lines
```

### Updating Snapshots

When UI changes are intentional:

```bash
# Update all snapshots
go test -update-snapshots

# Update specific test snapshots  
go test -update-snapshots -run TestWindowBasicVisual
```

### Snapshot Naming

Use descriptive names that indicate the test state:

```go
vt.AssertSnapshot("01_initial", "Empty desktop with background pattern")
vt.AssertSnapshot("02_menu_open", "Menu bar with File menu opened")
vt.AssertSnapshot("03_window_added", "Window with title bar on desktop")
vt.AssertSnapshot("04_dialog_shown", "Modal dialog with Yes/No buttons")
```

## Best Practices

### 1. Use Table-Driven Tests

```go
func TestVisualMenuOperations(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically via t.Cleanup()
    
    // Setup...
    
    tests := []struct {
        name     string
        action   func()
        snapshot string
        expectedVisual string
    }{
        {
            name:     "Initial state",
            action:   func() { /* no-op */ },
            snapshot: "menu/01_initial",
            expectedVisual: "Desktop with menu bar but no menus opened",
        },
        {
            name:     "Open File menu",
            action:   func() { vt.SendKey(kbF10) },
            snapshot: "menu/02_file_open",
            expectedVisual: "File menu opened showing New, Open, Save options",
        },
        {
            name:     "Navigate to Edit menu",
            action:   func() { vt.SendKey(kbRight) },
            snapshot: "menu/03_edit_menu",
            expectedVisual: "Edit menu opened showing Cut, Copy, Paste options",
        },
    }
    
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            tc.action()
            vt.AssertSnapshot(tc.snapshot, tc.expectedVisual)
        })
    }
}
```

### 2. Keep Tests Focused

- Test one feature at a time
- Use descriptive test names
- Keep setup minimal
- No need for manual cleanup - handled automatically via t.Cleanup()

### 3. Make Tests Deterministic

- Avoid time-based delays when possible
- Use stable component IDs/positions
- Initialize with consistent window sizes

### 4. Organize Snapshots

```
tvision/
├── window_visual_test.go
└── window_visual_test.snapshots/
    ├── empty_desktop_text.yaml
    ├── single_window_text.yaml
    ├── color_demo_text.yaml
    └── color_demo_rgb.yaml  # RGB snapshot for color testing
```

## RGB Color Snapshots

The visual testing framework supports capturing full RGB color information in snapshots, allowing precise testing of color-related features.

### Why Use RGB Snapshots?

Regular text-only snapshots capture character content but ignore colors. RGB snapshots capture:
- **Full color information**: BIOS, RGB (24-bit), XTerm-256, and terminal default colors
- **Style information**: Bold, italic, underline, strikethrough, etc.
- **Color type differentiation**: Distinguish between RGB #FF0000 and BIOS red

### Using RGB Snapshots

**The test decides what type of snapshot to use:**
```go
func TestVisualRGBColors(t *testing.T) {
    vt := NewVisualTest(t, 60, 12)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Setup with colored content
    desktop := NewTDeskTop(NewTRect(0, 0, 60, 11))
    vt.SetupApp(desktop)
    
    // Draw RGB gradient
    drawRGBGradient()
    
    // Use RGB snapshot method
    vt.AssertRGBSnapshot("gradient_colors", "RGB gradient with smooth color transitions")
    
    // Modify color and verify detection
    Screen.SetCell(30, 5, '★', 
        NewColorAttr(
            NewColorRGBHex(0x00FF00), // Bright green
            NewColorBIOS(0),
            StyleBold,
        ))
    
    vt.AssertRGBSnapshot("modified_gradient", "Modified gradient with different colors")
}
```

### RGB Snapshot Format

RGB snapshots use YAML format with full color information:

```yaml
version: "1.0"
metadata:
  snapshot_type: rgb  # Indicates RGB snapshot
content:
  type: rgb
  screen_cells:  # 2D array of cells with color info
    - - char: 'R'
        fg: b4       # BIOS color 4 (red)
        bg: b0
      - char: 'G'
        fg: '#00FF00'  # RGB green
        bg: b0
      - char: 'B'
        fg: x21      # XTerm-256 blue  
        bg: b0
        style: [bold]  # Style attributes
---
```

**Format**: `y,x,foreground,background,style`
- **b#**: BIOS color (0-15)
- **#RRGGBB**: RGB hex color
- **x#**: XTerm-256 color (0-255)
- **def**: Terminal default color
- **Style flags**: B=Bold, I=Italic, U=Underline, S=Strike, K=Blink, R=Reverse

### RGB Color Comparison

RGB snapshots detect precise color changes:

```go
func TestRGBColorChanges(t *testing.T) {
    vt := NewVisualTest(t, 50, 8)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Initial RGB content
    drawInitialColors()
    vt.AssertRGBSnapshot("initial", "Initial state with default colors")
    
    // Change RGB color slightly
    Screen.SetCell(20, 3, '■', 
        NewColorAttr(
            NewColorRGBHex(0xFF6B6B), // Original: coral
            NewColorBIOS(0),
            0,
        ))
    Screen.SetCell(20, 3, '■', 
        NewColorAttr(
            NewColorRGBHex(0xFF6C6C), // Modified: slightly different
            NewColorBIOS(0),
            0,
        ))
    
    vt.AssertRGBSnapshot("modified", "Modified state with changed colors") // Will detect the RGB difference
}
```

### Color Visualization

RGB snapshots include visualization for debugging:

```go
// Get RGB visualization
rgbSnapshot := CaptureRGBSnapshot("test", "colors")
visualization := rgbSnapshot.VisualizeRGB()
fmt.Println(visualization)

// Output:
// === RGB COLOR VISUALIZATION ===
// Text: ████████████████████
// Fg:   #ff0000 #ff3600 #ff6d00 #ffa300 #ffda00 #ecff00
// Bg:   b0      b0      b0      b0      b0      b0
//
// === COLOR USAGE ===
// BIOS colors: 1394 cells
// RGB colors: 41 cells  
// XTerm colors: 5 cells
```

### Storage and Organization

Both snapshot types are stored in the same directory with different suffixes:

```
window_visual_test.snapshots/
├── layout_test_text.yaml       # Text snapshot for layout
├── color_test_text.yaml        # Text snapshot (no colors)
└── color_test_rgb.yaml         # RGB snapshot (with colors)
```

### RGB vs Text Snapshot Comparison

| Feature | Text Snapshots | RGB Snapshots |
|---------|---------------|---------------|
| Method | `vt.AssertSnapshot()` | `vt.AssertRGBSnapshot()` |
| Content | Character only | Character + full color |
| File suffix | `_text.yaml` | `_rgb.yaml` |
| Size | Small (~1-2KB) | Larger (~5-60KB) |
| Speed | Fast | Slightly slower |
| Color detection | None | Full RGB precision |
| Use case | Layout, text | Color-critical features |

### Best Practices for RGB Testing

1. **Let tests decide snapshot type**: Use `AssertSnapshot()` for layout, `AssertRGBSnapshot()` for colors
2. **Mix snapshot types in same test**: Test layout with text, then colors with RGB
3. **Test color boundaries**: Verify gradients, transitions, and edge cases
4. **Document color expectations**: Comment on specific color choices
5. **Consider accessibility**: Test high-contrast modes

### RGB Testing Examples

#### Gradient Testing
```go
func TestVisualRGBGradient(t *testing.T) {
    vt := NewVisualTest(t, 60, 10)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Create rainbow gradient
    for i := 0; i < 40; i++ {
        hue := float64(i) / 40.0 * 360.0
        r, g, b := hslToRGB(hue, 1.0, 0.5)
        
        Screen.SetCell(10+i, 5, '█',
            NewColorAttr(
                NewColorRGB(r, g, b),
                NewColorBIOS(0),
                0,
            ))
    }
    
    vt.AssertRGBSnapshot("rainbow_gradient", "Full spectrum rainbow gradient")
}
```

#### Theme Testing
```go
func TestVisualThemeColors(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Apply dark theme
    applyDarkTheme()
    vt.AssertRGBSnapshot("dark_theme", "Dark theme with muted colors")
    
    // Apply light theme  
    applyLightTheme()
    vt.AssertRGBSnapshot("light_theme", "Light theme with bright colors")
    
    // Apply high contrast theme
    applyHighContrastTheme()
    vt.AssertRGBSnapshot("high_contrast_theme", "High contrast theme with sharp color differences")
}
```

## Debugging Tests

### Debug Mode

Enable interactive debugging:

```go
func TestVisualWithDebug(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    vt.EnableDebugMode()  // Shows screen after each assertion
    // ...
}
```

Or via command line:

```bash
go test -tags visual -debug -run TestName
```

### Using Environment Variables

Enable debug output to stderr for detailed trace logging:

```bash
# Enable debug output for tvision framework
TVISION_DEBUG=1 go test -run TestWindowSwitchingVisual ./tvision -v

# Debug output is written to stderr, can be redirected
TVISION_DEBUG=1 go test -run TestName ./tvision 2>debug.log
```

### Viewing Test Output

```go
// Print current screen content
content := vt.DumpScreen()
t.Logf("Current screen:\n%s", content)

// Check specific regions
vt.AssertScreenContains("Expected text")

// Save failed output
if t.Failed() {
    os.WriteFile("failed_output.txt", []byte(content), 0644)
}
```

### Debugging Window Focus and Z-Order

When testing window switching and focus:

```go
func TestWindowFocusDebugging(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Add debug logging to track focus changes
    t.Logf("Creating test windows...")
    
    // Create overlapping windows to test Z-order
    win1 := NewTWindow(NewTRect(5, 3, 35, 12), "Window 1", wnNoNumber)
    win2 := NewTWindow(NewTRect(15, 6, 45, 15), "Window 2", wnNoNumber)
    win3 := NewTWindow(NewTRect(25, 9, 55, 18), "Window 3", wnNoNumber)
    
    desktop.Insert(win1)
    desktop.Insert(win2)
    desktop.Insert(win3)
    
    // Window 3 should be on top and active initially
    vt.AssertSnapshot("all_windows_initial", "Three windows stacked on desktop")
    
    // When clicking on overlapped windows, be careful with coordinates
    // Windows may overlap, so click positions matter!
    
    // To click Window 1 when partially covered:
    // Find a visible area not covered by other windows
    vt.Click(10, 4)  // Click in Window 1's visible area
    vt.AssertSnapshot("window1_activated", "Window 1 brought to front and activated")
    
    // After Window 1 moves to front, old click coordinates may hit it
    // instead of the intended window. Recalculate positions!
    
    // To click Window 2 after Window 1 is on top:
    vt.Click(40, 7)  // Adjusted to hit Window 2's new visible area
    vt.AssertSnapshot("window2_activated", "Window 2 brought to front and activated")
}
```

#### Common Window Focus Issues

1. **Window not activating on click**: 
   - Check if click coordinates actually hit the window
   - Verify window bounds and overlaps
   - Windows with double borders (╔═══╗) are active

2. **Z-order not changing**:
   - Ensure `OfTopSelect` flag is set (automatic window raising)
   - Check that `MoveToFront()` is called properly
   - Verify owner's view list is correctly ordered

3. **Wrong window receiving events**:
   - After Z-order changes, click coordinates may hit different windows
   - Recalculate click positions after window reordering
   - Use debug output to verify which window is at a position

### Common Issues

1. **Empty snapshots**: Ensure views are marked as visible and exposed
2. **Mismatched sizes**: Use consistent terminal dimensions
4. **Wrong coordinates**: Remember 0-based indexing
5. **Window click coordinates**: Account for window overlap after Z-order changes
6. **Active window indication**: Double borders (╔═══╗) show active windows

## Examples

### Testing Window Management

```go
func TestVisualWindowOperations(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    desktop := NewTDeskTop(NewTRect(0, 0, 80, 24))
    vt.SetupApp(desktop)
    
    // Add first window
    win1 := NewTWindow(NewTRect(5, 2, 40, 12), "Window 1", wnNoNumber)
    desktop.Insert(win1)
    vt.AssertSnapshot("window_1_added", "First window added to desktop")
    
    // Add overlapping window
    win2 := NewTWindow(NewTRect(20, 5, 55, 15), "Window 2", wnNoNumber)
    desktop.Insert(win2)
    vt.AssertSnapshot("window_2_overlapping", "Second window overlapping the first")
    
    // Click on first window to bring to front
    vt.Click(10, 5)
    vt.AssertSnapshot("window_1_active", "First window reactivated and brought to front")
    
    // Close window
    vt.Click(6, 2)  // Click close button
    vt.AssertSnapshot("window_1_closed", "Desktop with only second window visible")
}
```

### Testing Window Switching and Z-Order

```go
func TestVisualWindowSwitching(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    desktop := NewTDeskTop(NewTRect(0, 0, 80, 24))
    vt.SetupApp(desktop)
    
    // Create three overlapping windows
    win1 := NewTWindow(NewTRect(5, 3, 35, 12), "Window 1", wnNoNumber)
    win2 := NewTWindow(NewTRect(15, 6, 45, 15), "Window 2", wnNoNumber)
    win3 := NewTWindow(NewTRect(25, 9, 55, 18), "Window 3", wnNoNumber)
    
    desktop.Insert(win1)
    desktop.Insert(win2)
    desktop.Insert(win3)
    vt.AssertSnapshot("three_windows", "Three windows on desktop")
    
    // Window 3 is on top and active (double border ╔═══╗)
    
    // Click Window 1's visible area (not covered by other windows)
    vt.Click(10, 4)
    vt.AssertSnapshot("window1_active", "Window 1 clicked and activated")
    
    // Window 1 now on top - adjust coordinates for Window 2
    vt.Click(40, 7)  // Click in Window 2's still-visible area
    vt.AssertSnapshot("window2_active", "Window 2 clicked and activated")
    
    // Test clicking on desktop background
    vt.Click(60, 20)  // Click outside all windows
    vt.AssertSnapshot("background_click", "Desktop background clicked")
    
    // Reactivate by clicking Window 3
    vt.Click(50, 10)
    vt.AssertSnapshot("window3_reactivated", "Window 3 reactivated after background click")
}
```

### Testing Terminal Resizing

```go
func TestVisualTerminalResize(t *testing.T) {
    // Start with a smaller terminal
    vt := NewVisualTest(t, 60, 20)
    
    desktop := NewTDeskTop(NewTRect(0, 0, 60, 19))
    vt.SetupApp(desktop)
    
    // Create a window in the small terminal
    win := NewTWindow(NewTRect(5, 2, 45, 12), "Resizable", wnNoNumber)
    win.Insert(NewTStaticText(NewTRect(2, 1, 35, 3), "Content in small terminal"))
    desktop.Insert(win)
    vt.AssertSnapshot("small_terminal", "Window in 60x20 terminal")
    
    // Resize to larger terminal
    vt.ResizeTerminal(100, 30)
    vt.AssertSnapshot("after_resize", "Same window after resize to 100x30")
    
    // Add a new window that uses the expanded space
    win2 := NewTWindow(NewTRect(50, 5, 90, 20), "New Space", wnNoNumber)
    win2.Insert(NewTStaticText(NewTRect(2, 1, 35, 3), "Using expanded area"))
    desktop.Insert(win2)
    vt.AssertSnapshot("with_new_window", "New window using expanded terminal space")
    
    // Resize back to smaller - windows remain but viewport changes
    vt.ResizeTerminal(60, 20)
    vt.AssertSnapshot("resized_back", "Terminal resized back to 60x20 - some content may be clipped")
}
```

### Testing Menus

```go
func TestVisualMenuNavigation(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Create desktop with menu bar
    desktop := NewTDeskTop(NewTRect(0, 1, 80, 24))
    menuBar := createTestMenuBar()
    
    app := vt.SetupApp(desktop)
    app.menuBar = menuBar
    
    // Test menu navigation
    vt.AssertSnapshot("menu_initial", "Menu bar with no menu opened")
    
    vt.SendKey(kbF10)  // Activate menu
    vt.AssertSnapshot("menu_activated", "File menu opened with items visible")
    
    vt.SendKey(kbDown)  // Navigate down
    vt.AssertSnapshot("menu_item_selected", "New item highlighted in File menu")
    
    vt.SendKey(kbRight)  // Next menu
    vt.AssertSnapshot("menu_next", "Edit menu opened after right arrow")
    
    vt.SendKey(kbEsc)  // Close menu
    vt.AssertSnapshot("menu_closed", "All menus closed after Escape")
}
```

### Testing Dialogs

```go
func TestVisualDialogInteraction(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    desktop := NewTDeskTop(NewTRect(0, 0, 80, 24))
    vt.SetupApp(desktop)
    
    // Create and show dialog
    dialog := NewTDialog(NewTRect(20, 8, 60, 16), "Confirm")
    dialog.Insert(NewTStaticText(NewTRect(2, 2, 38, 3), "Are you sure?"))
    dialog.Insert(NewTButton(NewTRect(8, 5, 18, 7), "~Y~es", cmYes, bfDefault))
    dialog.Insert(NewTButton(NewTRect(22, 5, 32, 7), "~N~o", cmNo, bfNormal))
    
    desktop.Insert(dialog)
    // NOTE: No vt.Wait() needed - AssertSnapshot calls WaitForIdle()
    vt.AssertSnapshot("dialog_shown", "Modal dialog with Yes button focused")
    
    // Tab to No button
    vt.SendKey(kbTab)
    vt.AssertSnapshot("dialog_no_focused", "Dialog with No button focused")
    
    // Press Enter to select No
    vt.SendKey(kbEnter)
    vt.AssertSnapshot("dialog_closed", "Desktop after dialog closed")
}
```

## Advanced Topics

### Custom Assertions

```go
func assertWindowTitle(t *testing.T, vt *VisualTest, title string) {
    content := vt.DumpScreen()
    if !strings.Contains(content, title) {
        t.Errorf("Window title %q not found", title)
        t.Logf("Screen content:\n%s", content)
    }
}
```

### Testing Resize Behavior

```go
func TestVisualResize(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    // Initial setup...
    
    // Simulate terminal resize
    vt.ResizeTerminal(100, 30)
    // NOTE: No vt.Wait() needed - AssertSnapshot calls WaitForIdle()
    vt.AssertSnapshot("after_resize", "Desktop and windows after terminal resize")
}
```

### Performance Testing

```go
func TestVisualPerformance(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    // NOTE: No defer vt.Cleanup() needed - handled automatically
    
    desktop := NewTDeskTop(NewTRect(0, 0, 80, 24))
    vt.SetupApp(desktop)
    
    start := time.Now()
    
    // Add many windows
    for i := 0; i < 10; i++ {
        bounds := NewTRect(i*2, i, i*2+30, i+10)
        window := NewTWindow(bounds, fmt.Sprintf("Window %d", i), wnNoNumber)
        desktop.Insert(window)
    }
    
    // NOTE: No explicit vt.Wait() - AssertSnapshot calls WaitForIdle()
    elapsed := time.Since(start)
    
    if elapsed > 100*time.Millisecond {
        t.Errorf("Rendering took too long: %v", elapsed)
    }
    
    vt.AssertSnapshot("many_windows", "Desktop with 10 windows in cascade")
}
```

## How the Testing Framework Works

### Production Event Flow in Tests

The visual testing framework uses the **same event flow as production applications**:

1. **Real Event Loop**: `SetupApp()` starts `app.Run()` in a goroutine
2. **Natural Event Processing**: Mouse clicks, key presses, and drags flow through the real event loop
3. **Modal Operations**: Operations like `DragView()` that create nested event loops work correctly
4. **Automatic Cleanup**: Tests automatically stop when they end via Go's `t.Cleanup()`

### Key Features

- **Production-identical behavior**: Tests exercise the exact same code paths as real apps
- **Real timing**: Events flow with realistic timing through the actual framework  
- **Modal support**: Nested event loops (like window dragging) work naturally
- **Simple test code**: Clean, straightforward test writing
- **Automatic resource cleanup**: Can't forget to clean up

### Example: How Window Dragging Works

```go
func TestWindowDragVisual(t *testing.T) {
    vt := NewVisualTest(t, 70, 20)
    
    desktop := NewTDeskTop(bounds)
    vt.SetupApp(desktop)  // Starts real event loop
    
    window := NewTWindow(bounds, "Drag Me", WnNoNumber)
    desktop.Insert(window)
    
    // NOTE: No vt.Wait() needed - AssertSnapshot calls WaitForIdle()
    vt.AssertSnapshot("before_drag", "Window at original position")
    
    // This drag operation uses DragView's modal event loop
    vt.Drag(25, 3, 35, 8)  // Queues mouse events
    vt.AssertSnapshot("after_drag", "Window moved to new position after drag")
}
```

When you call `vt.Drag()`:
1. Mouse events are queued in the test terminal
2. The running event loop picks them up
3. `TWindow` receives the mouse down and calls `DragView()`  
4. `DragView()` starts its modal loop (production behavior)
5. The modal loop processes the drag events
6. Control returns when the mouse is released

## Troubleshooting

### Problem: Tests pass locally but fail in CI

**Solution**: Ensure consistent terminal size and environment:
```go
vt := NewVisualTest(t, 80, 25)  // Always use same size
```

### Problem: Snapshots differ only in whitespace

**Solution**: Normalize whitespace in snapshots:
```go
// Snapshots automatically trim trailing spaces
vt.AssertSnapshot("normalized", "View with expected appearance")
```

### Problem: Tests are flaky

**Solutions**:
1. AssertSnapshot calls WaitForIdle() automatically, but you can add explicit `vt.Wait()` if needed for special cases
2. Use deterministic component positions
3. Avoid time-dependent content
4. Initialize random seeds if used

### Problem: Can't click on specific element

**Solution**: Use visual debugging to find coordinates:
```go
vt.EnableDebugMode()
// Or print screen with coordinates
content := vt.DumpScreen()
t.Logf("Screen:\n%s", content)
```

## Contributing

When adding new visual tests:

1. Follow the naming convention: `TestVisual<Feature>`
2. Add build tag: `// +build visual`
3. Document complex test scenarios
4. Keep snapshots minimal (test only what's needed)
5. Update this guide with new patterns

## Reference

### Key Constants

```go
// Common key codes
kbEsc, kbEnter, kbTab, kbSpace
kbUp, kbDown, kbLeft, kbRight
kbHome, kbEnd, kbPgUp, kbPgDn
kbF1...kbF12
kbCtrlA...kbCtrlZ
kbAltA...kbAltZ

// Window flags
wnNoNumber    // No window number
wfMove        // Can be moved
wfGrow        // Can be resized
wfClose       // Has close button
wfZoom        // Has zoom button
```

### VisualTest API

```go
type VisualTest struct { ... }

// Creation
func NewVisualTest(t *testing.T, width, height int) *VisualTest
func (vt *VisualTest) SetupApp(desktop *TDeskTop) *TProgram
// NOTE: Cleanup() is called automatically via t.Cleanup() - no manual call needed

// Actions
func (vt *VisualTest) SendKey(keyCode uint16)
func (vt *VisualTest) SendKeyWithModifiers(keyCode uint16, alt, ctrl bool)
func (vt *VisualTest) SendKeys(text string)
func (vt *VisualTest) Click(x, y int)
func (vt *VisualTest) DoubleClick(x, y int)
func (vt *VisualTest) Drag(x1, y1, x2, y2 int)
func (vt *VisualTest) Wait()  // Rarely needed - AssertSnapshot calls WaitForIdle()

// Assertions
func (vt *VisualTest) AssertSnapshot(name string, expectedVisual string)        // Text-only snapshot (ignores colors) - calls WaitForIdle() internally
func (vt *VisualTest) AssertRGBSnapshot(name string, expectedVisual string)     // RGB snapshot (captures colors) - calls WaitForIdle() internally
func (vt *VisualTest) AssertScreenContains(text string)
func (vt *VisualTest) AssertWindowCount(expected int)

// Debugging
func (vt *VisualTest) DumpScreen() string
// Debug mode is enabled with -debug flag
```