# TProgram Analysis

## Overview

TProgram is the foundational application class in the TVision framework. It manages the overall application lifecycle, event processing, screen initialization, and coordinates the three main application components: MenuBar, StatusLine, and DeskTop. It serves as the root container for all UI elements and implements the main event loop.

## Go Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/tvision/tprogram.go`

### Key Structures

#### TProgram Structure
```go
type TProgram struct {
    TGroupCore  // Embed by value, not pointer
    *TProgInit

    // Static-like fields (would be class static in C++)
    Application     *TProgram
    StatusLine      *TStatusLine
    MenuBar         *TMenuBar
    DeskTop         *TDeskTop
    AppPalette      int
    EventTimeoutMs  int

    // Private fields
    pending       TEvent
    exitText      string
    timerQueue    TTimerQueue
    eventQueue    *TEventQueue
    keyFallback   *KeyFallbackHandler
    pasteDetector *PasteDetector

    // Event capture stack for modal operations
    captureStack  *TCaptureStack
}
```

#### TProgInit Structure
```go
type TProgInit struct {
    CreateStatusLine func(bounds TRect) *TStatusLine
    CreateMenuBar    func(bounds TRect) *TMenuBar
    CreateDeskTop    func(bounds TRect) *TDeskTop
}
```

### Application Lifecycle

#### 1. Initialization (NewTProgram)
- Accepts custom initialization functions or uses defaults
- Creates TGroupCore with initial screen bounds
- Initializes event handling systems (event queue, key fallback, paste detector)
- Sets up capture stack for modal operations
- Calls `initializeProgram()` to complete setup

#### 2. Component Creation Order (C++ Compatible)
```go
// CRITICAL: Follow C++ initialization order exactly
// Order MUST be: DeskTop -> StatusLine -> MenuBar

// 1. Create and insert DeskTop first
if p.CreateDeskTop != nil {
    p.DeskTop = p.CreateDeskTop(p.GetExtent())
    if p.DeskTop != nil {
        InsertView(p, p.DeskTop)
    }
}

// 2. Create and insert StatusLine second
if p.CreateStatusLine != nil {
    p.StatusLine = p.CreateStatusLine(p.GetExtent())
}
if p.StatusLine != nil {
    InsertView(p, p.StatusLine)
}

// 3. Create and insert MenuBar last
if p.CreateMenuBar != nil {
    p.MenuBar = p.CreateMenuBar(p.GetExtent())
}
if p.MenuBar != nil {
    InsertView(p, p.MenuBar)
}
```

#### 3. Screen and State Setup
- Initialize screen system
- Set program state flags: `SfVisible | SfSelected | SfFocused | SfModal | SfExposed`
- Perform initial draw and flush

### Event Loop Implementation

#### Main Event Loop (Execute)
```go
func (p *TProgram) Execute() uint16 {
    var event TEvent
    needsRedraw := true

    for p.EndState == 0 {
        p.GetEvent(&event)

        if event.What != EvNothing {
            // Route to capture stack first (modal dialogs, menus)
            if !p.RouteToCapture(&event) {
                // Normal event handling
                p.HandleEvent(&event)
            }
            // Mark for redraw if significant event
            if event.What != EvNothing && event.What != EvMouseMove &&
               event.What != EvMouseDown && event.What != EvMouseUp {
                needsRedraw = true
            }
        }

        // Handle idle processing when no events
        if event.What == EvNothing {
            p.Idle()

            // Redraw if needed
            if Screen != nil && needsRedraw {
                DrawView(p)
                needsRedraw = false
            }
        }
    }

    return p.EndState
}
```

#### Event Processing (GetEvent)
1. **Pending Event Check**: Returns any queued event first
2. **Platform Event Translation**: Converts tcell events to TVision events
3. **Event Preprocessing**:
   - Applies ESC+X fallback handling
   - Routes keyboard events to MenuBar/StatusLine first
   - Handles screen resize commands
   - Processes paste detection
4. **Event Routing Priority**:
   - MenuBar gets first chance at keyboard shortcuts (especially Alt+letter)
   - StatusLine gets second chance at keyboard events
   - Mouse events check StatusLine bounds

### Modal Dialog Management

#### Modern Go Approach (Channel-Based)
```go
func (p *TProgram) ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode {
    // Set modal state and center dialog
    dialog.SetState(SfModal, true)
    // ... positioning logic ...

    // Insert into desktop
    InsertView(p.DeskTop, dialog)

    // Create capture handler
    if dialogView, ok := dialog.(*TDialog); ok {
        dialogHandler := NewTDialogCaptureHandler(dialogView)
        p.PushCaptureHandler(dialogHandler)
        return dialogHandler.GetResult()
    }
    // ... fallback handler ...
}
```

#### Event Capture Stack
- **TCaptureStack**: Manages priority-based event routing
- **Modal Handling**: Views in capture stack get events first
- **No Local Event Loops**: Uses channels instead of blocking loops

### Screen Management

#### Screen Mode Changes (SetScreenMode)
```go
func (p *TProgram) SetScreenMode(mode uint16) {
    // Update video mode (reallocates buffer if SmUpdate)
    Screen.SetVideoMode(mode)

    // Re-initialize screen parameters
    p.InitScreen()

    // Update application bounds to new screen size
    width, height := Screen.GetSize()
    newBounds := NewTRect(0, 0, width, height)
    p.ChangeBounds(newBounds)

    // Force complete redraw
    p.SetState(SfExposed, false)
    p.SetState(SfExposed, true)
    p.Redraw()
}
```

#### Component Bounds Management (ChangeBounds)
- **MenuBar**: Always at top, full width (0,0,width,1)
- **StatusLine**: Always at bottom, full width (0,height-1,width,height)
- **DeskTop**: Fills space between MenuBar and StatusLine (0,1,width,height-1)

### Default Initialization Functions

#### InitStatusLine
```go
func InitStatusLine(bounds TRect) *TStatusLine {
    bounds.A.Y = bounds.B.Y - 1  // Bottom row

    // Create status items chain
    items := NewTStatusItem("~Alt-X~ Exit", KbAltX, CmQuit,
        NewTStatusItem("", KbF10, CmMenu,
            NewTStatusItem("", KbAltF3, CmClose,
                NewTStatusItem("", KbF5, CmZoom,
                    NewTStatusItem("", KbCtrlF5, CmResize, nil)))))

    statusDef := NewTStatusDef(0, 0xFFFF, items, nil)
    return NewTStatusLine(bounds, statusDef)
}
```

#### InitDeskTop
```go
func InitDeskTop(bounds TRect) *TDeskTop {
    bounds.A.Y++    // Skip menu bar
    bounds.B.Y--    // Skip status line
    return NewTDeskTop(bounds)
}
```

### Shutdown Process
```go
func (p *TProgram) ShutDown() {
    // Shutdown in reverse order of initialization
    if p.StatusLine != nil {
        p.Remove(p.StatusLine)
        p.StatusLine = nil
    }

    if p.MenuBar != nil {
        p.Remove(p.MenuBar)
        p.MenuBar = nil
    }

    if p.DeskTop != nil {
        p.Remove(p.DeskTop)
        p.DeskTop = nil
    }

    // Shutdown screen
    ShutdownScreen()
}
```

## C++ Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tprogram.cpp`

### Key Differences from Go Implementation

#### Static Members vs Instance Fields
```cpp
// Static members in C++
TStatusLine * _NEAR TProgram::statusLine = 0;
TMenuBar * _NEAR TProgram::menuBar = 0;
TDeskTop * _NEAR TProgram::deskTop = 0;
TProgram * _NEAR TProgram::application = 0;
int _NEAR TProgram::appPalette = apColor;
int _NEAR TProgram::eventTimeoutMs = 20;
TEvent _NEAR TProgram::pending;
TTimerQueue _NEAR TProgram::timerQueue;
```

#### Constructor Initialization
```cpp
TProgram::TProgram() noexcept :
    TProgInit( &TProgram::initStatusLine,
               &TProgram::initMenuBar,
               &TProgram::initDeskTop ),
    TGroup( TRect( 0,0,TScreen::screenWidth,TScreen::screenHeight ) )
{
    application = this;
    initScreen();
    state = sfVisible | sfSelected | sfFocused | sfModal | sfExposed;
    options = 0;
    buffer = TScreen::screenBuffer;

    // Same component creation order as Go
    if( createDeskTop != 0 && (deskTop = createDeskTop( getExtent() )) != 0 )
        insert(deskTop);
    if( createStatusLine != 0 && (statusLine = createStatusLine( getExtent() )) != 0 )
        insert(statusLine);
    if( createMenuBar != 0 && (menuBar = createMenuBar( getExtent() )) != 0 )
        insert(menuBar);
}
```

#### Event Processing Differences
```cpp
void TProgram::getEvent(TEvent& event)
{
    if( pending.what != evNothing )
        {
        event = pending;
        pending.what = evNothing;
        }
    else
        {
        TEventQueue::waitForEvents(eventWaitTimeout());
        event.getMouseEvent();
        if( event.what == evNothing )
            {
            event.getKeyEvent();
            if( event.what == evNothing )
                idle();
            }
        }

    // StatusLine gets keyboard and mouse events
    if( statusLine != 0 )
        {
        if( (event.what & evKeyDown) != 0 ||
            ( (event.what & evMouseDown) != 0 &&
              firstThat( viewHasMouse, &event ) == statusLine
            )
          )
            statusLine->handleEvent( event );
        }

    // Handle screen changes
    if( event.what == evCommand && event.message.command == cmScreenChanged )
        {
        setScreenMode( TDisplay::smUpdate );
        clearEvent(event);
        }
}
```

#### Modal Dialog Execution
```cpp
ushort TProgram::executeDialog( TDialog* pD, void* data )
{
    ushort c = cmCancel;

    if (validView(pD))
        {
        if (data)
            pD->setData(data);
        c = deskTop->execView(pD);  // Blocking call
        if ((c != cmCancel) && data)
            pD->getData(data);
        destroy(pD);
        }

    return c;
}
```

#### Timer Management
```cpp
TTimerId TProgram::setTimer( uint timeoutMs, int periodMs )
{
    return timerQueue.setTimer( timeoutMs, periodMs );
}

void TProgram::idle()
{
    if( statusLine != 0 )
        statusLine->update();

    if( commandSetChanged == True )
        {
        message( this, evBroadcast, cmCommandSetChanged, 0 );
        commandSetChanged = False;
        }

    timerQueue.collectExpiredTimers( handleTimeout, this );
}
```

## Key Implementation Differences

### 1. **Memory Management**
- **C++**: Manual memory management with destroy/new
- **Go**: Garbage collection, nil assignments for cleanup

### 2. **Modal Dialog Handling**
- **C++**: Blocking `execView()` calls with local event loops
- **Go**: Channel-based non-blocking approach with capture stack

### 3. **Event Processing**
- **C++**: Direct platform polling with timeout management
- **Go**: tcell event translation with enhanced keyboard mapping

### 4. **Static vs Instance Members**
- **C++**: Static members for application-wide state
- **Go**: Instance fields with global ProgramInstance pointer

### 5. **Initialization Patterns**
- **C++**: Function pointers in constructor chain
- **Go**: Function values with optional customization struct

## Architectural Strengths

### Go Implementation Advantages
1. **Modern Event Handling**: Channel-based modal dialogs avoid blocking
2. **Type Safety**: Strong typing with interface-based design
3. **Memory Safety**: No manual memory management required
4. **Enhanced Features**: Paste detection, improved keyboard mapping
5. **Capture Stack**: Unified event routing system

### Design Fidelity
1. **Component Order**: Exactly matches C++ initialization sequence
2. **Event Priority**: Maintains MenuBar/StatusLine event precedence
3. **Screen Management**: Compatible resize and mode change handling
4. **Default Functions**: Same behavior for standard components

## Resource Management

### Initialization Resources
- Screen system initialization
- Event handling system setup
- Component creation and insertion
- State flag configuration

### Runtime Resources
- Event queue management
- Timer queue processing
- Screen buffer maintenance
- Capture stack coordination

### Cleanup Resources
- Component removal in reverse order
- Screen system shutdown
- Memory cleanup (Go: GC, C++: manual)
- Event system termination

## Integration Points

### With TApplication
- TProgram provides the foundation
- TApplication adds suspend/resume and window management
- Shared component management

### With Event System
- Central event distribution point
- Capture stack coordination
- Platform event translation

### With Screen System
- Direct screen buffer access
- Mode change coordination
- Resize event handling

## Critical Implementation Issues

### 1. Static vs Instance Members Problem
**C++ Design:**
- Uses static class members for MenuBar, StatusLine, DeskTop, and Application
- Ensures single global instance of these components
- All TProgram instances share the same components

**Go Implementation Flaw:**
```go
type TProgram struct {
    StatusLine *TStatusLine  // Instance field, not static!
    MenuBar    *TMenuBar     // Instance field, not static!
    DeskTop    *TDeskTop     // Instance field, not static!
    Application *TProgram    // Instance field, not static!
}
```

**Impact:** Multiple TProgram instances would have separate components, breaking the singleton pattern fundamental to Turbo Vision.

### 2. Execute() Method Misplacement
**C++ Design:**
- `execute()` is defined in TGroup base class
- Inherited by TProgram, TDialog, and other groups
- Enables uniform modal execution pattern

**Go Implementation Flaw:**
- `Execute()` defined directly in TProgram
- Not available in TGroupCore
- Dialogs and other groups can't use the same execution pattern

**Impact:** Breaks the inheritance chain and modal execution consistency.

### 3. Global State Management
**C++ Design:**
```cpp
TProgram * _NEAR TProgram::application = 0;  // Static member
```

**Go Implementation:**
```go
var ProgramInstance *TProgram  // Package-level variable
type TProgram struct {
    Application *TProgram       // Also instance field - redundant!
}
```

**Impact:** Confusing dual storage of application reference.

## Compatibility Assessment

**MAJOR COMPATIBILITY ISSUES** - The Go implementation has significant architectural deviations:

### ❌ Critical Failures
- **Static member pattern lost** - Components are instance-based, not global
- **Execute() inheritance broken** - Not available to all groups
- **Multiple instance problem** - Can create multiple programs with separate components
- **Global state confusion** - Dual storage of application reference

### ⚠️ Architectural Deviations
- Instance fields instead of static members
- Method placement doesn't match inheritance hierarchy
- Missing singleton enforcement

### ✅ Partially Maintained Features
- Component initialization order (correct sequence)
- Event processing priority (mostly correct)
- Screen management behavior (basic functionality)
- Default initialization functions (present but context differs)

### 🔄 Different Implementation Approach
- Channel-based modal dialogs (instead of blocking)
- Capture stack system (different from C++)
- Enhanced keyboard mapping (Go addition)
- Paste detection support (Go addition)

## Required Fixes

1. **Implement Static Pattern:**
   - Move MenuBar, StatusLine, DeskTop to package-level variables
   - Ensure singleton behavior

2. **Fix Execute() Hierarchy:**
   - Move Execute() to TGroupCore
   - Have TProgram override/extend as needed
   - Enable modal execution for all groups

3. **Clean Up Global State:**
   - Use only package-level ProgramInstance
   - Remove redundant Application field
   - Ensure proper singleton management

The current implementation does NOT successfully maintain C++ Turbo Vision architecture and requires significant corrections.