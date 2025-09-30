# C++ TurboVision Menu Switching Analysis

## Executive Summary

This document analyzes how C++ TurboVision handles menu switching (horizontal navigation between menubar items) and identifies what needs to be fixed in the Go port.

**Key Finding:** The C++ implementation uses a **clever return/re-execute pattern** where pressing Left/Right arrow in a dropdown causes it to **return from `execute()`**, then **puts the event back** so the parent menubar can process it. The Go port attempts this but has implementation gaps.

---

## 1. Core C++ Menu Switching Mechanism

### 1.1 The Return Pattern (Lines 287-293 in tmnuview.cpp)

```cpp
case  kbLeft:
case  kbRight:
    if( size.y == 1 )
        trackKey(Boolean(e.keyDown.keyCode == kbRight));
    else if( parentMenu != 0 )
        action = doReturn;  // ← KEY: Causes execute() to exit
    break;
```

**What happens:**
1. When Left/Right arrow pressed in a dropdown (`size.y != 1`), set `action = doReturn`
2. This causes the `while( action != doReturn )` loop (line 400) to exit
3. Before returning, the event is **put back** (lines 402-404):

```cpp
if( e.what != evNothing &&
    (parentMenu != 0 || e.what == evCommand))
        putEvent(e);  // ← Event goes back to event queue
```

4. The parent menubar's `execute()` continues its event loop
5. Menubar's `trackKey()` handles the Left/Right to move to next/prev item
6. Menubar then opens the next dropdown automatically

---

## 2. Detailed Breakdown by Scenario

### 2.1 Right Arrow in Dropdown Menu

**C++ Flow (tmnuview.cpp:287-293):**

```
1. Dropdown menu is executing (in execute() loop)
2. User presses Right arrow
3. Check: size.y == 1? NO (it's a dropdown, height > 1)
4. Check: parentMenu != 0? YES
5. Set: action = doReturn
6. Loop exits at line 400: while( action != doReturn )
7. Line 403: putEvent(e) - puts EvKeyDown/KbRight back
8. Line 411: return result (which is 0)
9. Parent menubar's execute() receives the KbRight event
10. Menubar's trackKey(true) moves to next item
11. Menubar loop continues, sees current changed
12. Menubar opens submenu for new current item
```

**Key Code References:**

- **Lines 287-293**: Detection of Left/Right in dropdown
- **Lines 402-404**: Putting event back for parent
- **Lines 128-144**: `trackKey()` - navigates through menu items
- **Lines 367-389**: Opening submenu logic (execView call)

---

### 2.2 Left Arrow in Dropdown Menu

**Same mechanism as Right arrow**, but trackKey(false) moves backward:

```cpp
void TMenuView::trackKey( Boolean findNext )
{
    // ...
    do  {
        if( findNext )
            nextItem();
        else
            prevItem();  // ← Called for Left arrow
        } while( current->name == 0 );
}
```

---

### 2.3 Alt+Key Shortcuts (Lines 313-339)

**C++ Logic:**

```cpp
default:  // Any other key
    target = this;
    ch = getAltChar(e.keyDown.keyCode);  // Extract Alt+letter
    if( ch == 0 )
        ch = e.keyDown.charScan.charCode;
    else
        target = topMenu();  // ← Alt key targets top menubar

    p = target->findItem(ch);  // Find item by hotkey

    if( p == 0 ) {
        // Not found locally, check for global hotkey
        p = topMenu()->hotKey(e.keyDown);
        if( p != 0 && commandEnabled(p->command) ) {
            result = p->command;
            action = doReturn;
        }
    }
    else if( target == this ) {
        // Found in current menu
        if( size.y == 1 )
            autoSelect = True;  // Menubar auto-opens
        action = doSelect;
        current = p;
    }
    else if( parentMenu != target ||
             parentMenu->current != p )
            action = doReturn;  // ← Close and switch menus
```

**Key Insight:** When Alt+letter pressed:
1. Get topMenu() (the menubar)
2. Find item in topMenu by letter
3. If found and it's different from current parent item → `action = doReturn`
4. Event gets put back, menubar processes it
5. Menubar sees Alt+letter, finds its item, opens corresponding submenu

---

### 2.4 Mouse Hover Auto-Switching (Lines 263-275)

**C++ Logic:**

```cpp
case  evMouseMove:
    if( e.mouse.buttons != 0 ) {
        trackMouse(e, mouseActive);
        if( !(mouseInView(e.mouse.where) || mouseInOwner(e)) &&
            mouseInMenus(e) )
            action = doReturn;  // ← Mouse over different menu

        // Auto-switch on menubar after first click
        else if ( size.y == 1 && mouseActive && current != lastTargetItem )
            autoSelect = True;
    }
    break;
```

**`mouseInMenus()` function (lines 159-166):**

```cpp
Boolean TMenuView::mouseInMenus( TEvent& e )
{
    TMenuView *p =  parentMenu;
    while( p != 0 && !p->mouseInView(e.mouse.where) )
        p = p->parentMenu;

    return Boolean( p != 0 );
}
```

**Flow:**
1. Mouse moves while button held
2. Check if mouse is over a different menu in the hierarchy
3. If yes → `action = doReturn` (closes current dropdown)
4. Event propagates, parent menu sees mouse and responds
5. For menubar: `autoSelect = True` enables immediate submenu opening

---

## 3. Critical State Variables

### 3.1 autoSelect (Line 180, 210, 274, 285, 305, 333, 345, 367)

```cpp
Boolean autoSelect = False;  // Initialized at start of execute()
```

**Purpose:** Controls whether submenus open immediately without requiring Enter/Click

**Set to True when:**
- Down arrow pressed in menubar (line 285)
- Enter pressed in menubar (line 305)
- Alt+letter pressed in menubar (line 333)
- Mouse drag between menubar items (line 274)
- MouseDown on menubar item (line 210)

**Used in:**
```cpp
if( (action == doSelect || (action == doNothing && autoSelect)) &&
    current != 0 && current->name != 0 )
{
    // Open submenu
    target = topMenu()->newSubView(r, current->subMenu, this);
    result = owner->execView(target);
    destroy( target );
}
```

### 3.2 firstEvent (Line 181, 213, 399)

```cpp
Boolean firstEvent = True;
```

**Purpose:** Prevents immediate closure on first event (protects against click-to-open immediately triggering click-outside-to-close)

**Used in:**
- Line 213: `if( !firstEvent && mouseInOwner(e) )` - only close on owner click after first event
- Line 399: `firstEvent = False;` - cleared at end of first loop iteration

### 3.3 lastTargetItem (Line 185, 210, 233, 273, 346, 358, 384)

```cpp
TMenuItem *lastTargetItem = 0;
```

**Purpose:** Tracks which submenu was just closed to prevent immediate re-opening

**Used in:**
- Line 210: `autoSelect = (Boolean) (!current || lastTargetItem != current);`
- Line 233: `if ( current != lastTargetItem )` - only select if different from last closed
- Line 358-359: Reset when current changes
- Line 384: `lastTargetItem = current;` - record when submenu opened

### 3.4 mouseActive (Line 191, 195, etc.)

```cpp
Boolean mouseActive = False;
```

**Purpose:** Tracks whether mouse has been used (vs. keyboard-only navigation)

**Set by:** `trackMouse()` when mouse is over a menu item

---

## 4. Key Helper Functions

### 4.1 trackKey(Boolean findNext) - Lines 128-144

```cpp
void TMenuView::trackKey( Boolean findNext )
{
    if( current == 0 ) {
        current = menu->items;
        if( !findNext )
            prevItem();
        if( current->name != 0 )
            return;
    }

    do  {
        if( findNext )
            nextItem();
        else
            prevItem();
        } while( current->name == 0 );  // Skip separators
}
```

**Purpose:** Navigate to next/previous menu item (wraps around, skips separators)

### 4.2 trackMouse(TEvent& e, Boolean& mouseActive) - Lines 96-108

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

**Purpose:** Find which menu item is under mouse, set current to it, mark mouseActive

### 4.3 topMenu() - Lines 168-174

```cpp
TMenuView *TMenuView::topMenu()
{
    TMenuView *p = this;
    while( p->parentMenu != 0 )
        p = p->parentMenu;
    return p;
}
```

**Purpose:** Walk up parent chain to find root menubar

### 4.4 mouseInOwner(TEvent& e) - Lines 147-157

```cpp
Boolean TMenuView::mouseInOwner( TEvent& e )
{
    if( parentMenu == 0 )
        return False;
    else
        {
        TPoint mouse = parentMenu->makeLocal( e.mouse.where );
        TRect r = parentMenu->getItemRect( parentMenu->current );
        return r.contains( mouse );
        }
}
```

**Purpose:** Check if mouse is over the parent menu's current item (the one that opened this dropdown)

---

## 5. The execView Pattern

### 5.1 Opening a Submenu (Lines 367-389)

```cpp
if( (action == doSelect || (action == doNothing && autoSelect)) &&
    current != 0 &&
    current->name != 0 )
{
    if( current->command == 0 && !current->disabled )
    {
        // It's a submenu (command == 0 means submenu)
        if( (e.what & (evMouseDown | evMouseMove)) != 0 )
            putEvent(e);  // Preserve mouse event for submenu

        // Calculate submenu position
        r = getItemRect( current );
        r.a.x = r.a.x + origin.x;
        r.a.y = r.b.y + origin.y;
        r.b = owner->size;
        if( size.y == 1 )
            r.a.x--;

        // Create and execute submenu
        target = topMenu()->newSubView(r, current->subMenu, this);
        result = owner->execView(target);  // ← RECURSIVE CALL
        destroy( target );

        lastTargetItem = current;
        menu->deflt = current;
    }
    else if( action == doSelect )
        result = current->command;  // Leaf command
}
```

**Key Points:**
1. `newSubView()` creates TMenuBox (vertical dropdown) from TMenu data
2. `execView(target)` **blocks** until submenu closes
3. Submenu has its own `execute()` loop
4. When submenu returns (Left/Right/Esc/selection), flow continues here
5. Menubar can then react to events put back by the submenu

---

## 6. Go Port Issues and Fixes

### 6.1 Current Go Implementation (tmenubar.go)

**Lines 1362-1435** show the Go port's attempt at handling Left/Right:

```go
case KbLeft:
    if h.isMenuBar {
        h.navigateLeft()
        return true
    } else if h.parentHandler != nil {
        // In submenu, left returns to parent
        h.action = MenuDoReturn
        // Close the submenu view
        if h.menuBox != nil {
            owner := h.menuBox.GetOwner()
            if owner != nil {
                owner.Remove(h.menuBox)
                owner.DrawView()
            }
        }
        // Pop from capture stack
        if h.stack != nil {
            h.stack.Pop()
        }
        return true
    } else {
        // In vertical menu (dropdown), try to navigate to menubar
        if h.menuView != nil && h.menuView.ParentMenu != nil {
            parentItem := h.findParentMenuItem()
            if parentItem != nil {
                h.closeMenu()
                h.navigateToNextMenu(parentItem, false)  // ← PROBLEMATIC
            }
            return true
        }
    }
```

**Problems Identified:**

1. **Direct navigation attempt instead of event propagation**
   - Go code calls `h.navigateToNextMenu()` directly
   - C++ puts event back and lets parent handle it naturally

2. **Missing event putback mechanism**
   - Go code doesn't call `PutEvent(event)` before closing
   - This breaks the natural event propagation

3. **Premature menu closure**
   - Go code calls `h.closeMenu()` immediately
   - C++ just sets `action = doReturn` and lets loop exit naturally

4. **Lost return value propagation**
   - Go channels complicate the return value flow
   - C++'s simple `ushort result` is passed up the stack

---

### 6.2 Recommended Fix Strategy

#### Fix 1: Implement Proper Event Putback

**What C++ does (lines 402-404):**
```cpp
if( e.what != evNothing &&
    (parentMenu != 0 || e.what == evCommand))
        putEvent(e);
```

**What Go should do:**
```go
// In handleKeyDown, for KbLeft/KbRight in dropdown:
case KbLeft, KbRight:
    if !h.isMenuBar && h.menuView.ParentMenu != nil {
        // Put the event back for parent to handle
        h.menuView.PutEvent(event)

        // Signal return action
        h.action = MenuDoReturn

        // Pop from stack (this will return control to parent)
        if h.stack != nil {
            h.stack.Pop()
        }
        return true
    }
```

#### Fix 2: Remove Direct Navigation Code

**Remove these lines (1391-1435):**
```go
// DELETE THIS ENTIRE BLOCK:
// In vertical menu (dropdown), try to navigate to previous menu in menubar
LogDebug("...")
if h.menuView != nil && h.menuView.ParentMenu != nil {
    LogDebug("...")
    parentItem := h.findParentMenuItem()
    if parentItem != nil {
        h.closeMenu()
        h.navigateToNextMenu(parentItem, false)
    }
    return true
}
```

**Replace with simple putback:**
```go
} else {
    // In dropdown, return event to parent menubar
    h.menuView.PutEvent(event)
    h.action = MenuDoReturn
    if h.stack != nil {
        h.stack.Pop()
    }
    return true
}
```

#### Fix 3: Let Parent Handler Process Events Naturally

The parent menubar handler will:
1. Receive the KbLeft/KbRight event from the event queue
2. Call its own `handleKeyDown()`
3. See it's a menubar (`h.isMenuBar == true`)
4. Call `navigateLeft()` or `navigateRight()`
5. Update `current` to next/prev menubar item
6. Open the new submenu automatically (via autoSelect logic)

**This already exists in the Go code (lines 1362-1367, 1407-1413)!**

```go
case KbLeft:
    if h.isMenuBar {
        h.navigateLeft()  // ← This will be called by parent
        return true
    }
```

#### Fix 4: Preserve autoSelect Behavior

The Go code needs to ensure that after returning from a dropdown:
1. Parent menubar's `autoSelect` is true
2. Parent menubar's event loop continues
3. Next menu item's submenu opens automatically

**Check if this exists:**
```go
// After navigateLeft/Right in menubar:
h.autoSelect = true  // Enable immediate submenu opening
```

---

### 6.3 Alt+Key Shortcut Switching

**Current Go code location:** Lines 1438-1441 calls `checkHotkey()`

**What needs verification:**
1. Does `checkHotkey()` call `topMenu()` to find menubar?
2. Does it compare found item with current parent?
3. Does it return MenuDoReturn if different?
4. Does it put event back?

**Recommended implementation:**
```go
func (h *TMenuCaptureHandler) checkHotkey(event *TEvent) bool {
    altChar := GetAltChar(event.KeyDown.KeyCode)
    if altChar == 0 {
        altChar = event.KeyDown.CharScan.CharCode
    }

    var target *TMenuView
    if altChar != 0 {
        target = h.topMenu()  // Alt+key targets menubar
    } else {
        target = h.menuView
    }

    item := target.FindItem(altChar)

    if item == nil {
        // Try global hotkey
        item = h.topMenu().HotKey(event.KeyDown.KeyCode)
        if item != nil && CommandEnabled(item.Command) {
            h.result = item.Command
            h.action = MenuDoReturn
            return true
        }
    } else if target == h.menuView {
        // Found in current menu
        h.selectItem(item)
        return true
    } else if h.menuView.ParentMenu != target ||
              h.menuView.ParentMenu.Current != item {
        // Different menu in hierarchy - switch to it
        h.menuView.PutEvent(event)  // ← KEY: Put event back
        h.action = MenuDoReturn
        if h.stack != nil {
            h.stack.Pop()
        }
        return true
    }

    return false
}
```

---

### 6.4 Mouse Hover Auto-Switching

**Current Go code location:** Lines 1600+ (handleMouseMove)

**What C++ does (lines 263-275):**
```cpp
case  evMouseMove:
    if( e.mouse.buttons != 0 ) {
        trackMouse(e, mouseActive);
        if( !(mouseInView(e.mouse.where) || mouseInOwner(e)) &&
            mouseInMenus(e) )
            action = doReturn;  // ← Close and let parent handle

        else if ( size.y == 1 && mouseActive && current != lastTargetItem )
            autoSelect = True;
    }
    break;
```

**Check Go implementation for:**
1. Does it have `mouseInMenus()` equivalent?
2. Does it detect mouse over different menu in hierarchy?
3. Does it set `action = MenuDoReturn` when mouse leaves?
4. Does it enable `autoSelect` for menubar mouse switching?

---

## 7. Testing the Fixes

### 7.1 Test Scenarios

**Test 1: Right arrow in File dropdown**
```
1. Click "File" in menubar
2. Press Right arrow
3. Expected: File dropdown closes, Edit dropdown opens
4. Verify: Edit is now highlighted in menubar
```

**Test 2: Left arrow in Edit dropdown**
```
1. Open Edit menu
2. Press Left arrow
3. Expected: Edit dropdown closes, File dropdown opens
```

**Test 3: Alt+V shortcut from File dropdown**
```
1. Open File menu
2. Press Alt+V
3. Expected: File closes, View opens
```

**Test 4: Mouse hover switching**
```
1. Click File in menubar (dropdown opens)
2. Move mouse to Edit (keep button down)
3. Expected: File closes, Edit opens
4. Move to View (keep button down)
5. Expected: Edit closes, View opens
```

---

## 8. Summary of Key Fixes

### 8.1 Minimal Change Approach

**Single fix that solves all scenarios:**

In `handleKeyDown()`, for Left/Right in dropdown:

```go
case KbLeft, KbRight:
    if !h.isMenuBar && h.menuView.ParentMenu != nil {
        // C++ pattern: put event back, set action, exit
        h.menuView.PutEvent(event)
        h.action = MenuDoReturn

        // Pop will return control to parent menubar
        if h.stack != nil {
            h.stack.Pop()
        }
        return true
    }
    // ... existing menubar navigation code stays
```

**Delete:** Lines 1391-1435 (the direct navigation attempt)

**Result:** Parent menubar naturally receives the Left/Right event, processes it with its own `navigateLeft()`/`navigateRight()`, and opens the next submenu.

---

## 9. Code References Summary

### C++ Files
- **cpp-source/source/tvision/tmnuview.cpp**
  - Lines 178-412: `TMenuView::execute()` - main event loop
  - Lines 287-293: Left/Right arrow detection
  - Lines 402-404: Event putback before return
  - Lines 128-144: `trackKey()` - navigation
  - Lines 313-339: Alt+key handling
  - Lines 263-275: Mouse move handling

- **cpp-source/source/tvision/tmenubar.cpp**
  - Lines 27-41: TMenuBar constructor
  - Lines 48-92: `draw()` - menubar rendering
  - Lines 94-107: `getItemRect()` - menubar item positions

### Go Files
- **tvision/tmenubar.go**
  - Lines 1323-1444: `handleKeyDown()` - keyboard handling
  - Lines 1362-1435: Current Left/Right implementation (needs fix)
  - Lines 1446-1600: `handleMouseDown()` - mouse handling
  - Lines 690-711: `Execute()` - entry point

---

## 10. Conclusion

The C++ TurboVision menu switching is **elegant and simple**:
1. Dropdown detects Left/Right arrow
2. Sets `action = doReturn` to exit its `execute()` loop
3. Puts event back via `putEvent(e)`
4. Returns to parent menubar's `execute()` loop
5. Parent receives event naturally, processes it, opens next submenu

The Go port **overcomplicates** this by trying to directly manipulate menus across handlers. The fix is to **remove the direct navigation code** and **trust the event propagation pattern** that C++ uses.

**Single line that matters most:**
```cpp
putEvent(e);  // C++ line 404 - the magic that makes menu switching work
```

Implement this in Go, remove the workaround code, and menu switching will work correctly.