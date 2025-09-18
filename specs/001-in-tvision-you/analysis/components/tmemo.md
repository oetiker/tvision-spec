# TMemo Analysis

## Overview
TMemo is a multi-line text editor component designed for simple text input scenarios. It provides basic text editing capabilities with scrolling support, making it suitable for memo fields, comments, and other multi-line text inputs.

## Architecture Comparison

### Go Implementation
- **Base**: Embeds `TScroller` (value embedding)
- **Structure**: Complete self-contained text editor implementation
- **Memory**: Line-based storage with string slices
- **Interface**: Direct text manipulation with cursor management

### C++ Implementation
- **Base**: Inherits from `TEditor` (which inherits from `TView`)
- **Structure**: Thin wrapper around full-featured TEditor
- **Memory**: Gap buffer implementation through TEditor
- **Interface**: Rich text editing through inherited TEditor methods

## Key Features Analysis

### 1. Text Storage Architecture

#### Go Implementation
```go
type TMemo struct {
    TScroller     // Value embedding for scrolling
    lines      []string   // The text lines
    cursorX    int        // Cursor column position (0-based)
    cursorY    int        // Cursor line position (0-based)
    selStart   TPoint     // Selection start point
    selEnd     TPoint     // Selection end point
    selecting  bool       // Currently selecting text
    modified   bool       // Text has been modified
    maxLength  int        // Maximum text length (0 = unlimited)
    indicator  *TIndicator // Optional position indicator
}
```

**Characteristics:**
- **Line-based Storage**: Simple array of strings, one per line
- **Direct Access**: Random access to any line
- **Memory Efficiency**: Only allocates space for actual text
- **Simple Cursor**: X/Y coordinates in line/column format
- **Selection Support**: Placeholder for text selection (not implemented)
- **Length Limits**: Optional maximum text length enforcement

#### C++ Implementation
```cpp
class TMemo : public TEditor {
public:
    TMemo( const TRect& bounds,
           TScrollBar *aHScrollBar,
           TScrollBar *aVScrollBar,
           TIndicator *aIndicator,
           ushort aBufSize ) noexcept;
    // Inherits all functionality from TEditor
};

// TMemo is essentially a wrapper around TEditor with:
// - Gap buffer for efficient text manipulation
// - Rich undo/redo system
// - Advanced selection and clipboard support
// - Syntax highlighting capabilities
// - Search and replace functionality
```

**Characteristics:**
- **Gap Buffer**: Efficient for insertions/deletions at cursor
- **Rich Features**: Full text editor functionality
- **Memory Pre-allocation**: Fixed buffer size allocated upfront
- **Complex Cursor**: Supports multiple cursor types and modes
- **Advanced Selection**: Full selection, clipboard, and undo support

### 2. Drawing and Rendering

#### Go Implementation
```go
func (m *TMemo) Draw() {
    // Get colors from theme
    normalColor := GetThemeColor(ThemeMemoNormal)
    selectedColor := GetThemeColor(ThemeMemoSelected)

    // Calculate visible range
    size := m.bounds.Size()
    startY := m.Delta.Y
    endY := startY + size.Y

    // Draw each visible line
    for y := 0; y < size.Y; y++ {
        lineIdx := startY + y

        if lineIdx < len(m.lines) {
            line := m.lines[lineIdx]
            // Handle horizontal scrolling
            startX := m.Delta.X
            if startX < len(line) {
                visibleText := line[startX:min(startX+size.X, len(line))]
                // Render with selection highlighting
                for x, ch := range visibleText {
                    color := normalColor
                    if m.isSelected(startX+x, lineIdx) {
                        color = selectedColor
                    }
                    buf.MoveChar(x, ch, color, 1)
                }
            }
        }
        // Fill rest with spaces
    }

    // Update cursor and indicator
    m.SetCursor(m.cursorX-m.Delta.X, m.cursorY-m.Delta.Y)
    if m.indicator != nil {
        m.indicator.SetValue(TPoint{X: m.cursorX + 1, Y: m.cursorY + 1})
    }
}
```

**Features:**
- **Scroll-aware**: Only renders visible portion
- **Theme Integration**: Uses theme colors for normal/selected text
- **Efficient**: Character-by-character with selection checking
- **Cursor Management**: Updates cursor position relative to scroll
- **Indicator Support**: Updates position indicator if present
- **Selection Highlighting**: Visual feedback for selected text (placeholder)

#### C++ Implementation
```cpp
// TMemo inherits TEditor's sophisticated drawing system:
class TEditor : public TView {
    virtual void draw();
    // Features include:
    // - Syntax highlighting
    // - Multiple color schemes
    // - Tab expansion
    // - Line numbering support
    // - Block cursor modes
    // - Selection rendering
    // - Optimized screen updates
};

TMemo::TMemo( const TRect& bounds, ... ) : TEditor( bounds, ... ) {
    // Inherits all TEditor drawing capabilities
}

void TMemo::handleEvent( TEvent& event ) {
    if( event.what != evKeyDown || event.keyDown.keyCode != kbTab )
        TEditor::handleEvent(event);  // Suppress tab handling
}
```

**Features:**
- **Rich Rendering**: Full TEditor drawing capabilities
- **Syntax Highlighting**: Built-in syntax coloring support
- **Optimized Updates**: Sophisticated screen update optimization
- **Multiple Cursors**: Various cursor styles and modes
- **Professional**: Publication-quality text rendering
- **Tab Suppression**: TMemo disables tab key handling

### 3. Text Editing Operations

#### Go Implementation
```go
// Insert character
func (m *TMemo) insertChar(ch rune) {
    if m.cursorY >= len(m.lines) {
        return
    }

    line := m.lines[m.cursorY]

    // Check max length
    if m.maxLength > 0 && m.getTextLength() >= m.maxLength {
        return
    }

    // Insert character
    newLine := line[:m.cursorX] + string(ch) + line[m.cursorX:]
    m.lines[m.cursorY] = newLine
    m.cursorX++
    m.modified = true
    m.makeCursorVisible()
}

// Insert new line
func (m *TMemo) insertNewLine() {
    line := m.lines[m.cursorY]
    leftPart := line[:m.cursorX]
    rightPart := line[m.cursorX:]

    m.lines[m.cursorY] = leftPart
    // Insert new line
    newLines := make([]string, 0, len(m.lines)+1)
    newLines = append(newLines, m.lines[:m.cursorY+1]...)
    newLines = append(newLines, rightPart)
    newLines = append(newLines, m.lines[m.cursorY+1:]...)
    m.lines = newLines

    m.cursorY++
    m.cursorX = 0
    m.modified = true
    m.SetLimit(m.getMaxLineLength(), len(m.lines))
}

// Backspace
func (m *TMemo) backspace() {
    if m.cursorX == 0 && m.cursorY == 0 {
        return
    }

    if m.cursorX == 0 {
        // Join with previous line
        if m.cursorY > 0 {
            prevLine := m.lines[m.cursorY-1]
            currLine := m.lines[m.cursorY]
            m.lines[m.cursorY-1] = prevLine + currLine
            // Remove current line
            m.lines = append(m.lines[:m.cursorY], m.lines[m.cursorY+1:]...)
            m.cursorY--
            m.cursorX = len(prevLine)
        }
    } else {
        // Delete character
        line := m.lines[m.cursorY]
        m.lines[m.cursorY] = line[:m.cursorX-1] + line[m.cursorX:]
        m.cursorX--
    }
    m.modified = true
}
```

**Features:**
- **String Manipulation**: Direct string operations for each edit
- **Line Management**: Explicit line array management
- **Length Checking**: Optional maximum length enforcement
- **Boundary Checking**: Safe operations at text boundaries
- **Scroll Updates**: Automatically updates scroll limits
- **Cursor Tracking**: Maintains cursor position through edits
- **Modified Flag**: Tracks whether text has been changed

#### C++ Implementation
```cpp
// TMemo inherits full TEditor text manipulation:
class TEditor {
    // Rich text operations:
    Boolean insertText( const void *, uint, Boolean );
    Boolean insertBuffer( const char *, uint, uint, Boolean, Boolean );
    Boolean insertEOL( Boolean );
    void deleteSelect();
    Boolean search( const char *, ushort );
    // Gap buffer operations for efficiency
    // Undo/redo system
    // Clipboard integration
    // Advanced selection modes
};

// TMemo data handling:
void TMemo::getData( void *rec ) {
    TMemoData *data = (TMemoData *)rec;
    data->length = bufLen;
    memcpy(data->buffer, buffer, curPtr);
    memcpy(&data->buffer[curPtr], buffer+(curPtr + gapLen), bufLen - curPtr);
    memset(&data->buffer[bufLen], 0, bufSize - bufLen);
}

void TMemo::setData( void *rec ) {
    TMemoData *data = (TMemoData *)rec;
    if (setBufSize(data->length)) {
        memcpy(&buffer[bufSize - data->length], data->buffer, data->length);
        setBufLen(data->length);
    }
}
```

**Features:**
- **Gap Buffer**: Efficient insertion/deletion at cursor position
- **Rich Operations**: Advanced text manipulation capabilities
- **Undo/Redo**: Built-in operation history
- **Binary Safe**: Handles binary data and various text encodings
- **Clipboard**: Full cut/copy/paste support
- **Search**: Built-in search and replace functionality
- **Data Interface**: Structured data input/output

### 4. Cursor and Navigation

#### Go Implementation
```go
func (m *TMemo) moveCursor(dx, dy int) {
    m.cursorY += dy
    if m.cursorY < 0 {
        m.cursorY = 0
    }
    if m.cursorY >= len(m.lines) {
        m.cursorY = len(m.lines) - 1
    }

    m.cursorX += dx
    if m.cursorX < 0 {
        if m.cursorY > 0 {
            // Move to end of previous line
            m.cursorY--
            m.cursorX = len(m.lines[m.cursorY])
        } else {
            m.cursorX = 0
        }
    } else if m.cursorY < len(m.lines) && m.cursorX > len(m.lines[m.cursorY]) {
        if m.cursorY < len(m.lines)-1 {
            // Move to start of next line
            m.cursorY++
            m.cursorX = 0
        } else {
            m.cursorX = len(m.lines[m.cursorY])
        }
    }
    m.makeCursorVisible()
}

func (m *TMemo) makeCursorVisible() {
    size := m.bounds.Size()
    // Horizontal scrolling
    if m.cursorX < m.Delta.X {
        m.ScrollTo(m.cursorX, m.Delta.Y)
    } else if m.cursorX >= m.Delta.X+size.X {
        m.ScrollTo(m.cursorX-size.X+1, m.Delta.Y)
    }
    // Vertical scrolling
    if m.cursorY < m.Delta.Y {
        m.ScrollTo(m.Delta.X, m.cursorY)
    } else if m.cursorY >= m.Delta.Y+size.Y {
        m.ScrollTo(m.Delta.X, m.cursorY-size.Y+1)
    }
}
```

**Features:**
- **Line Wrapping**: Cursor moves between lines naturally
- **Boundary Checking**: Safe movement at text boundaries
- **Auto-scroll**: Automatically scrolls to keep cursor visible
- **Smooth Navigation**: Fluid movement between lines
- **Position Tracking**: Maintains cursor position through operations

#### C++ Implementation
```cpp
// TMemo inherits TEditor's sophisticated cursor management:
class TEditor {
    // Advanced cursor capabilities:
    // - Multiple cursor positions
    // - Block vs insert modes
    // - Column selection mode
    // - Virtual columns for navigation
    // - Smart home/end positioning
    // - Word-based navigation
    // - Bookmark system
};
```

**Features:**
- **Advanced Modes**: Insert/overwrite, block selection modes
- **Smart Navigation**: Word-based, virtual column support
- **Multiple Cursors**: Support for multiple edit positions
- **Professional**: Full-featured editor cursor behavior

### 5. Mouse and Keyboard Support

#### Go Implementation
```go
func (m *TMemo) handleKey(event *TEvent) bool {
    switch key.KeyCode {
    case KbLeft:   m.moveCursor(-1, 0)
    case KbRight:  m.moveCursor(1, 0)
    case KbUp:     m.moveCursor(0, -1)
    case KbDown:   m.moveCursor(0, 1)
    case KbHome:   m.cursorX = 0; m.makeCursorVisible()
    case KbEnd:    m.cursorX = len(m.lines[m.cursorY]); m.makeCursorVisible()
    case KbPgUp:   m.moveCursor(0, -m.bounds.Size().Y)
    case KbPgDn:   m.moveCursor(0, m.bounds.Size().Y)
    case KbBackSpace: m.backspace()
    case KbDel:    m.deleteChar()
    case KbEnter:  m.insertNewLine()
    default:
        if key.CharCode >= 32 && key.CharCode < 127 {
            m.insertChar(rune(key.CharCode))
        } else {
            return false
        }
    }
    return true
}

func (m *TMemo) handleMouse(event *TEvent) bool {
    mouse := MakeLocal(event.Mouse.Where, m.origin)
    size := m.bounds.Size()
    if mouse.X >= 0 && mouse.X < size.X && mouse.Y >= 0 && mouse.Y < size.Y {
        newY := m.Delta.Y + mouse.Y
        newX := m.Delta.X + mouse.X
        // Position cursor at mouse click location
        m.cursorY = clamp(newY, 0, len(m.lines)-1)
        m.cursorX = clamp(newX, 0, len(m.lines[m.cursorY]))
        return true
    }
    return false
}
```

**Features:**
- **Basic Editing**: Standard navigation and editing keys
- **Printable Characters**: Handles ASCII printable character range
- **Mouse Positioning**: Click to position cursor
- **Page Navigation**: Page up/down support
- **Home/End**: Beginning/end of line navigation
- **Simple**: Focused on essential editing operations

#### C++ Implementation
```cpp
void TMemo::handleEvent( TEvent& event ) {
    if( event.what != evKeyDown || event.keyDown.keyCode != kbTab )
        TEditor::handleEvent(event);  // Full TEditor event handling except tabs
}

// TEditor provides comprehensive input handling:
class TEditor {
    virtual void handleEvent( TEvent& event );
    // Features:
    // - Full keyboard mapping
    // - Mouse selection support
    // - Context menu integration
    // - Drag and drop support
    // - Multi-key combinations
    // - International keyboard support
};
```

**Features:**
- **Full Editor**: Complete text editor input handling
- **Tab Suppression**: Only difference from TEditor is no tab handling
- **Mouse Selection**: Click and drag text selection
- **Context Menus**: Right-click context menu support
- **International**: Full Unicode and international keyboard support
- **Professional**: Publication-quality input handling

## Key Differences

### 1. Architecture Complexity
- **Go**: Simple, focused implementation for basic memo functionality
- **C++**: Full-featured text editor with memo-specific constraints

### 2. Text Storage Strategy
- **Go**: Line-based with string arrays, simple and intuitive
- **C++**: Gap buffer with sophisticated memory management

### 3. Feature Scope
- **Go**: Essential memo functionality, placeholder for advanced features
- **C++**: Complete text editor capabilities inherited from TEditor

### 4. Memory Management
- **Go**: Dynamic string allocation, garbage collected
- **C++**: Fixed buffer allocation, manual memory management

### 5. Implementation Philosophy
- **Go**: Build exactly what's needed for memo use case
- **C++**: Reuse sophisticated editor with minimal customization

## Inconsistencies

### 1. Feature Completeness
- **Issue**: Go version has basic functionality, C++ has full editor features
- **Impact**: Different user experience and capabilities between platforms

### 2. Selection Support
- **Issue**: Go has placeholder selection code, C++ has full selection
- **Impact**: Inconsistent text manipulation capabilities

### 3. Clipboard Operations
- **Issue**: Go has TODO placeholders, C++ has full clipboard support
- **Impact**: Cut/copy/paste works differently between versions

### 4. Undo/Redo Support
- **Issue**: Go has no undo system, C++ has full undo/redo
- **Impact**: Different editing workflow capabilities

### 5. Text Encoding
- **Issue**: Go uses UTF-8 strings, C++ uses byte-based buffer
- **Impact**: Different Unicode and international text support

## Recommendations

### 1. Define TMemo Scope Clearly
- Decide whether TMemo should be simple memo or full editor
- Document intended feature set and limitations

### 2. Implement Missing Core Features
- Add selection support to Go version
- Implement basic clipboard operations
- Consider simple undo for consistency

### 3. Harmonize User Experience
- Ensure similar keyboard shortcuts and behaviors
- Standardize mouse interaction patterns

### 4. Optimize for Use Case
- If simple memo: keep Go approach, simplify C++ wrapper
- If full editor: enhance Go version with more features

### 5. Address Text Encoding
- Ensure consistent Unicode support across platforms
- Document text encoding handling differences

### 6. Performance Considerations
- Evaluate line-based vs gap buffer for typical memo sizes
- Consider hybrid approach for different use cases