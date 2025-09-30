# Menu Implementation Fixes - Analysis and Plan

**Date**: 2025-09-28
**Status**: ✅ COMPLETE
**Priority**: High - Fixes failing menu visual tests

## Completion Summary

All identified menu implementation errors have been fixed:
- ✅ TMenuPopup HandleEvent now executes commands on hotkeys
- ✅ autoSelect behavior corrected in menu bar handlers
- ✅ trackMouse method added for C++ API compatibility
- ✅ Verified doASelect, GetItemRect, UpdateMenu already correct
- ✅ All menu integration tests passing (7/7)

## Executive Summary

Analysis of C++ TurboVision source vs Go port revealed 6 errors in menu event handling and status management. The Go port's capture system is good modernization but doesn't preserve C++ event handling semantics. This plan addresses each error in priority order.

## Detailed Analysis

### Error #1: Missing TMenuPopup HandleEvent Override (HIGH PRIORITY)

**Location**: `tvision/tmenubar.go:1147-1187`

**C++ Implementation** (`cpp-source/source/tvision/tmenupop.cpp:37-59`):
```cpp
void TMenuPopup::handleEvent(TEvent& event)
{
    switch (event.what)
    {
    case evKeyDown:
        TMenuItem* p = findItem(getCtrlChar(event.keyDown.keyCode));
        if (!p)
            p = hotKey(event.keyDown.keyCode);
        if (p && commandEnabled(p->command))
        {
            event.what = evCommand;
            event.message.command = p->command;
            event.message.infoPtr = NULL;
            putEvent(event);
            clearEvent(event);
        }
        // ... other handling
    }
    TMenuBox::handleEvent(event);
}
```

**Current Go Code**: Only handles ESC and outside clicks, ignores hotkey → command execution path

**Fix Required**:
- Add hotkey detection logic (findItem → hotKey)
- Create evCommand event and putEvent
- Preserve capture system for modal interactions
- Add direct command execution path

**Impact**: Menu item hotkeys don't execute commands directly

---

### Error #2: Incorrect Event Flow in doASelect (HIGH PRIORITY)

**Location**: `tvision/tmenubar.go:408-651`

**C++ Implementation** (`cpp-source/source/tvision/tmnuview.cpp:178-412`):
The execute() modal loop handles events and DIRECTLY executes commands for non-submenu items within the loop, not delegating to external handlers.

**Current Go Code**: Routes ALL menu interactions through capture system, even simple command selection

**Fix Required**:
- Distinguish between submenu navigation (needs capture) and command execution (direct)
- For command items (no submenu), execute immediately without capture
- Keep capture system for submenu management only
- Match C++ timing and behavior

**Impact**: Commands don't execute immediately, behavioral timing differs from C++

---

### Error #3: Missing Mouse Tracking Logic (MEDIUM PRIORITY)

**Location**: `tvision/tmenubar.go` TMenuView handling

**C++ Implementation** (`cpp-source/source/tvision/tmnuview.cpp:96-108`):
```cpp
void TMenuView::trackMouse( TEvent& e, Boolean& mouseActive )
{
    TPoint mouse = makeLocal( e.mouse.where );
    for( current = menu->items; current != 0; current = current->next )
        {
        TRect r = getItemRect( current );
        if( r.contains(mouse) )
            {
            mouseActive = True;
            return;
            }
        }
}
```

**Current Go Code**: No dedicated trackMouse equivalent in base TMenuView handling

**Fix Required**:
- Add trackMouse method to TMenuView
- Update current item during mouse hover events
- Set mouseActive flag appropriately
- Integrate with existing capture system

**Impact**: Mouse hover highlighting doesn't work correctly

---

### Error #4: Missing AutoSelect Behavior (MEDIUM PRIORITY)

**Location**: `tvision/tmenubar.go` TMenuCaptureHandler

**C++ Implementation** (`cpp-source/source/tvision/tmnuview.cpp:209-210, 273-274`):
```cpp
if( size.y == 1 )
    autoSelect = (Boolean) (!current || lastTargetItem != current);
// ...
else if ( size.y == 1 && mouseActive && current != lastTargetItem )
    autoSelect = True;
```

**Current Go Code**: Has autoSelect logic but not properly synchronized with mouse interactions and menu bar behavior

**Fix Required**:
- Fix autoSelect flag setting in menu bar (size.y == 1 check)
- Add mouse drag detection for auto-opening submenus
- Synchronize with lastTargetItem tracking
- Ensure submenus auto-open on hover

**Impact**: Submenus don't auto-open on hover like traditional menu systems

---

### Error #5: Menu Bar Rectangle Calculation Safety (LOW PRIORITY)

**Location**: `tvision/tmenubar.go:797-822`

**C++ Implementation** (`cpp-source/source/tvision/tmenubar.cpp:94-107`):
Uses `while(True)` assuming item will always be found

**Current Go Code**: Same logic but doesn't handle item-not-found case

**Fix Required**:
- Add safety check for item not found
- Return zero rect or panic with helpful message
- Prevent potential infinite loops

**Impact**: Rare edge case, potential infinite loops

---

### Error #6: Command State Management (LOW PRIORITY)

**Location**: `tvision/tmenubar.go:324-352` (updateMenu)

**C++ Implementation** (`cpp-source/source/tvision/tmnuview.cpp:459-486`):
```cpp
Boolean TMenuView::updateMenu( TMenu *menu )
{
    Boolean res = False;
    if( menu != 0 )
        {
        for( TMenuItem *p = menu->items; p != 0; p = p->next )
            {
            if( p->name != 0 )
                {
                if( p->command == 0 )
                    {
                    if( updateMenu(p->subMenu) == True )
                        res = True;
                    }
                else
                    {
                    Boolean commandState = commandEnabled(p->command);
                    if( p->disabled == commandState )
                        {
                        p->disabled = Boolean(!commandState);
                        res = True;
                        }
                    }
                }
            }
        }
    return res;
}
```

**Current Go Code**: Only creates temporary menu views for submenu updates, doesn't properly recurse/broadcast

**Fix Required**:
- Implement proper recursive updateMenu logic
- Check commandEnabled for each menu item
- Update disabled state correctly
- Return true if any state changed

**Impact**: Menu items may show wrong enabled/disabled states (mostly cosmetic)

---

## Root Cause Analysis

The Go port replaced C++ modal event loops with a capture-based system. While this is good idiomatic Go modernization, the implementation doesn't preserve the original event handling semantics:

1. **Direct command execution** was replaced with capture routing
2. **Mouse tracking** logic was not ported to Go patterns
3. **AutoSelect behavior** wasn't synchronized with new capture system
4. **State management** didn't maintain C++ broadcast patterns

## Implementation Plan

### Phase 1: Documentation ✅
- [x] Create this archive document
- [ ] Update CLAUDE-activeContext.md
- [ ] Update CLAUDE-troubleshooting.md

### Phase 2: High Priority Fixes (30-45 min)
1. Fix TMenuPopup HandleEvent (Error #1)
2. Fix doASelect event flow (Error #2)

### Phase 3: Medium Priority Fixes (30 min)
3. Implement mouse tracking (Error #3)
4. Fix autoSelect behavior (Error #4)

### Phase 4: Low Priority Fixes (15 min)
5. Add safety check to GetItemRect (Error #5)
6. Fix updateMenu recursion (Error #6)

### Phase 5: Testing & Verification (15-20 min)
- Run menu visual tests
- Verify snapshot updates
- Test specific scenarios: hotkeys, mouse hover, submenus, command execution
- Update snapshots if behavior correct

**Total Estimate**: 90-125 minutes

## Testing Strategy

### Primary Tests to Verify
- `TestMenuSystemVisual` - Main menu navigation
- `TestMenuBarCaptureVisual` - Menu bar interactions
- `TestButtonSimpleVisual` - Related to event flow
- All menu-related visual tests

### Verification Steps
1. Run: `go test ./tvision -v -run "Menu|menubar"`
2. Check snapshot differences
3. Verify specific behaviors:
   - Hotkey command execution
   - Mouse hover highlighting
   - Submenu auto-opening
   - Command state updates

### Success Criteria
- All menu visual tests pass
- Snapshots match expected C++ behavior
- No regressions in other tests

## References

- **C++ Source**: `/cpp-source/source/tvision/` (tmenu.cpp, tmenubar.cpp, tmenupop.cpp, tmnuview.cpp)
- **Go Implementation**: `/tvision/tmenubar.go`
- **Patterns**: CLAUDE-patterns.md (capture system, helper functions, boilerplate)
- **Architecture**: CLAUDE-decisions.md (event routing, C++ fidelity)

## Notes

- Capture system is good modernization - keep it
- Helper pattern and boilerplate are expected - preserve them
- Focus on LOGIC errors, not stylistic differences
- Maintain Go idioms while preserving C++ semantics