# Visual Testing Snapshot - Snapshot Management System

## Overview
The `visual_testing_snapshot.go` file implements a robust snapshot management system for visual testing. This component handles the storage, loading, and comparison of visual snapshots, providing the persistence layer for the visual testing framework.

## Core Architecture

### SnapshotManager Structure
```go
type SnapshotManager struct {
    baseDir string  // Base directory for snapshot storage
    update  bool    // Update mode vs comparison mode
}
```

**Key Responsibilities:**
- **Snapshot Persistence**: Save and load visual snapshots
- **Update Management**: Handle snapshot creation and updates
- **Directory Organization**: Manage snapshot file structure
- **Format Handling**: Parse snapshot file formats

## Snapshot Persistence System

### File-Based Storage
```go
func (sm *SnapshotManager) SaveSnapshot(name string, snapshot *platform.Snapshot) error {
    path := sm.getSnapshotPath(name)

    // Create directory structure
    dir := filepath.Dir(path)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("failed to create snapshot directory: %w", err)
    }

    // Write snapshot content
    file, err := os.Create(path)
    if err != nil {
        return fmt.Errorf("failed to create snapshot file: %w", err)
    }
    defer file.Close()

    if _, err := file.WriteString(snapshot.ToText()); err != nil {
        return fmt.Errorf("failed to write snapshot: %w", err)
    }

    return nil
}
```

**Storage Features:**
- **Automatic Directory Creation**: Creates directory structure as needed
- **Error Handling**: Comprehensive error reporting with context
- **Resource Management**: Proper file handle cleanup
- **Text Format**: Human-readable snapshot format

### Intelligent Loading
```go
func (sm *SnapshotManager) LoadSnapshot(name string) (*platform.Snapshot, error) {
    path := sm.getSnapshotPath(name)

    file, err := os.Open(path)
    if err != nil {
        if os.IsNotExist(err) && sm.update {
            // In update mode, missing snapshot is OK
            return nil, nil
        }
        return nil, fmt.Errorf("failed to open snapshot: %w", err)
    }
    defer file.Close()

    return parseSnapshot(file)
}
```

**Loading Strategy:**
- **Update Mode Handling**: Missing snapshots allowed in update mode
- **Error Differentiation**: Distinguishes missing files from read errors
- **Stream Processing**: Uses reader interface for flexible input sources
- **Memory Efficient**: Streams file content rather than loading all at once

## Snapshot Format Parser

### Structured Format Parsing
```go
func parseSnapshot(r io.Reader) (*platform.Snapshot, error) {
    scanner := bufio.NewScanner(r)
    snapshot := &platform.Snapshot{
        Timestamp: time.Now(),
    }

    // State machine for parsing
    const (
        stateHeader = iota
        stateContent
        stateFooter
    )
    state := stateHeader

    // Parse each section appropriately
    for scanner.Scan() {
        line := scanner.Text()
        switch state {
        case stateHeader:
            // Parse metadata (test name, size, cursor position)
        case stateContent:
            // Parse screen content into cell matrix
        case stateFooter:
            // Parse additional metadata
        }
    }
}
```

**Parsing Features:**
- **State Machine**: Robust multi-section format handling
- **Metadata Extraction**: Test name, size, cursor information
- **Content Processing**: Screen content to cell matrix conversion
- **Error Recovery**: Graceful handling of malformed files

### Header Processing
```go
case stateHeader:
    if strings.HasPrefix(line, "Test: ") {
        snapshot.TestName = strings.TrimPrefix(line, "Test: ")
    } else if strings.HasPrefix(line, "Step: ") {
        snapshot.StepName = strings.TrimPrefix(line, "Step: ")
    } else if strings.HasPrefix(line, "Size: ") {
        var w, h int
        if _, err := fmt.Sscanf(line, "Size: %dx%d", &w, &h); err == nil {
            snapshot.Width = w
            snapshot.Height = h
        }
    } else if strings.HasPrefix(line, "Cursor: ") {
        // Parse cursor position and visibility
    }
```

**Metadata Processing:**
- **Test Identification**: Preserves test and step names
- **Dimension Tracking**: Screen width and height information
- **Cursor State**: Position and visibility information
- **Flexible Format**: Extensible header format

### Content Matrix Generation
```go
case stateContent:
    if lineNum < snapshot.Height {
        contentLines = append(contentLines, line)
        // Convert line to cells
        runes := []rune(line)
        for x := 0; x < snapshot.Width && x < len(runes); x++ {
            snapshot.Content[lineNum][x] = platform.Cell{
                Rune: runes[x],
            }
        }
        // Fill remaining cells with spaces
        for x := len(runes); x < snapshot.Width; x++ {
            snapshot.Content[lineNum][x] = platform.Cell{
                Rune: ' ',
            }
        }
        lineNum++
    }
```

**Content Processing:**
- **Unicode Support**: Proper rune handling for international characters
- **Matrix Structure**: 2D cell array for precise positioning
- **Padding Handling**: Automatic space padding for short lines
- **Boundary Checking**: Safe array access with bounds checking

## Update and Comparison Workflow

### Dual-Mode Operation
```go
func (sm *SnapshotManager) CompareOrUpdate(name string, actual *platform.Snapshot) (bool, []string, error) {
    if sm.update {
        // Update mode: save the snapshot
        if err := sm.SaveSnapshot(name, actual); err != nil {
            return false, nil, err
        }
        return true, nil, nil
    }

    // Compare mode: load and compare
    expected, err := sm.LoadSnapshot(name)
    if err != nil {
        return false, nil, err
    }

    if expected == nil {
        return false, []string{"Snapshot not found"}, nil
    }

    equal, diffs := expected.CompareContent(actual)
    return equal, diffs, nil
}
```

**Workflow Management:**
- **Mode Switching**: Update vs comparison mode handling
- **Error Propagation**: Proper error handling and reporting
- **Difference Detection**: Integration with comparison system
- **Missing Snapshot Handling**: Clear error messages for missing snapshots

### File Organization
```go
func (sm *SnapshotManager) getSnapshotPath(name string) string {
    // Ensure .snapshot extension
    if !strings.HasSuffix(name, ".snapshot") {
        name = name + ".snapshot"
    }
    return filepath.Join(sm.baseDir, name)
}
```

**Organization Strategy:**
- **Consistent Extensions**: Automatic .snapshot extension
- **Directory Structure**: Organized under base directory
- **Flexible Naming**: Supports hierarchical naming schemes
- **Path Resolution**: Cross-platform path handling

## Advanced Features

### Memory Management
```go
// Initialize content buffer with proper dimensions
snapshot.Content = make([][]platform.Cell, snapshot.Height)
for i := range snapshot.Content {
    snapshot.Content[i] = make([]platform.Cell, snapshot.Width)
}

// Fill any remaining lines with spaces
for y := lineNum; y < snapshot.Height; y++ {
    for x := 0; x < snapshot.Width; x++ {
        snapshot.Content[y][x] = platform.Cell{
            Rune: ' ',
        }
    }
}
```

**Memory Optimization:**
- **Pre-allocation**: Allocates exact size matrices
- **Complete Initialization**: Ensures all cells are initialized
- **Space Filling**: Proper handling of short content
- **Deterministic State**: Consistent snapshot representation

### Error Handling
```go
if err := scanner.Err(); err != nil {
    return nil, fmt.Errorf("failed to parse snapshot: %w", err)
}
```

**Robust Error Handling:**
- **Scanner Errors**: Detects and reports I/O errors
- **Context Preservation**: Error wrapping for debugging
- **Graceful Degradation**: Continues parsing where possible
- **Clear Messages**: Descriptive error messages for debugging

## Integration Benefits

### Testing Workflow Integration
The snapshot manager integrates seamlessly with the visual testing framework:

1. **Capture Phase**: New snapshots saved automatically
2. **Update Mode**: `go test -update-snapshots` workflow
3. **Comparison Phase**: Automatic diff generation
4. **Debugging**: Failed snapshots saved for analysis

### File System Organization
```
test_file.snapshots/
├── step1_initial.snapshot
├── step2_button_click.snapshot
└── failures/
    ├── step1_initial.actual.snapshot
    └── step2_button_click.actual.snapshot
```

**Organizational Benefits:**
- **Co-location**: Snapshots stored with test files
- **Clear Naming**: Descriptive snapshot names
- **Failure Tracking**: Separate directory for failures
- **Version Control**: Git-friendly text format

## Data Format Example
```
=== Visual Snapshot ===
Test: TestWindow/basic_window
Step: initial_state
Size: 80x25
Cursor: hidden
---
┌─ Window Title ─┐
│                │
│   Hello World  │
│                │
└────────────────┘
---
Timestamp: 2023-12-01T10:30:00Z
```

**Format Advantages:**
- **Human Readable**: Easy to review and understand
- **Diff Friendly**: Git diff shows meaningful changes
- **Structured**: Clear separation of metadata and content
- **Extensible**: Easy to add new metadata fields

## Modernization Impact

### Original TVision Testing
- **No Automated Testing**: Manual visual inspection only
- **No Regression Detection**: Visual changes went unnoticed
- **No Reproducibility**: Environment-dependent results
- **No History**: No way to track visual changes over time

### Modern Snapshot System
- **Automated Regression Testing**: Catches visual changes automatically
- **Version Controlled**: Snapshots stored in source control
- **Reproducible**: Consistent results across environments
- **Historical Record**: Complete visual change history
- **Diff Integration**: Works with standard diff tools
- **CI/CD Integration**: Automated testing in build pipelines

### Development Workflow Improvements
- **Update Workflow**: Easy snapshot updating with flags
- **Debug Support**: Failure artifacts for investigation
- **Team Collaboration**: Shared visual expectations
- **Quality Assurance**: Prevents visual regressions in releases

The snapshot management system provides the foundation for reliable visual testing, enabling developers to catch visual regressions early and maintain consistent UI quality across changes and platforms.