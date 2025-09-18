# TStatusLine Analysis

## Overview
TStatusLine represents the status line typically displayed at the bottom of the screen in TVision applications. It provides context-sensitive help information, displays available function keys, and shows status hints based on the current application context.

## Go Implementation Analysis

### File Structure
- **File**: `/scratch/oetiker/tvision-spec/tvision/tstatusline.go`
- **Core Types**: `TStatusLine`, `TStatusItem`, `TStatusDef`
- **Purpose**: Context-aware status display and function key shortcuts

### Core Data Structures

#### TStatusItem Structure
```go
type TStatusItem struct {
    Text    string
    KeyCode uint32  // 32-bit key encoding (enhanced from C++)
    Command uint16
    Next    *TStatusItem
}
```

**Design Notes**:
- Linked list structure for status items
- Enhanced key code support (32-bit vs 16-bit in C++)
- Simple text/command association

#### TStatusDef Structure
```go
type TStatusDef struct {
    Min   uint16        // Minimum help context
    Max   uint16        // Maximum help context
    Items *TStatusItem  // List of status items
    Next  *TStatusDef   // Next definition
}
```

**Context-Based Display**:
- Help context ranges determine which status items to show
- Hierarchical status definitions for different application states
- Linked list of definitions for multiple contexts

#### TStatusLine Structure
```go
type TStatusLine struct {
    TViewCore        // Embedded view core (value embedding)
    Defs    *TStatusDef   // Status definitions
    Items   *TStatusItem  // Current items being displayed
}
```

**Architecture**:
- Value embedding of `TViewCore` (not pointer embedding)
- Dynamic item switching based on context
- Single-line view at bottom of screen

### Context-Sensitive Display System

#### Help Context Resolution
```go
func (s *TStatusLine) findItems() {
    helpCtx := s.getHelpCtx()

    for def := s.Defs; def != nil; def = def.Next {
        if helpCtx >= def.Min && helpCtx <= def.Max {
            s.Items = def.Items
            return
        }
    }

    s.Items = nil // No matching definition
}
```

**Algorithm**:
- Gets current help context from focused view
- Searches through status definitions for matching range
- Updates displayed items based on context
- Falls back to no items if no match found

#### Dynamic Item Updates
```go
func (s *TStatusLine) Update() {
    s.findItems()
    DrawView(s)
}
```

**Update Triggers**:
- Focus changes between views
- Help context broadcasts
- Manual updates from application

### Drawing System

#### Status Item Rendering
```go
func (s *TStatusLine) Draw() {
    buf := NewTDrawBuffer(s.size.X)
    normalColor := GetThemeColor(ThemeStatusNormal)
    keyColor := GetThemeColor(ThemeStatusKey)
    buf.MoveChar(0, ' ', normalColor, s.size.X)

    x := 0
    for item := s.Items; item != nil; item = item.Next {
        // Draw item with proper spacing and colors
    }

    s.WriteBuf(0, 0, s.size.X, 1, buf)
}
```

**Rendering Features**:
- Theme-based color system
- Hotkey highlighting with tilde markers (`~`)
- Automatic spacing between items
- Single-pass drawing for efficiency

#### Text Processing
```go
func getDisplayLength(text string) int {
    length := 0
    for _, ch := range text {
        if ch != '~' {
            length++
        }
    }
    return length
}
```

**Hotkey Processing**:
- Calculates display length excluding tilde markers
- Supports hotkey highlighting in status items
- Compatible with TVision's hotkey convention

#### Key Code Formatting
```go
func formatKeyCode(keyCode uint32) string {
    switch keyCode {
    case KbF1: return "F1"
    case KbF2: return "F2"
    // ... comprehensive key mapping
    case KbAltX: return "Alt-X"
    case KbCtrlF5: return "Ctrl-F5"
    default:
        // Handle Ctrl and Alt combinations
    }
}
```

**Key Display**:
- Human-readable key names
- Standard formatting conventions
- Support for modifier keys (Alt, Ctrl, Shift)
- 32-bit key code support

### Event Handling

#### Mouse Interaction
```go
func (s *TStatusLine) HandleEvent(event *TEvent) bool {
    switch event.What {
    case EvMouseDown:
        // Consume but don't act (prevents conflicts)
    case EvMouseUp:
        // Find clicked item and execute command
        local := MakeLocal(event.Mouse.Where, s.origin)
        // Calculate item boundaries and execute commands
    }
}
```

**Mouse Handling Strategy**:
- Mouse down is consumed but not acted upon
- Mouse up triggers command execution
- Prevents conflicts with menu system
- Accurate hit testing for status items

#### Keyboard Shortcuts
```go
case EvKeyDown:
    for item := s.Items; item != nil; item = item.Next {
        if item.KeyCode == event.KeyDown.KeyCode {
            if item.Command != 0 {
                // Generate command event
                var cmd TEvent
                cmd.What = EvCommand
                cmd.Message.Command = item.Command
                s.PutEvent(&cmd)
            }
            ClearEvent(event)
            return true
        }
    }
```

**Keyboard Integration**:
- Direct function key handling
- Command generation for matched keys
- Event consumption to prevent propagation
- Integration with application command system

#### Broadcast Events
```go
case EvBroadcast:
    if event.Message.Command == CmHelp {
        s.findItems()
        DrawView(s)
        return true
    }
```

**Context Updates**:
- Responds to help context changes
- Automatic item refresh
- Broadcast event handling

### Helper Functions

#### Item Chain Construction
```go
func StatusItemChain(items ...*TStatusItem) *TStatusItem {
    if len(items) == 0 {
        return nil
    }

    for i := 0; i < len(items)-1; i++ {
        items[i].Next = items[i+1]
    }

    return items[0]
}
```

**Convenience Functions**:
- Variadic parameter construction
- Automatic linking of status items
- Reduces boilerplate for status line setup

## C++ Implementation Analysis

### File Structure
- **File**: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tstatusl.cpp`
- **Header**: `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/menus.h`

### Key Differences from Go

#### Construction and Lifecycle
```cpp
TStatusLine::TStatusLine(const TRect& bounds, TStatusDef& aDefs) noexcept :
    TView(bounds),
    defs(&aDefs)
{
    options |= ofPreProcess;
    eventMask |= evBroadcast;
    growMode = gfGrowLoY | gfGrowHiX | gfGrowHiY;
    findItems();
}

TStatusLine::~TStatusLine(void) {
    // Manual cleanup of linked lists
    while(defs != 0) {
        TStatusDef *T = defs;
        defs = defs->next;
        disposeItems(T->items);
        delete T;
    }
}
```

**C++ Memory Management**:
- Manual destructor with explicit cleanup
- `disposeItems()` function for linked list cleanup
- Reference parameter in constructor (`TStatusDef& aDefs`)

#### Drawing Implementation
```cpp
void TStatusLine::drawSelect(TStatusItem *selected) {
    TDrawBuffer b;
    TAttrPair cNormal = getColor(0x0301);
    TAttrPair cSelect = getColor(0x0604);
    // ... similar drawing logic but with palette colors
}
```

**C++ Drawing Differences**:
- Palette-based color system
- `TAttrPair` color type
- `drawSelect()` method with selection highlighting
- `writeLine()` instead of `WriteBuf()`

#### Mouse Event Handling
```cpp
void TStatusLine::handleEvent(TEvent& event) {
    TView::handleEvent(event);

    switch(event.what) {
    case evMouseDown:
        TStatusItem *T = 0;
        do {
            TPoint mouse = makeLocal(event.mouse.where);
            if(T != itemMouseIsIn(mouse))
                drawSelect(T = itemMouseIsIn(mouse));
        } while(mouseEvent(event, evMouseMove));
        // ... command execution
    }
}
```

**C++ Mouse Handling**:
- Do-while loop for mouse tracking
- `mouseEvent()` function for event pumping
- Immediate visual feedback with `drawSelect()`
- More complex mouse tracking logic

#### Help Context System
```cpp
void TStatusLine::update() {
    TView *p = TopView();
    ushort h = (p != 0) ? p->getHelpCtx() : hcNoContext;
    if(helpCtx != h) {
        helpCtx = h;
        findItems();
        drawView();
    }
}
```

**C++ Context Management**:
- `TopView()` function to get focused view
- Direct help context comparison
- Member variable tracking of help context

## Go-Specific Enhancements

### Enhanced Key Code Support
```go
KeyCode uint32  // 32-bit encoding vs 16-bit in C++
```

**Improvements**:
- Extended key code range
- Better support for complex key combinations
- Future-proof key encoding system

### Value Embedding Architecture
```go
type TStatusLine struct {
    TViewCore  // Value embedding, no pointer
    // ... other fields
}
```

**Benefits**:
- Simpler memory layout
- No indirection overhead
- Automatic garbage collection
- No manual cleanup required

### Theme Integration
```go
normalColor := GetThemeColor(ThemeStatusNormal)
keyColor := GetThemeColor(ThemeStatusKey)
```

**Theme System**:
- Named color constants instead of palette indices
- Type-safe color handling
- Consistent with application theming

### Improved Error Handling
The Go implementation includes better bounds checking and defensive programming:
- Null pointer checks in drawing routines
- Bounds validation for mouse events
- Graceful handling of empty status definitions

## Integration Points

### With Application Framework
```go
app.StatusLine = NewTStatusLine(bounds, statusDefs)
```

**Application Integration**:
- Direct assignment to application status line
- Automatic integration with view hierarchy
- Help context synchronization

### With Command System
Status line items generate standard command events:
- Compatible with existing command routing
- Integration with menu command constants
- Unified command handling architecture

### With Help System
Context-sensitive display based on help contexts:
- Automatic updates on focus changes
- Integration with view help context system
- Support for hierarchical help contexts

## Usage Patterns

### Basic Status Line Setup
```go
statusItems := StatusItemChain(
    NewTStatusItem("~F1~ Help", KbF1, CmHelp, nil),
    NewTStatusItem("~F10~ Menu", KbF10, CmMenu, nil),
    NewTStatusItem("~Alt+X~ Exit", KbAltX, CmQuit, nil),
)

statusDefs := NewTStatusDef(HcNoContext, 0xFFFF, statusItems, nil)
statusLine := NewTStatusLine(bounds, statusDefs)
```

### Context-Specific Status Items
```go
// Editor context items
editorItems := StatusItemChain(
    NewTStatusItem("~F2~ Save", KbF2, CmSave, nil),
    NewTStatusItem("~F3~ Open", KbF3, CmOpen, nil),
    NewTStatusItem("~Alt+X~ Exit", KbAltX, CmQuit, nil),
)

// Dialog context items
dialogItems := StatusItemChain(
    NewTStatusItem("~Enter~ OK", KbEnter, CmOk, nil),
    NewTStatusItem("~Esc~ Cancel", KbEsc, CmCancel, nil),
)

// Multiple context definitions
statusDefs := StatusDefChain(
    NewTStatusDef(HcEditor, HcEditor, editorItems, nil),
    NewTStatusDef(HcDialog, HcDialog, dialogItems, nil),
    NewTStatusDef(HcNoContext, 0xFFFF, defaultItems, nil),
)
```

## Performance Considerations

### Drawing Optimization
- Single-pass rendering with pre-allocated buffer
- Efficient text length calculations
- Minimal memory allocations during drawing

### Event Processing
- Early event filtering and consumption
- Efficient hit testing for mouse events
- Minimal string processing during event handling

### Memory Efficiency
- Value embedding reduces pointer indirection
- Garbage collection eliminates manual cleanup
- Linked list structure minimizes memory overhead

## Architectural Significance

The TStatusLine serves as a crucial UI component that:

1. **Provides User Guidance**: Shows available commands and shortcuts
2. **Context Awareness**: Adapts to application state changes
3. **Command Integration**: Bridges UI display with command execution
4. **Theme Compliance**: Maintains consistent visual appearance

The Go implementation enhances the original C++ design with:
- Simplified memory management
- Enhanced key code support
- Better integration with Go's type system
- Improved error handling and robustness

This component demonstrates how the Go port can maintain TVision's essential functionality while leveraging Go's strengths for improved maintainability and reliability.