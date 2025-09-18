# Component Analysis: TEvent

**C++ File**: `cpp-source/include/tvision/system.h` (lines 66-255)
**Go File**: `tvision/tevent.go`
**Status**: complete
**Complexity**: moderate

### Overview

TEvent is the core event structure in TVision that represents all user interactions and system messages. It uses a union-based approach in C++ to efficiently handle different event types (mouse, keyboard, messages) through a single polymorphic structure. The Go port replaces the union with struct fields and uses type checking methods for event classification.

### C++ Implementation Summary

- **Key Classes/Structures**: `TEvent`, `MouseEventType`, `KeyDownEvent`, `MessageEvent`, `CharScanType`
- **Design Pattern**: Union-based polymorphic data structure with type discrimination
- **Dependencies**: System-level types (`TPoint`, platform-specific definitions)
- **Core Algorithms**: Event type determination via `what` field, union member access based on event type

Key C++ Features:
```cpp
struct TEvent {
    ushort what;              // Event type discriminator
    union {
        MouseEventType mouse;
        KeyDownEvent keyDown;
        MessageEvent message;
    };
};
```

### Go Implementation Summary

- **Key Types/Interfaces**: `TEvent`, `MouseEvent`, `KeyDownEvent`, `MessageEvent`
- **Design Approach**: Struct with all event types as fields, type checking via methods
- **Dependencies**: Constants from `constants.go`, `TPoint` from geometry types
- **Core Algorithms**: Event type checking via bitwise operations on `What` field

Key Go Features:
```go
type TEvent struct {
    What    uint16
    Mouse   MouseEvent
    KeyDown KeyDownEvent
    Message MessageEvent
}
```

### Porting Decisions

#### Decision 1: Union Replacement Strategy
- **C++ Pattern**: C union for memory efficiency and type safety
- **Go Pattern**: Struct with all event fields present simultaneously
- **Rationale**: Go lacks unions; struct fields are zero-valued when unused
- **Consistency**: Follows established Go union replacement pattern

#### Decision 2: Event Type Checking
- **C++ Pattern**: Direct union member access after `what` field check
- **Go Pattern**: Boolean methods (`IsMouseEvent()`, `IsKeyEvent()`, etc.)
- **Rationale**: More idiomatic Go, prevents direct access without type checking
- **Consistency**: Yes, follows Go best practices

#### Decision 3: Constructor Functions
- **C++ Pattern**: Constructor overloading and member initialization
- **Go Pattern**: Factory functions (`NewMouseEvent`, `NewKeyDownEvent`, etc.)
- **Rationale**: Go lacks constructors; factory functions provide type-safe creation
- **Consistency**: Yes, follows Go constructor pattern

### Pattern Applications

#### Pattern: Union Replacement
- **Location**: `tevent.go:32-37`
- **Applied Correctly**: Yes
- **Notes**: All union members become struct fields with proper zero values

#### Pattern: Factory Functions
- **Location**: `tevent.go:39-67`
- **Applied Correctly**: Yes
- **Notes**: Provides type-safe event creation replacing C++ constructors

#### Pattern: Type Checking Methods
- **Location**: `tevent.go:76-86`
- **Applied Correctly**: Yes
- **Notes**: Boolean methods for event type determination

### Inconsistencies Found

#### Inconsistency 1: Incomplete KeyDownEvent Structure
- **Type**: structure
- **Description**: Go KeyDownEvent lacks several C++ fields
- **Expected**: Should include `textLength` field and proper text handling
- **Actual**: Only has basic fields, missing text length tracking
- **Effort**: minor (2 hours)
- **Priority**: medium
- **Fix Recommendation**: Add missing fields to match C++ structure exactly

#### Inconsistency 2: Missing CharScanType Equivalent
- **Type**: missing
- **Description**: C++ CharScanType union not represented in Go
- **Expected**: Some way to access char/scan code components of keyCode
- **Actual**: Only keyCode as uint32, no char/scan separation
- **Effort**: minor (3 hours)
- **Priority**: low
- **Fix Recommendation**: Add methods to extract char/scan codes from keyCode

### Algorithm Comparison

#### Algorithm: Event Type Classification

```cpp
// C++ Implementation
if (event.what & evMouse) {
    // Handle mouse event via event.mouse union member
}
```

```go
// Go Implementation
if event.IsMouseEvent() {
    // Handle mouse event via event.Mouse struct field
}
```

**Analysis**: Logic preserved, Go version more explicit about type checking

#### Algorithm: Event Creation

```cpp
// C++ Implementation (implied constructor)
TEvent event;
event.what = evMouseDown;
event.mouse = mouseData;
```

```go
// Go Implementation
event := NewMouseEvent(EvMouseDown, point, buttons)
```

**Analysis**: Go version more type-safe and explicit

### Variable/Function Naming

| C++ Name | Go Name | Consistent? | Notes |
|----------|---------|-------------|-------|
| `what` | `What` | Yes | Capitalized for Go export |
| `mouse` | `Mouse` | Yes | Capitalized for Go export |
| `keyDown` | `KeyDown` | Yes | Capitalized for Go export |
| `message` | `Message` | Yes | Capitalized for Go export |
| `getMouseEvent()` | - | N/A | Replaced by TEventQueue method |
| `getKeyEvent()` | - | N/A | Replaced by TEventQueue method |

### Modernization Impact

- **Unicode Support**: KeyDownEvent.Text field supports Unicode strings vs. C++ char array
- **Theme System**: No direct theme impact, but MessageEvent can carry theme-related commands
- **Event Handling**: Compatible with Go's channel-based async event processing
- **Visual Testing**: Event creation functions enable easier test event generation

### Dependencies Graph
```
TEvent
    ├── Depends On:
    │   ├── Constants (event codes, button masks)
    │   ├── TPoint (mouse position)
    │   └── Basic Go types
    └── Used By:
        ├── TEventQueue (event processing)
        ├── TProgram (main event loop)
        ├── All Views (event handling)
        └── Input processing
```

### Recommendations

1. **Immediate Actions**:
   - Fix KeyDownEvent structure to match C++ completeness
   - Add CharScanType equivalent functionality
   - Document union replacement pattern clearly

2. **Future Improvements**:
   - Consider adding event validation methods
   - Add string representation methods for debugging
   - Consider event builder pattern for complex events

3. **Documentation Needs**:
   - Document the union → struct translation approach
   - Explain event type checking philosophy
   - Document factory function usage patterns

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