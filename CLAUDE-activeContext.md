# Active Context - TVision Go Port

## Current State (2025-09-30)

**Status**: TFileDialog C++ port implementation in progress

### Current Work: TFileDialog C++ Port (2025-09-30)
- 🔄 Comprehensive analysis completed - found 12 critical gaps vs C++ original
- 🔄 Implementation plan created with 37 steps across 8 phases
- **Key Issues**: Wrong constants, missing TFileInfoPane, missing broadcast events, incomplete Valid() logic
- **Estimated Effort**: 2-3 days of focused development
- **Reference**: archive/tfiledialog-implementation-plan.md for full analysis and plan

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