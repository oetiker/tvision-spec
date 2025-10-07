# TVision Go Port - Troubleshooting Guide

## Known Issues (Current)

### Window Exposure and Shadow Rendering (FIXED - 2025-10-07)
**Status**: ✅ RESOLVED - All shadow tests passing

**Issue 1: Windows Not Rendering After Insertion**
- **Problem**: Windows inserted but skipped during draw (SfExposed flag not set)
- **Root Cause**: Missing SfExposed propagation in SetState(SfVisible) handler
- **Fix**: Added propagation in tview_core.go:328-331 (exact match to C++ tview.cpp:789-790)
- **Result**: Windows now render correctly when shown

**Issue 2: Shadow Bottom-Right Corner Missing**
- **Problem**: Bottom shadow ended 2 characters short, missing bottom-right corner
- **Root Cause**: Bottom shadow calculation ended at `origin.x + size.x` instead of `origin.x + size.x + shadowSize.x`
- **Fix**: Changed tvwrite.go:300 to extend shadow to include corner
- **Result**: Shadow geometry now matches C++ exactly

**Issue 3: Architectural Error - DrawShadow() Methods**
- **Problem**: TWindow and TMenuBox had DrawShadow() methods (not in C++)
- **Root Cause**: Misunderstanding of shadow architecture - shadows rendered by tvwrite, not views
- **Fix**: Removed DrawShadow() from TWindow (lines 496-534) and TMenuBox (lines 1060-1098)
- **Result**: Code matches C++ architecture (shadows via tvwrite only)

**Test Results**: All 7 shadow visual tests passing (18 total test steps)

### Shadow System Buffer Flush (RESOLVED - 2025-10-03)
**Status**: Implementation nearly complete, fixing final routing issue
**Issue**: Buffered groups (TDeskTop, TWindow) draw children to buffer but flush doesn't reach screen
**Root Cause**: Using `writeCharDirect()` to flush buffers bypasses proper write path and virtual dispatch
**Solution**:
- Remove `writeCharDirect()` helper (wrong approach)
- In `TGroupCore.drawHelper`, convert `screenBuffer` to `TDrawBuffer` and call `actual.(TView).WriteBuf()`
- This matches C++ pattern where `TGroup::draw()` calls `this->writeBuf(buffer)` for virtual dispatch
- WriteBuf → writeBufHelper → writeView → TVWrite system (proper shadow/occlusion handling)
**Files**: tvision/tgroup_core.go:747-763, tvision/tvwrite.go
**Next Steps**: Convert buffer to TDrawBuffer, call actual.WriteBuf() instead of writeCharDirect()

### ESC Key Event Chain
**Failing Tests**: TestESCPropagationVisual, TestESCInNestedDialogsVisual, TestESCBlockedByModalVisual, TestESCDuringDragVisual
**Symptoms**: ESC not closing dialogs/menus in correct order, modal blocking not working
**Likely Cause**: ESC event propagation chain not implemented correctly

### Clipping Problems
**Failing Test**: TestClippingVisual
**Symptoms**: Views overflow parent boundaries, text/controls visible outside window frames
**Likely Cause**: Drawing routines not respecting parent clip bounds

### Dialog Rendering
**Failing Test**: TestSimpleDialogVisual
**Symptoms**: Dialogs showing parent menu bars, focus states not visible
**Likely Cause**: Dialog isolation not working, may need to hide parent chrome

### Other Test Failures
- TestWindowFrameVisual - Active/inactive frame states
- TestDemoWindowVisual - Likely just needs snapshot update
- TestTButtonVisual - Button rendering issues

## Recently Resolved (Reference Only)

### Circular List Corruption (FIXED - 2025-10-02)
**Issue**: Window zoom/restore showed double windows, desktop reported 0 children with non-nil last pointer
**Root Causes**:
1. **Dual pointer synchronization**: Go had both `first` and `last` stored pointers, C++ only has `last` and calculates `first()` as `last->next`
2. **NextView() vs GetNext() confusion**: Remove logic used `NextView()` which returns `nil` for last view instead of `GetNext()` which returns raw circular pointer
**Solution**:
- Removed `first` field from TGroupCore, made `First()` a calculated method: `return g.last.GetNext()`
- Changed remove logic to use `GetNext()` instead of `NextView()` to get raw circular pointer
- Matches C++ TGroup::removeView exactly (uses `p->next` not `nextView()` method)
**Files**: tvision/tgroup_core.go, tvision/tgroup_core_test.go
**Reference**: CLAUDE-patterns.md "Circular Linked List Management" section

### CalcBounds Size Limits Panic (FIXED - 2025-10-01)
**Issue**: Panic "makeslice: len out of range" in NewTDrawBuffer during resize operations
**Root Cause**: TViewCore.CalcBounds missing size limits enforcement, causing child views to get negative dimensions during parent resize
**Solution**:
- Converted CalcBounds to boilerplate pattern with helper `calcBoundsHelper(actual TView, bounds *TRect, delta TPoint)`
- Added size limits enforcement matching C++ TView::calcBounds (tview.cpp:145-148):
  ```go
  minSize, maxSize := actual.SizeLimits()
  v.fitToLimits(&newBounds.A.X, &newBounds.B.X, minSize.X, maxSize.X, &v.resizeBalance.X)
  v.fitToLimits(&newBounds.A.Y, &newBounds.B.Y, minSize.Y, maxSize.Y, &v.resizeBalance.Y)
  ```
- Updated TWindow.calcBoundsHelper to use polymorphic SizeLimits() call
- Removed standalone CalcBounds function (now uses interface method)
- Updated all mock types to implement CalcBounds
**Result**: Child views now properly enforce size limits during resize, preventing negative dimensions
**Files**: tvision/tview_core.go, tvision/twindow.go, tvision/tgroup_core.go, test files
**Reference**: C++ tview.cpp lines 129-148 (TView::calcBounds)

### TFileDialog C++ Port (COMPLETED - 2025-09-30)
**Issue**: TFileDialog implementation had 12 critical gaps vs C++ original
**Solution**:
- Fixed file dialog constants (FdReplaceButton=0x0004, FdClearButton=0x0008, FdHelpButton=0x0010, FdNoLoadDir=0x0100)
- Implemented TSearchRec struct with file attributes, size, and timestamps
- Created file utility functions (isWild, validFileName, pathValid, fexpand, fnsplit, fnmerge)
- Fixed TFileList with two-pass directory reading and broadcast events (cmFileFocused, cmFileDoubleClicked)
- Fixed TFileInputLine to respond to cmFileFocused broadcasts
- Implemented TFileInfoPane control showing file details
- Fixed TFileDialog constructor layout (proper button positioning, TFileInfoPane on bottom)
- Implemented complete GetFileName() with path expansion
- Implemented complete Valid() with wildcard/directory handling
- Fixed HandleEvent() to convert cmFileDoubleClicked to cmOK
- Fixed incorrect boilerplate annotations on helper methods (removed from TFileInputLine, TFileList, TFileInfoPane)
**Files**: tvision/tfiledialog.go, tvision/tfilelist.go, tvision/tfileinputline.go, tvision/tfileinfopane.go, tvision/file_utils.go, tvision/constants.go
**Reference**: archive/tfiledialog-implementation-plan.md

### Menu System Event Handling (FIXED - 2025-09-28)
**Issue**: Menu hotkeys didn't execute commands, autoSelect behavior broken, mouse events not reaching menubar after ESC
**Solution**:
- Added GetCtrlChar() function to tmenubar.go:930-938
- Fixed TMenuPopup.HandleEvent to execute commands on hotkey (tmenubar.go:1160-1206)
- Fixed autoSelect setting in handleMouseDown and handleMouseMove (tmenubar.go:1476-1481, 1510-1514)
- Added trackMouse method for C++ API compatibility (tmenubar.go:261-278)
- Added mouse event routing in TProgramCore.handleEventHelper (tprogram_core.go:1083-1102)
- Simplified doASelect to directly push submenu handlers (removed unnecessary "menubar handler" concept)
**Root Cause**:
1. C++ TProgram delegates to TGroup::handleEvent for positional events, Go was missing this delegation
2. C++ doesn't have separate "menubar activated" state - it immediately opens dropdown modally
**Files**: tvision/tmenubar.go, tvision/tprogram_core.go, tvision/menu_capture_integration_test.go
**Reference**: archive/menu-implementation-fixes.md

### Infinite Loop in Window Tests (FIXED - 2025-09-26)
**Issue**: Types embedding view types inherited methods with wrong receiver
**Solution**: Override NextView/PrevView in embedding types (TMenuBar, TBaseDialog)
**Reference**: archive/CLAUDE-multi-level-boilerplate.md for full details

### Button Not Receiving Enter Key Events (FIXED - 2025-09-26)
**Issue**: TProgramCore wasn't routing EvKeyDown to desktop
**Solution**: Added keyboard event routing in tprogram_core.go:1071-1080
**Files**: tprogram_core.go, twindow.go (removed duplicate call)

## Common Pitfalls and Solutions

### View State Flag Propagation
**Problem**: Views not rendering after insertion even though inserted correctly
**Diagnosis**: Check if view has SfExposed flag set
```go
t.Logf("View exposed=%v, visible=%v", view.GetState(SfExposed), view.GetState(SfVisible))
```
**Solution**: Ensure SetState(SfVisible) propagates SfExposed from parent (see tview_core.go:328-331)

### Shadow Architecture Error
**Problem**: Shadows not rendering or rendering incorrectly
**Wrong Approach**: Adding DrawShadow() methods to view types
**Correct Approach**: Shadows rendered automatically by TVWrite system during write operations
- Views just need SfShadow flag set
- Shadow geometry calculated in tvwrite.go L20
- No explicit shadow drawing in view classes

### Shadow Geometry
**Key Points**:
- Right shadow: Skips top-right corner, extends down full height
- Bottom shadow: Skips bottom-left corner, **INCLUDES bottom-right corner**
- Bottom shadow must extend to `origin.x + size.x + shadowSize.x`
- Common bug: Ending at `origin.x + size.x` (missing 2 chars on right)

## Common Solutions

### Update Test Snapshots
```bash
go test ./tvision -run TestName -update-snapshots
```

### Debug with Timeout
```bash
timeout 2 env TVISION_DEBUG=1 go test -run TestName -v 2>&1 | tail -50
```

### Check All Visual Tests
```bash
go test ./tvision -v -run ".*Visual" 2>&1 | grep -E "^--- (PASS|FAIL):"
```

### Regenerate Boilerplate
```bash
cd tvision && go generate
```

## Important Patterns to Remember

**Boilerplate Annotations**:
- `// boilerplate:MethodName` goes ONLY on public methods in base types
- NEVER annotate helper methods (drawHelper, handleEventHelper, etc.)
- Derived types override helpers WITHOUT annotations
- Incorrect annotations prevent proper method generation

**Circular List Termination**:
- Always include termination condition in loops
- Check `actual == start` to avoid infinite loops
- PrevView() requires O(n) traversal

**Helper Method Override**:
- Types embedding views must override NextView/PrevView
- Pass correct receiver: `m.TMenuView.nextViewHelper(m)`
- Prevents infinite loops in circular list iteration

**Broadcast Events**:
- Set `eventMask |= EvBroadcast` to listen for broadcasts
- Send broadcasts with Message(owner, EvBroadcast, command, data)
- Use for component communication (e.g., file list → input line, info pane)