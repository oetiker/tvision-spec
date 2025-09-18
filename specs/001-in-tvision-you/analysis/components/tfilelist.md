# TFileList Component Analysis

## Overview

The TFileList component provides a sorted list box for displaying and navigating file system contents, with support for file filtering, directory navigation, and file selection.

## Go Implementation Analysis

**File**: `/scratch/oetiker/tvision-spec/tvision/tfilelist.go`

### Structure
```go
type TFileList struct {
    *TSortedListBox
    directory string
    pattern   string
}

type FileInfo struct {
    Name  string
    Size  int64
    IsDir bool
}

type TFileCollection struct {
    *TCollection
    directory string
}

type TDirEntry struct {
    Name string
    Attr os.FileMode
    Size int64
}
```

### Key Features

1. **File System Navigation**:
   - Current directory tracking
   - Pattern-based filtering (*.ext support)
   - Parent directory navigation ("../")
   - Absolute path resolution

2. **Custom Sorting**:
   - Directories listed first
   - Alphabetical sorting within type
   - Custom compare function implementation
   - Visual directory indicators (trailing "/")

3. **Pattern Matching**:
   - Simple glob support ("*.ext")
   - Directory exclusion from pattern matching
   - Case-insensitive extension matching

4. **Event Handling**:
   - Enter key for directory navigation
   - File selection and focus handling
   - Double-click support for directory traversal

5. **File Information**:
   - File size tracking
   - Directory vs file distinction
   - OS native file mode support

### File Collection Pattern
Implements dual approach:
- Direct TSortedListBox integration in TFileList
- Separate TFileCollection class for complex operations

## C++ Implementation Analysis

**Files**:
- `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tfillist.cpp`
- Related header in `stddlg.h`

### Structure
```cpp
class TFileList : public TSortedListBox {
    // Uses TFileCollection internally
};

class TFileCollection : public TSortedCollection {
    // Stores TSearchRec entries
};

struct TSearchRec {
    uchar attr;
    int32_t time;
    int32_t size;
    char name[MAXFILE+MAXEXT-1];
};
```

### Key Features

1. **DOS File System Integration**:
   - Uses `findfirst()`/`findnext()` DOS functions
   - File attribute handling (FA_DIREC, FA_RDONLY, etc.)
   - Drive/path parsing with Borland utilities
   - Legacy file time formats

2. **Two-Pass Directory Reading**:
   - First pass: regular files matching pattern
   - Second pass: directories (always included)
   - Special handling for parent directory ("../")

3. **Memory Management**:
   - Custom memory allocation for DirSearchRec
   - Safety pool exhaustion handling
   - Automatic cleanup on destruction

4. **Event Broadcasting**:
   - `cmFileFocused` messages on item focus
   - `cmFileDoubleClicked` on item selection
   - Owner notification pattern

5. **Search Key Generation**:
   - Keyboard navigation support
   - Shift key modifier handling
   - Directory attribute filtering

## Architectural Differences

### File System Access
- **C++**: DOS-specific `findfirst()`/`findnext()` API
- **Go**: Modern `os.ReadDir()` with cross-platform support

### Directory Representation
- **C++**: Uses backslash separators, DOS path conventions
- **Go**: Uses `filepath` package for OS-appropriate separators

### Memory Model
- **C++**: Manual allocation with safety pool management
- **Go**: Garbage collected slice-based storage

### Event Model
- **C++**: Message-based broadcasting to owner
- **Go**: Direct event handling with method calls

## Standard Patterns

### Directory Reading
1. Read directory entries from file system
2. Apply pattern filtering (files only)
3. Add all directories regardless of pattern
4. Add parent directory if not at root
5. Sort entries (directories first, then alphabetical)
6. Update list display

### File Selection
1. Single click: focus item, broadcast focus event
2. Double click: select item, broadcast selection event
3. Enter key: navigate into directories
4. Return full path for selected item

### Pattern Filtering
1. Always show directories
2. Apply pattern to files only
3. Support basic wildcards (*.ext)
4. Case handling varies by platform

## Integration Patterns

### Owner Communication
- **C++**: Uses `message()` calls to owner with specific commands
- **Go**: Uses event system and direct method calls

### List Management
- **C++**: Uses TFileCollection to store TSearchRec entries
- **Go**: Uses string-based items with embedded type information

### Path Handling
- **C++**: DOS path conventions with drive letters
- **Go**: Modern cross-platform path handling

## File System Abstraction

### File Attributes
- **C++**: DOS file attributes (FA_DIREC, FA_RDONLY, etc.)
- **Go**: Go's FileMode with standard Unix-like permissions

### File Information
- **C++**: `TSearchRec` with DOS-specific time format
- **Go**: `os.FileInfo` with standard time.Time

### Path Construction
- **C++**: Uses `fnmerge()`, `fnsplit()` DOS functions
- **Go**: Uses `filepath.Join()`, `filepath.Dir()` functions

## Standard Command Patterns

### Focus Events
- **C++**: `cmFileFocused` broadcast with TSearchRec pointer
- **Go**: Direct method calls with file path

### Selection Events
- **C++**: `cmFileDoubleClicked` broadcast with TSearchRec pointer
- **Go**: Event handling with file path resolution

### Error Handling
- **C++**: Shows message box for "too many files" errors
- **Go**: Returns Go error types for proper error handling

## Recommendations

### Cross-Platform Path Handling
Current Go implementation properly uses `filepath` package for cross-platform compatibility.

### Error Handling Enhancement
Consider adding more robust error handling for file system operations beyond simple error returns.

### Performance Optimization
For large directories, consider implementing lazy loading or virtual list patterns.

### Event System Integration
Ensure proper integration with TVision's event broadcasting system for owner notifications.

### Pattern Matching
Consider implementing more sophisticated glob pattern matching beyond simple *.ext patterns.

## Consistency Status

**Moderately Consistent** - The Go implementation captures the essential functionality but with significant architectural differences:

### Well Preserved:
- Directory-first sorting
- File filtering patterns
- Navigation behavior
- Basic file information display

### Architectural Changes:
- Modern Go file system APIs vs DOS APIs
- Cross-platform path handling
- Garbage collection vs manual memory management
- Different event notification patterns

### Missing Features:
- File time information display
- Complex file attribute handling
- Safety pool memory management
- Broadcasting event pattern

The implementation successfully modernizes the file list component while maintaining core functionality and user experience patterns.