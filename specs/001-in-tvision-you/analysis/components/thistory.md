# THistory Component Analysis

## Overview

The THistory component provides a dropdown history button that allows users to access previously entered values for input fields, implementing a persistent input history system.

## Go Implementation Analysis

**File**: `/scratch/oetiker/tvision-spec/tvision/thistory.go`

### Structure
```go
type THistory struct {
    TViewCore
    Link      *TInputLine
    HistoryID uint16
}

type THistoryViewer struct {
    TListViewer
    HistoryID uint16
}

type THistoryWindow struct {
    TWindow
    Viewer *THistoryViewer
}

// Global history storage
var (
    historyMutex sync.RWMutex
    historyData  = make(map[uint16][]string)
    historyMax   = 100
)
```

### Key Features

1. **Global History Storage**:
   - Thread-safe map with `sync.RWMutex`
   - History ID-based organization
   - Configurable maximum items per history (default 100)
   - Automatic duplicate removal and LRU ordering

2. **History Button Component**:
   - Links to input line widget
   - Mouse and keyboard activation (down arrow, space)
   - Dropdown arrow icon display
   - Broadcast event handling for recording

3. **History Selection Window**:
   - Modal window with history list
   - Keyboard navigation and selection
   - Enter key for selection confirmation
   - Double-click support (commented out)

4. **History Management**:
   - `RecordHistory()`: adds items to history
   - Duplicate detection and removal
   - Most recent items appear first
   - Automatic size limiting

5. **Global History API**:
   - `AddToHistory()`: external history addition
   - `GetHistory()`: retrieves history copy
   - `ClearHistory()`: removes history for ID
   - `SetHistoryMax()`: adjusts size limits

### Event Handling
- Mouse click on button shows history window
- Down arrow or space key activation
- `CmRecordHistory` broadcast message handling
- Focus and selection management

### Incomplete Implementation
- Modal window execution (commented out)
- History window display (placeholder implementation)
- Draw method (placeholder only)
- Double-click handling (commented out)

## C++ Implementation Analysis

**Files**:
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/thistory.cpp`
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/histlist.cpp`

### Structure
```cpp
class THistory : public TView {
    TInputLine *link;
    ushort historyId;
    static const char *icon;
};

// Global history storage
struct HistRec {
    uchar id;
    uchar len;
    char str[1];  // Variable length
};

static HistRec *historyBlock;
static HistRec *lastRec;
static ushort historySize = 1024;
```

### Key Features

1. **Compact Memory Layout**:
   - Single contiguous memory block (`historyBlock`)
   - Variable-length records with embedded strings
   - Efficient memory management with compaction
   - Fixed total size with LRU eviction

2. **History Button Implementation**:
   - Icon display using `TDrawBuffer`
   - Mouse and keyboard event handling
   - Modal history window creation
   - Automatic focus management

3. **History Storage Functions**:
   - `historyAdd()`: adds string to history
   - `historyStr()`: retrieves string by index
   - `historyCount()`: returns count for history ID
   - `clearHistory()`: clears all history

4. **Complex Event Handling**:
   - Mouse down and keyboard down arrow activation
   - Broadcast message handling for `cmRecordHistory`
   - Focus release detection (`cmReleasedFocus`)
   - Automatic input line focus and selection

5. **Modal Window System**:
   - Creates `THistoryWindow` on activation
   - Modal execution with `execView()`
   - Selection retrieval and input line update
   - Automatic cleanup and redraw

### Memory Management
```cpp
void insertString(uchar id, TStringView str) {
    // Compact history block if needed
    while (len > available_space) {
        // Remove oldest entry
        // Shift remaining entries forward
    }
    // Place new entry at end
}
```

### Keyboard Handling
- Down arrow key when input line focused
- Mouse click on history icon
- Ctrl+Down arrow conversion via `ctrlToArrow()`

## Architectural Differences

### Storage Model
- **C++**: Single contiguous memory block with variable-length records
- **Go**: Map-based storage with string slices per history ID

### Memory Management
- **C++**: Manual allocation with compaction and size limits
- **Go**: Garbage collected with slice management

### Thread Safety
- **C++**: Single-threaded design with global state
- **Go**: Thread-safe with mutex protection

### Event Integration
- **C++**: Deep integration with broadcast message system
- **Go**: Simplified event handling with placeholders

## Standard Patterns

### History Recording
1. Input field loses focus or dialog closes
2. Current input value recorded to history
3. Duplicates removed from existing history
4. New entry added to front of list
5. List trimmed to maximum size

### History Selection
1. User clicks history button or presses down arrow
2. Modal history window opens
3. User navigates and selects entry
4. Selected value copied to input field
5. Input field gains focus and selects all text

### Integration with Dialogs
- History typically integrated with file dialogs
- Input lines paired with history buttons
- Automatic recording on dialog completion
- Persistent across application sessions (in C++)

## File Dialog Integration

### C++ Pattern
```cpp
insert(new THistory(TRect(31, 3, 34, 4), fileName, histId));
// History button positioned next to file input line
// Automatic recording and retrieval
```

### Go Pattern
```go
// Similar integration expected but implementation incomplete
historyBtn := NewTHistory(bounds, fileInputLine, historyID)
```

## Storage Persistence

### C++ Implementation
- Global memory block persists during application lifetime
- Can be saved/restored using streaming system
- Efficient memory usage with compaction

### Go Implementation
- In-memory map storage
- No persistence mechanism implemented
- Thread-safe concurrent access

## Recommendations

### Complete Modal Implementation
Implement proper modal history window execution:
```go
func (h *THistory) ShowHistoryWindow() {
    histWindow := NewTHistoryWindow(bounds, h.HistoryID)
    if result := ProgramInstance.ExecuteDialog(histWindow, nil); result == CmOK {
        selected := histWindow.GetSelection()
        h.Link.SetText(selected)
        h.Link.SelectAll(true)
    }
}
```

### Add Persistence
Consider adding history persistence to match C++ behavior:
```go
func SaveHistory(filename string) error
func LoadHistory(filename string) error
```

### Improve Event Integration
Complete broadcast event handling to match C++ patterns.

### History Window Enhancements
- Double-click selection
- Proper keyboard navigation
- Selection highlighting

## Consistency Status

**Core Concepts Preserved, Implementation Incomplete** - The Go implementation captures the essential history management patterns but lacks key functionality:

### Well Preserved:
- History ID-based organization
- LRU ordering with duplicate removal
- Size limiting and management
- Basic button activation patterns

### Missing Features:
- Complete modal window implementation
- Proper event system integration
- History persistence
- Icon display and drawing
- Complex keyboard handling

### Architectural Improvements:
- Thread-safe storage
- Modern Go idioms
- Cleaner API design
- Better memory management

The Go implementation provides a solid foundation but requires completion of modal dialog integration and event system connectivity to match C++ functionality.