# TVision Go Port - Troubleshooting Guide

## Known Issues (Current)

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

**Circular List Termination**:
- Always include termination condition in loops
- Check `actual == start` to avoid infinite loops
- PrevView() requires O(n) traversal

**Helper Method Override**:
- Types embedding views must override NextView/PrevView
- Pass correct receiver: `m.TMenuView.nextViewHelper(m)`
- Prevents infinite loops in circular list iteration