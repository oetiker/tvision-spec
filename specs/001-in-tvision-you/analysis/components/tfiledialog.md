# TFileDialog Component Analysis

## Overview

The TFileDialog component provides a standard file selection dialog with file browsing, path navigation, and file filtering capabilities.

## Go Implementation Analysis

**File**: `/scratch/oetiker/tvision-spec/tvision/tfiledialog.go`

### Structure
```go
type TFileDialog struct {
    *TDialog
    fileName    *TFileInputLine
    fileList    *TFileList
    directory   string
    wildCard    string
    options     uint16
}
```

### Key Features

1. **Dialog Construction**:
   - Fixed initial bounds: `NewTRect(15, 1, 64, 20)`
   - Embedded components: file input line, file list, directory label, buttons
   - Proper grow modes for resizing behavior
   - Complex layout with multiple controls

2. **File System Navigation**:
   - Current working directory initialization
   - Directory path shortening for display
   - Absolute/relative path handling
   - File vs directory detection

3. **Component Layout**:
   - File input line with label and grow mode `GfGrowHiX`
   - File list with scrollbar, grows `GfGrowHiX | GfGrowHiY`
   - Directory display with path shortening
   - Buttons positioned at bottom-right with proper grow modes

4. **Event Handling**:
   - File selection from list updates input line
   - Directory navigation on double-click
   - Validation for file operations
   - Modal dialog completion

5. **Button Configuration**:
   - `FdOkButton`, `FdCancelButton`, `FdHelpButton` support
   - References to `FdOpenButton`, `FdSaveButton` (undefined)
   - Proper grow mode assignment for resizing

6. **Validation**:
   - File name validation
   - File existence checking
   - Overwrite confirmation for replace operations

### Issues Identified

1. **Missing Constants**: Several fd* constants referenced but not defined
2. **Incomplete Button Support**: `FdOpenButton`, `FdSaveButton` referenced but undefined
3. **Sizing**: Uses `SizeLimits()` method with hardcoded minimums

## C++ Implementation Analysis

**Files**:
- `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/stddlg.h`
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tfildlg.cpp`

### Structure
```cpp
class TFileDialog : public TDialog {
    TFileInputLine *fileName;
    TFileList *fileList;
    char wildCard[MAXPATH];
    const char *directory;
    // ...
};
```

### Key Features

1. **Complete Constants**:
   ```cpp
   fdOKButton      = 0x0001,
   fdOpenButton    = 0x0002,
   fdReplaceButton = 0x0004,
   fdClearButton   = 0x0008,
   fdHelpButton    = 0x0010,
   fdNoLoadDir     = 0x0100
   ```

2. **Complex Layout**:
   - Input line with history support (`THistory`)
   - File list with scrollbar
   - File info pane (`TFileInfoPane`)
   - Multiple button configuration
   - Sophisticated grow mode assignment

3. **Adaptive Sizing**:
   - Screen size-aware resize algorithm
   - Minimum size enforcement (49x19)
   - Dynamic bounds calculation based on screen dimensions

4. **History Integration**:
   - History widget for file input line
   - History ID parameter support

5. **File Info Display**:
   - Dedicated `TFileInfoPane` component
   - File metadata display capability

6. **Button Management**:
   - Multiple button types: Open, OK, Replace, Clear, Cancel, Help
   - Default button logic based on options
   - Vertical button arrangement

## Architectural Differences

### Layout Strategy
- **C++**: Vertical button arrangement on right side
- **Go**: Horizontal button arrangement at bottom

### Component Composition
- **C++**: Includes `THistory` and `TFileInfoPane` components
- **Go**: Simpler composition, missing history and info pane

### Sizing Behavior
- **C++**: Complex adaptive sizing based on screen dimensions
- **Go**: Simple fixed initial size with grow modes

### Memory Management
- **C++**: Manual string allocation for directory (`newStr()`)
- **Go**: Native string handling

## Standard Patterns

### Dialog Construction
1. Create dialog with initial bounds
2. Add input line with label
3. Add file list with scrollbar
4. Add buttons based on options
5. Add auxiliary components (history, info pane)
6. Set grow modes for resizing
7. Load directory if not disabled

### File Selection
1. User navigates file list
2. Single click updates input line
3. Double click selects file or changes directory
4. Input line accepts manual entry
5. Validation occurs on OK/Open

### Modal Execution
1. Create dialog instance
2. Execute dialog modally
3. Validate selection before closing
4. Return selected file path

## Integration Patterns

### File System Access
- **C++**: Uses Borland DOS/DIR library functions
- **Go**: Uses standard `os` and `filepath` packages

### History Management
- **C++**: Integrated `THistory` widget
- **Go**: Not implemented (noted in code comments)

### File Information
- **C++**: Dedicated `TFileInfoPane` for file metadata
- **Go**: Not implemented

## Standard Button Behaviors

### Button Types
- **Open**: Opens selected file (`cmFileOpen`)
- **OK**: Generic OK button (`cmFileOpen`)
- **Replace**: Save with replace (`cmFileReplace`)
- **Clear**: Clear selection (`cmFileClear`)
- **Cancel**: Cancel operation (`cmCancel`)
- **Help**: Show help (`cmHelp`)

### Default Button Logic
First button type specified becomes default button.

## Recommendations

### Missing Constants
Define complete fd* constants to match C++ implementation:
```go
const (
    FdOkButton      uint16 = 0x0001
    FdOpenButton    uint16 = 0x0002
    FdReplaceButton uint16 = 0x0004
    FdClearButton   uint16 = 0x0008
    FdHelpButton    uint16 = 0x0010
    FdNoLoadDir     uint16 = 0x0100
)
```

### History Support
Consider implementing THistory integration for file input line.

### File Info Display
Consider implementing file metadata display component.

### Adaptive Sizing
Implement screen-aware sizing similar to C++ implementation.

### Button Layout
Consider supporting both vertical (C++ style) and horizontal (current) button layouts.

## Consistency Status

**Partially Consistent** - The Go implementation captures the core functionality but lacks several features present in the C++ version:
- Missing history integration
- Missing file info pane
- Simplified button layout
- Missing some button types
- Simplified sizing logic

The fundamental patterns and modal execution are well preserved.