# Turbo Vision Go User Manual

A comprehensive guide for developing terminal user interface (TUI) applications with tvision-go.

## Table of Contents
1. [Getting Started](#getting-started)
2. [Core Concepts](#core-concepts)
3. [Creating Your First Application](#creating-your-first-application)
4. [Working with Views](#working-with-views)
5. [Windows and Dialogs](#windows-and-dialogs)
6. [Event Handling](#event-handling)
7. [Menus and Commands](#menus-and-commands)
8. [Common UI Controls](#common-ui-controls)
9. [Extended Color Support](#extended-color-support)
10. [File Dialogs](#file-dialogs)
11. [Custom Views](#custom-views)
12. [Best Practices](#best-practices)

## Getting Started

### Installation

```bash
go get github.com/oetiker/tvision-go
```

### Basic Application Structure

Every Turbo Vision Go application follows this pattern:

```go
package main

import (
    "github.com/oetiker/tvision-go/tvision"
)

func main() {
    // Create application with default components (desktop, menu bar, status line)
    app := tvision.NewTApplication(nil)
    
    // CRITICAL: Set self reference for proper method dispatch
    app.SetSelf(app)
    
    // Ensure proper cleanup
    defer app.ShutDown()
    
    // Add your windows/dialogs here
    // (The application already has a DeskTop)
    
    // Run the application - returns nothing
    app.Run()
}
```

## Core Concepts

### The View Hierarchy

Turbo Vision Go uses a hierarchical view system where everything on screen is a view:

- **TView**: Base interface for all visual elements
- **TGroup**: Container that can hold other views (windows, dialogs)
- **TWindow**: Moveable, resizable containers with frames
- **TDialog**: Modal windows for user interaction
- **TDeskTop**: The main application workspace

### Coordinate System

- Origin (0,0) is at the top-left corner
- X increases to the right
- Y increases downward
- All coordinates are character-based, not pixel-based

```go
// Define a rectangle
bounds := tvision.TRect{
    A: tvision.TPoint{X: 10, Y: 5},   // Top-left corner
    B: tvision.TPoint{X: 50, Y: 20},  // Bottom-right corner
}
```

### The Self-Reference Pattern

**Critical:** When creating custom views in tvision-go, you MUST call `SetSelf()` in the constructor to enable proper method dispatch:

```go
type MyView struct {
    *tvision.TBaseView
}

func NewMyView(bounds tvision.TRect) *MyView {
    v := &MyView{
        TBaseView: tvision.NewTBaseView(bounds),
    }
    v.SetSelf(v)  // ESSENTIAL - enables virtual method dispatch!
    return v
}
```

## Creating Your First Application

### Custom Application with Menu and Status Line

When you need to customize the menu bar or status line, you can pass initialization functions:

```go
package main

import (
    "github.com/oetiker/tvision-go/tvision"
)

type MyApp struct {
    tvision.TApplication  // Embed by VALUE, not pointer
}

func NewMyApp() *MyApp {
    app := &MyApp{}
    
    // Initialize embedded TApplication with custom init functions
    app.TApplication = *tvision.NewTApplication(&tvision.ProgramInitFuncs{
        MenuBar:    app.InitMenuBar,
        StatusLine: app.InitStatusLine,
        // DeskTop not specified, uses default
    })  // Note the dereference with *
    
    // CRITICAL: Set self reference for proper method dispatch
    app.SetSelf(app)
    
    return app
}

func (app *MyApp) InitMenuBar(bounds tvision.TRect) *tvision.TMenuBar {
    // Adjust bounds (like C++ does)
    bounds.B.Y = bounds.A.Y + 1
    
    // Build custom menu bar
    fileMenu := tvision.NewSubMenuBuilder("~F~ile", tvision.KbAltF, tvision.HcNoContext).
        AddItem("~N~ew", CmFileNew, tvision.KbCtrlN, tvision.HcNoContext, "Ctrl+N").
        AddItem("~O~pen...", CmFileOpen, tvision.KbF3, tvision.HcNoContext, "F3").
        AddSeparator().
        AddItem("E~x~it", tvision.CmQuit, tvision.KbAltX, tvision.HcNoContext, "Alt+X").
        Build()
    
    editMenu := tvision.NewSubMenuBuilder("~E~dit", tvision.KbAltE, tvision.HcNoContext).
        AddItem("~U~ndo", tvision.CmUndo, tvision.KbCtrlZ, tvision.HcNoContext, "Ctrl+Z").
        AddSeparator().
        AddItem("Cu~t~", tvision.CmCut, tvision.KbCtrlX, tvision.HcNoContext, "Ctrl+X").
        AddItem("~C~opy", tvision.CmCopy, tvision.KbCtrlC, tvision.HcNoContext, "Ctrl+C").
        AddItem("~P~aste", tvision.CmPaste, tvision.KbCtrlV, tvision.HcNoContext, "Ctrl+V").
        Build()
    
    return tvision.NewTMenuBar(bounds, fileMenu, editMenu)
}

func (app *MyApp) InitStatusLine(bounds tvision.TRect) *tvision.TStatusLine {
    // Adjust bounds (like C++ does)
    bounds.A.Y = bounds.B.Y - 1
    
    // Build status line items
    items := tvision.NewTStatusItem("~F1~ Help", tvision.KbF1, tvision.CmHelp,
        tvision.NewTStatusItem("~Alt-X~ Exit", tvision.KbAltX, tvision.CmQuit,
            tvision.NewTStatusItem("~F10~ Menu", tvision.KbF10, tvision.CmMenu, nil)))
    
    def := tvision.NewTStatusDef(0, 0xFFFF, items, nil)
    return tvision.NewTStatusLine(bounds, def)
}

func main() {
    app := NewMyApp()
    defer app.ShutDown()
    
    // Add your windows here...
    
    app.Run()
}
```

This pattern mimics the C++ Turbo Vision approach where derived classes pass their initialization functions through the constructor chain.

### Hello World Window

```go
package main

import (
    "github.com/oetiker/tvision-go/tvision"
)

func main() {
    // Create application with defaults (nil means use default desktop, menu bar, status line)
    app := tvision.NewTApplication(nil)
    defer app.ShutDown()
    
    // Create a simple window
    bounds := tvision.TRect{
        A: tvision.TPoint{X: 20, Y: 5},
        B: tvision.TPoint{X: 60, Y: 15},
    }
    window := tvision.NewTWindow(bounds, "Hello, World!", 1)  // Window number
    
    // Add static text to window
    textBounds := tvision.TRect{
        A: tvision.TPoint{X: 5, Y: 2},
        B: tvision.TPoint{X: 35, Y: 3},
    }
    text := tvision.NewTStaticText(textBounds, "Welcome to Turbo Vision Go!")
    window.Insert(text)
    
    // Insert window into the application's DeskTop
    app.DeskTop.Insert(window)
    
    // Run the application
    app.Run()
}
```

## Working with Views

### View States

Views have states that control their behavior:

```go
// Common state flags
tvision.SfVisible    // View is visible
tvision.SfActive     // View is active
tvision.SfSelected   // View is selected
tvision.SfFocused    // View has focus
tvision.SfDisabled   // View is disabled
tvision.SfModal      // View is modal

// Set states
view.SetState(tvision.SfVisible, true)   // Show view
view.SetState(tvision.SfDisabled, true)  // Disable view

// Check states
if view.GetState(tvision.SfFocused) {
    // View has focus
}
```

### View Options

Options control view behavior:

```go
// Common options
tvision.OfSelectable   // Can be selected
tvision.OfTopSelect    // Selects on top
tvision.OfFramed       // Has a frame
tvision.OfCentered     // Centered in owner

// Set options in constructor
view.Options |= tvision.OfSelectable | tvision.OfCentered
```

### Drawing in Views

Override the `Draw()` method to customize appearance:

```go
func (v *MyView) Draw() {
    // Get draw buffer
    b := tvision.NewDrawBuffer()
    
    // Clear background
    b.MoveChar(0, ' ', v.GetColor(1), v.Size.X)
    
    // Draw text
    b.MoveStr(2, "Hello from MyView", v.GetColor(2))
    
    // Write to screen
    v.WriteLine(0, 0, v.Size.X, 1, b)
}
```

## Windows and Dialogs

### Creating Windows

Windows are the primary containers for your UI:

```go
// Create a window with title and number
window := tvision.NewTWindow(
    bounds,
    "My Window",
    tvision.WnNoNumber,  // or window number
)

// Window flags
window.Flags = tvision.WfMove | tvision.WfGrow | tvision.WfClose | tvision.WfZoom

// Add a frame (automatic with NewTWindow)
// The frame provides borders and title bar
```

### Creating Dialogs

Dialogs are modal windows for user interaction:

```go
func CreateDialog() *tvision.TDialog {
    bounds := tvision.TRect{
        A: tvision.TPoint{X: 20, Y: 8},
        B: tvision.TPoint{X: 60, Y: 17},
    }
    
    dialog := tvision.NewTDialog(bounds, "Confirm Action")
    
    // Add static text
    textBounds := tvision.TRect{
        A: tvision.TPoint{X: 5, Y: 2},
        B: tvision.TPoint{X: 35, Y: 3},
    }
    text := tvision.NewTStaticText(textBounds, "Are you sure?")
    dialog.Insert(text)
    
    // Add OK button
    okBounds := tvision.TRect{
        A: tvision.TPoint{X: 10, Y: 5},
        B: tvision.TPoint{X: 20, Y: 7},
    }
    okBtn := tvision.NewTButton(okBounds, "~O~K", tvision.CmOK, tvision.BfDefault)
    dialog.Insert(okBtn)
    
    // Add Cancel button
    cancelBounds := tvision.TRect{
        A: tvision.TPoint{X: 22, Y: 5},
        B: tvision.TPoint{X: 32, Y: 7},
    }
    cancelBtn := tvision.NewTButton(cancelBounds, "~C~ancel", tvision.CmCancel, tvision.BfNormal)
    dialog.Insert(cancelBtn)
    
    return dialog
}

// Execute dialog
result := app.ExecuteDialog(CreateDialog())
if result == tvision.CmOK {
    // User clicked OK
}
```

## Event Handling

### Event Types

```go
const (
    EvNothing   = 0x0000  // No event
    EvMouse     = 0x0001  // Mouse event
    EvKeyDown   = 0x0002  // Keyboard event (Note: Use EvKeyDown, not EvKeyboard)
    EvCommand   = 0x0100  // Command event
    EvBroadcast = 0x0200  // Broadcast event
)
```

### Handling Events

Override `HandleEvent()` to process events:

```go
func (v *MyView) HandleEvent(event *tvision.TEvent) {
    // Call base implementation first
    v.TBaseView.HandleEvent(event)
    
    // Handle specific events
    switch event.What {
    case tvision.EvKeyDown:  // Note: Use EvKeyDown, not EvKeyboard
        v.handleKeyboard(event)
    case tvision.EvMouse:
        v.handleMouse(event)
    case tvision.EvCommand:
        v.handleCommand(event)
    }
}

func (v *MyView) handleKeyboard(event *tvision.TEvent) {
    switch event.KeyDown.KeyCode {
    case tvision.KbEnter:
        // Handle Enter key
        v.doAction()
        v.ClearEvent(event)  // Mark event as handled
    case tvision.KbEsc:
        // Handle Escape key
        v.cancel()
        v.ClearEvent(event)
    }
}

func (v *MyView) handleMouse(event *tvision.TEvent) {
    if event.Mouse.Buttons == tvision.MbLeftButton {
        if event.Mouse.DoubleClick {
            // Handle double-click
            v.activate()
            v.ClearEvent(event)
        }
    }
}

func (v *MyView) handleCommand(event *tvision.TEvent) {
    switch event.Command.Command {
    case tvision.CmOK:
        v.confirm()
        v.ClearEvent(event)
    case tvision.CmCancel:
        v.cancel()
        v.ClearEvent(event)
    }
}
```

### Event Flow

1. Events originate from user input (keyboard, mouse)
2. Application receives and routes events
3. Events flow through the view hierarchy
4. Views can handle, modify, or pass events

### Keyboard Handling and Function Keys

Turbo Vision Go provides comprehensive keyboard support including function keys, navigation keys, and modifier combinations. Due to terminal limitations, some key combinations might not work directly, so we provide workarounds.

#### Function Key Workarounds

Many terminal emulators have limited support for function keys, especially when combined with modifiers. Turbo Vision Go provides an **Alt+number workaround** that's enabled by default:

```go
// Alt+number mappings (enabled by default)
Alt+1 through Alt+9  →  F1-F9
Alt+0                →  F10
Alt+-                →  F11
Alt+=                →  F12
```

To use these workarounds:
1. Press ESC followed quickly by the number/symbol, or
2. Hold Alt and press the number/symbol (if your terminal supports Alt)

You can disable this workaround if you need the original Alt+number combinations:

```go
// Disable function key workarounds globally
tvision.EnableFunctionKeyWorkarounds = false

// Now Alt+1 produces KbAlt1 instead of KbF1
```

#### Standard Function Key Alternatives

Besides the Alt+number workaround, these standard alternatives usually work:

```go
// Shift+F1 through Shift+F12 produce F13-F24
Shift+F1   →  F13  (KeyF13)
Shift+F2   →  F14  (KeyF14)
...
Shift+F12  →  F24  (KeyF24)

// Some terminals support Ctrl+F and Ctrl+Shift+F combinations
Ctrl+F1    →  F25  (KeyF25)
Ctrl+F2    →  F26  (KeyF26)
...
```

#### Common Keyboard Constants

```go
// Function keys
tvision.KbF1 through tvision.KbF12

// Navigation keys
tvision.KbUp, KbDown, KbLeft, KbRight
tvision.KbHome, KbEnd, KbPgUp, KbPgDn
tvision.KbIns, KbDel

// Control combinations
tvision.KbCtrlA through tvision.KbCtrlZ
tvision.KbCtrlEnter, KbCtrlTab

// Alt combinations (when workarounds disabled)
tvision.KbAltA through tvision.KbAltZ
tvision.KbAlt0 through tvision.KbAlt9

// Special keys
tvision.KbEsc, KbEnter, KbTab, KbBackSpace
tvision.KbSpace, KbShiftTab
```

#### Handling Keyboard Events

```go
func (v *MyView) HandleEvent(event *tvision.TEvent) {
    v.TBaseView.HandleEvent(event)
    
    if event.What == tvision.EvKeyDown {
        switch event.KeyDown.KeyCode {
        case tvision.KbF1:
            v.showHelp()
            tvision.ClearEvent(event)
            
        case tvision.KbF5:
            v.refresh()
            tvision.ClearEvent(event)
            
        case tvision.KbCtrlS:
            v.save()
            tvision.ClearEvent(event)
            
        case tvision.KbAltX:
            v.exit()
            tvision.ClearEvent(event)
        }
        
        // Check for printable characters
        if event.KeyDown.CharCode >= 32 && event.KeyDown.CharCode <= 126 {
            v.handleChar(rune(event.KeyDown.CharCode))
            tvision.ClearEvent(event)
        }
    }
}
```

#### Testing Keyboard Support

Use the keyboard test demo to verify which keys work in your terminal:

```bash
cd demos/keyboard_test
go build
./keyboard_test
```

This will show you the exact key codes received for each key press, helping you debug keyboard issues.

### Common Pattern: ESC Key to Quit

A common UI pattern is allowing users to quit the application with the ESC key. To implement this, override the application's `HandleEvent` method:

```go
// Custom application with ESC handling
type MyApp struct {
    tvision.TApplication  // Embed by VALUE
}

func NewMyApp() *MyApp {
    app := &MyApp{
        TApplication: *tvision.NewTApplication(nil),  // Dereference to get value
    }
    app.SetSelf(app)  // Important: enable virtual dispatch
    return app
}

func (app *MyApp) HandleEvent(event *tvision.TEvent) {
    // Let base class handle first
    app.TApplication.HandleEvent(event)
    
    // Handle ESC key to quit
    if event.What == tvision.EvKeyDown {
        if event.KeyDown.KeyCode == tvision.KbEsc {
            // Convert ESC to quit command
            quitEvent := tvision.NewCommandEvent(tvision.CmQuit)
            app.PutEvent(&quitEvent)
            tvision.ClearEvent(event)
        }
    }
}

// Usage in main
func main() {
    app := NewMyApp()  // Use custom app with ESC handling
    defer app.ShutDown()
    
    // Add your windows and views...
    
    app.Run()
}
```

This pattern converts the ESC key press into a `CmQuit` command, which the application framework handles to exit gracefully.

## Menus and Commands

### Creating Menu Bar

```go
func CreateMenuBar(bounds tvision.TRect) *tvision.TMenuBar {
    menuBar := tvision.NewTMenuBar(bounds,
        tvision.NewSubMenu("~F~ile", tvision.KbAltF, tvision.HcNoContext,
            tvision.NewMenuItem("~N~ew", tvision.CmNew, tvision.KbCtrlN, tvision.HcNoContext, "Ctrl+N"),
            tvision.NewMenuItem("~O~pen...", tvision.CmOpen, tvision.KbCtrlO, tvision.HcNoContext, "Ctrl+O"),
            tvision.NewMenuItem("~S~ave", tvision.CmSave, tvision.KbCtrlS, tvision.HcNoContext, "Ctrl+S"),
            tvision.NewMenuLine(),
            tvision.NewMenuItem("E~x~it", tvision.CmQuit, tvision.KbAltX, tvision.HcNoContext, "Alt+X"),
        ),
        tvision.NewSubMenu("~E~dit", tvision.KbAltE, tvision.HcNoContext,
            tvision.NewMenuItem("~U~ndo", tvision.CmUndo, tvision.KbCtrlZ, tvision.HcNoContext, "Ctrl+Z"),
            tvision.NewMenuItem("~R~edo", tvision.CmRedo, tvision.KbCtrlY, tvision.HcNoContext, "Ctrl+Y"),
            tvision.NewMenuLine(),
            tvision.NewMenuItem("Cu~t~", tvision.CmCut, tvision.KbCtrlX, tvision.HcNoContext, "Ctrl+X"),
            tvision.NewMenuItem("~C~opy", tvision.CmCopy, tvision.KbCtrlC, tvision.HcNoContext, "Ctrl+C"),
            tvision.NewMenuItem("~P~aste", tvision.CmPaste, tvision.KbCtrlV, tvision.HcNoContext, "Ctrl+V"),
        ),
    )
    return menuBar
}

// Add menu bar to application
menuBar := CreateMenuBar(tvision.TRect{
    A: tvision.TPoint{X: 0, Y: 0},
    B: tvision.TPoint{X: 80, Y: 1},
})
app.Insert(menuBar)
```

### Defining Custom Commands

```go
// Define command constants (start at 100 to avoid conflicts)
const (
    CmMyCommand    = 100
    CmAnotherCmd   = 101
    CmSpecialAction = 102
)

// Handle commands in your view or application
func (a *MyApplication) HandleEvent(event *tvision.TEvent) {
    a.TApplication.HandleEvent(event)
    
    if event.What == tvision.EvCommand {
        switch event.Command.Command {
        case CmMyCommand:
            a.doMyCommand()
            a.ClearEvent(event)
        case CmAnotherCmd:
            a.doAnotherCommand()
            a.ClearEvent(event)
        }
    }
}
```

## ScrollBars

### Overview

ScrollBars provide a visual way for users to navigate through content that extends beyond the visible area of a view. Turbo Vision Go supports both horizontal and vertical scrollbars with comprehensive mouse and keyboard interaction.

### Creating ScrollBars with StandardScrollBar

The easiest way to add scrollbars to a window is using the `StandardScrollBar` method:

```go
type MyWindow struct {
    tvision.TWindow
    vScrollBar *tvision.TScrollBar
    hScrollBar *tvision.TScrollBar
    contentView *ContentView
}

func NewMyWindow() *MyWindow {
    bounds := tvision.NewTRect(5, 2, 70, 20)
    w := &MyWindow{
        TWindow: *tvision.NewTWindow(bounds, "My Window", 1), // Dereference!
    }
    
    // CRITICAL: Set Self for proper event dispatch
    w.SetSelf(w)
    
    // Create standard scrollbars
    w.vScrollBar = w.StandardScrollBar(tvision.SbVertical | tvision.SbHandleKeyboard)
    w.hScrollBar = w.StandardScrollBar(tvision.SbHorizontal | tvision.SbHandleKeyboard)
    
    // Set scrollbar parameters (value, min, max, pageSize, step)
    w.vScrollBar.SetParams(0, 0, 100, 10, 1)  // 100 lines, 10 visible
    w.hScrollBar.SetParams(0, 0, 200, 50, 1)  // 200 columns, 50 visible
    
    return w
}
```

### ScrollBar Options

```go
// ScrollBar creation options
const (
    SbVertical       = 0x01  // Create vertical scrollbar
    SbHorizontal     = 0x00  // Create horizontal scrollbar (default)
    SbHandleKeyboard = 0x02  // Enable keyboard navigation
)
```

### Handling ScrollBar Events

ScrollBars send broadcast events when their value changes. Handle these in your window's `HandleEvent` method:

```go
func (w *MyWindow) HandleEvent(event *tvision.TEvent) {
    // Handle scrollbar events FIRST
    if event.What == tvision.EvBroadcast {
        switch event.Message.Command {
        case tvision.CmScrollBarChanged:
            if event.Message.InfoPtr == w.vScrollBar {
                // Vertical scrollbar changed
                w.scrollContent(0, w.vScrollBar.Value)
                tvision.ClearEvent(event)
            } else if event.Message.InfoPtr == w.hScrollBar {
                // Horizontal scrollbar changed
                w.scrollContent(w.hScrollBar.Value, 0)
                tvision.ClearEvent(event)
            }
        }
    }
    
    // Let base window handle other events
    w.TWindow.HandleEvent(event)
}

func (w *MyWindow) scrollContent(x, y int) {
    // Update your content view's scroll position
    if w.contentView != nil {
        w.contentView.SetScrollPos(x, y)
        w.contentView.DrawView()
    }
}
```

### ScrollBar Parameters

Use `SetParams` to configure scrollbar behavior:

```go
// SetParams(value, min, max, pageSize, stepSize)
scrollBar.SetParams(
    0,    // Current value
    0,    // Minimum value
    100,  // Maximum value
    10,   // Page size (for page up/down)
    1,    // Step size (for arrow clicks)
)
```

### Complete ScrollBar Example

### Complete ScrollBar Example

```go
package main

import (
    "fmt"
    "github.com/oetiker/tvision-go/tvision"
)

// ContentView that displays scrollable content
type ContentView struct {
    *tvision.TBaseView
    scrollX, scrollY int
    maxLines, maxCols int
}

func NewContentView(bounds tvision.TRect) *ContentView {
    v := &ContentView{
        TBaseView: tvision.NewTBaseView(bounds),
        maxLines:  200,  // 200 lines of content
        maxCols:   100,  // 100 columns wide
    }
    v.SetSelf(v)
    return v
}

func (v *ContentView) Draw() {
    for y := 0; y < v.Size.Y; y++ {
        buf := tvision.NewTDrawBuffer(v.Size.X)
        
        lineNum := y + v.scrollY
        if lineNum < v.maxLines {
            line := fmt.Sprintf("Line %03d: ", lineNum)
            
            // Add horizontal content
            for x := len(line); x < v.maxCols; x++ {
                if x % 10 == 0 {
                    line += fmt.Sprintf("%d", (x/10)%10)
                } else {
                    line += "."
                }
            }
            
            // Apply horizontal scroll
            if v.scrollX < len(line) {
                line = line[v.scrollX:]
            }
            
            color := tvision.GetThemeColor(tvision.ThemeListNormal)
            buf.MoveStr(0, line, color)
        }
        
        v.WriteBuf(0, y, v.Size.X, 1, buf)
    }
}

func (v *ContentView) SetScrollPos(x, y int) {
    v.scrollX = x
    v.scrollY = y
}

// ScrollWindow demonstrates scrollbar integration (embedding by VALUE)
type ScrollWindow struct {
    tvision.TWindow  // Embed by VALUE - this is the Go way!
    vScrollBar *tvision.TScrollBar
    hScrollBar *tvision.TScrollBar
    contentView *ContentView
}

func NewScrollWindow() *ScrollWindow {
    bounds := tvision.NewTRect(5, 2, 70, 20)
    w := &ScrollWindow{
        TWindow: *tvision.NewTWindow(bounds, "ScrollBar Demo", 1), // Dereference to get value
    }
    
    // Clean SetSelf pattern
    w.SetSelf(w)
    
    // Create content view
    contentBounds := tvision.NewTRect(1, 1, bounds.B.X-bounds.A.X-1, bounds.B.Y-bounds.A.Y-2)
    w.contentView = NewContentView(contentBounds)
    w.Insert(w.contentView)
    
    // Create scrollbars using StandardScrollBar
    w.vScrollBar = w.StandardScrollBar(tvision.SbVertical | tvision.SbHandleKeyboard)
    w.hScrollBar = w.StandardScrollBar(tvision.SbHorizontal | tvision.SbHandleKeyboard)
    
    // Configure scrollbar ranges
    w.vScrollBar.SetParams(0, 0, w.contentView.maxLines - w.contentView.Size.Y, 10, 1)
    w.hScrollBar.SetParams(0, 0, w.contentView.maxCols - w.contentView.Size.X, 5, 1)
    
    return w
}

func (w *ScrollWindow) HandleEvent(event *tvision.TEvent) {
    // Handle scrollbar events BEFORE base class
    if event.What == tvision.EvBroadcast {
        switch event.Message.Command {
        case tvision.CmScrollBarChanged:
            if event.Message.InfoPtr == w.vScrollBar {
                w.contentView.SetScrollPos(w.contentView.scrollX, w.vScrollBar.Value)
                w.contentView.DrawView()
                tvision.ClearEvent(event)
            } else if event.Message.InfoPtr == w.hScrollBar {
                w.contentView.SetScrollPos(w.hScrollBar.Value, w.contentView.scrollY)
                w.contentView.DrawView()
                tvision.ClearEvent(event)
            }
        }
    }
    
    // Let base window handle other events
    w.TWindow.HandleEvent(event)
}

func main() {
    app := tvision.NewTApplication()
    defer app.ShutDown()
    
    window := NewScrollWindow()
    app.DeskTop.Insert(window)
    
    app.Run()
}
```

### ScrollBar User Interactions

ScrollBars respond to various user interactions:

**Mouse:**
- Click arrows: Scroll by step size
- Click page area: Jump toward mouse position
- Drag thumb: Direct positioning

**Keyboard (with SbHandleKeyboard):**
- Arrow keys: Scroll by step
- Page Up/Down: Scroll by page size
- Home/End: Go to min/max values

### Best Practices

1. **Handle broadcast events first** before calling base HandleEvent
2. **Set proper scrollbar ranges** based on content size - max should be `contentSize - viewSize`
3. **Update content immediately** when scrollbar changes
4. **Use StandardScrollBar** for consistent positioning
5. **Check InfoPtr** to identify which scrollbar sent the event

## Common UI Controls

### Buttons

Buttons can be activated by:
- Clicking with the mouse (press and release while over the button)
- Pressing Enter or Space when focused
- Using the accelerator key (Alt + highlighted letter)

```go
// Create button with accelerator (~O~ makes 'O' the hotkey)
button := tvision.NewTButton(
    bounds,
    "~O~K",           // Label with accelerator
    tvision.CmOK,     // Command to send
    tvision.BfDefault, // Button flags (BfDefault, BfNormal, BfBroadcast)
)
```

#### Button Focus Behavior

By default, buttons in Turbo Vision do NOT grab keyboard focus when clicked with the mouse (classic behavior). To enable modern UX where buttons gain focus on click, add the `BfGrabFocus` flag:

```go
// Button that grabs focus when clicked
button := tvision.NewTButton(
    bounds,
    "~C~lick Me",
    tvision.CmCustom,
    tvision.BfNormal | tvision.BfGrabFocus, // Add BfGrabFocus for click-to-focus
)
```

With `BfGrabFocus`, clicking the button will:
1. Give it keyboard focus (shown with focused color)
2. Allow activation with Space/Enter keys
3. Make it part of Tab navigation

This matches modern UI expectations where clicking a control gives it focus.

### Input Lines

```go
// Create input line with max length
inputLine := tvision.NewTInputLine(bounds, 50)  // Max 50 characters

// Set initial text
inputLine.SetData("Initial text")

// Get text value
text := inputLine.GetData()
```

### Check Boxes

```go
// Single checkbox
checkBox := tvision.NewTCheckBox(bounds, "Enable feature")

// Get/set state
if checkBox.Mark == 'X' {
    // Checked
}
checkBox.Press()  // Toggle state
```

### Radio Buttons

```go
// Create radio button group
items := []string{
    "Option 1",
    "Option 2", 
    "Option 3",
}
radioButtons := tvision.NewTRadioButtons(bounds, items)

// Get selected index
selected := radioButtons.Value
```

### List Boxes

```go
// Create list box
bounds := tvision.TRect{A: tvision.TPoint{X: 5, Y: 5}, B: tvision.TPoint{X: 35, Y: 15}}
scrollBar := tvision.NewTScrollBar(scrollBounds)
listBox := tvision.NewTListBox(bounds, 1, scrollBar)

// Add items to list
collection := tvision.NewTStringCollection()
collection.Insert("Item 1")
collection.Insert("Item 2")
collection.Insert("Item 3")
listBox.NewList(collection)

// Get selected item
focused := listBox.Focused
```

### Static Text

```go
// Display non-interactive text
text := tvision.NewTStaticText(bounds, "This is static text\nSupports multiple lines")

// Centered text
text := tvision.NewTStaticText(bounds, "Centered Text")
text.Options |= tvision.OfCenterX
```

## Extended Color Support

### Overview

Turbo Vision Go provides comprehensive color support beyond the traditional 16-color BIOS palette. Modern terminals support millions of colors through RGB values, 256-color palettes, and styled text. The extended color system allows you to use these capabilities while maintaining backward compatibility with traditional Turbo Vision applications.

### Color Types

#### TColorRGB - 24-bit True Color

Represents colors using Red, Green, and Blue components (0-255 each):

```go
// Create RGB colors directly
red := tvision.TColorRGB{R: 255, G: 0, B: 0}
purple := tvision.TColorRGB{R: 128, G: 0, B: 128}
teal := tvision.TColorRGB{R: 0, G: 128, B: 128}

// Create from hex values
blue := tvision.NewTColorRGB(0x0000FF)     // #0000FF
orange := tvision.NewTColorRGB(0xFF8800)   // #FF8800
darkGreen := tvision.NewTColorRGB(0x006400) // #006400

// Convert to hex for storage/display
hex := blue.ToUint32() // Returns 0x0000FF
```

#### TColorXTerm - 256-Color Palette

Uses the standard xterm-256 color palette:

```go
// XTerm colors use indices 0-255
basic := tvision.TColorXTerm{Index: 12}      // Bright blue
cube := tvision.TColorXTerm{Index: 196}      // Red from RGB cube
gray := tvision.TColorXTerm{Index: 244}      // Gray from grayscale ramp

// Index ranges:
// 0-15:    Standard 16 colors (compatible with BIOS)
// 16-231:  6x6x6 RGB cube
// 232-255: 24 grayscale levels
```

#### TColorBIOS - Classic 4-bit Colors

Traditional DOS/BIOS colors for compatibility:

```go
// BIOS colors use the classic 4-bit encoding
black := tvision.TColorBIOS{Value: 0x00}
lightGray := tvision.TColorBIOS{Value: 0x07}
brightWhite := tvision.TColorBIOS{Value: 0x0F}
```

#### TColorDesired - Universal Color Container

A flexible type that can hold any color format:

```go
// Create colors in any format
defaultFg := tvision.NewColorDefault()                    // Terminal default
biosYellow := tvision.NewColorBIOS(0x0E)                 // BIOS bright yellow
rgbMagenta := tvision.NewColorRGB(255, 0, 255)          // RGB magenta
rgbFromHex := tvision.NewColorRGBHex(0x00FF00)          // RGB green from hex
xtermOrange := tvision.NewColorXTerm(208)               // XTerm orange

// Check color type and convert
if rgbMagenta.IsRGB() {
    rgb := rgbMagenta.AsRGB()
    fmt.Printf("R:%d G:%d B:%d\n", rgb.R, rgb.G, rgb.B)
}

// Automatic conversion to BIOS when needed
biosEquivalent := rgbMagenta.ToBIOS(true) // true for foreground
```

### Color Attributes and Styles

#### TColorAttr - Complete Cell Attributes

Combines foreground, background, and text styles:

```go
// Create styled text with RGB colors
attr := tvision.NewColorAttr(
    tvision.NewColorRGB(255, 200, 0),    // Gold foreground
    tvision.NewColorRGB(0, 0, 64),       // Dark blue background
    tvision.StyleBold | tvision.StyleUnderline,
)

// Create from traditional BIOS attribute
biosAttr := tvision.NewColorAttrBIOS(0x1F)  // White on blue

// Available style flags
styles := tvision.StyleBold | 
          tvision.StyleItalic | 
          tvision.StyleUnderline | 
          tvision.StyleBlink |
          tvision.StyleReverse | 
          tvision.StyleStrike
```

### Extended Draw Buffer

The `TDrawBufferEx` provides full color support for drawing:

```go
func (v *MyView) Draw() {
    bounds := v.GetExtent()
    buffer := tvision.NewTDrawBufferEx(bounds.B.X)
    
    // Simple RGB text
    buffer.MoveRGB(0, "RGB Colors!", 255, 128, 0)
    
    // Text with full attributes
    attr := tvision.NewColorAttr(
        tvision.NewColorRGB(0, 255, 0),     // Green text
        tvision.NewColorXTerm(234),         // Dark gray background
        tvision.StyleBold,
    )
    buffer.MoveStr(0, "Bold Green Text", attr)
    
    // Fill with character and color
    buffer.MoveChar(0, '█', attr, bounds.B.X)
    
    // Write buffer to screen
    v.WriteLine(0, 0, bounds.B.X, 1, buffer.ToBasicBuffer())
}
```

### Creating Color Gradients

Generate smooth color transitions for visual effects:

```go
func (v *MyView) DrawGradient() {
    bounds := v.GetExtent()
    buffer := tvision.NewTDrawBufferEx(bounds.B.X)
    
    // Create a gradient from blue to red
    startColor := tvision.TColorRGB{R: 0, G: 0, B: 255}
    endColor := tvision.TColorRGB{R: 255, G: 0, B: 0}
    background := tvision.NewColorDefault()
    
    // Draw gradient text
    buffer.MoveGradient(0, "Gradient Text Effect!", startColor, endColor, background)
    
    // Create multi-line gradient
    for y := 0; y < bounds.B.Y; y++ {
        // Calculate color for this line
        t := float32(y) / float32(bounds.B.Y-1)
        r := uint8(float32(startColor.R)*(1-t) + float32(endColor.R)*t)
        g := uint8(float32(startColor.G)*(1-t) + float32(endColor.G)*t)
        b := uint8(float32(startColor.B)*(1-t) + float32(endColor.B)*t)
        
        lineAttr := tvision.NewColorAttr(
            tvision.NewColorRGB(r, g, b),
            tvision.NewColorDefault(),
            0,
        )
        buffer.MoveChar(0, '█', lineAttr, bounds.B.X)
        v.WriteLine(0, y, bounds.B.X, 1, buffer.ToBasicBuffer())
    }
}
```

### Color Themes and Palettes

Create consistent color schemes using extended palettes:

```go
// Define a modern dark theme
type DarkTheme struct {
    Background   tvision.TColorAttr
    Text        tvision.TColorAttr
    Border      tvision.TColorAttr
    Highlight   tvision.TColorAttr
    Error       tvision.TColorAttr
    Success     tvision.TColorAttr
}

func CreateDarkTheme() *DarkTheme {
    return &DarkTheme{
        Background: tvision.NewColorAttr(
            tvision.NewColorRGB(200, 200, 200),  // Light gray text
            tvision.NewColorRGB(30, 30, 40),     // Dark background
            0,
        ),
        Text: tvision.NewColorAttr(
            tvision.NewColorRGB(220, 220, 220),
            tvision.NewColorRGB(30, 30, 40),
            0,
        ),
        Border: tvision.NewColorAttr(
            tvision.NewColorRGB(100, 100, 120),
            tvision.NewColorRGB(30, 30, 40),
            0,
        ),
        Highlight: tvision.NewColorAttr(
            tvision.NewColorRGB(255, 255, 255),
            tvision.NewColorRGB(60, 100, 180),
            tvision.StyleBold,
        ),
        Error: tvision.NewColorAttr(
            tvision.NewColorRGB(255, 100, 100),
            tvision.NewColorDefault(),
            tvision.StyleBold,
        ),
        Success: tvision.NewColorAttr(
            tvision.NewColorRGB(100, 255, 100),
            tvision.NewColorDefault(),
            tvision.StyleBold,
        ),
    }
}
```

### Backward Compatibility

The extended color system maintains full compatibility with traditional Turbo Vision code:

```go
// Traditional TAttribute still works
oldAttr := tvision.TAttribute(0x1F)  // White on blue

// Automatic conversion when needed
colorAttr := tvision.TAttributeToColorAttr(oldAttr)
backToBasic := tvision.ColorAttrToTAttribute(colorAttr)

// TDrawBuffer and TDrawBufferEx are interchangeable
basicBuffer := tvision.NewTDrawBuffer(80)
extBuffer := tvision.NewTDrawBufferEx(80)

// Convert between buffer types
extFromBasic := basicBuffer.ToExtendedBuffer()
basicFromExt := extBuffer.ToBasicBuffer()
```

### Color Conversion and Quantization

When targeting terminals with limited color support, colors are automatically quantized:

```go
// RGB to BIOS conversion (for 16-color terminals)
rgb := tvision.TColorRGB{R: 200, G: 100, B: 50}
bios := tvision.RGBtoBIOS(rgb)  // Finds nearest BIOS color

// XTerm-256 to BIOS conversion
xterm := tvision.TColorXTerm{Index: 208}  // Orange
biosEquiv := tvision.XTerm256toXTerm16(xterm.Index)

// Check terminal capabilities and adapt
func ChooseColorMode() {
    if TerminalSupportsRGB() {
        // Use full RGB colors
        return tvision.NewColorRGB(255, 128, 0)
    } else if TerminalSupports256() {
        // Use XTerm-256 palette
        return tvision.NewColorXTerm(208)
    } else {
        // Fall back to BIOS colors
        return tvision.NewColorBIOS(0x06)
    }
}
```

### Best Practices for Extended Colors

1. **Terminal Detection**: Check terminal capabilities before using extended colors:
   ```go
   // Detect color support level
   if term := os.Getenv("TERM"); strings.Contains(term, "256color") {
       // Safe to use 256 colors
   }
   ```

2. **Provide Fallbacks**: Always provide BIOS color alternatives for compatibility:
   ```go
   func GetHighlightColor(extended bool) tvision.TColorDesired {
       if extended {
           return tvision.NewColorRGB(100, 200, 255)  // Bright blue
       }
       return tvision.NewColorBIOS(0x0B)  // Cyan
   }
   ```

3. **Consistent Themes**: Use color themes to maintain visual consistency:
   ```go
   type ColorScheme interface {
       GetWindowFrame() tvision.TColorAttr
       GetMenuBar() tvision.TColorAttr
       GetStatusLine() tvision.TColorAttr
   }
   ```

4. **Performance Considerations**: Extended colors may impact performance on some terminals:
   ```go
   // Cache converted colors for repeated use
   var colorCache = make(map[tvision.TColorRGB]tvision.TColorBIOS)
   
   func CachedRGBtoBIOS(rgb tvision.TColorRGB) tvision.TColorBIOS {
       if bios, ok := colorCache[rgb]; ok {
           return bios
       }
       bios := tvision.RGBtoBIOS(rgb)
       colorCache[rgb] = bios
       return bios
   }
   ```

5. **Accessibility**: Consider color blindness and contrast:
   ```go
   // Ensure sufficient contrast
   func HasGoodContrast(fg, bg tvision.TColorRGB) bool {
       // Calculate relative luminance
       fgLum := 0.299*float64(fg.R) + 0.587*float64(fg.G) + 0.114*float64(fg.B)
       bgLum := 0.299*float64(bg.R) + 0.587*float64(bg.G) + 0.114*float64(bg.B)
       
       // Check contrast ratio
       ratio := (math.Max(fgLum, bgLum) + 0.05) / (math.Min(fgLum, bgLum) + 0.05)
       return ratio >= 4.5  // WCAG AA standard
   }
   ```

6. **Style Usage**: Use text styles to enhance, not replace, color coding:
   ```go
   // Good: Use both color and style for emphasis
   errorAttr := tvision.NewColorAttr(
       tvision.NewColorRGB(255, 100, 100),
       tvision.NewColorDefault(),
       tvision.StyleBold | tvision.StyleUnderline,
   )
   
   // Avoid: Relying only on color
   badError := tvision.NewColorAttr(
       tvision.NewColorRGB(255, 0, 0),
       tvision.NewColorDefault(),
       0,  // No style - harder to distinguish
   )
   ```

## File Dialogs

### Overview

File dialogs provide a standard way for users to browse and select files or directories. Turbo Vision Go includes a comprehensive file dialog system with support for:

- Opening files
- Saving files with overwrite confirmation
- Directory browsing
- File pattern filtering
- Path completion
- Custom dialog configurations

### Quick Start: Using Helper Functions

The simplest way to use file dialogs is through the helper functions:

```go
// Open a file
fileName := tvision.OpenFileDialog("*.txt")
if fileName != "" {
    // User selected a file
    fmt.Printf("Selected: %s\n", fileName)
}

// Save a file
saveLocation := tvision.SaveFileDialog("*.go")
if saveLocation != "" {
    // User specified a save location
    fmt.Printf("Save to: %s\n", saveLocation)
}

// General purpose dialog
result := tvision.StdFileDialog("Select File", "*.json", tvision.FdOpenButton)
```

### Creating Custom File Dialogs

For more control over the dialog's appearance and behavior:

```go
// Create a custom file dialog
dialog := tvision.NewTFileDialog(
    "*.go",                // File pattern filter
    "Select Go File",      // Dialog title
    "~F~ile Name",        // Input line label
    tvision.FdOkButton | tvision.FdCancelButton | tvision.FdHelpButton,
    0,                     // History ID (0 for none)
)

// Set initial directory
dialog.SetDirectory("/path/to/directory")

// Execute the dialog
if app.ExecuteDialog(dialog, nil) != tvision.CmCancel {
    selectedFile := dialog.GetFileName()
    fmt.Printf("Selected: %s\n", selectedFile)
}
```

### File Dialog Options

Configure dialog behavior with these flags:

```go
const (
    FdOkButton      = 0x0001  // Show OK button
    FdCancelButton  = 0x0002  // Show Cancel button
    FdHelpButton    = 0x0004  // Show Help button
    FdNoLoadDir     = 0x0100  // Don't load directory on init
    FdOpenButton    = 0x0001  // Alias for OK in Open dialog
    FdSaveButton    = 0x0001  // Alias for OK in Save dialog
    FdReplaceButton = 0x0008  // Show Replace button
)
```

### Working with File Filters

File dialogs support pattern-based filtering:

```go
// Single extension filter
dialog := tvision.NewTFileDialog("*.txt", "Text Files", "~F~ile",
    tvision.FdOkButton | tvision.FdCancelButton, 0)

// Multiple extensions (basic pattern matching)
dialog := tvision.NewTFileDialog("*.{go,mod}", "Go Files", "~F~ile",
    tvision.FdOkButton | tvision.FdCancelButton, 0)

// All files
dialog := tvision.NewTFileDialog("*", "All Files", "~F~ile",
    tvision.FdOkButton | tvision.FdCancelButton, 0)

// Directories only (note the trailing slash)
dialog := tvision.NewTFileDialog("*/", "Select Directory", "~D~irectory",
    tvision.FdOkButton | tvision.FdCancelButton, 0)
```

### Complete Example: File Manager Dialog

Here's a complete example from `examples/file_selector_demo.go` showing how to integrate file dialogs into an application:

```go
// FileSelectorApp demonstrates file dialog usage
type FileSelectorApp struct {
    *tvision.TApplication
    selectedFile string
}

// openFile shows the standard open file dialog
func (app *FileSelectorApp) openFile() {
    fileName := tvision.OpenFileDialog("*")
    if fileName != "" {
        app.selectedFile = fileName
        app.updateFileInfo("File Opened", fileName)
    }
}

// saveFile shows the standard save file dialog
func (app *FileSelectorApp) saveFile() {
    fileName := tvision.SaveFileDialog("*")
    if fileName != "" {
        app.selectedFile = fileName
        app.updateFileInfo("File Save Location", fileName)
    }
}

// changeDirectory shows a dialog for directory selection
func (app *FileSelectorApp) changeDirectory() {
    // Create dialog configured for directories
    dialog := tvision.NewTFileDialog("*/", "Change Directory", "~D~irectory",
        tvision.FdOkButton | tvision.FdCancelButton, 0)
    
    if app.ExecuteDialog(dialog, nil) != tvision.CmCancel {
        newDir := dialog.GetFileName()
        if newDir != "" {
            os.Chdir(newDir)
            app.updateFileInfo("Directory Changed", newDir)
        }
    }
}

// openWithFilter demonstrates filtered file selection
func (app *FileSelectorApp) openWithFilter(filter, description string) {
    dialog := tvision.NewTFileDialog(filter, 
        "Open " + description, 
        "~F~ile Name",
        tvision.FdOkButton | tvision.FdCancelButton | tvision.FdHelpButton, 
        0)
    
    if app.ExecuteDialog(dialog, nil) != tvision.CmCancel {
        fileName := dialog.GetFileName()
        if fileName != "" {
            app.selectedFile = fileName
            app.updateFileInfo("Filtered Selection", fileName)
        }
    }
}
```

### File Input Line with Auto-Completion

The `TFileInputLine` component provides file name auto-completion:

```go
// Create a file input line
inputBounds := tvision.NewTRect(3, 4, 47, 5)
fileInput := tvision.NewTFileInputLine(inputBounds, 79)  // Max 79 chars

// The input line supports:
// - Tab key for auto-completion
// - Automatic path expansion
// - Directory traversal

// Get the entered file path
fileName := fileInput.GetText()
```

### Handling File Dialog Events

File dialogs generate specific commands that you can handle:

```go
func (app *MyApp) HandleEvent(event *tvision.TEvent) {
    app.TApplication.HandleEvent(event)
    
    if event.What == tvision.EvCommand {
        switch event.Message.Command {
        case tvision.CmFileOpen:
            // File was selected for opening
            app.openSelectedFile()
            tvision.ClearEvent(event)
            
        case tvision.CmFileSave:
            // File was selected for saving
            app.saveToSelectedFile()
            tvision.ClearEvent(event)
            
        case tvision.CmFileReplace:
            // User confirmed file replacement
            app.replaceFile()
            tvision.ClearEvent(event)
        }
    }
}
```

### Advanced: Custom File List

For specialized file browsing needs, use `TFileList` directly:

```go
// Create a file list with scroll bar
scrollBar := tvision.NewTScrollBar(scrollBounds)
fileList := tvision.NewTFileList(listBounds, scrollBar)

// Set file pattern filter
fileList.SetPattern("*.go")

// Change directory
fileList.SetDirectory("/path/to/directory")

// Get selected file
selectedFile := fileList.GetSelectedFile()

// Handle double-click to open
func (f *TFileList) HandleEvent(event *tvision.TEvent) {
    f.TSortedListBox.HandleEvent(event)
    
    if event.What == tvision.EvKeyDown && 
       event.KeyDown.KeyCode == tvision.KbEnter {
        selected := f.GetSelectedFile()
        if selected != "" {
            info, _ := os.Stat(selected)
            if info.IsDir() {
                f.ReadDirectory(selected)  // Navigate into directory
            } else {
                // File selected - trigger action
                message := tvision.NewMessage(tvision.CmFileOpen, selected)
                tvision.PostEvent(message)
            }
        }
    }
}
```

### Best Practices for File Dialogs

1. **Always Check Return Values**: Users can cancel dialogs
   ```go
   if fileName := tvision.OpenFileDialog("*"); fileName != "" {
       // Process file
   }
   ```

2. **Handle File Permissions**: Check if files are readable/writable
   ```go
   info, err := os.Stat(fileName)
   if err != nil {
       tvision.MessageBox("Cannot access file", 
           tvision.MfError | tvision.MfOkButton)
       return
   }
   ```

3. **Provide Clear Filters**: Use descriptive filter patterns
   ```go
   // Good: Clear what's being filtered
   dialog := tvision.NewTFileDialog("*.go", "Go Source Files", ...)
   
   // Better: Support multiple related extensions
   dialog := tvision.NewTFileDialog("*.{go,mod,sum}", "Go Project Files", ...)
   ```

4. **Remember User's Directory**: Preserve navigation context
   ```go
   var lastDirectory string
   
   func openWithMemory() {
       dialog := tvision.NewTFileDialog("*", "Open", "File", ...)
       if lastDirectory != "" {
           dialog.SetDirectory(lastDirectory)
       }
       
       if app.ExecuteDialog(dialog, nil) != tvision.CmCancel {
           fileName := dialog.GetFileName()
           lastDirectory = filepath.Dir(fileName)
           // Process file...
       }
   }
   ```

5. **Validate Save Locations**: Ensure write permissions
   ```go
   func validateSaveLocation(path string) bool {
       dir := filepath.Dir(path)
       
       // Check if directory exists
       if info, err := os.Stat(dir); err != nil || !info.IsDir() {
           tvision.MessageBox("Invalid directory", 
               tvision.MfError | tvision.MfOkButton)
           return false
       }
       
       // Check write permission (create temp file)
       tempFile := filepath.Join(dir, ".write_test")
       if file, err := os.Create(tempFile); err != nil {
           tvision.MessageBox("Cannot write to directory", 
               tvision.MfError | tvision.MfOkButton)
           return false
       } else {
           file.Close()
           os.Remove(tempFile)
       }
       
       return true
   }
   ```

### File Dialog Commands Reference

```go
// Standard file dialog commands
const (
    CmFileOpen    = 1000  // Open file command
    CmFileSave    = 1001  // Save file command
    CmFileReplace = 1002  // Replace existing file
    CmFileNew     = 1003  // Create new file
    CmFileClose   = 1004  // Close file
    CmFileQuit    = 1005  // Quit application
)
```

For a complete working example demonstrating all file dialog features, see `examples/file_selector_demo.go`.

## Custom Views

### Creating a Custom View

```go
package main

import "github.com/yourusername/tvision-go/tvision"

// Custom view that displays and edits a counter
type CounterView struct {
    *tvision.TBaseView
    counter int
    label   string
}

func NewCounterView(bounds tvision.TRect, label string) *CounterView {
    v := &CounterView{
        TBaseView: tvision.NewTBaseView(bounds),
        counter:   0,
        label:     label,
    }
    v.SetSelf(v)  // CRITICAL: Enable virtual dispatch
    v.Options |= tvision.OfSelectable
    v.EventMask = tvision.EvKeyboard | tvision.EvMouse
    return v
}

func (v *CounterView) Draw() {
    b := tvision.NewDrawBuffer()
    
    // Clear background
    color := v.GetColor(1)
    if v.GetState(tvision.SfFocused) {
        color = v.GetColor(2)  // Different color when focused
    }
    b.MoveChar(0, ' ', color, v.Size.X)
    
    // Draw label and counter
    text := fmt.Sprintf("%s: %d", v.label, v.counter)
    b.MoveStr(2, text, color)
    
    // Draw increment/decrement hints when focused
    if v.GetState(tvision.SfFocused) {
        b.MoveStr(v.Size.X-15, "[+/- to change]", color)
    }
    
    v.WriteLine(0, 0, v.Size.X, 1, b)
}

func (v *CounterView) HandleEvent(event *tvision.TEvent) {
    v.TBaseView.HandleEvent(event)
    
    if event.What == tvision.EvKeyboard {
        switch event.KeyDown.CharScan.CharCode {
        case '+':
            v.counter++
            v.DrawView()
            v.ClearEvent(event)
        case '-':
            v.counter--
            v.DrawView()
            v.ClearEvent(event)
        }
    }
}

func (v *CounterView) GetPalette() *tvision.TPalette {
    // Define custom colors
    palette := &tvision.TPalette{
        Colors: []byte{
            0x17,  // Normal: white on blue
            0x1F,  // Focused: bright white on blue
        },
    }
    return palette
}
```

### Composite Custom Views

```go
// Custom dialog with multiple controls (embedding by VALUE)
type SettingsDialog struct {
    tvision.TDialog  // Embed by VALUE
    nameInput    *tvision.TInputLine
    enableCheck  *tvision.TCheckBox
    modeRadio    *tvision.TRadioButtons
}

func NewSettingsDialog() *SettingsDialog {
    bounds := tvision.TRect{
        A: tvision.TPoint{X: 15, Y: 5},
        B: tvision.TPoint{X: 65, Y: 20},
    }
    
    d := &SettingsDialog{
        TDialog: *tvision.NewTDialog(bounds, "Settings"),  // Dereference
    }
    d.SetSelf(d)
    
    // Add name input
    d.Insert(tvision.NewTStaticText(
        tvision.TRect{A: tvision.TPoint{X: 3, Y: 2}, B: tvision.TPoint{X: 15, Y: 3}},
        "Name:",
    ))
    d.nameInput = tvision.NewTInputLine(
        tvision.TRect{A: tvision.TPoint{X: 15, Y: 2}, B: tvision.TPoint{X: 45, Y: 3}},
        30,
    )
    d.Insert(d.nameInput)
    
    // Add checkbox
    d.enableCheck = tvision.NewTCheckBox(
        tvision.TRect{A: tvision.TPoint{X: 3, Y: 4}, B: tvision.TPoint{X: 30, Y: 5}},
        "Enable advanced features",
    )
    d.Insert(d.enableCheck)
    
    // Add radio buttons
    modes := []string{"Basic", "Advanced", "Expert"}
    d.modeRadio = tvision.NewTRadioButtons(
        tvision.TRect{A: tvision.TPoint{X: 3, Y: 6}, B: tvision.TPoint{X: 30, Y: 9}},
        modes,
    )
    d.Insert(d.modeRadio)
    
    // Add buttons
    d.Insert(tvision.NewTButton(
        tvision.TRect{A: tvision.TPoint{X: 15, Y: 11}, B: tvision.TPoint{X: 25, Y: 13}},
        "~O~K",
        tvision.CmOK,
        tvision.BfDefault,
    ))
    
    d.Insert(tvision.NewTButton(
        tvision.TRect{A: tvision.TPoint{X: 27, Y: 11}, B: tvision.TPoint{X: 37, Y: 13}},
        "~C~ancel",
        tvision.CmCancel,
        tvision.BfNormal,
    ))
    
    return d
}

func (d *SettingsDialog) GetSettings() Settings {
    return Settings{
        Name:     d.nameInput.GetData(),
        Enabled:  d.enableCheck.Mark == 'X',
        Mode:     d.modeRadio.Value,
    }
}
```

## Best Practices

### 1. Always Call SetSelf()

When creating custom views, ALWAYS call `SetSelf()` in the constructor:

```go
func NewMyView(bounds tvision.TRect) *MyView {
    v := &MyView{
        TBaseView: tvision.NewTBaseView(bounds),
    }
    v.SetSelf(v)  // DON'T FORGET THIS!
    return v
}
```

### 2. Debug with Environment Variable

During development, enable self-tracking to catch missing `SetSelf()` calls:

```bash
TVISION_GO_SELF_TRACKING=1 ./myapp
```

### 3. Handle Cleanup

Implement proper cleanup for resources:

```go
func main() {
    app := tvision.NewTApplication()
    app.Init()
    defer app.ShutDown()  // Always clean up
    
    // Your application code
}
```

### 4. Event Handling Order

1. Call base implementation first
2. Handle your specific events
3. Use `ClearEvent()` to mark events as handled

```go
func (v *MyView) HandleEvent(event *tvision.TEvent) {
    v.TBaseView.HandleEvent(event)  // Base first
    
    if event.What == tvision.EvKeyboard {
        // Handle keyboard
        v.ClearEvent(event)  // Mark as handled
    }
}
```

### 5. Coordinate Calculations

Be careful with coordinate systems:

```go
// Global coordinates (screen-relative)
globalPos := v.MakeGlobal(tvision.TPoint{X: 0, Y: 0})

// Local coordinates (view-relative)
localPos := v.MakeLocal(globalPos)

// Check if point is within view
if v.MouseInView(event.Mouse.Where) {
    // Mouse is inside this view
}
```

### 6. Color Palettes

Define consistent color schemes:

```go
func (v *MyView) GetPalette() *tvision.TPalette {
    return &tvision.TPalette{
        Colors: []byte{
            0x70,  // Normal: black on gray
            0x74,  // Highlighted: blue on gray
            0x7F,  // Selected: white on gray
        },
    }
}

// Use colors in Draw()
func (v *MyView) Draw() {
    normalColor := v.GetColor(1)
    highlightColor := v.GetColor(2)
    selectedColor := v.GetColor(3)
}
```

### 7. Focus Management

Handle focus changes properly:

```go
func (v *MyView) SetState(state uint16, enable bool) {
    v.TBaseView.SetState(state, enable)
    
    if state == tvision.SfFocused {
        if enable {
            // Got focus
            v.showCursor()
        } else {
            // Lost focus
            v.hideCursor()
        }
        v.DrawView()  // Redraw with new state
    }
}
```

### 8. Modal Dialogs

Use `ExecuteDialog()` for modal behavior:

```go
dialog := NewMyDialog()
result := app.ExecuteDialog(dialog)

switch result {
case tvision.CmOK:
    // User confirmed
case tvision.CmCancel:
    // User cancelled
}
```

### 9. Memory Considerations

- Views are garbage collected when removed from groups
- Call `ShutDown()` for explicit cleanup
- Use object pools for frequently created/destroyed objects

### 10. Testing Tips

```go
// Test custom views in isolation
func TestMyView(t *testing.T) {
    bounds := tvision.TRect{
        A: tvision.TPoint{X: 0, Y: 0},
        B: tvision.TPoint{X: 40, Y: 10},
    }
    view := NewMyView(bounds)
    
    // Test event handling
    event := &tvision.TEvent{
        What: tvision.EvKeyboard,
        KeyDown: tvision.KeyDownEvent{
            KeyCode: tvision.KbEnter,
        },
    }
    view.HandleEvent(event)
    
    // Verify behavior
    // ...
}
```

## Common Pitfalls and Solutions

| Problem | Solution |
|---------|----------|
| Custom Draw() not called | Add `v.SetSelf(v)` to constructor |
| Events not received | Set `EventMask` properly |
| View not visible | Check `SfVisible` state and insertion |
| Focus issues | Ensure `OfSelectable` option is set |
| Colors wrong | Override `GetPalette()` method |
| Coordinates off | Use `MakeGlobal()`/`MakeLocal()` |
| Dialog won't close | Return command in `HandleEvent()` |
| Compilation errors with constructors | Check API signatures - many changed from C++ |
| Application has no DeskTop | Use `app.DeskTop`, not `app.Desktop` |
| Run() used as value | `app.Run()` returns nothing, not an error |

## Known Issues and Differences from C++ Turbo Vision

### Visual Differences

1. **Hotkey Display**: Currently, accelerator keys marked with `~` (like `~F~ile`) display the tildes literally instead of highlighting the hotkey character. In C++ Turbo Vision, the `F` would be highlighted/underlined.

2. **Button Appearance**: Buttons lack the 3D shadow effect present in C++ Turbo Vision. They appear flat instead of raised.

3. **Color Palette**: The default color scheme doesn't fully match the classic Turbo Vision appearance yet.

### API Differences

1. **Event Constants**: Use `EvKeyDown` instead of `EvKeyboard`:
   ```go
   // Correct
   if event.What == tvision.EvKeyDown { }
   
   // Wrong (will not work)
   if event.What == tvision.EvKeyboard { }
   ```

2. **Window Creation**: Window number parameter requires explicit casting:
   ```go
   // Cast WnNoNumber to int
   window := tvision.NewTWindow(bounds, "Title", int(tvision.WnNoNumber))
   ```

3. **Menu System**: Menus use linked structures instead of arrays:
   ```go
   // Create submenu using helper
   fileMenu := tvision.NewTSubMenu("~F~ile", tvision.KbAltF)
   fileMenu.Append(tvision.NewTMenuItem("~N~ew", CmNew, tvision.KbCtrlN, 
                                        tvision.HcNoContext, "", nil))
   
   // Link submenus together
   fileMenu.Next = editMenu.TMenuItem
   
   // Create main menu from first submenu
   mainMenu := tvision.NewTMenu(fileMenu.TMenuItem)
   menuBar := tvision.NewTMenuBar(bounds, mainMenu)
   ```

4. **Input Line API**: Use specific methods instead of generic GetData:
   ```go
   // Get text from input line
   text := inputLine.GetText()  // Not GetData()
   
   // Set text
   inputLine.SetText("value")   // Not SetData()
   ```

5. **Draw Buffer Creation**: Requires size parameter:
   ```go
   // Must specify buffer size
   buffer := tvision.NewTDrawBuffer(width)
   
   // For extended color support
   bufferEx := tvision.NewTDrawBufferEx(width)
   ```

6. **Status Line Construction**: Items must be linked:
   ```go
   // Status items are linked, not passed as separate arguments
   statusLine := tvision.NewTStatusLine(bounds,
       tvision.NewTStatusDef(0, 0xFFFF,
           tvision.NewTStatusItem("~F1~ Help", tvision.KbF1, tvision.CmHelp,
               tvision.NewTStatusItem("~Alt+X~ Exit", tvision.KbAltX, tvision.CmQuit, nil)),
           nil))
   ```

### Working Examples

For tested, working examples of all these patterns, see the demo applications in `/scratch/oetiker/tvision-go/demos/`:

- `01_minimal/` - Basic application lifecycle
- `02_static_text/` - Windows and text rendering
- `03_events/` - Event handling and display
- `04_controls/` - UI controls (buttons, checkboxes, etc.)
- `05_menus/` - Menu system implementation

## API Quick Reference

### Constructor Signatures

```go
// Application - nil for defaults, or pass custom init functions
app := tvision.NewTApplication(nil)  // Use default menu bar, status line, desktop

// Application with custom components
app := tvision.NewTApplication(&tvision.ProgramInitFuncs{
    MenuBar:    myMenuBarInit,     // Custom menu bar
    StatusLine: myStatusLineInit,  // Custom status line
    DeskTop:    myDeskTopInit,     // Custom desktop (rare)
})

// Windows - bounds, title, window number
window := tvision.NewTWindow(bounds, "Title", 1)

// Static text - bounds and text
text := tvision.NewTStaticText(bounds, "Text content")

// Buttons - bounds, label, command, flags
button := tvision.NewTButton(bounds, "~O~K", tvision.CmOK, tvision.BfDefault)

// Input lines - bounds and max length
input := tvision.NewTInputLine(bounds, 50)

// Status line - bounds and status definition
statusLine := tvision.NewTStatusLine(bounds, statusDef)

// Desktop - bounds (rarely created manually, TApplication creates one)
desktop := tvision.NewTDeskTop(bounds)
```

### Common Properties

```go
// TApplication
app.DeskTop      // The desktop (note capital T)
app.Run()        // Returns nothing
app.ShutDown()   // Cleanup

// TWindow
window.Flags     // Window behavior flags (WfMove, WfGrow, WfClose, WfZoom)
window.ZoomRect  // Saved position when zoomed

// Views
view.State       // View state flags
view.Options     // View options
view.Size        // TPoint with X, Y
view.Origin      // TPoint with X, Y
```

### Window Flags

```go
const (
    WfMove  = 0x01  // Window can be moved
    WfGrow  = 0x02  // Window can be resized
    WfClose = 0x04  // Window has close button
    WfZoom  = 0x08  // Window has zoom button
)
```

## Next Steps

1. Study the demo applications in `demos/`
2. Experiment with custom views
3. Build a simple application
4. Help fix the rendering issues!
5. Contribute back to the project

Remember: The key to success with tvision-go is understanding the self-reference pattern and following the established conventions. When in doubt, check the demo implementations for working examples.