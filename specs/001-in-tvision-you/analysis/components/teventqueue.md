# Component Analysis: TEventQueue

**C++ File**: `cpp-source/source/tvision/tevent.cpp` + `cpp-source/include/tvision/system.h` (lines 257-333)
**Go File**: `tvision/teventqueue.go`
**Status**: complete
**Complexity**: complex

### Overview

TEventQueue is the event processing engine of TVision, responsible for converting raw system events (mouse, keyboard) into TVision TEvent structures. It handles mouse state tracking, click detection (single/double/triple), auto-repeat, event queuing, and complex mouse button state transitions. The Go port modernizes this by integrating with tcell for cross-platform terminal input.

### C++ Implementation Summary

- **Key Classes/Structures**: `TEventQueue`, mouse state tracking variables, platform-specific event queues
- **Design Pattern**: Singleton-style static event processor with state machine for mouse events
- **Dependencies**: `TMouse`, `THardwareInfo`, platform-specific keyboard/mouse APIs
- **Core Algorithms**: Mouse button state transitions, double-click detection, auto-repeat timing, event queueing

Key C++ Features:
- Platform-specific event handling (`__FLAT__` vs DOS interrupts)
- Static member variables for mouse state tracking
- Complex mouse button state machine
- Interrupt-based event queuing for DOS

### Go Implementation Summary

- **Key Types/Interfaces**: `TEventQueue` struct with mouse state fields
- **Design Approach**: Instance-based event processor integrating with tcell
- **Dependencies**: `github.com/gdamore/tcell/v2` for terminal input
- **Core Algorithms**: tcell event processing, mouse button state tracking, wheel event detection

Key Go Features:
```go
type TEventQueue struct {
    lastMouse    MouseEvent    // Last mouse event state
    curMouse     MouseEvent    // Current mouse event state
    downMouse    MouseEvent    // Mouse state when button went down
    pendingMouseUp bool        // Pending mouse up detection
    lastTcellButtons tcell.ButtonMask // tcell button tracking
}
```

### Porting Decisions

#### Decision 1: Static to Instance-Based Architecture
- **C++ Pattern**: Static class with static member variables for global state
- **Go Pattern**: Instance-based struct with member fields
- **Rationale**: Go idiom prefers instances; allows multiple event queues if needed
- **Consistency**: Yes, follows Go OOP patterns

#### Decision 2: Platform Abstraction Replacement
- **C++ Pattern**: Platform-specific code (`__FLAT__`, DOS interrupts, Windows API)
- **Go Pattern**: Single tcell-based implementation for all platforms
- **Rationale**: tcell provides cross-platform terminal abstraction
- **Consistency**: Yes, follows Go cross-platform approach

#### Decision 3: Interrupt vs. Polling Event Processing
- **C++ Pattern**: DOS interrupt handlers with event queuing
- **Go Pattern**: Polling-based processing of tcell events
- **Rationale**: tcell handles low-level event capture; Go lacks interrupt handling
- **Consistency**: Yes, appropriate for Go's event model

#### Decision 4: Complex Mouse State Machine Preservation
- **C++ Pattern**: Detailed mouse button state tracking with pending events
- **Go Pattern**: Same state machine logic adapted to tcell button events
- **Rationale**: Preserves original mouse behavior and click detection
- **Consistency**: Yes, maintains TVision user experience

### Pattern Applications

#### Pattern: State Machine Preservation
- **Location**: `teventqueue.go:84-151`
- **Applied Correctly**: Yes
- **Notes**: Complex C++ mouse state transitions accurately translated

#### Pattern: Platform Abstraction
- **Location**: `teventqueue.go:40-67` (tcell integration)
- **Applied Correctly**: Yes
- **Notes**: Single implementation replaces multiple C++ platform variants

#### Pattern: Factory Constructor
- **Location**: `teventqueue.go:30-36`
- **Applied Correctly**: Yes
- **Notes**: `NewTEventQueue` replaces C++ constructor

### Inconsistencies Found

#### Inconsistency 1: Incomplete Auto-Repeat Implementation
- **Type**: missing
- **Description**: Auto-repeat functionality is stubbed out in Go version
- **Expected**: Full auto-repeat with proper tick counting like C++
- **Actual**: TODO comment indicating missing implementation
- **Effort**: moderate (8 hours)
- **Priority**: medium
- **Fix Recommendation**: Implement timer-based auto-repeat using Go time package

#### Inconsistency 2: Missing Paste Event Processing
- **Type**: missing
- **Description**: C++ has complex paste text processing logic not in Go
- **Expected**: `setPasteText`, `getPasteEvent`, paste state management
- **Actual**: No paste event processing in Go version
- **Effort**: moderate (10 hours)
- **Priority**: medium
- **Fix Recommendation**: Implement paste detection and processing similar to C++

#### Inconsistency 3: No Event Queue Buffer
- **Type**: missing
- **Description**: C++ uses event queue array for buffering, Go processes immediately
- **Expected**: Event buffering capability for high-frequency events
- **Actual**: Direct event processing without queuing
- **Effort**: minor (4 hours)
- **Priority**: low
- **Fix Recommendation**: Add event buffering if needed for performance

#### Inconsistency 4: Missing Wheel Left/Right Support
- **Type**: missing
- **Description**: Go version has TODO for wheel left/right events
- **Expected**: Full wheel direction support like C++
- **Actual**: Only up/down wheel events implemented
- **Effort**: trivial (1 hour)
- **Priority**: low
- **Fix Recommendation**: Add WheelLeft/WheelRight detection when tcell supports it

### Algorithm Comparison

#### Algorithm: Mouse Button State Detection

```cpp
// C++ Implementation
if( ev.mouse.buttons == 0 && lastMouse.buttons != 0 ) {
    if( ev.mouse.where == lastMouse.where ) {
        ev.what = evMouseUp;
        // ... handle mouse up
    } else {
        ev.what = evMouseMove;
        // ... handle move with pending mouse up
        pendingMouseUp = True;
    }
}
```

```go
// Go Implementation
if buttons == tcell.ButtonNone && eq.lastTcellButtons != tcell.ButtonNone {
    if eq.curMouse.Where == eq.lastMouse.Where {
        ev.What = EvMouseUp
        // ... handle mouse up
    } else {
        ev.What = EvMouseMove
        // ... handle move with pending mouse up
        eq.pendingMouseUp = true
    }
}
```

**Analysis**: Logic structure perfectly preserved, adapted to tcell button types

#### Algorithm: Double-Click Detection

```cpp
// C++ Implementation (partial)
if( ev.mouse.buttons == downMouse.buttons &&
    ev.mouse.where == downMouse.where &&
    ev.what - downTicks <= doubleDelay )
{
    if( !(downMouse.eventFlags & (meDoubleClick | meTripleClick)) )
        ev.mouse.eventFlags |= meDoubleClick;
    // ... handle double/triple clicks
}
```

```go
// Go Implementation - NOT YET IMPLEMENTED
// TODO: Implement double-click detection with proper timing
```

**Analysis**: C++ double-click logic not yet ported to Go version

### Variable/Function Naming

| C++ Name | Go Name | Consistent? | Notes |
|----------|---------|-------------|-------|
| `getMouseEvent()` | `GetMouseEvent()` | Yes | Capitalized for Go export |
| `lastMouse` | `lastMouse` | Yes | Private field in Go |
| `curMouse` | `curMouse` | Yes | Private field in Go |
| `downMouse` | `downMouse` | Yes | Private field in Go |
| `pendingMouseUp` | `pendingMouseUp` | Yes | Perfect match |
| `doubleDelay` | `doubleDelay` | Yes | Perfect match |
| `autoTicks` | `autoTicks` | Yes | Field exists but unused |

### Modernization Impact

- **Unicode Support**: No direct Unicode impact, but ready for Unicode text events
- **Theme System**: Event processing independent of theming
- **Event Handling**: Foundation for channel-based async event processing in TProgram
- **Visual Testing**: Allows programmatic event injection for testing

### Dependencies Graph
```
TEventQueue
    ├── Depends On:
    │   ├── tcell (terminal event capture)
    │   ├── TEvent (event structure creation)
    │   ├── Constants (event codes, button masks)
    │   └── Logging (debug output)
    └── Used By:
        ├── TProgram (main event loop)
        ├── Event processing pipeline
        └── Mouse/keyboard input handling
```

### Recommendations

1. **Immediate Actions**:
   - Implement complete auto-repeat functionality
   - Add paste event processing
   - Complete double-click detection implementation
   - Add wheel left/right support

2. **Future Improvements**:
   - Consider event buffering for performance optimization
   - Add comprehensive debugging/logging
   - Implement event replay capabilities for testing
   - Add event filtering/transformation hooks

3. **Documentation Needs**:
   - Document the complex mouse state machine
   - Explain tcell integration approach
   - Document event processing flow and timing
   - Add examples of custom event processing

### Review Status

- [x] C++ code reviewed
- [x] Go code reviewed
- [x] Patterns identified
- [x] Inconsistencies documented
- [x] Algorithms compared
- [x] Naming checked
- [x] Dependencies mapped
- [x] Recommendations made

---

**Analyzed By**: Claude Code Analysis System
**Date**: 2025-09-14
**Version**: 1.0