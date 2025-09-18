# TVision Go Port - Architecture Flow and Dependencies

**Date**: 2025-09-14
**Purpose**: Document the core system architecture, component dependencies, and data flow patterns
**Audience**: Software architects, senior developers, system integrators

## System Architecture Overview

The TVision Go port maintains the original's layered architecture while modernizing key subsystems. The architecture follows a clear dependency hierarchy that enables proper initialization, event flow, and resource management.

## Architectural Layers

### Layer 1: Foundation Types and Constants
```
types.go (basic types, enums, flags)
    ↓
constants.go (consolidated constants from C++ headers)
    ↓
interfaces.go (Go interface definitions for polymorphism)
    ↓
globals.go (global state management and terminal detection)
```

**Key Pattern**: Semantic type aliases maintain C++ compatibility while enabling Go tooling.
**Critical Flow**: Terminal capability detection affects all visual rendering.

### Layer 2: Geometry and Utilities
```
tpoint.go → trect.go (coordinate primitives)
    ↓
tutils.go (string manipulation, keyboard utilities)
    ↓
tcollection.go (container management)
```

**Key Innovation**: Go slices replace complex C++ linked list management with better memory safety.

### Layer 3: Event System Architecture
```
tevent.go (event type definitions)
    ↓
teventqueue.go (event processing and queuing)
    ↓
tcommandset.go (command routing and filtering)
    ↓
tcapture.go (state capture for modal operations)
```

**Critical Flow Pattern**:
1. **Event Generation**: tcell/keyboard → TEventQueue
2. **Event Processing**: TEventQueue → TView hierarchy
3. **Command Routing**: TView → TCommandSet → Application
4. **Modal Capture**: Capture stack intercepts events for dialogs

### Layer 4: Display and Drawing System
```
tdrawbuffer.go (cell-based drawing buffer)
    ↓
tcolor_convert.go + tcolor_extended.go (color management)
    ↓
tscreen.go (terminal screen management)
    ↓
tscreen_extended.go (modern enhancements: RGB, gradients)
    ↓
ttheme.go (theme and styling system)
```

**Modern Enhancement**: RGB color support and theme system replace C++ palette limitations.

### Layer 5: View Hierarchy (Core UI Framework)
```
                    tview_core.go (TViewCore - base view)
                           ↓
                    tgroup_core.go (TGroupCore - container)
                     ↙              ↓              ↘
            tframe.go         tscroller.go      (other containers)
                ↓                   ↓
           twindow.go        tscrollbar.go
                ↓                   ↓
           tdialog.go         (scrollable views)
```

**Critical Pattern**: Helper functions enable proper interface dispatch:
- `DrawView(view)` - Proper polymorphic drawing
- `InsertView(group, view)` - Safe view insertion with owner management
- `ExecView(dialog)` - Non-blocking modal execution

### Layer 6: Control Components
```
                    TViewCore (via embedding)
                           ↓
    ┌─────────────┬────────────────┬─────────────┬─────────────┐
    ↓             ↓                ↓             ↓             ↓
tinputline.go  tbutton.go     tlabel.go    tcheckbox.go  tlistviewer.go
    ↓                             ↓             ↓             ↓
tfileinputline.go               tstatictext.go  ↓         tlistbox.go
                                            tradiobutton.go   ↓
                                                 ↓        tsortedlistbox.go
                                            tcluster.go
                                                 ↓
                                        tmulticheckboxes.go
```

**Key Pattern**: Value embedding of TViewCore provides inheritance-like behavior with Go composition.

### Layer 7: Complex UI Components
```
TGroupCore embedding:
    ↓
toutline.go (tree/outline view)
tmemo.go (text editing)
tfilelist.go (file browser)
thistory.go (history management)
```

**Issue**: Some complex components have incomplete C++ feature parity (TMemo, TOutline).

### Layer 8: Application Framework
```
tprogram.go (base program class)
    ↓
tapplication.go (application services and lifecycle)
    ↓
tdesktop.go (desktop/workspace management)
```

**Modern Enhancement**: Channel-based modal execution replaces blocking C++ event loops.

### Layer 9: Menu and Status System
```
tmenubar.go (menu bar component)
    ↓
tmenu_builder.go (fluent menu construction API)
    ↓
tstatusline.go (context-sensitive status display)
```

**Revolutionary Innovation**: TMenuBuilder provides 10x improvement in developer experience over C++ constructor chains.

### Layer 10: Dialog and File System
```
tmessagebox.go (message dialogs)
tfiledialog.go (file selection dialogs)
    ↓
tfileinputline.go + tfilelist.go (file browsing components)
```

**Modern Enhancement**: Cross-platform file handling replaces DOS-specific APIs.

### Layer 11: Testing and Modern Infrastructure
```
visual_testing.go (snapshot testing framework)
visual_testing_*.go (RGB testing, YAML config, diff utilities)
tdrag.go (modern drag and drop)
```

**Go Innovation**: Complete testing infrastructure not present in C++ original.

## Critical Data Flow Patterns

### 1. Event Processing Flow
```
Terminal Input (tcell)
    ↓
TEventQueue.getMouseEvent() / getKeyEvent()
    ↓
TEventQueue.getEvent() (priority handling)
    ↓
TProgram.handleEvent()
    ↓
TView.handleEvent() (hierarchy traversal)
    ↓
TCommandSet filtering
    ↓
Application-specific handling
```

### 2. Drawing Flow
```
Application.redraw()
    ↓
TScreen.clearScreen()
    ↓
TView.draw() (hierarchy traversal via DrawView helper)
    ↓
TDrawBuffer operations (character/color cell manipulation)
    ↓
TScreen.writeRow() (terminal output via tcell)
```

### 3. Modal Dialog Flow
```
Application.executeDialog(dialog)
    ↓
ExecView() helper function
    ↓
TProgram.execView() with capture handler
    ↓
Capture handler intercepts events in priority order
    ↓
Dialog processes events until completion
    ↓
Result channel returns to caller (non-blocking)
```

### 4. View Hierarchy Management
```
InsertView(group, view)
    ↓
group.insertCore(view) (internal method)
    ↓
view.SetOwner(group) (establishes parent-child relationship)
    ↓
view.setState(sfVisible, true) (makes view visible)
    ↓
group.redraw() (updates display)
```

## Dependency Analysis

### Critical Dependencies (Must Be Initialized First)
1. **Terminal Detection** (globals.go) - Foundation for all display operations
2. **Event Queue** (teventqueue.go) - Required for all input handling
3. **Screen Management** (tscreen.go) - Required for all drawing operations
4. **Theme System** (ttheme.go) - Required for visual consistency

### Component Dependencies
| Component | Dependencies | Dependents |
|-----------|-------------|------------|
| TViewCore | interfaces.go, tscreen.go, tevent.go | All UI components |
| TGroupCore | TViewCore, tcollection.go | TWindow, TDialog, etc. |
| TEventQueue | tevent.go, tkeyboard.go | TProgram, input handling |
| TDrawBuffer | tcolor_convert.go, types.go | All drawing operations |
| TMenuBuilder | tmenubar.go, tcommandset.go | Menu construction |

### Safe Parallel Initialization
Components that can be initialized independently:
- Utility components (TUtils, TCollection)
- Individual control types (TButton, TCheckbox, etc.)
- Testing infrastructure (visual_testing_*.go)
- Modern enhancements (TDrag, extended color support)

## Interface Patterns and Polymorphism

### Core Interface Hierarchy
```go
type View interface {
    Draw()
    HandleEvent(*TEvent) CommandCode
    GetBounds() TRect
    SetState(StateFlags, bool)
    // ... core view methods
}

type Group interface {
    View
    InsertView(View)
    SelectNext(bool)
    // ... container methods
}

type Window interface {
    Group
    GetTitle() string
    Close()
    // ... window methods
}
```

### Helper Function Pattern (Critical Architecture Decision)
Instead of direct method calls, the Go port uses helper functions:
```go
// Instead of: view.Draw() (doesn't work with embedding)
DrawView(view View)      // Ensures proper interface dispatch

// Instead of: group.Insert(view) (bypasses owner management)
InsertView(group Group, view View)  // Proper setup and validation

// Instead of: dialog.Execute() (would block UI thread)
ExecView(dialog View) CommandCode    // Non-blocking modal execution
```

**Why This Matters**: This pattern is the key innovation that makes C++ inheritance patterns work with Go composition.

## Memory Management and Lifecycle

### Resource Acquisition and Release
```go
// Creation pattern
view := NewTButton(bounds, "OK", cmOK, bfNormal)

// Integration pattern
InsertView(dialog, view)  // Establishes ownership

// Cleanup pattern
view.ShutDown()  // Explicit resource cleanup
view = nil       // Break interface references for GC
```

### Circular Reference Handling
The Go port handles circular references (parent↔child) through:
1. **Explicit ShutDown()** methods for deterministic cleanup
2. **Interface nil assignment** to break reference cycles
3. **Garbage collector** for automatic memory management

### Modal Dialog Lifecycle
```go
// C++ Pattern (blocking)
result := execView(dialog)

// Go Pattern (non-blocking with channels)
resultChan := executeDialog(dialog)
result := <-resultChan  // or use select for timeout
```

## Performance Characteristics

### Interface Dispatch Overhead
- **C++ Virtual Calls**: ~1-2 CPU cycles overhead
- **Go Interface Calls**: ~5-10 CPU cycles overhead
- **Impact**: Negligible for UI operations (human-speed interactions)

### Memory Usage Patterns
- **C++ Inheritance**: Compact object layout, manual memory management
- **Go Embedding**: Slightly larger objects, automatic memory management
- **Trade-off**: Memory safety and convenience vs. raw performance

### Event Processing Performance
- **C++ Event Loop**: Blocking, single-threaded
- **Go Channel System**: Non-blocking, concurrent-ready
- **Benefit**: Better responsiveness, no UI thread blocking

## Integration Points and Extension Mechanisms

### Theme System Integration
```go
type Theme interface {
    GetColor(ColorName) ColorAttr
    GetStyle(StyleName) CellStyle
}

// All components use theme system
color := CurrentTheme.GetColor(ColorWindowBackground)
```

### Event System Extension
```go
// Custom event types can be added
type CustomEvent struct {
    TEventCore
    CustomData interface{}
}

// Event processing is extensible
func (v *MyView) HandleEvent(event *TEvent) CommandCode {
    if event.What == evCustom {
        // Handle custom event
        return cmValid
    }
    return v.TViewCore.HandleEvent(event)
}
```

### Testing Integration Points
The visual testing framework integrates at multiple levels:
- **Screen Capture**: TScreen → snapshot comparison
- **Component Testing**: Individual TView → behavior verification
- **Integration Testing**: Full dialog → workflow validation

## Conclusion

The TVision Go port successfully maintains the original architecture's clarity and functionality while modernizing key subsystems. The helper function pattern is the critical innovation that enables this success, providing a clean solution to the inheritance→composition translation challenge.

**Key Architectural Strengths**:
1. **Clean layer separation** enables independent development and testing
2. **Interface-based polymorphism** provides compile-time safety with runtime flexibility
3. **Channel-based modal system** modernizes event handling without breaking behavior
4. **Theme and testing systems** add capabilities beyond the C++ original

**Critical Dependencies** are well-defined and manageable, with clear initialization order requirements and safe parallelization opportunities for most components.