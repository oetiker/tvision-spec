# Helper Function Refactoring Plan

## Background
The Go port of TurboVision uses embedded structs (composition) instead of inheritance. This causes a fundamental issue: methods on embedded structs (like `TViewCore`) receive the embedded struct as receiver, not the containing type (like `TWindow`). This breaks methods that need to manipulate the actual view.

## Solution: Hybrid Approach
We use a hybrid approach that combines the best of Go idioms with the familiar TurboVision API:

### Two Patterns Working Together

1. **External Helper Functions** - For operations done TO views from outside
   - `DrawView(v TView)` - Redraws a view
   - `InsertView(group TGroup, view TView)` - Inserts view into group
   - `ExecView(group TGroup, view TView)` - Executes modal view
   - `GetProgram(v TView)`, `GetScreen(v TView)` - Gets context
   - `MakeFirst(v TView)` - Moves view to front
   - `PutInFrontOf(v TView, target TView)` - Reorders views

2. **Forced Interface Implementation** - For view behaviors (polymorphic methods)
   - Each type MUST implement interface methods when they need the actual view
   - TViewCore provides internal helper methods (lowercase) to avoid code duplication
   - Types call these helpers passing themselves as the actual view

## Types Affected

### Types that Embed TViewCore Directly:
- TButton, TCheckBox, TIndicator, TStaticText, TFrame
- TInputLine, TLabel, TScrollBar, TStatusLine, TMenuBar
- TListViewer, TScroller, TCluster, THistory, TRadioButton
- TGroupCore (which itself embeds TViewCore)
- TDesktop (TBackground embeds TViewCore)
- Menu types: TMenuView, TMenuBox, TMenuPopup

### Types that Embed TGroupCore (indirectly have TViewCore):
- TWindow, TBaseDialog, TProgram, TDesktop, TRadioButtons

## Methods Requiring Forced Implementation

### CRITICAL - These methods incorrectly use the embedded struct as TView:

| Method | Problem | Uses |
|--------|---------|------|
| **Select(mode SelectMode)** | Needs actual view for MakeFirst/SetCurrent | MakeFirst(v), SetCurrent(v) |
| **SetState(flags, enable)** | Needs actual view for DrawView | DrawView(v) when SfVisible changes |
| **Focus() bool** | Needs actual view for SetCurrent | group.SetCurrent(v) |
| **Locate(bounds TRect)** | Needs actual view for DrawView | DrawView(v) after bounds change |
| **DragView(...)** | Needs actual view for drag handler | GetProgram(v), NewTDragCaptureHandler(v) |

### POTENTIALLY - May need actual view for special behavior:
| Method | Problem | Uses |
|--------|---------|------|
| **WriteChar(x, y, ch, attr)** | Gets program context | GetProgram(v) |
| **ReadScreenCell(x, y)** | Gets program context | GetProgram(v) |
| **endDrag(accept bool)** | Gets program/desktop | GetProgram(v), GetDeskTop(v) |

### WORK FINE - No changes needed:
- Draw() - Interface dispatch works correctly
- HandleEvent() - Interface dispatch works correctly
- GetBounds(), SetBounds() - Work on embedded data only
- GetState() - Works on embedded data only
- Most getters/setters - Work on embedded data only

## Implementation Pattern

### Step 1: Convert Methods to Internal Helpers

For each problematic method in TViewCore:
```go
// Instead of:
func (v *TViewCore) SetState(flags StateFlags, enable bool) {
    // ... modify state ...
    DrawView(v)  // WRONG: v is *TViewCore, not actual view!
}

// Convert to:
func (v *TViewCore) setStateHelper(actual TView, flags StateFlags, enable bool) {
    // ... modify state ...
    DrawView(actual)  // CORRECT: actual is the real view
}
```

### Step 2: Force Implementation in Every Type

Each type that embeds TViewCore must implement the interface methods:

```go
// Boilerplate for simple types (TButton, TCheckBox, etc.)
func (b *TButton) Select(mode SelectMode)                     { b.selectBasic(mode) }
func (b *TButton) SetState(flags StateFlags, enable bool)     { b.setStateHelper(b, flags, enable) }
func (b *TButton) Focus() bool                                { return b.focusHelper(b) }
func (b *TButton) Locate(bounds TRect)                        { b.locateHelper(b, bounds) }
func (b *TButton) DragView(e *TEvent, mode byte, limits TRect, min, max TPoint) {
    b.dragViewHelper(b, e, mode, limits, min, max)
}

// For types needing hierarchy operations (TWindow, TDialog)
func (w *TWindow) Select(mode SelectMode) {
    w.selectWithHierarchy(w, mode)  // Uses MakeFirst for OfTopSelect
}
```

## Complete Method List

### Helper Methods to Create in TViewCore:

| Current Method | Helper Name | Parameters |
|----------------|-------------|------------|
| Select | selectBasic | (mode SelectMode) |
| Select | selectWithHierarchy | (actual TView, mode SelectMode) |
| SetState | setStateHelper | (actual TView, flags StateFlags, enable bool) |
| Focus | focusHelper | (actual TView) bool |
| Locate | locateHelper | (actual TView, bounds TRect) |
| DragView | dragViewHelper | (actual TView, event *TEvent, mode byte, limits TRect, min, max TPoint) |
| WriteChar | writeCharHelper | (actual TView, x, y int, ch rune, attr TColorAttr) |
| ReadScreenCell | readScreenCellHelper | (actual TView, x, y int) (rune, TColorAttr) |
| endDrag | endDragHelper | (actual TView, accept bool) |

## Implementation Status

### Phase 1: Select Method ✅ COMPLETED
1. ✅ Created selectBasic and selectWithHierarchy helpers
2. ✅ Removed Select from TViewCore/TGroupCore
3. ✅ Implemented Select for all types

### Phase 2: SetState Method 🚧 IN PROGRESS
1. ⚠️ Create setStateHelper
2. ⚠️ Remove SetState from TViewCore
3. ⚠️ Implement SetState for all types

### Phase 3: Focus Method ⏳ PENDING
1. Create focusHelper
2. Remove Focus from TViewCore
3. Implement Focus for all types

### Phase 4: Other Methods ⏳ PENDING
1. Convert Locate, DragView, WriteChar, ReadScreenCell, endDrag to helpers
2. Implement for all types

### Phase 5: Testing ⏳ PENDING
1. Test window numbering functionality
2. Test window switching functionality
3. Test focus management
4. Test drag operations

## Benefits

1. **Correctness** - Methods always work with the actual view, not embedded struct
2. **Compile-time Safety** - Missing implementations caught by compiler
3. **Consistency** - All types handle operations the same way
4. **Maintainability** - Clear pattern, easy to understand
5. **Go Idiomatic** - Embraces composition over inheritance

## Drawbacks

1. **Boilerplate** - Every type needs 5-8 method implementations
2. **Repetition** - Similar code in many places
3. **Maintenance** - Changes to signatures require updating all types

## Mitigation Strategies

1. **Code Generation** - Use `go generate` to create boilerplate
2. **Clear Documentation** - Document the pattern clearly
3. **Consistent Naming** - Helper methods follow predictable patterns
4. **Testing** - Comprehensive tests to catch missing overrides

## Notes

- This approach fully embraces Go's composition model
- The boilerplate is the price we pay for Go's simplicity
- Once implemented, the pattern is stable and maintainable
- Consider using code generation for the boilerplate implementations