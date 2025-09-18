# TFileInputLine Component Analysis

## Overview

The TFileInputLine component is a specialized input line control designed for file name entry, providing auto-completion and file-specific event handling within file dialogs.

## Go Implementation Analysis

**File**: `/scratch/oetiker/tvision-spec/tvision/tfileinputline.go`

### Structure
```go
type TFileInputLine struct {
    *TInputLine
}
```

### Key Features

1. **Auto-Completion Support**:
   - Tab key triggers file name completion
   - Directory and file name parsing using `filepath` package
   - Case-insensitive prefix matching
   - Directory indicator appending (separator for directories)

2. **Completion Logic**:
   - Single match: complete automatically
   - Multiple matches: complete to common prefix
   - Path-aware completion (handles directory/file separation)
   - Visual directory distinction with path separators

3. **Smart Path Handling**:
   - Uses `filepath.Dir()` and `filepath.Base()` for path components
   - Cross-platform path separator handling
   - Relative path support with current directory fallback

4. **Cursor Management**:
   - Updates cursor position after completion
   - Handles horizontal scrolling when text exceeds field width
   - Proper view redrawing after completion

5. **Common Prefix Algorithm**:
   - Iterative comparison for multiple matches
   - Early termination for efficiency
   - Empty string fallback for no common prefix

### Limitations
- No history integration
- Limited validation beyond parent class
- No integration with broadcast events from file lists
- TODO comment suggests match list display not implemented

## C++ Implementation Analysis

**Files**:
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/stddlg.cpp` (lines 69-92)
- `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/stddlg.h` (lines 65-105)

### Structure
```cpp
class TFileInputLine : public TInputLine {
    // Constructor only, inherits most functionality
    TFileInputLine(const TRect& bounds, short aMaxLen);
    virtual void handleEvent(TEvent& event);
};
```

### Key Features

1. **Broadcast Event Integration**:
   ```cpp
   eventMask |= evBroadcast;  // Listen for broadcast events
   ```

2. **File List Synchronization**:
   - Responds to `cmFileFocused` broadcast messages
   - Automatically updates text when file list selection changes
   - Extracts file name from `TSearchRec` pointer

3. **Directory Handling**:
   - Detects directory entries via `FA_DIREC` attribute
   - Appends directory separator and wildcard pattern
   - Integrates with parent dialog's wildcard setting

4. **Selection Management**:
   - Only updates when not currently selected (editing)
   - Calls `selectAll(False)` to highlight updated text
   - Triggers view redraw after update

5. **Owner Integration**:
   - Accesses parent dialog (`TFileDialog`) for wildcard pattern
   - Seamless integration with dialog's file filtering

### Core Implementation
```cpp
void TFileInputLine::handleEvent(TEvent& event) {
    TInputLine::handleEvent(event);
    if(event.what == evBroadcast &&
       event.message.command == cmFileFocused &&
       !(state & sfSelected)) {
        strcpy(data, ((TSearchRec*)event.message.infoPtr)->name);
        if((((TSearchRec*)event.message.infoPtr)->attr & FA_DIREC) != 0) {
            strcat(data, "\\");
            strcat(data, ((TFileDialog*)owner)->wildCard);
        }
        selectAll(False);
        drawView();
    }
}
```

## Architectural Differences

### Completion Strategy
- **C++**: Reactive - responds to file list selection broadcasts
- **Go**: Proactive - user-initiated tab completion

### Event Integration
- **C++**: Deep integration with broadcast event system
- **Go**: Isolated event handling with tab key focus

### Path Construction
- **C++**: Direct string manipulation with DOS paths
- **Go**: Modern path handling with cross-platform support

### Owner Relationship
- **C++**: Strong coupling to TFileDialog parent for wildcard access
- **Go**: Loosely coupled, no parent dialog dependency

## Standard Patterns

### File Name Synchronization (C++)
1. File list broadcasts focus changes
2. Input line receives `cmFileFocused` event
3. Extracts file name from `TSearchRec`
4. Updates input field automatically
5. Handles directory vs file distinction

### Auto-Completion (Go)
1. User presses Tab key
2. Parse current input into directory/file components
3. Read directory contents
4. Find matching entries
5. Complete to single match or common prefix

### Dialog Integration
- **C++**: Bidirectional - file list updates input, input affects dialog
- **Go**: Unidirectional - input provides completion independently

## File System Interaction

### Directory Navigation
- **C++**: Uses DOS file attributes and path separators
- **Go**: Uses `os.ReadDir()` with cross-platform paths

### File Attribute Detection
- **C++**: DOS `FA_DIREC` attribute for directory detection
- **Go**: `entry.IsDir()` method from file system API

### Path Handling
- **C++**: Manual string concatenation with backslashes
- **Go**: `filepath` package for proper path construction

## Integration Patterns

### Event Broadcasting
- **C++**: Participates in TVision's message broadcasting system
- **Go**: Uses direct event handling without broadcasts

### Parent Dialog Access
- **C++**: Direct access to `((TFileDialog*)owner)->wildCard`
- **Go**: Self-contained without parent dependencies

### State Management
- **C++**: Checks `sfSelected` state to avoid conflicts
- **Go**: No state conflict management

## Recommendations

### Broadcast Integration
Consider implementing broadcast event listening in Go version for file list synchronization:
```go
// Listen for file list selection changes
if event.What == EvBroadcast && event.Message.Command == CmFileFocused {
    if selectedFile := event.Message.InfoPtr.(string); selectedFile != "" {
        f.SetText(selectedFile)
    }
}
```

### History Support
The C++ version often pairs with `THistory` widget. Consider similar integration.

### Enhanced Validation
Implement file-specific validation in the `Valid()` method for file existence, permissions, etc.

### Parent Dialog Integration
Consider optional parent dialog integration for wildcard pattern access.

## Consistency Status

**Functionally Different but Complementary** - The implementations serve similar purposes but use different approaches:

### C++ Strengths:
- Seamless integration with file list selection
- Automatic synchronization without user action
- Deep dialog integration

### Go Strengths:
- User-controlled completion with Tab key
- Cross-platform path handling
- Self-contained operation

### Missing from Go:
- Broadcast event integration
- Automatic updates from file list selection
- Parent dialog wildcard integration

### Enhanced in Go:
- Modern path handling
- Explicit completion control
- Better error handling

The implementations represent different UI paradigms - C++ focuses on automatic synchronization while Go provides explicit user-controlled completion.