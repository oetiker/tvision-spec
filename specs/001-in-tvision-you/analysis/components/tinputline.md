# Component Analysis: TInputLine

**C++ File**: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tinputli.cpp`
**Go File**: `/scratch/oetiker/tvision-spec/tvision/tinputline.go`
**Status**: complete
**Complexity**: complex

## Overview

TInputLine represents a single-line text input control that handles text editing, selection, scrolling, and validation. It supports multiple limit modes (by bytes, display width, or character count), Unicode text processing, clipboard operations, and validator integration. The control provides full text editing capabilities including word navigation, selection, and proper cursor management.

## C++ Implementation Summary

- **Key Classes/Structures**: TInputLine (inherits from TView), TValidator
- **Design Pattern**: Observer pattern for validation, Strategy pattern for limit modes
- **Dependencies**: TView, TDrawBuffer, TEvent, TValidator, TText (Unicode handling)
- **Core Algorithms**:
  - Text display with horizontal scrolling
  - Mouse-based text selection with auto-scroll
  - Word boundary navigation
  - Selection highlighting and manipulation

## Go Implementation Summary

- **Key Types/Interfaces**: TInputLine (embeds TViewCore), validation interface placeholder
- **Design Approach**: Value embedding, string-based text handling with UTF-8 support
- **Dependencies**: TViewCore, TDrawBuffer, TEvent, unicode packages
- **Core Algorithms**:
  - UTF-8 aware text processing with proper rune handling
  - Display width calculation for international characters
  - Enhanced Unicode word boundary detection
  - Modern text selection and cursor management

## Porting Decisions

### Decision 1: String vs char* for Text Storage
- **C++ Pattern**: `char* data` with manual memory management
- **Go Pattern**: `string Data` with automatic memory management
- **Rationale**: Go's string type provides better Unicode support and memory safety
- **Consistency**: Modernized approach while maintaining same functionality

### Decision 2: UTF-8 Native Support
- **C++ Pattern**: Uses TText helper for Unicode operations
- **Go Pattern**: Native utf8 and unicode packages for proper rune handling
- **Rationale**: Go's built-in Unicode support is more robust and idiomatic
- **Consistency**: Enhances C++ approach with proper Unicode handling

### Decision 3: Limit Mode Implementation
- **C++ Pattern**: Three separate int fields (maxLen, maxWidth, maxChars)
- **Go Pattern**: Same three fields with enhanced UTF-8 boundary checking
- **Rationale**: Preserves compatibility while adding UTF-8 safety
- **Consistency**: Maintains same logical structure with improvements

### Decision 4: Event Handling Structure
- **C++ Pattern**: Single large handleEvent method with nested switches
- **Go Pattern**: Separate handler methods (handleMouseDown, handleKeyDown, handleCommand)
- **Rationale**: Better code organization and maintainability
- **Consistency**: Preserves same event handling logic with cleaner structure

## Pattern Applications

### Pattern: Text Selection and Editing
- **Location**: HandleEvent and helper methods (lines 155-397)
- **Applied Correctly**: Yes
- **Notes**: Full implementation of text selection, word navigation, and editing operations

### Pattern: Horizontal Scrolling
- **Location**: getVisibleText, adjustView methods (lines 492-772)
- **Applied Correctly**: Yes
- **Notes**: Proper scrolling with arrow indicators and smooth cursor following

### Pattern: Mouse Tracking
- **Location**: handleMouseDown method (lines 183-223)
- **Applied Correctly**: Partially
- **Notes**: Basic implementation present, but lacks full mouse tracking loop like C++ version

### Pattern: State Management
- **Location**: saveState, restoreState methods (lines 774-790)
- **Applied Correctly**: Yes
- **Notes**: Proper undo/redo state management for validation

## Inconsistencies Found

### Inconsistency 1: Mouse Tracking Implementation
- **Type**: logic
- **Description**: Go version has simplified mouse tracking, missing auto-scroll during selection
- **Expected**: Full mouse tracking loop with auto-scroll like C++ version
- **Actual**: Basic single-click handling with TODO comment about event loop
- **Effort**: moderate (4-6 hours)
- **Priority**: medium
- **Fix Recommendation**: Implement full mouse tracking with auto-scroll support

### Inconsistency 2: Validator System
- **Type**: structure
- **Description**: Go version has placeholder validator interface, not implemented
- **Expected**: Full validator system with isValidInput, transfer methods
- **Actual**: Empty interface{} with TODO comments
- **Effort**: major (8-12 hours)
- **Priority**: medium
- **Fix Recommendation**: Design and implement complete validator system

### Inconsistency 3: Clipboard Operations
- **Type**: logic
- **Description**: Cut/Copy/Paste operations are stubs in Go version
- **Expected**: Full clipboard integration like C++ version
- **Actual**: Comments indicating "real implementation" needed
- **Effort**: moderate (3-4 hours)
- **Priority**: medium
- **Fix Recommendation**: Implement platform-specific clipboard support

### Inconsistency 4: Command State Updates
- **Type**: logic
- **Description**: updateCommands method has no actual implementation
- **Expected**: Enable/disable menu commands based on selection state
- **Actual**: Empty setCmdState function with TODO
- **Effort**: minor (2 hours)
- **Priority**: low
- **Fix Recommendation**: Implement command state management system

## Algorithm Comparison

### Algorithm: Text Display and Scrolling
```cpp
// C++ Implementation
b.moveStr( 1, data, color, size.x - 1, firstPos);
if( canScroll(1) )
    b.moveChar( size.x-1, rightArrow, getColor(4), 1 );
if( canScroll(-1) )
    b.moveChar( 0, leftArrow, getColor(4), 1 );
```

```go
// Go Implementation
visibleText := il.getVisibleText()
if il.canScroll(-1) {
    startX = 1
    buf.MoveChar(0, '<', color, 1)
}
if il.canScroll(1) {
    endX = size.X - 1
    buf.MoveChar(size.X-1, '>', color, 1)
}
buf.MoveStr(startX, visibleText, color)
```

**Analysis**: Same logical approach but Go version has more explicit visible text calculation with UTF-8 handling

### Algorithm: Cursor Position Calculation
```cpp
// C++ Implementation
int TInputLine::displayedPos( int pos )
{
    return strwidth( TStringView(data, pos) );
}
```

```go
// Go Implementation
func (il *TInputLine) displayedPos(pos int) int {
    if pos <= 0 {
        return 0
    }
    if pos >= len(il.Data) {
        return il.displayWidth(len(il.Data))
    }
    return il.displayWidth(pos)
}

func (il *TInputLine) displayWidth(bytePos int) int {
    width := 0
    for _, r := range il.Data[:bytePos] {
        width += il.runeWidth(r)
    }
    return width
}
```

**Analysis**: Go version is more explicit about UTF-8 handling and provides better boundary checking

## Variable/Function Naming

| C++ Name | Go Name | Consistent? | Notes |
|----------|---------|-------------|-------|
| data | Data | No | Go uses public field |
| maxLen | MaxLen | No | Go uses public field |
| curPos | CurPos | No | Go uses public field |
| firstPos | FirstPos | No | Go uses public field |
| selStart | SelStart | No | Go uses public field |
| selEnd | SelEnd | No | Go uses public field |
| handleEvent | HandleEvent | Yes | Consistent method naming |
| selectAll | SelectAll | Yes | Consistent method naming |
| deleteSelect | deleteSelect | Yes | Consistent private method |
| canScroll | canScroll | Yes | Consistent private method |

## Modernization Impact

- **Unicode Support**: Comprehensive UTF-8 support with proper rune handling and display width calculation
- **Theme System**: Modern theme integration instead of hard-coded palette offsets
- **Event Handling**: Structured approach with separate handler methods for different event types
- **Visual Testing**: Component likely has visual test support based on project structure

## Dependencies Graph
```
TInputLine
    ├── Depends On:
    │   ├── TViewCore (core view functionality)
    │   ├── TDrawBuffer (screen rendering)
    │   ├── TEvent (event system)
    │   ├── Theme system (colors)
    │   ├── unicode package (text processing)
    │   └── utf8 package (character handling)
    └── Used By:
        ├── TDialog (input forms)
        ├── TWindow (input forms)
        ├── File dialogs
        └── Data entry forms
```

## Recommendations

1. **Immediate Actions**:
   - Implement full mouse tracking with auto-scroll during selection
   - Design and implement validator system interface
   - Add basic clipboard operations support
   - Implement command state management for menu integration

2. **Future Improvements**:
   - Add support for bidirectional text (RTL languages)
   - Implement input method editor (IME) support for international input
   - Add more sophisticated word boundary detection
   - Consider adding undo/redo history beyond single-level

3. **Documentation Needs**:
   - Document the three limit modes and their use cases
   - Explain UTF-8 handling and display width calculations
   - Document validator interface design when implemented
   - Provide examples of text input usage patterns

## Review Status

- [x] C++ code reviewed
- [x] Go code reviewed
- [x] Patterns identified
- [x] Inconsistencies documented
- [x] Algorithms compared
- [x] Naming checked
- [x] Dependencies mapped
- [x] Recommendations made

---

**Analyzed By**: Claude Code Analysis
**Date**: 2025-09-14
**Version**: 1.0