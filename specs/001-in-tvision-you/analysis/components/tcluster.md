# TCluster Analysis: Abstract Base for Clustered Controls

## Component Overview
**Component Type:** Abstract control cluster
**C++ Source:** `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tcluster.cpp`
**Go Port:** `/scratch/oetiker/tvision-spec/tvision/tcluster.go`
**Header:** `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/dialogs.h` (lines 376-429)

TCluster is the abstract base class for clustered controls like radio buttons and checkboxes, managing groups of related controls as a single unit with coordinated state management and keyboard navigation.

## Architectural Translation Assessment

### ✅ Successful Patterns

#### 1. **State Management Architecture**
**C++ Implementation:**
- `uint32_t value` - Bitfield of selected items
- `uint32_t enableMask` - Mask of enabled items
- `int sel` - Currently focused item
- `TStringCollection *strings` - Dynamic collection

**Go Translation:**
```go
type TCluster struct {
    TViewCore              // Value embedding
    Value      uint32      // Bit field of selected items
    Sel        int         // Currently focused item
    Strings    []string    // Item labels as slice
    EnableMask uint32      // Mask of enabled items
}
```
**Quality:** EXCELLENT - Direct semantic translation with Go-idiomatic slice usage.

#### 2. **TSItem Linked List Conversion**
**C++ Pattern:**
```cpp
TSItem *aStrings;  // Linked list input
TStringCollection *strings; // Dynamic collection storage
```

**Go Translation:**
```go
// Input still uses TSItem for compatibility
type TSItem struct {
    Value string
    Next  *TSItem
}

// Converts to slice in constructor
c.Strings = make([]string, 0)
for item := strings; item != nil; item = item.Next {
    c.Strings = append(c.Strings, item.Value)
}
```
**Quality:** EXCELLENT - Maintains API compatibility while using Go-native collections.

#### 3. **Multi-Column Layout System**
**C++ Implementation:**
```cpp
int TCluster::column(int item) {
    // Complex algorithm for multi-column positioning
    int width = 0;
    int col = -6;
    // ... column calculation logic
}

int TCluster::row(int item) {
    return item % size.y;
}
```

**Go Translation:**
```go
// Row returns the row for an item index (for multi-column layouts)
func (c *TCluster) Row(item int) int {
    return item  // Override in derived classes
}

// Column returns the column for an item index
func (c *TCluster) Column(item int) int {
    return 0     // Override in derived classes
}
```
**Quality:** GOOD - Simplified base implementation, defers complexity to derived classes.

#### 4. **Keyboard Navigation System**
**C++ Implementation:**
```cpp
case kbUp:
    int i = 0;
    do {
        i++; s--;
        if (s < 0) s = strings->getCount()-1;
    } while (!(buttonState(s) || (i > strings->getCount())));
    moveSel(i, s);
```

**Go Translation:**
```go
case KbUp:
    if c.GetState(SfFocused) {
        i := s
        for {
            i--
            if i < 0 {
                i = len(c.Strings) - 1
            }
            if c.ButtonState(i) {
                c.MoveSel(i, s)
                ClearEvent(event)
                return true
            }
            if i == s {
                return false  // Prevent infinite loop
            }
        }
    }
```
**Quality:** EXCELLENT - Improved logic with infinite loop protection.

#### 5. **Hotkey Processing**
**C++ Implementation:**
```cpp
char c = hotKey((char *)(strings->at(i)));
if (event.keyDown.keyCode != 0 &&
    (getAltCode(c) == event.keyDown.keyCode ||
     // Complex hotkey matching logic
    ))
```

**Go Translation:**
```go
func (c *TCluster) FindHotkey(s string) rune {
    for i := 0; i < len(s)-1; i++ {
        if s[i] == '~' {
            return rune(s[i+1])
        }
    }
    return 0
}

func (c *TCluster) HotkeyMatch(ch byte, hotkey rune) bool {
    // Convert to lowercase for comparison
    if ch >= 'A' && ch <= 'Z' {
        ch = ch - 'A' + 'a'
    }
    hk := byte(hotkey)
    if hk >= 'A' && hk <= 'Z' {
        hk = hk - 'A' + 'a'
    }
    return ch == hk
}
```
**Quality:** EXCELLENT - Clean, testable hotkey extraction and matching.

### ⚠️ Implementation Concerns

#### 1. **Drawing Method Incompleteness**
**Issue:** Drawing methods are placeholder implementations
```go
func (c *TCluster) DrawBox(icon string, marker byte) {
    // Note: These would write using the view's drawing methods in full implementation
    // For now, this is a placeholder that derived classes will override
}
```
**Impact:** Medium - Base class drawing is typically overridden anyway.

#### 2. **Multi-Column Support Deferred**
**Issue:** Complex column calculation deferred to derived classes
```go
func (c *TCluster) Column(item int) int {
    return 0  // Override in derived classes for multi-column support
}
```
**Impact:** Medium - Acceptable for base class, but derived classes must implement.

#### 3. **Event Handling Scope**
**C++ Pattern:** Calls `TView::handleEvent(event)` first
**Go Pattern:** Implements from scratch without base handler

**Impact:** Low - TViewCore doesn't provide base event handling anyway.

## Relationship Analysis

### Group Management Features

#### 1. **Item State Coordination**
- Uses bitfield (`Value`) for compact state storage
- Supports up to 32 items via `EnableMask`
- Individual item enable/disable via bitmask operations

#### 2. **Focus Management**
- Single focused item (`Sel`) within the cluster
- Navigation respects enabled state via `ButtonState()`
- Proper focus indication and cursor positioning

#### 3. **Event Coordination**
- Unified event processing for all cluster items
- Mouse hit-testing to determine item selection
- Keyboard shortcuts (hotkeys) for direct item access

### Individual Checkbox/Radio Relationship

#### 1. **Abstract Interface**
The base class defines the contract:
```go
// Press handles pressing an item (override in derived classes)
func (c *TCluster) Press(item int) {
    c.Value = c.Value ^ (1 << uint(item))  // Default toggle behavior
    DrawView(c)
}

// Mark returns whether an item is marked (checked)
func (c *TCluster) Mark(item int) bool {
    return (c.Value & (1 << uint(item))) != 0
}
```

#### 2. **Derived Class Customization**
Radio buttons and checkboxes override `Press()` to implement their specific behaviors:
- **Radio buttons:** Clear other selections (mutual exclusion)
- **Checkboxes:** Toggle independently (multiple selections)

## Data Management

### Data Exchange Interface
```go
func (c *TCluster) GetData(rec interface{}) {
    switch v := rec.(type) {
    case *uint32: *v = c.Value
    case *uint16: *v = uint16(c.Value)
    case *uint8:  *v = uint8(c.Value)
    }
}

func (c *TCluster) SetData(rec interface{}) {
    switch v := rec.(type) {
    case *uint32: c.Value = *v
    case *uint16: c.Value = uint32(*v)
    case *uint8:  c.Value = uint32(*v)
    }
    DrawView(c)
}
```

### Data Size Management
```go
func (c *TCluster) DataSize() uint16 {
    return 4 // uint32 value
}
```

Note: C++ returns `sizeof(ushort)` for backward compatibility, but Go correctly returns 4 bytes.

## Layout and Positioning

### Default Layout Strategy
- Single-column vertical layout (base implementation)
- Items positioned sequentially: item 0 at (0,0), item 1 at (0,1), etc.
- Derived classes can override `Row()` and `Column()` for custom layouts

### Mouse Hit Testing
```go
func (c *TCluster) FindSel(p TPoint) int {
    size := c.bounds.Size()
    if p.X < 0 || p.X >= size.X {
        return -1
    }
    if p.Y >= 0 && p.Y < len(c.Strings) {
        return p.Y
    }
    return -1
}
```
Simple implementation assumes single-column layout.

## Quality Assessment

### Strengths
1. **Clean State Management** - Bitfield operations are efficient and clear
2. **Go-Idiomatic Collections** - slice usage instead of complex collections
3. **Robust Navigation** - Proper infinite loop prevention and bounds checking
4. **Flexible Architecture** - Good separation of concerns between base and derived classes
5. **Type-Safe Data Exchange** - Go type switches provide better type safety than C++ void pointers

### Areas for Improvement
1. **Drawing Implementation** - Placeholder methods need completion
2. **Multi-Column Layout** - Complex layout logic needs porting from C++
3. **Visual Feedback** - Missing cursor management and visual state indicators
4. **Help System Integration** - Basic help context support needs enhancement

### Consistency with TVision Architecture
- ✅ Proper TViewCore embedding
- ✅ Event handling pattern consistency
- ✅ Drawing system integration points
- ✅ State management alignment
- ⚠️ Missing advanced layout features from C++ version

## Summary

TCluster provides a solid foundation for clustered controls in the Go port. The core state management, keyboard navigation, and event handling are well-implemented with Go-idiomatic improvements. The main gaps are in advanced drawing capabilities and multi-column layout support, which are appropriately deferred to derived classes or future implementation phases. The architectural translation successfully maintains the flexibility and functionality of the original C++ design while leveraging Go's strengths.