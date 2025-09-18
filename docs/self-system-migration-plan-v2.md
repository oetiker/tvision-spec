# Self/SetSelf System Migration Plan (v2)

## Overview

This document outlines the migration from our current Self/SetSelf virtual dispatch system to the idiomatic Go approach described in the porting guide. The migration involves two major architectural changes:

1. **Replace TBaseView/TBaseGroup with TViewCore/TGroupCore**, eliminating the Self pointer pattern entirely
2. **Implement a generic event capture stack** for a single event loop, removing all local event loops

## Current vs Target Architecture

### View Hierarchy

#### Current (Self/SetSelf Pattern)
```
TView (interface)
  ↓
TBaseView (struct with Self: TView pointer)
  ↓
*TBaseView (pointer embedding in types)
  ↓
TButton, TWindow, etc. (must call SetSelf)
```

#### Target (Idiomatic Go)
```
TView (interface)
  ↓
TViewCore (simple struct, no Self)
  ↓
TViewCore (value embedding in types)
  ↓
TButton, TWindow, etc. (direct interface implementation)
```

### Event Loop Architecture

#### Current (Multiple Event Loops)
```
Main Loop
  ↓
Modal Dialog → Creates LOCAL event loop (blocks)
  ↓
Menu System → Creates LOCAL event loop (blocks)
  ↓
Drag Operation → Creates LOCAL event loop (blocks)
```

#### Target (Single Event Loop with Generic Capture Stack)
```
Single Main Event Loop
  ↓
Event Capture Stack (generic mechanism)
  ├── Can capture: Modal dialogs
  ├── Can capture: Menus
  ├── Can capture: Drag operations
  └── Can capture: ANY component needing focus

One simple mechanism for all event capture needs!
```

## Migration Phases

### Phase 1: Create New Core Types
**Goal**: Introduce TViewCore and TGroupCore alongside existing types

#### 1.1 Create TViewCore
- [ ] Create new file `tvision/tview_core.go`
- [ ] Implement TViewCore struct (based on porting guide)
- [ ] Add basic methods without Self references
- [ ] No virtual dispatch - simple direct implementations

#### 1.2 Create TGroupCore
- [ ] Create new file `tvision/tgroup_core.go`
- [ ] Implement TGroupCore struct embedding TViewCore
- [ ] Use slices for children (not linked lists)
- [ ] Direct method implementations without Self

#### 1.3 Create Migration Helpers
- [ ] Add temporary conversion functions if needed
- [ ] Document which methods need override in derived types

### Phase 2: Migrate Simple Views
**Goal**: Convert non-container views to use TViewCore

#### 2.1 Static Views (no interaction)
- [ ] TStaticText - embed TViewCore instead of *TBaseView
- [ ] TFrame - embed TViewCore
- [ ] TIndicator - embed TViewCore
- [ ] Remove all `v.Self = v` assignments
- [ ] Update constructors to initialize TViewCore directly

#### 2.2 Interactive Views (buttons, inputs)
- [ ] TButton - embed TViewCore
- [ ] TCheckBox - embed TViewCore  
- [ ] TRadioButton - embed TViewCore
- [ ] TLabel - embed TViewCore
- [ ] TInputLine - embed TViewCore
- [ ] Update HandleEvent methods to not rely on Self

#### 2.3 List-based Views
- [ ] TListViewer - embed TViewCore
- [ ] TListBox - embed TViewCore
- [ ] TSortedListBox - embed TViewCore
- [ ] THistory - embed TViewCore

### Phase 3: Migrate Container Views
**Goal**: Convert container views to use TGroupCore

#### 3.1 Basic Containers
- [ ] TWindow - embed TGroupCore instead of *TBaseGroup
- [ ] TDialog - update to work with new TWindow
- [ ] Remove Self assignments in constructors

#### 3.2 Special Containers
- [ ] TDeskTop - embed TGroupCore
- [ ] TBackground - embed TViewCore
- [ ] TStatusLine - embed TViewCore
- [ ] TMenuBar - embed TViewCore

#### 3.3 Complex Views
- [ ] TScroller - embed TViewCore
- [ ] TScrollBar - embed TViewCore
- [ ] TMemo - embed TViewCore
- [ ] TOutlineViewer - embed TViewCore

### Phase 4: Implement Generic Event Capture Stack
**Goal**: Replace all local event loops with a generic capture mechanism

#### 4.1 Add Event Capture Infrastructure
- [ ] Add `captureStack []TView` to TProgram
- [ ] Implement `PushCapture(view TView)` method
- [ ] Implement `PopCapture()` method
- [ ] Optional: Add `PeekCapture() TView` for inspection

#### 4.2 Update Event Routing
```go
func (app *TProgram) routeEvent(event *TEvent) {
    handled := false
    
    // Top of capture stack gets first shot at events
    if len(app.captureStack) > 0 {
        topCapture := app.captureStack[len(app.captureStack)-1]
        handled = topCapture.HandleEvent(event)
    }
    
    // If not handled by capture, normal routing
    if !handled {
        handled = app.desktop.HandleEvent(event)
    }
    
    if handled {
        app.needsRedraw = true
    }
}
```

#### 4.3 Convert Modal Dialogs
Current (blocking with local loop):
```go
func (d *TDialog) Execute() uint16 {
    // LOCAL EVENT LOOP - blocks until dialog closes
    for {
        event := GetEvent()
        if event.Command == CmdOK || event.Command == CmdCancel {
            return event.Command
        }
    }
}
```

Target (using capture stack):
```go
func (app *TProgram) ExecuteModal(dialog TView) {
    app.desktop.Insert(dialog)
    app.PushCapture(dialog)  // Dialog captures all events
}

func (dialog *TDialog) HandleEvent(event *TEvent) bool {
    if event.Type == EventCommand {
        switch event.Command {
        case CmdOK, CmdCancel:
            GetTProgram().PopCapture()  // Release capture
            // Notify via channel or callback if needed
            return true
        }
    }
    // Normal dialog event handling...
}
```

#### 4.4 Convert Menu System
- [ ] Remove local loops from TMenuBar
- [ ] Use PushCapture when menu activates
- [ ] Use PopCapture when menu closes
- [ ] Handle menu navigation in HandleEvent

#### 4.5 Convert Drag Operations
- [ ] Remove local loops from drag handlers
- [ ] Use PushCapture when drag starts
- [ ] Use PopCapture when drag ends
- [ ] Handle drag updates in HandleEvent

#### 4.6 Optional: Advanced Capture Features
Consider adding these enhancements:
```go
// Capture with filtering
type CaptureMode int
const (
    CaptureAll        CaptureMode = iota  // Get everything
    CaptureKeyboard                        // Only keyboard
    CaptureMouse                          // Only mouse  
    CaptureExceptAlt                      // All except Alt+X etc.
)

type EventCapture struct {
    View   TView
    Mode   CaptureMode
    Filter func(*TEvent) bool  // Optional custom filter
}

func (app *TProgram) PushCaptureWithMode(view TView, mode CaptureMode) {
    // Implementation
}
```

### Phase 5: Fix Virtual Dispatch Points
**Goal**: Remove all Self-based virtual dispatch

#### 5.1 DrawView Method
Current:
```go
func (v *TBaseView) DrawView() {
    if v.GetState(SfVisible) {
        v.Self.Draw()  // Virtual dispatch through Self
    }
}
```

Target options:
```go
// Option 1: Each type implements DrawView
func (b *TButton) DrawView() {
    if b.GetState(SfVisible) {
        b.Draw()  // Direct call
    }
}

// Option 2: Helper function
func DrawView(v TView) {
    if v.GetState(SfVisible) {
        v.Draw()  // Interface dispatch
    }
}
```

#### 5.2 Event Handling
- [ ] Update HandleEvent chains to not use Self
- [ ] Fix event routing in TGroupCore
- [ ] Update phase-based event processing

#### 5.3 Bounds Management
- [ ] Remove `v.Self.SizeLimits()` calls
- [ ] Update CalcBounds to work without Self
- [ ] Fix ChangeBounds implementations

### Phase 6: Remove Old Infrastructure
**Goal**: Clean up all Self-related code

#### 6.1 Remove TBaseView/TBaseGroup
- [ ] Delete TBaseView from tview.go
- [ ] Delete TBaseGroup from tgroup.go
- [ ] Remove SetSelf method from TView interface

#### 6.2 Remove Self-tracking
- [ ] Delete all self-tracking debug code
- [ ] Remove selfCheckLogger and related functions
- [ ] Remove TVISION_GO_SELF_TRACKING environment variable
- [ ] Clean up init() functions

#### 6.3 Update Tests
- [ ] Fix unit tests that reference TBaseView/TBaseGroup
- [ ] Update visual tests to work with new structure
- [ ] Ensure all tests pass

### Phase 7: Update Application Layer
**Goal**: Ensure TProgram and demos work

#### 7.1 TProgram Updates
- [ ] Ensure capture stack is properly managed
- [ ] Test nested captures (modal in modal, menu in dialog)
- [ ] Verify no event leaks or stuck captures

#### 7.2 Demo Applications
- [ ] Update all demo apps to use new constructors
- [ ] Test each demo thoroughly
- [ ] Document any API changes

## Event Capture Stack Benefits

The generic event capture stack approach provides several advantages over specific state machines:

### Simplicity
- **One mechanism** instead of multiple state machines
- **Simple interface**: just PushCapture/PopCapture
- **Clear semantics**: top of stack captures events

### Flexibility
- **Any view can capture** for any reason
- **Natural stacking**: modals on modals, menus in dialogs work automatically
- **Custom capture modes**: can filter what events to capture

### Extensibility
- **No core changes needed** for new capture scenarios
- **Components manage themselves**: they decide when to capture/release
- **Future-proof**: new UI patterns can use the same mechanism

### Example Scenarios

#### Nested Modal Dialogs
```go
app.PushCapture(dialog1)  // First dialog captures
app.PushCapture(dialog2)  // Second dialog on top
app.PopCapture()          // Back to first dialog
app.PopCapture()          // Back to normal routing
```

#### Menu in Modal Dialog
```go
app.PushCapture(dialog)   // Dialog capturing
app.PushCapture(menu)     // Menu activated within dialog
app.PopCapture()          // Menu closes, back to dialog
app.PopCapture()          // Dialog closes, normal routing
```

#### Custom Component Needing Focus
```go
// Any component can use capture without framework changes
func (c *CustomComponent) BeginEdit() {
    GetTProgram().PushCapture(c)
}

func (c *CustomComponent) EndEdit() {
    GetTProgram().PopCapture()
}
```

## Implementation Strategy

### Order of Implementation
1. Start with Phase 1 (create new types) - non-breaking
2. Migrate one simple view as proof of concept
3. Implement event capture stack early (Phase 4)
4. Migrate remaining views using new patterns
5. Remove old code only after everything works

### Testing Strategy
- Run visual tests after each component migration
- Test event capture stack thoroughly:
  - Single capture/release
  - Nested captures
  - Capture during capture
  - Error cases (pop empty stack, etc.)
- Keep old and new implementations side-by-side initially
- Test demos frequently to catch integration issues

### Rollback Plan
- Use version control branches for each phase
- Keep old implementation until new one is proven
- Document any discovered issues for future reference

## Key Code Patterns

### Before (with Self and local loops)
```go
type TButton struct {
    *TBaseView  // Pointer embedding
    title string
}

func NewTButton(bounds TRect, title string) *TButton {
    b := &TButton{
        TBaseView: NewTBaseView(bounds),
        title: title,
    }
    b.Self = b  // Manual Self setup
    return b
}

// Modal with local loop
func (d *TDialog) Execute() uint16 {
    for {  // LOCAL EVENT LOOP
        event := GetEvent()
        // ...
    }
}
```

### After (idiomatic Go with capture stack)
```go
type TButton struct {
    TViewCore  // Value embedding
    title string
}

func NewTButton(bounds TRect, title string) *TButton {
    return &TButton{
        TViewCore: TViewCore{
            bounds: bounds,
            state: StateVisible,
        },
        title: title,
    }
}

// Modal using capture stack
func (app *TProgram) ExecuteModal(dialog TView) {
    app.desktop.Insert(dialog)
    app.PushCapture(dialog)  // No loop, just capture
}
```

## Success Criteria

- [ ] All Self fields removed
- [ ] All SetSelf calls removed
- [ ] All local event loops eliminated
- [ ] Generic capture stack working for all scenarios
- [ ] All visual tests passing
- [ ] All demos working correctly
- [ ] No performance regression
- [ ] Code is more readable and maintainable

## Risks and Mitigations

### Risk 1: Breaking Existing Behavior
**Mitigation**: Extensive testing, gradual migration, keep old code until new is proven

### Risk 2: Capture Stack Leaks
**Mitigation**: Careful capture/release pairing, consider automatic cleanup on view removal

### Risk 3: Event Handling Regression
**Mitigation**: Thorough testing of event chains, especially with nested captures

## Timeline Estimate

- Phase 1: 2-3 hours (create new types)
- Phase 2: 4-6 hours (simple views)
- Phase 3: 4-6 hours (containers)
- Phase 4: 4-5 hours (event capture stack - simpler than state machines!)
- Phase 5: 3-4 hours (fix dispatch)
- Phase 6: 2-3 hours (cleanup)
- Phase 7: 2-3 hours (integration)

**Total: 21-30 hours of focused work**

Note: Phase 4 (Event Capture Stack) is simpler than the original state machine approach, saving several hours.

## Next Steps

1. Review this plan with team
2. Create feature branch for migration
3. Start with Phase 1 implementation
4. Implement event capture stack early to validate approach
5. Test proof of concept with TButton
6. Proceed based on results

## Appendix: Why Event Capture Stack?

The event capture stack is superior to specific state machines because:

1. **Generic**: One solution for all event capture needs
2. **Simple**: Easy to understand and use
3. **Composable**: Natural support for nested scenarios
4. **Extensible**: New patterns don't require framework changes
5. **Idiomatic**: Fits well with Go's simplicity philosophy

This approach aligns perfectly with the porting guide's goal of "keeping the architecture simple" while being "more flexible" than the original.