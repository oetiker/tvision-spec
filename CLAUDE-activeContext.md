# Active Context - TVision Go Port

## Current State (2025-10-07)

**Status**: ✅ Shadow system fully fixed! All shadow tests passing! Bottom-right corner now correct!

### Recently Fixed: Shadow Bottom-Right Corner (2025-10-07)

**Problem**: Bottom shadow was missing the bottom-right corner (2x1 area where right shadow meets bottom shadow)

**Root Cause**:
- Bottom shadow calculation in tvwrite.go was wrong
- Was ending at `origin.x + size.x` instead of `origin.x + size.x + shadowSize.x`
- This excluded the bottom-right corner from being shadowed

**Fix Applied**:
- tvwrite.go:300: Changed `tw.esi = bounds.B.X` to `tw.esi = bounds.B.X + ShadowSize.X`
- Bottom shadow now spans `[origin.x + shadowSize.x, origin.x + size.x + shadowSize.x)`
- This includes the bottom-right corner!

**Additional Cleanup**:
- Removed unused `DrawShadow()` methods from TWindow and TMenuBox
- Shadows are handled entirely by tvwrite.go (matching C++ architecture)
- C++ TWindow has no drawShadow method - all shadow rendering is in tvwrite.cpp

**Results**:
- ✅ Bottom-right corner now has shadow
- ✅ All 7 shadow visual tests passing
- ✅ Code matches C++ architecture (no DrawShadow in TWindow)

### Previously Fixed: Window Exposure Bug (2025-10-07)

**Problem**: Windows inserted into exposed parent weren't getting SfExposed flag, causing them to be skipped during rendering

**Root Cause**:
- Missing SfExposed propagation in SetState(SfVisible) handler
- C++ tview.cpp:789-790 propagates SfExposed when SfVisible is set and owner is exposed
- Our implementation was calling drawShow() but not propagating exposure first

**Fix Applied** (exact C++ match):
- Added SfExposed propagation in tview_core.go:328-331 in setStateViewHelper
- When SetState(SfVisible) is called and owner is exposed, propagate SfExposed to child
- Exact match to C++ tview.cpp:789-790

**How it works**:
1. `insertBeforeHelper` calls `hide()` (clears SfVisible)
2. Does the linking and sets owner
3. Calls `show()` which calls `SetState(SfVisible, true)`
4. SetState handler checks if owner is exposed and sets SfExposed accordingly
5. Then calls drawShow() to render

This matches C++ TGroup::insertBefore flow exactly.

**Results**:
- ✅ Windows now appear and render correctly!
- ✅ Shadow system working perfectly!
- ✅ Circular list structure is correct
- ✅ MoveTo() works correctly
- ✅ All 7 shadow visual tests passing!

**Files Modified**:
- tview_core.go:328-331: Added SfExposed propagation in SetState(SfVisible) handler (exact C++ match)
- Removed incorrect double exposure checks from tgroup_core.go (stayed with C++ approach)

**Status Summary**:
The window exposure bug is **COMPLETELY FIXED**!
- Windows render correctly when inserted
- Shadow system works perfectly
- All shadow visual tests passing
- Implementation matches C++ exactly (SfExposed propagates via SetState(SfVisible))

**Test Results**:
- ✅ TestShadowBasic (3 steps)
- ✅ TestShadowOverlapping (3 steps)
- ✅ TestShadowZOrder (3 steps)
- ✅ TestShadowSizeVariations (4 steps)
- ✅ TestShadowWithoutFlag (1 step)
- ✅ TestShadowDesktopPattern (1 step)
- ✅ TestShadowOnTextContent (3 steps)

### Previously Completed: Shadow System Implementation (2025-10-03)
- ✅ Implemented TVWrite system (L0-L50 chain from C++ tvwrite.cpp)
- ✅ Added shadow detection and occlusion checking in L20
- ✅ Implemented shadow attribute application in L50
- ✅ Fixed critical z-order traversal bug: L10 must call L20(group.Last()) not L20(group.First())
  - Matches C++ tvwrite.cpp line 133: `L20(owner->last)`
  - L20 then gets `next = last->next` which wraps to first in circular list
  - This ensures proper z-order traversal for shadow detection
- ✅ Fixed critical coordinate/buffer offset bug in L30
  - Problem: After writing partial buffer (occlusion), WOffset was restored instead of advanced
  - Result: Same buffer cells written twice at different X positions (duplicate text)
  - Fix: Calculate `cellsWritten = esi - savedX`, then advance both X and WOffset by that amount
  - This matches C++ behavior where X advances but buffer reading position must also advance
- ✅ All shadow visual tests passing including TestShadowOnTextContent (shadows on text labels)
- **Root Causes**:
  1. Incorrect z-order traversal start point prevented shadow detection
  2. WOffset not advancing after partial writes caused text corruption with overlapping views
- **Reference**: See implementation in tvwrite.go, L10 line 141 and L30 lines 293-322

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