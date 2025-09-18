# Component Analysis: TRadioButton

**C++ File**: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/tradiobu.cpp` (TRadioButtons class)
**Go File**: `/scratch/oetiker/tvision-spec/tvision/tradiobutton.go`
**Status**: complete with dual architecture
**Complexity**: moderate

## Overview

TRadioButton represents radio button controls that allow users to select one option from a group of mutually exclusive choices. The Go implementation provides both individual radio button controls and a group container, while the C++ version uses only a cluster-based approach. Radio buttons ensure that selecting one automatically deselects others in the same group.

## C++ Implementation Summary

- **Key Classes/Structures**: TRadioButtons (inherits from TCluster), TCluster base class
- **Design Pattern**: Cluster pattern - radio buttons managed as a group with shared selection
- **Dependencies**: TCluster, TView, TDrawBuffer, TSItem, TStringCollection
- **Core Algorithms**:
  - Single integer value representing selected item index
  - Cluster-based layout and navigation
  - Automatic mutual exclusion within cluster

## Go Implementation Summary

- **Key Types/Interfaces**:
  - TRadioButton (individual control, embeds TViewCore)
  - TRadioButtons (group container, embeds TGroupCore)
- **Design Approach**: Dual approach - individual controls plus optional grouping container
- **Dependencies**: TViewCore, TGroupCore, TDrawBuffer, TEvent, theme system
- **Core Algorithms**:
  - Individual boolean state with group ID for mutual exclusion
  - Broadcast-based communication between group members
  - Flexible grouping via Group field or container approach

## Porting Decisions

### Decision 1: Dual Architecture Approach
- **C++ Pattern**: TRadioButtons as cluster container only
- **Go Pattern**: Both individual TRadioButton controls and TRadioButtons group container
- **Rationale**: Flexibility - supports both manual grouping and container-based approach
- **Consistency**: Extends C++ approach while maintaining compatibility

### Decision 2: Group Communication Mechanism
- **C++ Pattern**: Shared cluster state with centralized selection management
- **Go Pattern**: Broadcast events (CmRadioButtonSelected) for inter-button communication
- **Rationale**: More flexible grouping, supports non-sibling radio button groups
- **Consistency**: Different implementation but same logical behavior

### Decision 3: Individual Control Support
- **C++ Pattern**: No standalone radio button controls
- **Go Pattern**: TRadioButton can work independently with Group ID field
- **Rationale**: More flexible composition, allows custom layouts and groupings
- **Consistency**: Enhancement over C++ approach

### Decision 4: State Representation
- **C++ Pattern**: Integer index representing selected item in cluster
- **Go Pattern**: Boolean per radio button plus group index in container
- **Rationale**: More intuitive individual state, clearer API
- **Consistency**: Different representation but equivalent functionality

## Pattern Applications

### Pattern: Mutual Exclusion (Individual)
- **Location**: HandleEvent, SelectRadio, notifySelection (lines 75-219)
- **Applied Correctly**: Yes
- **Notes**: Broadcast-based mutual exclusion works across view hierarchy

### Pattern: Group Management (Container)
- **Location**: TRadioButtons.HandleEvent, SelectButton (lines 258-318)
- **Applied Correctly**: Yes
- **Notes**: Container approach provides C++-like cluster behavior

### Pattern: Event Handling
- **Location**: HandleEvent methods in both classes (lines 75-111, 258-311)
- **Applied Correctly**: Yes
- **Notes**: Proper event handling for both individual and group contexts

### Pattern: Drawing
- **Location**: Draw method (lines 31-72)
- **Applied Correctly**: Yes
- **Notes**: Clean visual representation with proper theming and focus indication

## Inconsistencies Found

### Inconsistency 1: Dual Architecture Complexity
- **Type**: structure
- **Description**: Two different ways to create radio button groups may confuse users
- **Expected**: Single approach like C++ cluster model
- **Actual**: Both individual controls and container approach
- **Effort**: n/a (design choice)
- **Priority**: low
- **Fix Recommendation**: Document when to use each approach clearly

### Inconsistency 2: Group ID Implementation
- **Type**: logic
- **Description**: Group ID uses unsafe pointer conversion for uniqueness
- **Expected**: More robust group identification system
- **Actual**: `int(uintptr(unsafe.Pointer(rg)))` for group ID
- **Effort**: minor (2 hours)
- **Priority**: medium
- **Fix Recommendation**: Use atomic counter or string-based group IDs

### Inconsistency 3: Selection Notification Timing
- **Type**: logic
- **Description**: Broadcast events may have race conditions with multiple radio button changes
- **Expected**: Synchronous selection updates like C++ cluster
- **Actual**: Asynchronous broadcast communication
- **Effort**: moderate (3-4 hours)
- **Priority**: medium
- **Fix Recommendation**: Ensure atomic selection updates within groups

### Inconsistency 4: Missing Cluster Features
- **Type**: feature
- **Description**: Individual radio buttons don't support multi-column layout like C++ clusters
- **Expected**: Automatic layout in columns like TRadioButtons cluster
- **Actual**: Single-line layout per radio button
- **Effort**: moderate (4-6 hours)
- **Priority**: low
- **Fix Recommendation**: Enhance TRadioButtons container with column layout support

## Algorithm Comparison

### Algorithm: Selection Management (C++ Cluster)
```cpp
// C++ TRadioButtons Implementation
Boolean TRadioButtons::mark( int item )
{
    return Boolean( item == (int) value );  // Simple index comparison
}

void TRadioButtons::press( int item )
{
    value = item;  // Direct assignment of selected index
}

void TRadioButtons::movedTo( int item )
{
    value = item;  // Cursor movement also changes selection
}
```

### Algorithm: Selection Management (Go Individual)
```go
// Go TRadioButton Implementation
func (rb *TRadioButton) SelectRadio() {
    if !rb.Value {
        rb.Value = true
        DrawView(rb)
        rb.notifySelection()  // Broadcast to deselect others
    }
}

func (rb *TRadioButton) HandleEvent(event *TEvent) bool {
    case EvBroadcast:
        if event.Message.Command == CmRadioButtonSelected {
            if other, ok := event.Message.InfoPtr.(*TRadioButton); ok {
                if other != rb && other.Group == rb.Group && rb.Value {
                    rb.Value = false  // Deselect if another was selected
                    DrawView(rb)
                }
            }
        }
}
```

**Analysis**: C++ uses simple integer index management within cluster. Go uses broadcast communication for mutual exclusion across individual controls. Both achieve same result but Go approach is more flexible.

### Algorithm: Drawing Comparison
```cpp
// C++ Implementation (from cluster)
void TRadioButtons::draw()
{
    drawMultiBox( button, " \x7" );  // Uses cluster's multi-item drawing
}
```

```go
// Go Implementation
func (rb *TRadioButton) Draw() {
    var selChar rune
    if rb.Value {
        selChar = '*'  // Selected indicator
    } else {
        selChar = ' '  // Not selected
    }
    buf.MoveStr(0, "( ) ", color)
    buf.PutChar(1, selChar)
    buf.MoveCStr(4, rb.Text, color, hotkeyColor)
}
```

**Analysis**: Go version has explicit individual drawing with clear selection indicators. C++ relies on cluster's complex multi-item drawing system.

## Variable/Function Naming

| C++ Name (Cluster) | Go Name | Consistent? | Notes |
|-------------------|---------|-------------|-------|
| value (int index) | Value (bool), Selected (int) | Partially | Go separates individual and group state |
| mark(item) | IsSelected() | No | Go has clearer boolean methods |
| press(item) | SelectRadio() | No | Go has more explicit method names |
| movedTo(item) | SelectButton(index) | No | Go separates navigation from selection |
| N/A | Group (int) | N/A | Go enhancement for flexible grouping |

## Modernization Impact

- **Unicode Support**: Full Unicode support for radio button text and selection indicators
- **Theme System**: Modern theme integration with named color constants (ThemeRadioNormal, etc.)
- **Event Handling**: Flexible event model supporting both individual and group management
- **Visual Testing**: Component likely has comprehensive visual test support

## Dependencies Graph
```
TRadioButton (Go individual)
    ├── Depends On:
    │   ├── TViewCore (core view functionality)
    │   ├── TDrawBuffer (screen rendering)
    │   ├── TEvent (event system)
    │   └── Theme system (colors)
    └── Used By:
        ├── TDialog (forms)
        ├── Configuration dialogs
        └── Option selection interfaces

TRadioButtons (Go container)
    ├── Depends On:
    │   ├── TGroupCore (group management)
    │   ├── TRadioButton (individual controls)
    │   └── TDrawBuffer (rendering)
    └── Used By:
        ├── TDialog (forms)
        └── Multi-option selection dialogs

TRadioButtons (C++ cluster)
    ├── Depends On:
    │   ├── TCluster (cluster management)
    │   ├── TView (base functionality)
    │   └── TStringCollection (item storage)
    └── Used By:
        ├── TDialog (forms)
        └── Option selection dialogs
```

## Recommendations

1. **Immediate Actions**:
   - Replace unsafe pointer group ID with atomic counter or string IDs
   - Add documentation explaining when to use individual vs container approach
   - Ensure atomic selection updates to prevent race conditions
   - Add keyboard navigation support (arrow keys) for individual radio buttons

2. **Future Improvements**:
   - Add multi-column layout support to TRadioButtons container
   - Implement animation for selection changes
   - Add custom radio button symbols/styles
   - Consider adding radio button groups that span multiple containers

3. **Documentation Needs**:
   - Document the dual architecture and when to use each approach
   - Explain group ID system and how mutual exclusion works
   - Provide examples of both individual and container usage
   - Document migration patterns from C++ cluster approach

## Review Status

- [x] C++ code reviewed
- [x] Go code reviewed
- [x] Patterns identified
- [x] Inconsistencies documented
- [x] Algorithms compared
- [x] Naming checked
- [x] Dependencies mapped
- [x] Recommendations made

---

**Analyzed By**: Claude Code Analysis
**Date**: 2025-09-14
**Version**: 1.0