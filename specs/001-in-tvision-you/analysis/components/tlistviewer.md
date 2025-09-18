# TListViewer Analysis

## Component Overview

TListViewer is the base class for list viewing controls in TVision, providing fundamental list navigation, scrolling, and item selection capabilities.

## Go Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/tvision/tlistviewer.go`

### Structure and Design
- **Type**: `TListViewer` struct with value embedding of `TViewCore`
- **Key Fields**:
  - `HScrollBar`, `VScrollBar *TScrollBar`: Scroll bar references
  - `NumCols int`: Number of columns (multi-column support)
  - `TopItem int`: Index of top visible item
  - `Focused int`: Index of focused/selected item
  - `Range int`: Total number of items

### List Data Management
- **Collection Model**: Abstract - no direct data storage
- **Range Management**: Simple integer count (`Range` field)
- **Item Access**: Via virtual `GetText()` method
- **Data Updates**: `SetRange()` method with bounds checking

### Scrolling and Navigation
- **Vertical Scrolling**: Full implementation with `TopItem` tracking
- **Horizontal Scrolling**: Placeholder implementation (multi-column lists)
- **Scroll Bar Integration**: Connected to both horizontal and vertical scroll bars
- **Auto-scroll**: Focused item kept in view via `FocusItem()`

### Selection Handling
- **Selection Model**: Single selection via `Focused` field
- **Selection Interface**: Virtual `IsSelected()` method (returns `item == Focused`)
- **Selection Actions**: `SelectItem()` and `FocusItem()` methods

### Drawing Optimization
- **Rendering Strategy**: Row-by-row rendering of visible items only
- **Theme Integration**: Uses theme colors for different states
- **Buffer Management**: `TDrawBuffer` for efficient screen updates
- **State-based Colors**: Different colors for focused, selected, normal states

### Virtual Scrolling
- **Implementation**: Full virtual scrolling (only visible items rendered)
- **Visible Area**: Calculated as `bounds.Size().Y` rows
- **Item Positioning**: `TopItem + y` for each visible row

### Key Methods
- `Draw()`: Renders visible items with proper coloring
- `HandleEvent()`: Processes mouse, keyboard, and scroll bar events
- `GetText()`: Virtual method for item text retrieval
- `FocusItem()`: Manages focus with auto-scrolling
- `handleCharSearch()`: Character-based item search

## C++ Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tlstview.cpp`
### Header: `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/views.h` (lines 767-817)

### Structure and Design
- **Type**: `TListViewer` class inheriting from `TView`
- **Key Fields** (same layout as Go):
  - `hScrollBar`, `vScrollBar *TScrollBar`
  - `numCols short`: Number of columns
  - `topItem short`: Top visible item
  - `focused short`: Focused item
  - `range short`: Total items

### List Data Management
- **Collection Model**: Abstract base class design
- **Range Management**: `setRange()` method with focus adjustment
- **Item Access**: Virtual `getText()` method (default empty)
- **Type System**: Uses `short` for indices vs Go's `int`

### Scrolling and Navigation
- **Multi-column Support**: Full implementation for columnar layouts
- **Scroll Steps**: Automatic calculation based on layout
- **Focus Management**: Complex logic for multi-column navigation
- **Auto-scroll**: Sophisticated column-aware positioning

### Selection Handling
- **Selection Model**: Single selection (virtual `isSelected()`)
- **Selection Actions**: Virtual `selectItem()` sends broadcast message
- **Focus Methods**: `focusItem()` and `focusItemNum()` with bounds checking

### Drawing Optimization
- **Color Palette**: Dedicated palette (`cpListViewer`)
- **Multi-column Layout**: Complex column width calculations
- **Markers**: Special character markers for selection states
- **Cursor Management**: Explicit cursor positioning

### Virtual Scrolling
- **Full Implementation**: Only visible items processed
- **Column-aware**: Items laid out in column-major order
- **Efficient Updates**: Selective redrawing

### Advanced Features
- **Multi-column Navigation**: Left/right arrow support
- **Mouse Auto-scroll**: Drag scrolling with auto-repeat
- **Special Characters**: Visual selection markers
- **Streaming Support**: Serialization for persistence

## Key Differences

### 1. **Type System**
- **Go**: Uses `int` for all indices and counts
- **C++**: Uses `short` for indices (16-bit limitation)

### 2. **Multi-column Support**
- **Go**: Basic placeholder implementation
- **C++**: Full multi-column layout with sophisticated navigation

### 3. **Drawing System**
- **Go**: Theme-based coloring system
- **C++**: Palette-based coloring with special markers

### 4. **Event Handling**
- **Go**: Simplified event processing
- **C++**: Complex mouse tracking with auto-scroll and double-click

### 5. **Navigation**
- **Go**: Basic arrow key navigation
- **C++**: Full multi-column navigation (left/right arrows)

### 6. **Character Search**
- **Go**: Implements incremental character search
- **C++**: No visible character search implementation

## Consistency Issues

### 1. **Multi-column Implementation Gap**
- Go implementation has placeholder multi-column support
- C++ has full multi-column layout and navigation
- **Impact**: Feature parity loss

### 2. **Mouse Handling Complexity**
- Go has simple click handling
- C++ has sophisticated drag-scroll and auto-repeat
- **Impact**: User experience differences

### 3. **Visual Feedback**
- Go uses theme colors only
- C++ uses special marker characters and palettes
- **Impact**: Visual consistency issues

### 4. **Performance Considerations**
- Go uses larger integer types (potential memory impact)
- C++ uses 16-bit indices (range limitation)
- **Impact**: Scale and memory trade-offs

## Recommendations

### 1. **Enhance Multi-column Support**
- Implement full multi-column layout in Go version
- Add left/right arrow navigation
- Proper column width calculations

### 2. **Improve Mouse Handling**
- Add drag-scroll functionality
- Implement auto-repeat for mouse operations
- Better double-click handling

### 3. **Visual Enhancements**
- Consider adding selection markers
- Enhance visual feedback options
- Maintain theme system while adding flexibility

### 4. **Type System Consistency**
- Document integer type choices
- Consider range limitations for large lists
- Ensure consistent overflow handling

## Impact Assessment

**Critical**: Multi-column functionality gap affects applications using columnar lists
**Medium**: Mouse handling differences impact user experience
**Low**: Visual differences are mostly aesthetic

The TListViewer serves as the foundation for all list-based controls, making consistency critical for the entire list control hierarchy.