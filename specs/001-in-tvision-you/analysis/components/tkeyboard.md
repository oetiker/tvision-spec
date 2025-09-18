# TKeyboard Component Analysis

## Overview

The `tkeyboard.go` file implements comprehensive keyboard input handling for the TVision Go port, providing key normalization, fallback support for limited terminals, and integration with the tcell library.

## Component Structure

### Core Types

#### TKey Type
```go
type TKey struct {
    keyCode uint32
}
```

**Purpose**: Provides key normalization for consistent comparisons
- Equivalent to C++ TKey class functionality
- Normalizes key codes to ensure consistent behavior across different input methods

#### KeyFallbackHandler Type
```go
type KeyFallbackHandler struct {
    escPressed bool
    escTime    time.Time
    escTimeout time.Duration
}
```

**Purpose**: ESC+X fallback for terminals with limited modifier support
- Handles ESC-based key sequences (ESC+1 → F1, ESC+A → Alt+A)
- 500ms timeout for ESC sequence detection

#### PasteDetector Type
```go
type PasteDetector struct {
    events    []KeyDownEvent
    lastTime  time.Time
    threshold time.Duration
    minEvents int
}
```

**Purpose**: Detects when multiple text events arrive rapidly (paste operations)
- 10ms threshold between events
- Minimum 5 events to trigger paste detection
- Marks events with KbPaste control state

### Key Functions

#### Key Normalization
- `normalizeKeyCode()`: Converts key codes for consistent comparison
- Handles control keys (Ctrl+A-Z)
- Converts lowercase to uppercase for comparison
- Processes extended keys with scan codes

#### Tcell Integration
- `MapTcellKeyEvent()`: Primary interface for converting tcell events to TVision KeyDownEvents
- Handles modifier keys (Shift, Ctrl, Alt)
- Supports function key workarounds (Alt+number → F-key)

#### Fallback Support
- ESC+key combinations mapped to Alt+key or function keys
- Double ESC handling for real ESC key
- Timeout-based sequence detection

#### Utility Functions
- `KeyCodeToString()`: Converts key codes to display strings for menus
- `GetAltChar()`: Extracts Alt+letter character from key codes
- Alt+letter lookup tables

## C++ Correspondence Analysis

### Key Constants (tkeys.h)
The C++ implementation defines key constants as `ushort` (16-bit) values:
```cpp
const ushort
    kbCtrlA     = 0x0001,   kbCtrlB     = 0x0002,   // etc
    kbF1        = 0x3b00,   kbF2        = 0x3c00,   // etc
```

**Go Implementation**: Uses `uint32` constants defined in `constants.go`
- Maintains same hex values but extended to 32-bit
- Consistent naming convention (KbCtrlA, KbF1, etc.)

### TKey Class
The C++ TKey class:
```cpp
class TKey {
public:
    TKey(ushort keyCode, ushort shiftState = 0) noexcept;
    ushort code;
    ushort mods;
};
```

**Go Implementation**: Simplified structure
- Single `keyCode` field instead of separate code/mods
- Normalization handled in constructor via `normalizeKeyCode()`
- Similar equality comparison logic

### Key Modifier Handling
C++ uses separate shift state masks:
```cpp
kbShift = 0x0001, kbCtrlShift = 0x0004, kbAltShift = 0x0008
```

**Go Implementation**: Maps tcell modifiers to these same constants
- Preserves C++ shift state semantics
- Handles left/right key distinctions where supported

## Platform Integration

### Tcell Library Integration
- Native Go terminal library for cross-platform support
- Handles terminal capability detection
- Provides consistent key event abstraction

### Terminal Compatibility
- Function key workarounds for terminals lacking F-key support
- ESC-based fallback sequences
- Paste detection for improved user experience

## Key Features

### Function Key Workarounds
```go
var EnableFunctionKeyWorkarounds = true
```
- Alt+1-9 → F1-F9
- Alt+0 → F10
- Alt+- → F11
- Alt+= → F12

### ESC Sequence Fallback
- ESC+letter → Alt+letter
- ESC+number → F-key
- ESC+arrow → Alt+arrow
- 500ms timeout for sequence completion

### Paste Detection
- Rapid keystroke detection (10ms threshold)
- Minimum 5 events to trigger
- Marks events with KbPaste flag

## Inconsistencies and Concerns

### 1. Key Code Width Mismatch
- **C++**: Uses 16-bit `ushort` for key codes
- **Go**: Uses 32-bit `uint32` for key codes
- **Impact**: Potential compatibility issues with serialization/persistence

### 2. TKey Structure Difference
- **C++**: Separate `code` and `mods` fields
- **Go**: Single `keyCode` field with embedded modifiers
- **Impact**: Different internal representation may affect advanced key handling

### 3. Deprecated Code Present
- Function `mapSpecialKey_OLD()` marked as deprecated
- Should be removed or replaced with reference to `tkeyboard_simple.go`

### 4. Platform-Specific Behavior
- Function key workarounds enabled by default
- May not match C++ behavior on all platforms
- Could cause inconsistent user experience

### 5. Missing Features
- No equivalent to C++ enhanced key detection
- Limited keyboard state tracking compared to C++
- No scroll lock/caps lock state handling

## Recommendations

### 1. Key Code Standardization
- Consider standardizing on 16-bit key codes to match C++
- Or document the 32-bit extension rationale

### 2. TKey Structure Alignment
- Consider adding separate `mods` field to match C++ structure
- Or ensure normalization produces equivalent results

### 3. Code Cleanup
- Remove deprecated `mapSpecialKey_OLD()` function
- Consolidate key mapping logic

### 4. Platform Behavior Consistency
- Review function key workaround defaults
- Document platform-specific behaviors

### 5. Feature Parity
- Add keyboard state tracking (caps lock, etc.)
- Implement enhanced key detection if needed

## Integration Points

### With TEvent System
- Produces `KeyDownEvent` structures
- Integrates with event queue processing
- Supports paste event marking

### With Menu System
- `KeyCodeToString()` for hotkey display
- `GetAltChar()` for Alt+letter shortcuts
- Key normalization for menu matching

### With Input Components
- Provides consistent key handling for all input widgets
- Supports advanced editing operations
- Enables platform-independent key behavior

## Testing Considerations

### Key Mapping Verification
- Test all modifier combinations
- Verify function key workarounds
- Check ESC sequence handling

### Platform Compatibility
- Test on various terminal emulators
- Verify tcell integration
- Check paste detection accuracy

### Performance
- Key normalization overhead
- Event processing latency
- Memory usage of paste detector