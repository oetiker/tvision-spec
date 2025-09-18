# TDrag Component Analysis

## Overview

The `tdrag.go` file implements drag and drop operations for the TVision Go port, providing a capture-based approach that replaces the local event loop mechanism used in the C++ implementation. It handles both moving and resizing operations with visual feedback and constraint support.

## Component Structure

### Core Types

#### TDragCaptureHandler Type
```go
type TDragCaptureHandler struct {
    *TBaseCaptureHandler

    // Drag state
    view        TView          // View being dragged
    startPoint  TPoint         // Initial mouse position
    startBounds TRect          // Original view bounds
    offset      TPoint         // Offset from view origin to mouse

    // Drag constraints
    limits      TRect          // Drag limits
    minSize     TPoint         // Minimum size for resize
    maxSize     TPoint         // Maximum size for resize

    // Operation type
    dragMode    byte           // DmDragMove, DmDragGrow, etc.

    // Visual feedback
    showOutline bool           // Show outline during drag
}
```

**Purpose**: Handles drag operations with highest priority capture
- Replaces C++ local event loop with capture-based approach
- Provides visual feedback through outlines
- Supports both move and resize operations
- Handles constraint enforcement

#### DragState Type
```go
type DragState struct {
    mode        byte     // Drag mode (DmDragMove, DmDragGrow, etc.)
    limits      TRect    // Drag limits
    minSize     TPoint   // Minimum size constraints
    maxSize     TPoint   // Maximum size constraints
    startBounds TRect    // Original bounds before drag
    startPoint  TPoint   // Initial mouse position
    offset      TPoint   // Offset from view origin to mouse
}
```

**Purpose**: Holds state information for drag operations
- Immutable state container
- Can be used for external drag state management
- Provides initialization convenience

### Key Functions

#### Drag Initialization
- `NewTDragCaptureHandler()`: Creates and configures drag handler
- Sets default constraints (minimum size 5x3)
- Calculates mouse offset from view origin
- Configures highest priority capture

#### Event Processing
- `HandleEvent()`: Main event dispatcher for drag operations
- Handles mouse move, mouse up, and keyboard events
- Captures all events during drag operation
- ESC key cancels drag and restores original position

#### Movement Operations
- `moveView()`: Updates view position based on mouse movement
- Respects drag limits and constraints
- Maintains view size during move operations
- Updates view bounds through `ChangeBounds()`

#### Resize Operations
- `resizeView()`: Handles view resizing based on drag mode
- Supports resizing from different edges (left, right, top, bottom)
- Enforces minimum and maximum size constraints
- Prevents negative dimensions

#### Visual Feedback
- `drawOutline()`: Shows visual feedback during drag (stub)
- `clearOutline()`: Removes visual feedback (stub)
- Configurable outline display

## C++ Correspondence Analysis

### Drag Mode Constants
C++ implementation in `views.h`:
```cpp
// TView DragMode masks
dmDragMove      = 0x01,
dmDragGrow      = 0x02,
dmDragGrowLeft  = 0x04,
dmLimitLoX      = 0x10,
dmLimitLoY      = 0x20,
dmLimitHiX      = 0x40,
dmLimitHiY      = 0x80,
dmLimitAll      = dmLimitLoX | dmLimitLoY | dmLimitHiX | dmLimitHiY,
```

**Go Implementation**: Uses same constant names and values
- `DmDragMove`, `DmDragGrow`, `DmDragGrowLeft` maintained
- Bitwise operations preserved for mode checking
- Same semantic meaning and behavior

### Drag Implementation Approach

#### C++ Approach (tview.cpp)
```cpp
void TView::dragView( TEvent& event,
                      uchar mode,
                      TRect& limits,
                      TPoint minSize,
                      TPoint maxSize )
{
    // Local event loop with immediate processing
    TRect saveBounds;
    setState( sfDragging, True );
    // ... mouse tracking loop
}
```

**Characteristics**:
- Local event loop within `dragView()` method
- Direct mouse tracking with immediate updates
- Sets `sfDragging` state flag on view
- Synchronous operation blocking other events

#### Go Approach (tdrag.go)
**Characteristics**:
- Capture-based asynchronous approach
- Uses capture stack for event prioritization
- Non-blocking operation integrated with main event loop
- Handler-based architecture with lifecycle callbacks

### State Management

#### C++ State Flags
```cpp
sfDragging = 0x080  // View state flag
```

**Go Implementation**: Uses capture stack priority instead
- No direct state flag on view
- Priority-based event capture ensures drag events are processed first
- Cleaner separation of concerns

## Design Philosophy

### Capture-Based Architecture
The Go implementation replaces C++'s local event loop with a capture handler:

**Benefits**:
- Non-blocking operation
- Integration with main event loop
- Proper event prioritization
- Clean lifecycle management

**Trade-offs**:
- More complex architecture
- Additional abstraction layer
- Requires capture stack implementation

### Event Flow
1. **Initiation**: Drag starts when `TDragCaptureHandler` is pushed to capture stack
2. **Processing**: Handler receives all events at highest priority
3. **Updates**: Mouse events trigger view position/size updates
4. **Completion**: Mouse release or ESC key pops handler and completes drag

## Key Features

### Drag Modes
- **Move Mode** (`DmDragMove`): Translates view position
- **Grow Mode** (`DmDragGrow`): Resizes view dimensions
- **Grow Left** (`DmDragGrowLeft`): Resizes from left edge

### Constraint Support
- **Drag Limits**: Rectangular boundaries for movement
- **Minimum Size**: Prevents views from becoming too small
- **Maximum Size**: Prevents views from growing too large
- **Edge-specific**: Different constraints for different resize operations

### Visual Feedback
- **Outline Display**: Optional outline during drag operations
- **Real-time Updates**: Immediate visual feedback during drag
- **Cancel Support**: ESC key restores original position

### Error Handling
- **Bounds Validation**: Ensures valid rectangles
- **Nil Checks**: Guards against nil view references
- **Cancellation**: Proper cleanup on drag cancellation

## Inconsistencies and Concerns

### 1. Incomplete Visual Feedback
```go
func (h *TDragCaptureHandler) drawOutline() {
    // This would draw an outline rectangle
    // Implementation depends on drawing system
}
```
- Visual feedback functions are stubs
- No actual drawing implementation provided
- May impact user experience

### 2. Architecture Mismatch
- **C++**: Synchronous local event loop
- **Go**: Asynchronous capture-based approach
- Different programming models may cause behavioral differences

### 3. Missing Features from C++
- No equivalent to `sfDragging` state flag
- Limited drag mode support compared to C++
- No integration with view grow mode settings

### 4. Constraint Logic Gaps
```go
// Apply limits if set
if h.limits.A.X != 0 || h.limits.A.Y != 0 || h.limits.B.X != 0 || h.limits.B.Y != 0 {
```
- Zero-check may not be appropriate for all coordinate systems
- Could conflict with legitimate zero coordinates

### 5. Redraw Integration
```go
// Redraw affected area - needs proper implementation
// if h.view != nil && owner != nil {
//     DrawView(owner)
// }
```
- Incomplete integration with drawing system
- May cause visual artifacts during drag

## Recommendations

### 1. Complete Visual Feedback
- Implement `drawOutline()` and `clearOutline()` functions
- Integrate with screen/drawing system
- Consider platform-specific implementations

### 2. Enhanced Constraint Logic
- Improve zero-coordinate handling
- Add validation for constraint consistency
- Support relative constraint specifications

### 3. Drawing System Integration
- Complete redraw logic in `endDrag()`
- Ensure proper invalidation of affected areas
- Handle overlapping views correctly

### 4. Feature Parity
- Add support for all C++ drag modes
- Integrate with view grow mode settings
- Consider adding state flag equivalent

### 5. Error Handling Enhancement
- Add bounds validation
- Improve nil pointer checking
- Handle edge cases in constraint application

## Integration Points

### With Capture System
- Uses `TBaseCaptureHandler` as foundation
- Integrates with `TCaptureStack` for priority management
- Provides proper lifecycle callbacks

### With Event System
- Processes mouse and keyboard events
- Integrates with main event loop
- Maintains event flow control

### With View System
- Updates view bounds through `ChangeBounds()`
- Respects view hierarchy and ownership
- Handles view invalidation (partially)

## Testing Considerations

### Drag Operations
- Test move and resize operations
- Verify constraint enforcement
- Check cancellation behavior

### Event Handling
- Test event capture and release
- Verify priority system works correctly
- Check for event leaks

### Visual Feedback
- Test outline display (when implemented)
- Verify proper cleanup
- Check for visual artifacts

### Edge Cases
- Test with minimal/maximal constraints
- Verify behavior at screen boundaries
- Test with nested views

## Performance Considerations

### Event Processing
- Handler processes every event during drag
- Should be optimized for frequent updates
- Consider throttling for very rapid mouse events

### Drawing Operations
- Outline drawing may be expensive
- Consider double-buffering or damage tracking
- Optimize for smooth visual feedback

### Memory Management
- Handler lifecycle tied to capture stack
- Proper cleanup prevents memory leaks
- Consider pooling for frequently used operations

This drag implementation represents a significant architectural change from the C++ version, moving from a synchronous blocking approach to an asynchronous event-driven model that better fits Go's concurrency model and the capture-based event system.