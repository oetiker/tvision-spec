# Active Context - TVision Go Port

## Current State (2025-10-02)

**Status**: Circular list corruption bug fixed - window zoom/restore works correctly

### Recently Completed: Circular List Corruption Fix (2025-10-02)
- ✅ Fixed dual pointer synchronization bug (removed `first` field, made `First()` calculated from `last->next`)
- ✅ Fixed NextView() vs GetNext() confusion in remove logic (use GetNext() for raw circular pointer)
- ✅ Matched C++ TGroup implementation exactly (only store `last`, calculate `first()`)
- ✅ Window zoom/restore now works correctly (no more double-window redraw artifacts)
- ✅ All TestWindowZoomVisual tests passing
- **Root Causes**:
  1. Go had both `first` and `last` stored pointers, C++ only has `last`
  2. Remove logic used `NextView()` (nil for last) instead of `GetNext()` (raw circular pointer)
- **Reference**: CLAUDE-patterns.md for circular list implementation details

### Recently Completed: CalcBounds Size Limits Fix (2025-10-01)
- ✅ Fixed panic "makeslice: len out of range" in NewTDrawBuffer during resize
- ✅ Added missing size limits enforcement to TViewCore.CalcBounds (matches C++ TView::calcBounds)
- ✅ Converted CalcBounds to boilerplate pattern with helper for polymorphic SizeLimits() calls
- ✅ Updated TWindow.calcBoundsHelper to use polymorphic dispatch
- ✅ Removed standalone CalcBounds function (now uses interface method)
- ✅ Updated all mock types (MockView, MockGroup, MockCaptureView, MockCoreView)
- **Result**: Child views now properly enforce size limits during parent resize, preventing negative dimensions
- **Note**: ChangeBounds doesn't enforce limits (matches C++ behavior) - limits only in CalcBounds and dragView

### Recently Completed: TFileDialog C++ Port (2025-09-30)
- ✅ Fixed file dialog constants (FdReplaceButton, FdClearButton, FdHelpButton, FdNoLoadDir)
- ✅ Implemented TSearchRec struct with file attributes, size, and timestamps
- ✅ Created file utility functions (isWild, validFileName, pathValid, fexpand, fnsplit, fnmerge)
- ✅ Fixed TFileList with two-pass directory reading and broadcast events
- ✅ Fixed TFileInputLine to respond to cmFileFocused broadcasts
- ✅ Implemented TFileInfoPane control showing file details
- ✅ Fixed TFileDialog constructor layout (proper button positioning, TFileInfoPane)
- ✅ Implemented complete GetFileName() with path expansion
- ✅ Implemented complete Valid() with wildcard/directory handling
- ✅ Fixed HandleEvent() to convert cmFileDoubleClicked to cmOK
- ✅ All visual tests passing
- **Reference**: archive/tfiledialog-implementation-plan.md for full implementation details

### Recently Completed: Menu System Corrections (2025-09-28)
- ✅ Fixed TMenuPopup HandleEvent hotkey execution (added GetCtrlChar, proper command execution)
- ✅ Fixed autoSelect behavior in menu bar (mouseDown and mouseMove logic)
- ✅ Added trackMouse method to TMenuView for C++ API compatibility
- ✅ Verified other systems (doASelect, GetItemRect, UpdateMenu) already correct
- ✅ Rewrote menu_capture_integration_test.go with proper unit tests (all passing)
- **Reference**: archive/menu-implementation-fixes.md for full analysis

## Recent Completions

### Helper Pattern Enforcement (✅ COMPLETE - 2025-09-26)
- Added validation to boilerplate generator for helper pattern violations
- Fixed 6/12 non-leaf types (TCluster, TDialog, TInputLine, TListBox, TListViewer, TMenuView)
- Remaining types deferred for menu system fix
- **Reference**: Helper pattern validation in gen_boilerplate_auto.go

### Multi-Level Boilerplate System (✅ COMPLETE - 2025-09-26)
- Extended boilerplate generation to handle deep inheritance chains (3+ levels)
- Pattern-based template detection (zero hardcoded type names)
- Fixed TFileDialog hangs and type preservation issues
- **Reference**: See archive/CLAUDE-multi-level-boilerplate.md for full implementation plan

### Visual Testing Synchronization (✅ COMPLETE - 2025-09-25)
- Implemented pending visual update registry
- Replaced arbitrary sleeps with deterministic waiting
- Button animation conversion from blocking to non-blocking
- Event queue enhancement with diagnostics API
- **Reference**: CLAUDE-visual-testing-sync.md for architecture

### Event Routing Fix (✅ COMPLETE - 2025-09-26)
- Fixed TProgramCore keyboard event routing to desktop
- Removed duplicate handleEventHelper call in TWindow
- Buttons now receive Enter key events correctly
- **Reference**: CLAUDE-troubleshooting.md "Button Not Receiving Enter Key Events"

## Test Status

**Passing**: 29+ tests ✅
**Known Failures**: ~10 tests (ESC propagation, clipping, some rendering)

## Quick Reference

### Generate Boilerplate
```bash
cd tvision && go generate
```

### Debug Tests
```bash
env TVISION_DEBUG=1 go test ./tvision -v -run TestName -timeout 10s
```

### Update Snapshots
```bash
go test ./tvision -run TestName -update-snapshots
```

## Architecture Quick Facts

- **Pattern**: Helper methods with `actual` parameter for polymorphism
- **Lists**: Circular singly-linked (only `next` pointers)
- **Events**: TApplication → TProgramCore → TDeskTop → TWindow → TGroupCore → focused control
- **Testing**: Snapshot-based visual regression with synchronization
- **Boilerplate**: Generated via `go generate`, template-defining types auto-detected

## Memory Bank Files

- **CLAUDE-patterns.md** - Code patterns and conventions
- **CLAUDE-decisions.md** - Architecture decisions and rationale
- **CLAUDE-troubleshooting.md** - Common issues and solutions
- **CLAUDE-visual-testing-sync.md** - Visual testing synchronization architecture
- **archive/** - Completed implementation plans and historical docs