# TVision Go Port - Code Patterns and Conventions

## Shadow System Architecture (✅ COMPLETE - 2025-10-07)

### Overview
The shadow system replicates C++ TVision's attribute-based shadow rendering through the write path. Shadows are NOT drawn explicitly by views - they're applied automatically during write operations by the TVWrite system checking z-order and view flags.

### Key Architectural Principle
**CRITICAL**: Views do NOT draw their own shadows. C++ TWindow has no `drawShadow()` method. All shadow rendering happens in tvwrite.cpp during write operations. Any `DrawShadow()` methods in view classes are architectural errors.

### Key Components

#### 1. TVWrite System (tvwrite.go)
Port of C++ tvwrite.cpp with L0-L50 function chain:
- **L0**: Validates coordinates and clips to target bounds
- **L10**: Transforms to owner coordinates and clips to owner's clip rect
- **L20**: Z-order traversal for visibility/shadow detection (heart of the system)
- **L30**: Saves state for recursive traversal
- **L40**: Routes to appropriate buffer write
- **L50**: Performs actual write with shadow application

#### 2. Shadow Detection (L20)
For each write position, traverse views in front (z-order) to check:
- **Occlusion**: Is cell hidden by view in front?
- **Shadow**: Is cell in shadow region of view with SfShadow flag?

Shadow regions:
- **Right edge**: Y ∈ [origin.y + shadowSize.y, origin.y + size.y), X ∈ [origin.x + size.x, origin.x + size.x + shadowSize.x)
  - Skips top-right corner (first shadowSize.y rows)
  - Extends down the full height of the view
- **Bottom edge**: Y ∈ [origin.y + size.y, origin.y + size.y + shadowSize.y), X ∈ [origin.x + shadowSize.x, origin.x + size.x + shadowSize.x)
  - Skips bottom-left corner (first shadowSize.x columns)
  - **INCLUDES bottom-right corner** (last shadowSize.x columns)

**Critical Fix (2025-10-07)**: Bottom shadow must extend to `origin.x + size.x + shadowSize.x` to include the bottom-right corner where right and bottom shadows meet (tvwrite.go:300)

#### 3. Buffer Flush Pattern
**CRITICAL**: Buffered groups (TDeskTop, TWindow with OfBuffered flag) must flush buffers using virtual dispatch:

```go
// In TGroupCore.drawHelper() after drawing children:
if buffer := actual.GetBuffer(); buffer != nil {
    size := actual.GetBounds().Size()
    // Convert screenBuffer to TDrawBuffer
    db := NewTDrawBuffer(size.X * size.Y)
    copy(db.GetData(), buffer)

    // Use virtual dispatch (matches C++ TGroup::draw calling this->writeBuf)
    actual.(TView).WriteBuf(0, 0, size.X, size.Y, db)
}
```

This ensures: WriteBuf → writeBufHelper → writeView → TVWrite (proper shadow/occlusion)

**Anti-pattern**: Direct buffer writes bypass shadow system and cause routing issues.

### Write Path Flow
1. View calls WriteBuf/WriteChar (generated method)
2. → writeBufHelper/writeCharHelper (uses writeView)
3. → writeView creates TVWrite struct
4. → L0-L50 chain with shadow detection
5. → Final write to parent buffer or screen

### Integration Points
- **WriteBuf/WriteChar**: Modified to use writeView (tview_core.go:607-671)
- **GetBuffer()**: Added to TGroupCore for buffered groups (tgroup_core.go:488-505)
- **drawHelper**: Flushes buffer after drawing children (tgroup_core.go:747-763)
- **Shadow constants**: ShadowSize, ThemeWindowShadow (constants.go, ttheme.go)

## Boilerplate Generation System (✅ IMPLEMENTED)

### Template Definition
Templates are defined with `// boilerplate:MethodName` annotations on PUBLIC methods in base types:

```go
// In tview_core.go (base type)
// boilerplate:Draw
func (v *TView) Draw() {
    v.drawHelper(v)
}
```

**CRITICAL**: Boilerplate annotations belong ONLY on public methods in base types, NEVER on helper methods.

```go
// ✅ CORRECT - Annotation on public method
// boilerplate:Draw
func (v *TView) Draw() { v.drawHelper(v) }

// ❌ WRONG - Never annotate helper methods
// boilerplate:drawHelper  // NEVER DO THIS
func (v *TView) drawHelper(actual TView) { ... }

// ✅ CORRECT - Derived types just override helpers (no annotation)
func (w *TWindow) drawHelper(actual TView) { ... }
```

### Code Generation
- Run: `go generate` in tvision directory
- Generator: `gen_boilerplate_auto.go`
- Output: `*_gen.go` files (never edit directly)
- Only generates missing methods (skips if already in main file)

### Helper Method Pattern - Complete Architecture

Due to Go's embedding limitations, the codebase uses a consistent helper pattern with three distinct layers:

#### The Three-Layer Architecture

```go
// 1. Template Method (TViewCore ONLY) - Safety checks before drawing
func (v *TViewCore) drawViewHelper(actual TView) {
    if !actual.GetState(SfExposed) {
        return
    }
    actual.Draw()  // Calls the hook method
}

// 2. Hook Method (GENERATED for all types) - Interface fulfillment
func (w *TWindow) Draw() {
    w.drawHelper(w)  // Always calls helper with actual type
}

// 3. Helper Method (OPTIONAL override) - Actual implementation
func (w *TWindow) drawHelper(actual TView) {
    // Custom drawing logic here
    // Can explicitly call parent: w.TGroupCore.drawHelper(actual)
}
```

#### Critical Rules for Helper Methods

**NEVER create placeholder helpers!** Go's method resolution stops at the first match:

```go
// ❌ WRONG - Blocks parent implementation
func (c *TCluster) drawHelper(actual TView) {
    // TODO: implement later
}

// ✅ CORRECT - Don't define it, inherit from parent
// (No drawHelper in TCluster at all)
```

**Key Principles**:
1. **Only override helpers when adding functionality** - Never create empty placeholders
2. **Delete placeholder helpers** - They block inheritance from parent types
3. **Explicit parent calls when extending** - Use `parent.drawHelper(actual)` to extend behavior
4. **Let Go's method resolution work** - Don't define a method unless you're adding value

#### Method Naming Rules
- **drawViewHelper**: Template method, EXISTS ONLY in TViewCore
- **drawHelper**: Implementation hook, what types override for custom behavior
- **Draw()**: Interface method, ALWAYS generated, never manual

### Rationale
- Embedded structs in Go receive themselves as receiver, not the containing type
- Helper pattern ensures methods can call the correct implementation on the actual type
- Boilerplate is now generated automatically via `go generate`
- Generator uses simple `receiver.helperName(receiver)` - Go's method resolution handles inheritance
- Go's method resolution stops at first match - placeholder methods break inheritance

### Critical Implementation Rules (✅ FIXED 2025-09-29)
1. **First embedded field defines inheritance**: Generator only follows the chain of the FIRST embedded field
2. **Never manual interface methods**: DrawView, Draw, HandleEvent etc are ALWAYS generated
3. **Override helpers only**: Customize via drawHelper, handleEventHelper, not public methods
4. **Field order matters**: View hierarchy type (TViewCore, TGroupCore, etc) MUST be first field

### Helper Pattern Validation (✅ IMPLEMENTED 2025-09-26)

**Problem**: If non-leaf types (types that are embedded by others) override public methods instead of helpers, the override won't propagate through the inheritance chain.

**Rule**: Types that are embedded by others MUST override helpers, not public methods.

**Example Violation**:
```go
// WRONG - TWindow is embedded by TDialog
func (w *TWindow) Draw() {
    // Custom behavior here
}

// CORRECT - Override helper instead
func (w *TWindow) drawHelper(actual TView) {
    // Custom behavior here - will propagate to TDialog
}
```

**Generator Enforcement**:
- `gen_boilerplate_auto.go` validates helper pattern compliance
- Only enforces for non-leaf types (types that have children)
- Leaf types (nobody embeds them) can override public methods directly
- Builds "who embeds whom" map to determine non-leaf types

**Benefits**:
- ✅ Catches pattern violations at generation time
- ✅ Smart detection - only enforces where it matters
- ✅ Clear error messages showing which types embed the violator
- ✅ Prevents subtle inheritance bugs

**Run validation**:
```bash
cd tvision
go run gen_boilerplate_auto.go  # Shows violations if any
```

### Important Embedding Pitfall
**Problem**: Types that embed other view types (e.g., `TMenuBar` embeds `*TMenuView`) inherit their methods but with wrong receiver.

**Example**:
```go
type TMenuBar struct {
    *TMenuView  // Inherits TMenuView's methods
}
```
When `TMenuBar.NextView()` is called, it delegates to `TMenuView.NextView()` which passes `TMenuView` (not `TMenuBar`) to the helper.

**Solution**: Override critical methods in the embedding type:
```go
func (m *TMenuBar) NextView() TView {
    return m.TMenuView.nextViewHelper(m)  // Pass TMenuBar as receiver
}

func (m *TMenuBar) PrevView() TView {
    return m.TMenuView.prevViewHelper(m)  // Pass TMenuBar as receiver
}
```

### Common Helper Methods
- `drawViewHelper` - Drawing logic
- `handleEventHelper` - Event handling
- `setStateHelper` - State management
- `makeFirstHelper` - Z-order management
- `putInFrontOfHelper` - View reordering
- `insertHelper` - Adding views to groups
- `removeHelper` - Removing views from groups
- `changeBoundsHelper` - Bounds changes (after resize/move)
- `sizeLimitsHelper` - Size limit calculations
- `calcBoundsHelper` - Bounds calculations during parent resize (enforces size limits)

### Multi-Level Inheritance Chains (✅ IMPLEMENTED 2025-09-26)

**Problem**: Deep inheritance chains (3+ levels) like `TFileDialog → TDialog → TWindow → TGroupCore` were losing type information, causing hangs.

**Solution**: Generator automatically builds inheritance chains and navigates to correct helpers while preserving actual type.

**Example Generated Code**:
```go
// TFileDialog navigates through chain to helper
func (fd *TFileDialog) SetState(flags StateFlags, enable bool) {
    fd.TDialog.TWindow.TGroupCore.setStateGroupHelper(fd, flags, enable)
    //                                                  ^^^ actual type preserved
}
```

**Key Features**:
- **Automatic chain detection**: Generator uses first embedded field to build inheritance chain
- **Type preservation**: Always passes actual concrete type (`fd`) through entire chain
- **Helper overrides**: Types can override helpers by defining same-named method
- **Explicit navigation**: Full path shown for clarity (e.g., `fd.TDialog.TWindow.TGroupCore`)

**First Embedded Field Convention**:
```go
type TFileDialog struct {
    *TDialog      // First field → inheritance parent
    *THistoryList // Other fields → composition, not inheritance
    WildCard string
}
```

**Helper Override Pattern**:
```go
// TWindow overrides helper with window-specific logic
func (w *TWindow) setStateHelper(actual TView, flags StateFlags, enable bool) {
    w.TGroupCore.setStateGroupHelper(actual, flags, enable)
    // Window-specific: sync frame's active state with selected state
    if (flags & SfSelected) != 0 && w.Frame != nil {
        w.Frame.SetState(SfActive, enable)
    }
}
```

### Pattern-Based Template Detection (✅ IMPLEMENTED 2025-09-26)

**Core Types Are Detected by Markers, Not Names**:
- Any type with `// boilerplate:MethodName` comments defines templates
- Generator scans ALL .go files (not just *_core.go)
- Types with templates are skipped during generation (incomplete by design)
- Types embedding template-definers get boilerplate generated

**Benefits**:
- ✅ Zero hardcoded type names in generator
- ✅ Can add template-defining types anywhere in codebase
- ✅ Self-documenting: `// boilerplate:` means "I define templates"

### Method Name Conflicts (Node Suffix Pattern)

**Problem**: Go doesn't support method overloading. Types like `TOutline` need both:
- Node operations: `GetNext(*TNode) *TNode`
- View operations: `NextView() TView`

**Solution**: Add "Node" suffix to all node-specific methods.

**TOutline Method Naming**:
```go
// Node operations (tree structure)
func (o *TOutline) GetRootNode() *TNode
func (o *TOutline) GetNextNode(node *TNode) *TNode
func (o *TOutline) GetChildNode(node *TNode, i int) *TNode
func (o *TOutline) GetNodeAt(i int) *TNode
func (o *TOutline) GetNodeText(node *TNode) string
func (o *TOutline) HasChildNodes(node *TNode) bool
func (o *TOutline) IsNodeExpanded(node *TNode) bool
func (o *TOutline) AdjustNode(node *TNode, expand bool)

// View operations (inherited/generated)
func (o *TOutline) NextView() TView          // From boilerplate
func (o *TOutline) PrevView() TView          // From boilerplate
func (o *TOutline) DrawView()                // From boilerplate
```

**Rationale**:
- C++ allows overloading, Go doesn't
- "Node" suffix clearly distinguishes node operations from view operations
- Maintains C++ functionality while adapting to Go constraints
- Consistent with Go naming conventions (e.g., `http.FileServer`)

## Circular Linked List Management (✅ CRITICAL FIXES 2025-10-02)

### Structure (Matching C++ TurboVision)
- Groups (TGroupCore) maintain children in a **circular SINGLY linked list**
- Only `next` pointers (no `prev` pointers - matches C++ exactly)

### Critical Implementation Details (FIXED 2025-10-02)

**Problem 1: Dual Pointer Synchronization Bug**
- **Original Go implementation**: Had both `first` and `last` stored fields
- **C++ implementation**: Only stores `last`, calculates `first()` as `last->next`
- **Bug**: Two stored pointers could get out of sync, corrupting the circular list

**Fix 1: Removed first field, made First() a calculated method**
```go
// ❌ WRONG - Dual pointers can get out of sync
type TGroupCore struct {
    first TView  // Stored field
    last  TView  // Stored field
}

// ✅ CORRECT - Only store last, calculate first
type TGroupCore struct {
    last TView  // Only stored pointer (matches C++)
}

func (g *TGroupCore) First() TView {
    if g.last == nil {
        return nil
    }
    return g.last.GetNext()  // Calculate from circular list
}
```

**Problem 2: NextView() vs GetNext() Confusion**
- **NextView()**: Helper that returns `nil` for last view (breaks circle for safe iteration)
- **GetNext()**: Raw circular pointer (matches C++ `p->next` field access)
- **Bug**: Remove logic used `NextView()` which returned `nil` for last view, corrupting circular structure

**Fix 2: Use GetNext() in remove logic, not NextView()**
```go
// ❌ WRONG - NextView() returns nil for last view
next := view.NextView()  // nil if view is last!

// ✅ CORRECT - GetNext() returns raw circular pointer
next := view.GetNext()   // Always returns actual next (matches C++ p->next)
```

**C++ Reference** (from tgrmv.cpp:30-32):
```cpp
s->next = p->next;        // Uses raw next pointer
if (p == last)
    last = (p == p->next) ? 0 : s;
```

**Key Principles**:
1. **Single source of truth**: Only store `last`, calculate `first` from `last->next`
2. **GetNext() for structure manipulation**: Use raw circular pointer in Insert/Remove
3. **NextView() for iteration**: Use nil-terminated helper for safe traversal
4. **Match C++ exactly**: Go's `GetNext()` = C++ `p->next` field access

### Z-Order Semantics (UNCHANGED)

### Critical Distinction: GetNext() vs NextView()
- **GetNext()**: Returns raw `next` pointer, maintains circular structure (never nil)
- **NextView()**: Returns nil for last view, breaks circle for safe iteration
- Internal operations use GetNext() for circular access
- Public iteration uses NextView() to prevent infinite loops
- Matches C++ pattern: direct `next` field vs `nextView()` method

### Drawing Order
- Views are drawn from `first` to `last`
- First drawn = bottom of z-order (behind)
- Last drawn = top of z-order (in front)

### Key Operations (from C++ source)
```go
// Get first view (bottom of z-order)
// C++: return last->next
func (g *TGroupCore) First() TView {
    if g.last == nil {
        return nil
    }
    return g.last.NextView()  // In circular list, last.next = first
}

// Get previous view - O(n) traversal
// C++ exact implementation:
// TView* res = this;
// while(res->next != this) res = res->next;
// return res;
func (v *TViewCore) prevViewHelper(actual TView) TView {
    res := actual  // Start at this
    for res.NextView() != actual {  // Find node whose next points to us
        res = res.NextView()
        if res == nil {
            return nil  // Safety check
        }
    }
    return res  // Return predecessor
}

// Insert at end (make topmost)
// C++: p->next = last->next; last->next = p; last = p;
func (g *TGroupCore) insertCore(view TView) {
    if g.last == nil {
        view.SetNext(view)  // Self-reference
    } else {
        view.SetNext(g.last.NextView())  // Point to first
        g.last.SetNext(view)              // Last points to new
    }
    g.last = view  // New view becomes topmost
}

// Remove view - O(n) to find predecessor
// C++: Find s where s->next == p, then s->next = p->next
func (g *TGroupCore) removeHelper(view TView) {
    // Find predecessor by traversal
    // Bridge the gap
    // Update last if needed
}
```

### Mouse Event Iteration (C++ firstThat pattern)
```go
// C++ uses firstThat(hasMouse) which iterates FORWARD
// Start from first (bottom of z-order) and go to last (top)
if g.last != nil {
    child := g.last.NextView()  // Start from first
    for {
        if bounds.Contains(mousePos) {
            // Process first matching view
            return
        }
        child = child.NextView()
        if child == g.last.NextView() {
            break  // Completed full circle
        }
    }
}
```

### Important Notes
- `PrevView()` requires traversing the entire list (O(n))
- Mouse events iterate FORWARD (first to last), not backward as might be expected
- Each concrete type must implement `PrevView()` via generated boilerplate
- Removal requires finding predecessor by traversal
- Always include termination conditions to avoid infinite loops in circular lists
- Maintains exact C++ TurboVision behavior and performance characteristics

## Visual Testing Framework

### Test Structure
```go
func TestFeatureVisual(t *testing.T) {
    vt := NewVisualTest(t, width, height)
    app := vt.NewTApplication(initStatusLine, initMenuBar, initDesktop)

    // Perform operations
    app.DrawView()

    // Assert snapshot matches expected
    vt.AssertSnapshot("snapshot_name", "Description of expected state")
}
```

### Debugging Tests
```bash
# Run with debug output
env TVISION_DEBUG=1 go test ./tvision -v -run TestName

# Update snapshots when intentional changes are made
go test ./tvision -run TestName -update-snapshots
```

### Snapshot Storage
- Snapshots stored in `testname.snapshots/` directories
- Expected snapshots in main directory
- Failed snapshots in `failures/` subdirectory
- YAML format with visual representation and metadata

## Event Handling

### Event Flow Architecture (✅ VERIFIED 2025-09-26)

Complete event routing chain from TApplication to leaf controls:

```
TApplication.HandleEvent
    ↓
TProgramCore.handleEventHelper
    ↓ (routes EvKeyDown after handling Alt+numbers)
TDeskTop.HandleEvent
    ↓
TWindow.HandleEvent
    ↓
TGroupCore.handleEventHelper (PhaseFocusing)
    ↓ (routes to focused child)
TButton.HandleEvent (or other focused control)
```

**Critical Pattern**: Each level handles its own events first, then delegates to children.

**TProgramCore Routing** (tprogram_core.go lines 1071-1080):
```go
// After handling Alt+number window switching...

// Route other EvKeyDown events to desktop hierarchy
// WHY: Keyboard events should reach focused controls (buttons, inputs, etc.)
if p.deskTop != nil {
    if p.deskTop.HandleEvent(event) {
        return true
    }
}
```

**TGroupCore Routing** (tgroup_core.go PhaseFocusing):
```go
// Phase 1: Focused phase - give focused child first chance
if g.phase == PhaseFocusing {
    if g.current != nil && g.current.GetState(SfVisible) {
        if g.current.HandleEvent(event) {
            return true
        }
    }
    return false
}
```

**Key Principles**:
1. **Program-level shortcuts first**: Alt+numbers, system commands
2. **Then route to children**: Desktop → Window → Group → Focused control
3. **Focused view gets priority**: Current (focused) child handles events before siblings
4. **Return true if handled**: Stops propagation
5. **Return false if not handled**: Allows parent to try

### Common Event Types
- `EvKeyDown` - Keyboard input (routed through hierarchy)
- `EvMouseDown` - Mouse clicks (positional routing)
- `EvBroadcast` - System-wide messages (broadcast to all)
- `EvCommand` - Menu/button commands (targeted delivery)

## Required View Methods

### Every View Must Implement (via Boilerplate)

All view types MUST implement these interface methods. Most should be boilerplate calling helpers:

```go
// DrawView - Required for rendering pipeline (BOILERPLATE)
func (v *TViewType) DrawView() {
    v.drawViewHelper(v)  // Delegates to embedded core
}

// PrevView - Required for circular list operations (BOILERPLATE)
func (v *TViewType) PrevView() TView {
    return v.prevViewHelper(v)  // Uses helper for list traversal
}

// SetState - State management (SOMETIMES CUSTOM)
func (v *TViewType) SetState(flags StateFlags, enable bool) {
    v.setStateHelper(v, flags, enable)  // Or custom implementation
}

// Focus - Focus handling (USUALLY BOILERPLATE)
func (v *TViewType) Focus() bool {
    return v.focusHelper(v)
}

// Draw - Actual rendering logic (USUALLY CUSTOM)
func (v *TViewType) Draw() {
    // View-specific drawing implementation
}
```

### Boilerplate Generation Strategy

**✅ IMPLEMENTED**: All boilerplate now in generated `_gen.go` files.

Rule: "If it's in the main file, it's custom. Otherwise, it's generated."

To regenerate after changes:
```bash
cd tvision
go generate
```

**⚠️ Missing these methods causes:**
- DrawView: View won't render at all
- PrevView: Nil pointer panic when removing view
- Draw: Empty rendering even if DrawView called

## Menu System

### Menu Dropdown Bounds Calculation
```go
// Menu boxes auto-size based on content
func getMenuBoxBounds(bounds TRect, menu *TMenu) TRect {
    // Calculate minimum dimensions from menu items
    w := 10  // minimum width
    h := 2   // frame borders

    // Add space for each item
    for item := menu.Items; item != nil; item = item.Next {
        // Calculate width including margins and submenu arrows
        h++  // Each item adds height
    }

    // Clamp to available space
    // Returns properly sized bounds
}
```

### Menu Event Flow
1. F10 key → StatusLine handles → Generates CmMenu command
2. MenuBar receives CmMenu → Opens dropdown → Creates TMenuBox
3. TMenuCaptureHandler pushed → Captures all input
4. Navigation/ESC handled by capture handler
5. Selection or cancel pops handler

## Resize and Size Limits (✅ FIXED 2025-10-01)

### Size Limit Enforcement Points

**Three places enforce size limits** (matches C++ TurboVision):

1. **CalcBounds** - During parent-driven resize (e.g., terminal/desktop resize)
   - Called by parent on children with delta
   - Applies growMode flags to calculate new bounds
   - **Enforces size limits** via `SizeLimits()` and `fitToLimits()`
   - Uses `resizeBalance` to track accumulated rounding errors

2. **dragView** - During interactive user resize
   - User drags window corners/edges
   - Enforces min/max size during drag operation
   - Calls `moveGrow()` which respects size limits

3. **Locate** - Programmatic positioning with size constraints
   - Explicitly enforces size limits when placing views
   - Used for initial positioning

### ChangeBounds Does NOT Enforce Limits

**Critical**: `ChangeBounds()` does NOT enforce size limits (matches C++ behavior):

```go
// ✅ CORRECT - ChangeBounds just updates bounds
func (v *TViewCore) changeBoundsHelper(bounds TRect) {
    v.SetBounds(bounds)
    // No size limit enforcement!
}
```

**Why**: ChangeBounds is the low-level method called AFTER size limits have been enforced by CalcBounds or dragView. Enforcing limits here would cause double-enforcement and incorrect behavior.

### CalcBounds Implementation Pattern

```go
// Base implementation in TViewCore
// boilerplate:CalcBounds
// func (receiver *Type) CalcBounds(bounds *TRect, delta TPoint) {
//     receiver.calcBoundsHelper(receiver, bounds, delta)
// }
func (v *TViewCore) calcBoundsHelper(actual TView, bounds *TRect, delta TPoint) {
    newBounds := v.GetBounds()

    // Apply growMode transformations
    // ... (omitted for brevity)

    // Enforce size limits - matches C++ tview.cpp:145-148
    minSize, maxSize := actual.SizeLimits()
    v.fitToLimits(&newBounds.A.X, &newBounds.B.X, minSize.X, maxSize.X, &v.resizeBalance.X)
    v.fitToLimits(&newBounds.A.Y, &newBounds.B.Y, minSize.Y, maxSize.Y, &v.resizeBalance.Y)

    *bounds = newBounds
}
```

### Key Requirements

- **CalcBounds needs polymorphic SizeLimits()**: Uses helper pattern with `actual` parameter
- **fitToLimits preserves balance**: Accumulates rounding errors for smooth resize recovery
- **balancedRange clamps values**: Ensures min ≤ value ≤ max while tracking remainder

### Common Mistake

```go
// ❌ WRONG - Enforcing limits in ChangeBounds
func (v *TViewCore) changeBoundsHelper(bounds TRect) {
    min, max := v.sizeLimitsHelper()
    // Clamp bounds to limits... NO!
    v.SetBounds(bounds)
}

// ✅ CORRECT - ChangeBounds just sets bounds
func (v *TViewCore) changeBoundsHelper(bounds TRect) {
    v.SetBounds(bounds)
}
```

## State Management

### View States (StateFlags)
- `SfVisible` - View is visible
- `SfSelected` - View is selected/active
- `SfFocused` - View has keyboard focus
- `SfExposed` - View is connected to screen
- `SfModal` - View captures all input
- `SfShadow` - View casts shadow

### State Changes
- Use `SetState(flags, enable)` to modify states
- State changes propagate to children when appropriate
- Some states trigger redraws automatically

## Theme System

### Color Management
- Replaced C++ palette system with modern theme system
- Colors retrieved via `GetThemeColor(ThemeElement)`
- Supports both legacy BIOS colors and modern RGB

### Common Theme Elements
- `ThemeDesktopBackground`
- `ThemeWindowFrame`
- `ThemeWindowTitle`
- `ThemeMenuBar`
- `ThemeStatusLine`