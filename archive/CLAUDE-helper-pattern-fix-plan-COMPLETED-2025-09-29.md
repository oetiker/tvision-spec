# Helper Pattern Critical Fix Plan
**Date**: 2025-09-29
**Status**: PLANNED
**Priority**: CRITICAL - Architectural foundation issue

## Executive Summary

We have identified fundamental issues with the helper pattern implementation that violate the core design principles. The boilerplate generator is bypassing intermediate type overrides, and several types have incorrect method implementations. This plan details the fixes needed to restore proper helper pattern behavior.

## Core Issues Identified

### 1. Generator Bypasses Intermediate Overrides (CRITICAL)

**Problem**: The generator creates explicit navigation paths that bypass intermediate type customizations.

**Example**:
```go
// Current (WRONG) - in tdialog_gen.go
func (d *TDialog) Draw() {
    d.TWindow.TGroupCore.drawHelper(d)  // Bypasses TWindow.drawGroupHelper!
}

// Should be:
func (d *TDialog) Draw() {
    d.drawHelper(d)  // Let Go find the right helper
}
```

**Impact**: TWindow's helper overrides (drawGroupHelper, locateViewHelper, etc.) are never called for TDialog and other types that embed TWindow.

### 2. TGroupCore Violates Template Method Pattern

**Problem**: TGroupCore overrides drawViewHelper when it shouldn't (C++ TGroup doesn't override drawView).

**Current**:
- TGroupCore.drawViewHelper checks SfVisible and lockFlag
- Takes TGroup parameter instead of TView
- Calls drawHelper instead of actual.Draw()

**Should be**:
- TGroupCore should NOT have drawViewHelper
- Should inherit TViewCore.drawViewHelper
- lockFlag check belongs in drawHelper

### 3. Method Naming Inconsistencies

**Problem**: Some types use wrong helper names.

**Examples**:
- TInputLine has `drawViewHelper` instead of `drawHelper`
- This causes the drawing code to never be called

### 4. Missing Default Implementations

**Problem**: TViewCore.drawHelper is empty.

**C++ Behavior**: TView::draw() fills the view with spaces using default color.

**Impact**: Views without custom Draw() appear blank instead of having default background.

## The Helper Pattern Principle

### Correct Understanding

The helper pattern exists to solve Go's embedding limitation where methods receive the embedded type as receiver, not the containing type.

**Key Principles**:
1. **Public methods are always generated** - Never manually override DrawView(), Draw(), etc.
2. **Helpers are what types override** - drawHelper, drawViewHelper, etc.
3. **Go's method resolution finds the right helper** - Through embedding chain
4. **Explicit parent calls when needed** - `w.TGroupCore.drawHelper(actual)`

### Architectural Intent

```go
// Template Method (public, never override)
DrawView() → checks exposure → calls Draw()

// Hook Method (interface requirement, generated)
Draw() → calls drawHelper(actual)

// Helper Method (what types actually override)
drawHelper(actual TView) → custom implementation
```

## Detailed Fix Plan

### Phase 1: Fix the Generator (CRITICAL)

**File**: `gen_boilerplate_auto.go`

**Changes Required**:

1. **Simplify processTemplateForType function**:
   - Remove `findHelperPath()` calls
   - Remove `buildNavigationPath()` logic
   - Generate simple: `receiver.helperName(receiver)`

2. **Delete unnecessary functions**:
   - Remove `findHelperPath()` (lines 687-701)
   - Remove `buildNavigationPath()` (lines 703-715)
   - Remove complex inheritance chain navigation

3. **Update template processing**:
```go
// Old (complex navigation)
helperCall := buildNavigationPath(...) + "." + helperName + "(" + receiver + ")"

// New (simple, correct)
helperCall := receiver + "." + helperName + "(" + receiver + ")"
```

**Rationale**: Go's method resolution will automatically find the most specific helper through the embedding chain.

### Phase 2: Fix TGroupCore

**File**: `tgroup_core.go`

**Changes Required**:

1. **Delete drawViewHelper method** (lines 768-775):
   - This method shouldn't exist
   - Groups should inherit TViewCore.drawViewHelper

2. **Move lockFlag check to drawHelper**:
```go
func (g *TGroupCore) drawHelper(actual TGroup) {
    // Add at beginning
    if g.lockFlag != 0 {
        return
    }

    // Existing drawing logic...
    g.forEachChild(func(child TView) {
        // ...
    })
}
```

3. **Remove DrawView boilerplate template** (if present):
   - Groups should not define DrawView template
   - They inherit it from TViewCore

### Phase 3: Fix Method Names

**File**: `tinputline.go`

**Changes Required**:

1. **Rename drawViewHelper to drawHelper** (line 87):
   - The method contains drawing logic, not view management
   - Must be named drawHelper to match boilerplate calls

**File**: `tstatictext.go`

**Changes Required**:

1. **Verify drawHelper exists and is named correctly**
   - Should be drawHelper, not drawViewHelper

### Phase 4: Implement Defaults

**File**: `tview_core.go`

**Changes Required**:

1. **Implement drawHelper with default behavior** (line 139):
```go
func (v *TViewCore) drawHelper(actual TView) {
    // Match C++ TView::draw() default behavior
    b := make([]Cell, actual.GetSize().X)
    color := actual.GetColor(1) // Default color
    for i := range b {
        b[i] = Cell{
            Ch:    ' ',
            Style: color,
        }
    }
    // Fill entire view with spaces
    for y := 0; y < actual.GetSize().Y; y++ {
        actual.WriteBuf(0, y, actual.GetSize().X, 1, b)
    }
}
```

### Phase 5: Regenerate All Boilerplate

**Command**: `cd tvision && go generate`

**Expected Changes**:
- All generated files will use `receiver.helperName(receiver)`
- No more explicit navigation paths
- Go's method resolution will handle inheritance

**Files Affected**: All `*_gen.go` files

### Phase 6: Update Documentation

**File**: `CLAUDE-patterns.md`

**Updates Required**:

1. **Clarify helper pattern principles**:
   - Boilerplate methods are never manually overridden
   - Helpers are the customization points
   - Go's embedding provides automatic inheritance

2. **Document the fix**:
   - Why explicit paths were wrong
   - How Go's method resolution works
   - The importance of intermediate overrides

3. **Add examples of correct patterns**:
   - How to override helpers
   - How to call parent helpers
   - What not to do

### Phase 7: Validate

**Tests to Run**:
```bash
# Run all visual tests
go test ./tvision -v -run Visual

# Specific focus areas
go test ./tvision -v -run TestWindowDrawing
go test ./tvision -v -run TestDialogDrawing
go test ./tvision -v -run TestInputLine
```

**Validation Criteria**:
1. TWindow's helper overrides are called for TDialog
2. TInputLine displays correctly
3. TStaticText displays correctly
4. No visual regressions
5. lockFlag behavior preserved

## Expected Outcomes

### Correct Call Chains

**DrawView Flow**:
```
TDialog.DrawView() [generated]
  → d.drawViewHelper(d) [Go finds TViewCore.drawViewHelper]
    → checks SfExposed
    → calls d.Draw()
      → TDialog.Draw() [generated]
        → d.drawHelper(d) [Go finds most specific helper]
```

**Helper Resolution**:
- If TDialog has drawHelper → use it
- Else if TWindow has drawHelper → use it
- Else if TGroupCore has drawHelper → use it
- Else use TViewCore.drawHelper

### Benefits

1. **Correct Inheritance**: Intermediate type overrides are respected
2. **Simpler Code**: Generator is much simpler
3. **Go Idiomatic**: Uses Go's natural method resolution
4. **C++ Fidelity**: Matches original architecture
5. **Maintainable**: Clear, understandable pattern

## Risk Assessment

**Low Risk**: These changes restore the intended architecture and fix clear bugs.

**Potential Issues**:
- Some types may depend on the broken behavior
- Visual tests may need updating if they expect wrong output

**Mitigation**: Run comprehensive tests after each phase.

## Implementation Order

1. Write this plan to memory bank ✓
2. Fix generator first (enables all other fixes)
3. Fix TGroupCore (removes incorrect override)
4. Fix method names (enables drawing)
5. Add defaults (provides fallback behavior)
6. Regenerate (applies all fixes)
7. Test thoroughly
8. Update documentation

## Success Criteria

- [ ] Generator produces `receiver.helperName(receiver)` calls
- [ ] TGroupCore has no drawViewHelper
- [ ] TInputLine draws correctly
- [ ] TDialog uses TWindow's helpers
- [ ] All visual tests pass
- [ ] Documentation updated

## Notes

This fix is critical because it affects the fundamental architecture of the entire view system. The helper pattern is the foundation for polymorphism in the Go port, and these bugs have been preventing proper method dispatch throughout the codebase.

The current implementation has been working "by accident" in many cases, but the architectural violations make the code fragile and prevent proper customization at intermediate inheritance levels.