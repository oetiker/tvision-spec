# TFrame Analysis - Window Frame Decoration Component

## Overview

TFrame provides the visual border decoration and interactive window controls for TWindow. It handles drawing the frame, title bar with buttons, and window manipulation operations like drag-to-move, resize, close, and zoom. TFrame serves as the visual and interactive shell around a window's content area.

## Go Implementation Analysis

### Structure
```go
type TFrame struct {
    TViewCore  // Value embedding, no pointer
}
```

- **Value embedding**: Uses direct embedding of TViewCore (not pointer)
- **Simple structure**: Contains no additional data fields beyond the embedded view
- **Owner dependency**: Relies on its owner (typically TWindow) for window-specific data

### Key Features

#### Frame Drawing
- **Dynamic character sets**: Uses single-line vs double-line frames based on active/selected state
- **Color management**: Different colors for active, inactive, and dragging states
- **Title positioning**: Smart title centering with truncation handling
- **Button rendering**: Close and zoom buttons with state-dependent visibility

#### Interactive Elements
- **Close button**: Positioned at columns 2-4 when WfClose flag is set
- **Zoom button**: Positioned at size.x-5 to size.x-3 when WfZoom flag is set
- **Resize corners**: Bottom-left and bottom-right corners for resize operations
- **Title bar dragging**: Drag-to-move functionality on non-button areas

#### Event Handling
- **Mouse interaction**: Comprehensive mouse handling for all frame areas
- **Window controls**: Button clicks generate appropriate commands (CmClose, CmZoom)
- **Drag operations**: Three types - move, resize from right, resize from left
- **State updates**: Responds to broadcast resize messages

### Drawing Implementation

The Go implementation uses a sophisticated draw buffer approach:

```go
func (f *TFrame) frameLineWithTitle(width int, frameColor, titleColor TColorAttr) {
    buf := NewTDrawBuffer(width)
    // Build entire line in buffer, then write at once
    buf.MoveChar(0, frameChars.TopLeft, frameColor, 1)
    buf.MoveChar(1, frameChars.Horizontal, frameColor, width-2)
    buf.MoveChar(width-1, frameChars.TopRight, frameColor, 1)
    // ... add buttons and title ...
    f.writeLine(0, 0, width, 1, buf)
}
```

## C++ Implementation Analysis

### Structure
```cpp
class TFrame : public TView {
    // No additional data members
};
```

### Key Differences from Go

#### Drawing Approach
- **Character indexing**: Uses frame character indices (f=0, f+3, f+6) instead of direct characters
- **Single buffer reuse**: Reuses the same TDrawBuffer for all lines
- **Palette-based colors**: Uses palette indices instead of direct color attributes

#### Event Handling
- **Mouse tracking loop**: Uses `while(mouseEvent(event, evMouse))` for button tracking
- **Pointer casting**: Heavy use of `((TWindow *)owner)` casting
- **Event consumption**: More explicit event clearing patterns

#### Visual Features
- **Window numbering**: Supports window numbers displayed in title bar (Go version omits this)
- **Double-click zoom**: Supports double-click on title bar for zoom (not in Go)
- **Middle button support**: Middle mouse button drag (Go implements this)

## Architecture Integration

### Relationship with TWindow
- **Owner dependency**: Frame gets window flags, title, and number from owner
- **State synchronization**: Active/selected states are synchronized between window and frame
- **Command delegation**: Frame generates commands that window handles

### View Hierarchy Position
- **Child of window**: Frame is inserted as first child of TWindow
- **Decoration layer**: Provides visual border around window's content area
- **Event interceptor**: Intercepts mouse events for window manipulation

## Key Implementation Patterns

### Go Idioms
- **Value embedding**: Direct embedding without pointer indirection
- **Interface checking**: Type assertions for window-specific functionality
- **Goroutine safety**: No shared state, relies on owner for data
- **Resource management**: Automatic cleanup through Go's GC

### C++ Patterns
- **Virtual inheritance**: Standard OOP inheritance from TView
- **Manual memory**: Explicit resource management
- **Pointer manipulation**: Direct pointer arithmetic and casting
- **Template usage**: Uses TPalette template for color management

## Behavioral Analysis

### Mouse Interaction Flow
1. **Hit testing**: Determine which frame area was clicked
2. **Button detection**: Check for close/zoom button clicks
3. **Drag initiation**: Start appropriate drag operation
4. **Command generation**: Generate CmClose or CmZoom commands
5. **Event clearing**: Clear event to prevent propagation

### Drawing State Machine
1. **State analysis**: Check window active, selected, dragging states
2. **Character selection**: Choose single vs double-line frame chars
3. **Color computation**: Calculate frame and title colors
4. **Buffer building**: Construct visual representation
5. **Screen writing**: Output to display

## Key Behavioral Differences

### Drawing Philosophy
- **Go**: Build complete line in buffer, write atomically
- **C++**: Build and write line-by-line with same buffer

### Type Safety
- **Go**: Interface-based type checking with assertions
- **C++**: Direct pointer casting with runtime assumptions

### Resource Management
- **Go**: Automatic memory management, value semantics
- **C++**: Manual memory management, pointer semantics

### Event Handling
- **Go**: Single-pass event processing
- **C++**: Multi-pass with mouse tracking loops

## Migration Considerations

### Successful Adaptations
- **Core functionality**: All essential frame features are implemented
- **Visual fidelity**: Maintains visual appearance of original
- **Interaction model**: Preserves user interaction patterns
- **Integration**: Works correctly with TWindow and TView system

### Notable Simplifications
- **Window numbering**: Removed window number display feature
- **Double-click zoom**: Not implemented in Go version
- **Mouse tracking**: Simplified to single-event processing
- **Palette system**: Uses direct color values instead of palette indices

### Architecture Benefits
- **Type safety**: Go's type system prevents many runtime errors
- **Memory safety**: No pointer arithmetic or manual memory management
- **Simplicity**: Cleaner code with fewer casting operations
- **Maintainability**: More readable with Go's interface system

The TFrame implementation demonstrates how window decoration and interaction can be cleanly separated from content management, providing a reusable component for window-based applications.