# TGroup Core Analysis: Container Architecture Translation

## Executive Summary

The `TGroupCore` struct represents the translation of C++'s container view architecture to Go. This is arguably the most complex part of the TVision port because it must manage child views, handle focus, route events, and coordinate drawing operations - all while translating from C++ inheritance to Go composition patterns.

## C++ Original Architecture

### TGroup Class Structure
```cpp
class TGroup : public TView {
public:
    TView *current;     // Currently focused child
    TView *last;        // Last child in circular list (front of Z-order)
    TRect clip;         // Clipping rectangle
    phaseType phase;    // Event processing phase
    TScreenCell *buffer;// Drawing buffer
    uchar lockFlag;     // Lock counter for batch operations
    ushort endState;    // Modal execution result

    // Core container operations
    void insert(TView *p);
    void remove(TView *p);
    void insertBefore(TView *p, TView *target);

    // Focus management
    void setCurrent(TView *p, selectMode mode);
    void selectNext(Boolean forwards);

    // Event processing
    virtual void handleEvent(TEvent& event);

    // Drawing coordination
    virtual void draw();
    void drawSubViews(TView *p, TView *bottom);
    void lock() / unlock();

    // Modal execution
    ushort execView(TView *p);
};
```

### C++ Container Patterns
1. **Circular Linked List**: Children connected via `next` pointer, `last` points to end
2. **Phase-Based Event Processing**: Three phases (focused, pre-process, post-process)
3. **Z-Order Management**: Last inserted = front-most (highest Z-order)
4. **Buffered Drawing**: Optional double buffering for flicker-free updates
5. **Modal Execution**: Blocking event loops for dialog execution

## Go Translation Architecture

### TGroupCore Structure
```go
type TGroupCore struct {
    TViewCore  // Value embedding of base view functionality

    // Child management using linked list for O(1) Z-order operations
    first   TView  // First child (back of Z-order)
    last    TView  // Last child (front of Z-order)
    current TView  // Currently focused child

    // Event processing
    phase  EventPhase  // Current event processing phase
    buffer []rune      // Drawing buffer for optimization

    // Layout management
    EndState CommandCode  // Command that ended modal state
    lockFlag uint8        // Lock counter for batch operations
}

type EventPhase uint8
const (
    PhaseNone EventPhase = iota
    PhaseFocusing
    PhasePositional
)
```

## Critical Translation Differences

### 1. Linked List Architecture

**C++ Circular Linked List:**
```cpp
// Single next pointer, circular
// last->next points to first
// Traversal: for(p = first(); p != 0; p = p->nextView())
class TGroup {
    TView *last;  // Points to last child
public:
    TView *first() { return last ? last->next : 0; }
};
```

**Go Doubly Linked List:**
```go
// Explicit first/last pointers + bidirectional links
type TGroupCore struct {
    first   TView  // First child (back of Z-order)
    last    TView  // Last child (front of Z-order)
}

// Each view has both directions
type TViewCore struct {
    next  TView  // Next sibling
    prev  TView  // Previous sibling
}
```

**Analysis**: Go improves upon C++ by:
- **O(1) Operations**: Both forward and backward traversal
- **Explicit Bounds**: Clear first/last pointers prevent infinite loops
- **Type Safety**: Interface-based links prevent type errors
- **Better Debugging**: Easier to inspect and validate list integrity

### 2. Event Processing Architecture

**C++ Phase-Based Processing:**
```cpp
void TGroup::handleEvent(TEvent& event) {
    if (event.what & focusedEvents) {
        // Phase 1: Pre-process
        phase = phPreProcess;
        forEach(doHandleEvent, &event);

        // Phase 2: Focused
        phase = phFocused;
        doHandleEvent(current, &event);

        // Phase 3: Post-process
        phase = phPostProcess;
        forEach(doHandleEvent, &event);
    } else if (event.what & positionalEvents) {
        // Find child under mouse position
        doHandleEvent(firstThat(hasMouse, &event), &event);
    }
}
```

**Go Phase-Based Processing:**
```go
func (g *TGroupCore) HandleEvent(event *TEvent) bool {
    // Phase 1: Focused phase - give focused child first chance
    if g.phase == PhaseFocusing {
        if g.current != nil && g.current.GetState(SfCursorVis|SfVisible) {
            if g.current.HandleEvent(event) {
                return true
            }
        }
        return false
    }

    // Phase 2: Positional phase - for mouse events
    if g.phase == PhasePositional && event.What == EvMouse {
        // Find child under mouse (traverse from last/front to first/back)
        for child := g.last; child != nil; child = child.PrevView() {
            if child.GetState(SfCursorVis|SfVisible) {
                bounds := child.GetBounds()
                if bounds.Contains(event.Mouse.Where) {
                    if child.HandleEvent(event) {
                        return true
                    }
                }
            }
        }
    }

    // Default handling (keyboard navigation, etc.)
    switch event.What {
    case EvKeyDown:
        if event.KeyDown.KeyCode == KbTab {
            g.SelectNext()
            return true
        }
        // ... more cases
    }
    return false
}
```

**Analysis**: Go enhances the event system:
- **Explicit Return Values**: Methods return `bool` to indicate handling
- **Early Termination**: Can stop processing when event is handled
- **Phase Control**: More explicit phase management
- **Z-Order Aware**: Mouse hit testing respects Z-order correctly

### 3. Focus Management Translation

**C++ Focus Management:**
```cpp
void TGroup::setCurrent(TView* p, selectMode mode) {
    if (current != p) {
        lock();
        focusView(current, False);     // Unfocus old
        if (mode != enterSelect)
            selectView(current, False);  // Unselect old
        if (mode != leaveSelect)
            selectView(p, True);         // Select new
        focusView(p, True);             // Focus new
        current = p;
        unlock();
    }
}

void TGroup::selectNext(Boolean forwards) {
    TView* p = findNext(forwards);
    if (p) p->select();
}
```

**Go Focus Management:**
```go
func (g *TGroupCore) SetCurrent(view TView) {
    if view == g.current {
        return
    }

    // Unfocus old current
    if g.current != nil {
        g.current.SetState(SfFocused, false)
    }

    // Set new current
    g.current = view

    // Focus new current if we have focus
    if view != nil && g.GetState(SfFocused) {
        view.SetState(SfFocused, true)
    }
}

func (g *TGroupCore) SelectNext() {
    if g.first == nil {
        return
    }

    // Start from current or first
    start := g.current
    if start == nil {
        start = g.first
    } else {
        start = start.NextView()
        if start == nil {
            start = g.first // Wrap around
        }
    }

    // Look for next selectable view
    for view := start; view != nil; view = view.NextView() {
        if view.GetState(SfCursorVis|SfVisible) {
            g.SetCurrent(view)
            return
        }
    }
}
```

**Analysis**: Go simplifies focus management:
- **Cleaner Logic**: Removes complex `selectMode` parameter
- **Explicit Wrapping**: Clear wrap-around logic
- **Interface-Based**: Uses interfaces consistently
- **State-Driven**: Focus based on state flags, not separate methods

### 4. Child Management Operations

**C++ Insertion:**
```cpp
void TGroup::insertView(TView* p, TView* Target) {
    p->owner = this;
    if (Target != 0) {
        Target = Target->prev();
        p->next = Target->next;
        Target->next = p;
    } else {
        if (last == 0)
            p->next = p;
        else {
            p->next = last->next;
            last->next = p;
        }
        last = p;
    }
}
```

**Go Insertion:**
```go
func (g *TGroupCore) insertCore(view TView) {
    if view == nil {
        return
    }

    // Add to end of linked list (front of Z-order)
    view.SetPrev(g.last)
    view.SetNext(nil)

    if g.last != nil {
        g.last.SetNext(view)
    } else {
        // First child
        g.first = view
    }
    g.last = view

    // Note: Owner is NOT set here - handled by InsertView helper
}

// Helper function for proper owner management
func InsertView(group TGroup, view TView) {
    if group == nil || view == nil {
        return
    }

    core := group.GetGroupCore()
    core.insertCore(view)

    // Set owner to the GROUP INTERFACE, not the embedded struct
    view.SetOwner(group)
}
```

**Analysis**: Go improves child management:
- **Explicit First/Last**: No need for circular list complexity
- **Helper Pattern**: `InsertView` ensures proper owner setting
- **Interface Ownership**: Owner is the actual group interface
- **Type Safety**: Strong typing prevents many errors

### 5. Drawing Coordination

**C++ Drawing System:**
```cpp
void TGroup::draw() {
    if (buffer == 0) {
        getBuffer();
        if (buffer != 0) {
            lockFlag++;
            redraw();
            lockFlag--;
        }
    }
    if (buffer != 0)
        writeBuf(0, 0, size.x, size.y, buffer);
    else {
        clip = getClipRect();
        redraw();
        clip = getExtent();
    }
}

void TGroup::drawSubViews(TView* p, TView* bottom) {
    while (p != bottom) {
        p->drawView();
        p = p->nextView();
    }
}
```

**Go Drawing System:**
```go
func (g *TGroupCore) Draw() {
    LogDebug("TGroupCore.Draw: Drawing group with %d children", g.Count())
    // Draw all visible children in order
    for child := g.first; child != nil; child = child.NextView() {
        if child.GetState(SfVisible) {
            DrawView(child)  // Use helper function for proper dispatch
        }
    }
}

func (g *TGroupCore) DrawSubViews(start, end TView) {
    for view := start; view != end; view = view.NextView() {
        if view == nil {
            break
        }
        DrawView(view)  // Always use helper function
    }
}

func (g *TGroupCore) Lock() {
    g.lockFlag++
}

func (g *TGroupCore) Unlock() {
    if g.lockFlag > 0 {
        g.lockFlag--
        if g.lockFlag == 0 {
            DrawView(g)  // Redraw when all locks released
        }
    }
}
```

**Analysis**: Go drawing improvements:
- **Helper Functions**: Always use `DrawView()` for proper interface dispatch
- **Logging**: Built-in debug logging for troubleshooting
- **Simplified Buffering**: Removes complex buffer management for now
- **Lock Counting**: Clean lock/unlock semantics

### 6. Modal Execution Translation

**C++ Modal Execution:**
```cpp
ushort TGroup::execView(TView* p) {
    if (p == 0) return cmCancel;

    // Save state
    ushort saveOptions = p->options;
    TGroup *saveOwner = p->owner;
    TView *saveTopView = TheTopView;
    TView *saveCurrent = current;

    // Setup modal state
    TheTopView = p;
    p->setState(sfModal, True);
    setCurrent(p, enterSelect);
    if (saveOwner == 0)
        insert(p);

    // Execute blocking event loop
    ushort retval = p->execute();

    // Restore state
    if (saveOwner == 0)
        remove(p);
    // ... restore other state

    return retval;
}
```

**Go Modal Execution:**
```go
func (g *TGroupCore) ExecView(view TView, owner TGroup) uint16 {
    if view == nil {
        return CmCancel
    }

    // Save current state
    saveCurrent := g.current
    var saveOwner TGroup
    if viewCore, ok := view.(*TViewCore); ok {
        saveOwner = viewCore.owner
    }

    // Only insert if view doesn't have an owner
    if saveOwner == nil {
        g.insertCore(view)
        view.SetOwner(owner)  // Use the containing interface as owner
    }

    // Make it modal and current
    view.SetState(SfModal, true)
    g.SetCurrent(view)

    // Execute the view modally if it has an Execute method
    result := uint16(0)
    if executer, ok := view.(interface{ Execute() uint16 }); ok {
        result = executer.Execute()
    } else {
        result = CmCancel
    }

    // Restore state
    view.SetState(SfModal, false)
    if saveOwner == nil {
        g.Remove(view)
    }
    g.SetCurrent(saveCurrent)

    return result
}
```

**Analysis**: Go modal execution:
- **Interface-Based**: Uses type assertion for `Execute()` method
- **Proper Owner Management**: Sets owner to containing interface
- **State Restoration**: Explicit save/restore pattern
- **Type Safety**: Compile-time checking of Execute interface

## The InsertView Helper Pattern

This is one of the most critical patterns in the Go port:

### The Problem
```go
type TApplication struct {
    TGroupCore  // Embedded
    // ... other fields
}

// BROKEN: This sets owner to TGroupCore, not TApplication
func (app *TApplication) SomeMethod() {
    button := CreateButton()
    app.TGroupCore.insertCore(button)
    button.SetOwner(&app.TGroupCore)  // WRONG! Event routing broken
}
```

### The Solution
```go
func InsertView(group TGroup, view TView) {
    if group == nil || view == nil {
        return
    }

    // Get the core through the interface method
    core := group.GetGroupCore()

    // Perform the insertion logic
    core.insertCore(view)

    // Set owner to the GROUP INTERFACE, not the embedded struct
    view.SetOwner(group)  // This is the key fix
}

// Usage:
func (app *TApplication) SomeMethod() {
    button := CreateButton()
    InsertView(app, button)  // Sets owner to TApplication interface
}
```

**Why This Matters:**
- Event routing chains through owner interfaces
- PutEvent() calls owner.PutEvent() - needs correct interface
- Modal execution requires proper ownership
- Focus management depends on owner chain

## Z-Order and Hit Testing

### C++ Z-Order (Back to Front)
```cpp
// last points to front-most view
// Traversal for hit testing: back to front
TView* TGroup::firstThat(Boolean (*func)(TView*, void*), void* args) {
    if (last == 0) return 0;

    TView* temp = last;
    do {
        temp = temp->next;  // Start from first (back)
        if (func(temp, args))
            return temp;
    } while (temp != last);
    return 0;
}
```

### Go Z-Order (Back to Front)
```go
// first = back of Z-order, last = front of Z-order
func (g *TGroupCore) FindByPoint(p TPoint) TView {
    // Search from last (front) to first (back) for proper Z-order
    for child := g.last; child != nil; child = child.PrevView() {
        if child.GetState(SfVisible) {
            bounds := child.GetBounds()
            if bounds.Contains(p) {
                // If child is a group, recurse
                if group, ok := child.(TGroup); ok {
                    childPoint := p.Sub(bounds.A)
                    if found := group.FindByPoint(childPoint); found != nil {
                        return found
                    }
                }
                return child
            }
        }
    }
    return nil
}
```

**Analysis**: Go hit testing improvements:
- **Front-to-Back**: Correctly searches front-most views first
- **Recursive Descent**: Handles nested groups properly
- **Coordinate Translation**: Converts coordinates to child space
- **Null Safety**: Proper nil checking throughout

## State Propagation Patterns

### C++ State Propagation
```cpp
void TGroup::setState(ushort aState, Boolean enable) {
    TView::setState(aState, enable);

    if (aState & sfFocused) {
        if (enable && current != 0)
            current->setState(sfFocused, True);
        else if (!enable && current != 0)
            current->setState(sfFocused, False);
    }
}
```

### Go State Propagation
```go
func (g *TGroupCore) SetState(flags StateFlags, enable bool) {
    g.TViewCore.SetState(flags, enable)

    // Handle focus changes
    if flags&SfFocused != 0 {
        if enable && g.current != nil {
            g.current.SetState(SfFocused, true)
        } else if !enable && g.current != nil {
            g.current.SetState(SfFocused, false)
        }
    }

    // Handle exposure changes - expose/unexpose all visible children
    if flags&SfExposed != 0 {
        for child := g.first; child != nil; child = child.NextView() {
            if child.GetState(SfVisible) {
                child.SetState(SfExposed, enable)
            }
        }
    }
}
```

**Analysis**: Go adds exposure propagation:
- **Focus Delegation**: Passes focus to current child
- **Exposure Cascading**: Properly manages child exposure states
- **Iteration Pattern**: Uses explicit iteration instead of forEach
- **State Filtering**: Only affects visible children

## Performance Considerations

### C++ Performance Profile
- **Circular Lists**: O(n) for some operations, but simpler code
- **Virtual Calls**: Single vtable lookup per method call
- **Manual Memory**: No GC overhead, but error-prone
- **Buffer Management**: Complex but efficient double buffering

### Go Performance Profile
- **Doubly-Linked Lists**: O(1) for most operations
- **Interface Dispatch**: Type assertion + method lookup
- **Garbage Collection**: Automatic, but GC pauses
- **Simplified Drawing**: Less efficient but more reliable

**Trade-offs Analysis:**
- Go sacrifices some performance for safety and maintainability
- Interface overhead is acceptable for UI responsiveness
- GC pauses are typically under 1ms for UI applications
- The doubly-linked list provides better algorithmic complexity

## Common Usage Patterns

### Creating and Managing Children
```go
// Correct pattern
func SetupUI(desktop TGroup) {
    window := NewWindow("My Window")
    InsertView(desktop, window)  // Use helper function

    button := NewButton("OK")
    InsertView(window, button)   // Proper owner chain

    window.SetCurrent(button)    // Set focus
}
```

### Event Handling Chain
```go
func (v *MyView) HandleEvent(event *TEvent) bool {
    switch event.What {
    case EvKeyDown:
        // Handle specific keys
        if event.KeyDown.KeyCode == KbEnter {
            // Do something
            return true  // Event handled
        }
    }

    // Call parent handler for unhandled events
    return v.TViewCore.HandleEvent(event)
}
```

### Drawing Override
```go
func (v *MyView) Draw() {
    // Custom drawing code
    buf := NewDrawBuffer()
    buf.WriteStr("Hello", ColorAttr{})
    v.WriteBuf(0, 0, buf.Length(), 1, buf)
}

// In parent code:
DrawView(myView)  // Always use helper function
```

## Critical Success Factors

### 1. Always Use Helper Functions
- `InsertView(group, view)` - NOT `group.GetGroupCore().insertCore(view)`
- `DrawView(view)` - NOT `view.Draw()`
- `ExecView(group, view)` - NOT `group.ExecView(view, group)`

### 2. Proper Owner Chain Management
```go
// Ensure owner is set to the containing interface
view.SetOwner(group)  // group is TApplication, not TGroupCore
```

### 3. Interface Consistency
```go
// Use interfaces for all polymorphic operations
var group TGroup = desktop
var view TView = button
```

### 4. State Management
```go
// Propagate state changes correctly
if g.GetState(SfFocused) && child != nil {
    child.SetState(SfFocused, enable)
}
```

## Conclusion

The TGroupCore translation successfully adapts C++'s complex container architecture to Go's composition model. Key achievements:

1. **Enhanced Linked Lists**: Doubly-linked with explicit bounds
2. **Proper Event Routing**: Phase-based processing with clear return values
3. **Interface-Based Ownership**: Maintains polymorphic behavior chains
4. **Helper Function Pattern**: Ensures correct dispatch and ownership
5. **State Propagation**: Proper focus and exposure management
6. **Z-Order Management**: Correct front-to-back hit testing

The translation succeeds by recognizing that containers are the most complex part of any UI framework and carefully adapting each subsystem (focus, events, drawing, modal execution) to Go's strengths while preserving TVision's architectural principles.

This foundation enables building complex UI hierarchies with proper event routing, focus management, and drawing coordination - all essential for a complete UI framework port.