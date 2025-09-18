# Data Model: TVision Go Port Idiomatic Migration

## Core Entities

### TViewCore
**Purpose**: Base struct for all view components (replaces TBaseView)
**Fields**:
- `bounds TRect` - View position and size
- `state ViewState` - Visibility, focus, modal flags
- `owner TGroup` - Parent container reference
- `next TView` - Next sibling in Z-order (linked list)
- `prev TView` - Previous sibling in Z-order (linked list)
- `options ViewOptions` - Configuration flags
- `helpCtx HelpContext` - Context-sensitive help

**Validation**:
- Bounds must be within parent bounds
- State flags must be consistent (e.g., can't be focused if invisible)

**State Transitions**:
- Visible ↔ Hidden
- Enabled ↔ Disabled  
- Focused ↔ Unfocused

### TGroupCore
**Purpose**: Base struct for container components (replaces TBaseGroup)
**Inherits**: TViewCore (via embedding)
**Fields**:
- `first TView` - First child in Z-order (back-most)
- `last TView` - Last child in Z-order (front-most)
- `current TView` - Currently focused child
- `phase EventPhase` - Event processing phase

**Validation**:
- Children bounds must be within group bounds
- Only one child can be current/focused
- Linked list integrity (next/prev pointers consistent)

**Operations**:
- Insert(view TView) - Add to end (front of Z-order)
- Remove(view TView) - O(1) removal via pointer updates
- MoveToFront(view TView) - O(1) Z-order change
- DrawSubViews(start, end TView) - Partial redraw
- Redraw() - Full redraw via DrawSubViews(first, nil)
- SelectNext() / SelectPrev()

### TProgram
**Purpose**: Application controller with event loop
**Fields**:
- `desktop *TDesktop` - Root view container
- `menuBar *TMenuBar` - Application menu
- `statusLine *TStatusLine` - Status display
- `captureStack []TView` - Event capture stack (NEW)
- `running bool` - Event loop control

**Key Methods**:
- `Run()` - Main event loop
- `PushCapture(view TView)` - Add to capture stack
- `PopCapture()` - Remove from capture stack
- `RouteEvent(event *TEvent) bool` - Event routing with capture

### TEvent
**Purpose**: Represents user input or system events
**Fields**:
- `Type EventType` - Keyboard, Mouse, Command, Broadcast
- `KeyCode` - For keyboard events
- `MousePos TPoint` - For mouse events  
- `Command uint16` - For command events
- `Captured bool` - Whether event was captured

**Event Flow**:
1. Check capture stack (top to bottom)
2. If not captured, normal routing
3. Mark captured if handled by capture

### EventCapture
**Purpose**: Capture configuration (future enhancement)
**Fields**:
- `View TView` - Capturing view
- `Mode CaptureMode` - All, KeyboardOnly, MouseOnly
- `Filter func(*TEvent) bool` - Optional custom filter

## Relationships

```
TProgram
├── desktop: TDesktop (TGroupCore)
│   └── children: []TView
│       ├── TWindow (TGroupCore)
│       │   └── children: []TView
│       │       ├── TButton (TViewCore)
│       │       └── TInputLine (TViewCore)
│       └── TDialog (TGroupCore)
│           └── children: []TView
├── menuBar: TMenuBar (TViewCore)
├── statusLine: TStatusLine (TViewCore)
└── captureStack: []TView (references to views in tree)
```

## Migration Mappings

| Old Structure | New Structure | Changes |
|--------------|---------------|---------|
| TBaseView with Self pointer | TViewCore without Self | Value embedding, direct methods |
| TBaseGroup with Self pointer | TGroupCore without Self | Value embedding, slice for children |
| Linked list (First, Next) | Slice (children []TView) | Index-based access |
| Local event loops | Capture stack | Non-blocking capture mechanism |
| Virtual dispatch via Self | Interface dispatch | Direct interface implementation |

## Interface Definitions

### TView Interface
```go
type TView interface {
    // Drawing
    Draw()
    DrawView()
    
    // Events
    HandleEvent(event *TEvent) bool
    
    // Geometry
    GetBounds() TRect
    SetBounds(bounds TRect)
    SizeLimits(min, max *TPoint)
    
    // State
    GetState(flags ViewState) bool
    SetState(flags ViewState, enable bool)
    
    // Hierarchy
    GetParent() TView
    SetParent(parent TView)
}
```

### TGroup Interface
```go
type TGroup interface {
    TView
    
    // Child management
    Insert(view TView)
    Remove(view TView)
    ForEach(fn func(TView))
    
    // Focus management
    SelectNext()
    SelectPrev()
    GetCurrent() TView
}
```

## Architecture Decision: Linked List for Child Management

**Problem**: Initial slice-based implementation caused performance issues:
- O(n) operations for Z-order changes (window bring-to-front)
- Complex index management for partial redraws
- No natural way to implement drawSubViews(start, end)

**Solution**: Use doubly-linked list like original C++ TVision:
- Each TView has next/prev pointers to siblings
- TGroupCore maintains first/last pointers
- Z-order is the linked list order

**Benefits**:
- O(1) MoveToFront operations (critical for window management)
- Natural implementation of partial redraws
- Direct port of C++ algorithms
- Views know their neighbors without searching

**Trade-off**: Less idiomatic Go, but necessary for windowing system performance

## Validation Rules

1. **View Hierarchy**
   - Parent-child relationships must be bidirectional
   - View can only have one parent
   - Circular references prohibited

2. **Event Capture**
   - View must be in hierarchy to capture
   - Capture stack must be consistent with view tree
   - Removed views automatically popped from capture

3. **Bounds Management**
   - Child bounds clipped to parent
   - Negative dimensions not allowed
   - Origin relative to parent

4. **State Consistency**
   - Invisible views cannot be focused
   - Disabled views cannot capture events
   - Modal state requires capture

## Data Integrity

### Invariants
- Every view in capture stack exists in view tree
- No duplicate views in capture stack
- Current child of group is member of children
- All children have group as parent

### Cleanup Operations
- Remove from capture stack when view destroyed
- Clear parent reference when removed from group
- Release resources in reverse order of acquisition