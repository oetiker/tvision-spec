# Turbo Vision to Go: Practical Porting Guide

## Philosophy

**Core Principle:** Port the proven Turbo Vision design to idiomatic Go without over-engineering. The original design has worked well for 30+ years - respect it while adapting to Go's strengths.

**What We Keep:**
- The elegant simplicity of the original architecture
- The runtime UI hierarchy (tree of visual components)
- Event flow patterns (top-down propagation)
- Coordinate systems (local coordinates within parent)
- Drawing order and clipping logic

**What We Change:**
- C++ inheritance → Go composition with embedding
- Local event loops → State machines (major improvement!)
- Linked lists → Slices (simpler and faster)
- Manual memory → Garbage collection
- Exceptions → Error returns

## Architecture Overview

### Core Types

```go
// Basic geometry
type TPoint struct {
    X, Y int
}

type TRect struct {
    Min, Max TPoint
}

func (r TRect) Width() int  { return r.Max.X - r.Min.X }
func (r TRect) Height() int { return r.Max.Y - r.Min.Y }
func (r TRect) Contains(p TPoint) bool { 
    return p.X >= r.Min.X && p.X < r.Max.X && 
           p.Y >= r.Min.Y && p.Y < r.Max.Y
}

// Events
type EventType int

const (
    EventNone EventType = iota
    EventKeyDown
    EventMouseDown
    EventMouseUp
    EventMouseMove
    EventCommand
    EventFocus
)

type TEvent struct {
    Type      EventType
    Time      time.Time
    
    // Specific event data (no unions in Go)
    Key       KeyEvent
    Mouse     MouseEvent
    Command   TCommand
    
    // Routing
    Target    TView  // Specific target (if any)
    Handled   bool  // Has been processed
}

// View states
type TViewState uint32

const (
    StateVisible TViewState = 1 << iota
    StateDisabled
    StateFocused
    StateSelected
    StateModal
    StateDragging
)
```

### View System

```go
// Core interface that all views implement
type TView interface {
    // Drawing
    Draw(ctx *TDrawContext)
    
    // Events
    HandleEvent(event *TEvent) bool
    
    // Geometry
    GetBounds() TRect
    SetBounds(bounds TRect)
    
    // Hierarchy
    Owner() TView
    SetOwner(owner TView)
    
    // State
    GetState() TViewState
    SetState(state TViewState, enable bool)
}

// Base implementation that most views embed
type TViewCore struct {
    bounds   TRect
    owner    TView
    state    TViewState
    options  TViewOptions
    growMode TGrowMode
}

// Implement all View interface methods
func (v *TViewCore) Draw(ctx *TDrawContext) {
    // Default: clear the area
}

func (v *TViewCore) HandleEvent(event *TEvent) bool {
    // Base event handling (move, resize, etc.)
    return false
}

func (v *TViewCore) GetBounds() TRect { return v.bounds }
func (v *TViewCore) SetBounds(bounds TRect) { 
    v.bounds = bounds
    v.Invalidate()
}

func (v *TViewCore) Owner() TView { return v.owner }
func (v *TViewCore) SetOwner(owner TView) { v.owner = owner }

func (v *TViewCore) GetState() TViewState { return v.state }
func (v *TViewCore) SetState(state TViewState, enable bool) {
    if enable {
        v.state |= state
    } else {
        v.state &^= state
    }
    v.Invalidate()
}

func (v *TViewCore) Invalidate() {
    // Mark for redraw
    if app := GetTProgram(); app != nil {
        app.needsRedraw = true
    }
}
```

### Container Views

```go
// Additional interface for views that contain children
type TContainer interface {
    TView
    Insert(child TView)
    Remove(child TView)
    Children() []TView
    Current() TView
}

// Base for container views (TGroup equivalent)
type TGroupCore struct {
    TViewCore
    children []TView  // Use slice, not linked list!
    current  TView    // Focused child
}

func (g *TGroupCore) Insert(child TView) {
    g.children = append(g.children, child)
    child.SetOwner(g)
    g.Invalidate()
}

func (g *TGroupCore) Remove(child TView) {
    for i, c := range g.children {
        if c == child {
            g.children = append(g.children[:i], g.children[i+1:]...)
            child.SetOwner(nil)
            g.Invalidate()
            return
        }
    }
}

func (g *TGroupCore) Draw(ctx *TDrawContext) {
    // Draw self first
    g.TViewCore.Draw(ctx)
    
    // Draw children with transformed context
    for _, child := range g.children {
        if child.GetState()&StateVisible == 0 {
            continue
        }
        
        childBounds := child.GetBounds()
        childCtx := &TDrawContext{
            Surface:  ctx.Surface,
            Origin:   TPoint{
                X: ctx.Origin.X + childBounds.Min.X,
                Y: ctx.Origin.Y + childBounds.Min.Y,
            },
            ClipRect: ctx.ClipRect.Intersect(TRect{
                Min: TPoint{
                    X: ctx.Origin.X + childBounds.Min.X,
                    Y: ctx.Origin.Y + childBounds.Min.Y,
                },
                Max: TPoint{
                    X: ctx.Origin.X + childBounds.Max.X,
                    Y: ctx.Origin.Y + childBounds.Max.Y,
                },
            }),
        }
        
        if !childCtx.ClipRect.Empty() {
            child.Draw(childCtx)
        }
    }
}

func (g *TGroupCore) HandleEvent(event *TEvent) bool {
    // Try focused child first
    if g.current != nil && g.current.HandleEvent(event) {
        return true
    }
    
    // Then try all children for mouse events
    if event.Type == EventMouseDown || event.Type == EventMouseMove {
        // Iterate in reverse for top-most first
        for i := len(g.children) - 1; i >= 0; i-- {
            child := g.children[i]
            if child.GetState()&StateDisabled != 0 {
                continue
            }
            
            childBounds := child.GetBounds()
            localPos := TPoint{
                X: event.Mouse.Pos.X - childBounds.Min.X,
                Y: event.Mouse.Pos.Y - childBounds.Min.Y,
            }
            
            if childBounds.Contains(event.Mouse.Pos) {
                // Transform mouse coordinates
                originalPos := event.Mouse.Pos
                event.Mouse.Pos = localPos
                
                if child.HandleEvent(event) {
                    return true
                }
                
                // Restore coordinates
                event.Mouse.Pos = originalPos
            }
        }
    }
    
    // Finally try base handling
    return g.TViewCore.HandleEvent(event)
}
```

## Drawing System

```go
// Minimal context for coordinate transformation
type TDrawContext struct {
    Surface  *TDrawSurface
    Origin   TPoint  // Absolute position on screen
    ClipRect TRect   // Absolute clipping rectangle
}

type TDrawSurface struct {
    cells  [][]TCell
    width  int
    height int
}

type TCell struct {
    Rune  rune
    Style TStyle
}

func (s *TDrawSurface) WriteStr(ctx *TDrawContext, x, y int, text string, style TStyle) {
    absX := ctx.Origin.X + x
    absY := ctx.Origin.Y + y
    
    for _, r := range text {
        pos := TPoint{absX, absY}
        if ctx.ClipRect.Contains(pos) {
            s.cells[absY][absX] = TCell{Rune: r, Style: style}
        }
        absX += runewidth.RuneWidth(r)
    }
}
```

## State Machine Event System (No Local Loops!)

This is the major improvement over the original design - everything flows through one main event loop.

```go
type TProgram struct {
    // Core components
    screen      TScreen
    desktop     *TDeskTop
    running     bool
    needsRedraw bool
    
    // State machines instead of local loops!
    modalStack  []*TModalState
    dragState   *TDragState
    menuState   *TMenuState
    
    // Event queue for async events
    eventQueue  chan TEvent
}

type TModalState struct {
    View   TView
    Result chan TCommand
}

type TDragState struct {
    View       TView
    StartPos   TPoint
    Offset     TPoint
}

type TMenuState struct {
    MenuBar    *TMenuBar
    ActiveMenu *TMenuPopup
}

func NewTProgram() *TProgram {
    app := &TProgram{
        eventQueue: make(chan TEvent, 100),
    }
    
    // Initialize screen
    app.screen = NewTScreen()
    bounds := TRect{Max: TPoint{app.screen.Width(), app.screen.Height()}}
    app.desktop = NewTDeskTop(bounds)
    
    return app
}

func (app *TProgram) Run() {
    app.screen.Init()
    defer app.screen.Close()
    
    app.running = true
    app.needsRedraw = true
    
    // Single event loop - no nested loops!
    for app.running {
        // Draw if needed
        if app.needsRedraw {
            app.draw()
            app.needsRedraw = false
        }
        
        // Get next event
        var event TEvent
        select {
        case event = <-app.eventQueue:
            // Async event from goroutine
        default:
            // Poll terminal (with small timeout for queue check)
            event = app.screen.PollEvent(10 * time.Millisecond)
        }
        
        if event.Type != EventNone {
            app.routeEvent(&event)
        }
    }
}

func (app *TProgram) routeEvent(event *TEvent) {
    handled := false
    
    // Modal views get first priority
    if len(app.modalStack) > 0 {
        modal := app.modalStack[len(app.modalStack)-1]
        handled = modal.View.HandleEvent(event)
        
        // Check for modal completion
        if event.Type == EventCommand {
            switch event.Command {
            case CmdOK, CmdCancel:
                modal.Result <- event.Command
                app.EndModal()
                handled = true
            }
        }
    }
    
    // Active drag operation
    if !handled && app.dragState != nil {
        handled = app.handleDragEvent(event)
    }
    
    // Active menu
    if !handled && app.menuState != nil {
        handled = app.handleMenuEvent(event)
    }
    
    // Normal desktop routing
    if !handled {
        handled = app.desktop.HandleEvent(event)
    }
    
    if handled {
        app.needsRedraw = true
    }
}

// Modal execution without local loop!
func (app *TProgram) ExecuteModal(view TView) <-chan TCommand {
    result := make(chan TCommand, 1)
    
    modal := &TModalState{
        View:   view,
        Result: result,
    }
    
    app.modalStack = append(app.modalStack, modal)
    app.desktop.Insert(view)
    view.SetState(StateModal, true)
    app.needsRedraw = true
    
    return result  // Caller can wait or continue
}

func (app *TProgram) EndModal() {
    if len(app.modalStack) == 0 {
        return
    }
    
    modal := app.modalStack[len(app.modalStack)-1]
    app.modalStack = app.modalStack[:len(app.modalStack)-1]
    
    modal.View.SetState(StateModal, false)
    app.desktop.Remove(modal.View)
    app.needsRedraw = true
}

// Drag handling without local loop
func (app *TProgram) handleDragEvent(event *TEvent) bool {
    switch event.Type {
    case EventMouseMove:
        newPos := event.Mouse.Pos.Sub(app.dragState.Offset)
        bounds := app.dragState.View.GetBounds()
        bounds.Min = newPos
        bounds.Max = newPos.Add(TPoint{bounds.Width(), bounds.Height()})
        app.dragState.View.SetBounds(bounds)
        return true
        
    case EventMouseUp:
        app.dragState = nil
        return true
        
    case EventKeyDown:
        if event.Key.Code == KeyEsc {
            // Cancel drag - restore position
            app.dragState = nil
            app.needsRedraw = true
            return true
        }
    }
    return false
}

// Menu handling without local loop
func (app *TProgram) handleMenuEvent(event *TEvent) bool {
    menu := app.menuState.ActiveMenu
    
    switch event.Type {
    case EventKeyDown:
        switch event.Key.Code {
        case KeyEsc:
            app.CloseMenu()
            return true
        case KeyEnter:
            if item := menu.SelectedItem(); item != nil {
                app.CloseMenu()
                app.PostCommand(item.Command)
                return true
            }
        case KeyUp, KeyDown:
            menu.MoveSelection(event.Key.Code == KeyDown)
            return true
        }
        
    case EventMouseMove:
        menu.UpdateHover(event.Mouse.Pos)
        return true
        
    case EventMouseDown:
        if !menu.Contains(event.Mouse.Pos) {
            app.CloseMenu()
            return false  // Let click go through
        }
        if item := menu.ItemAt(event.Mouse.Pos); item != nil {
            app.CloseMenu()
            app.PostCommand(item.Command)
            return true
        }
    }
    
    return false
}

// Thread-safe event posting
func (app *TProgram) PostEvent(event TEvent) {
    select {
    case app.eventQueue <- event:
    default:
        // Queue full - could log or expand
    }
}

func (app *TProgram) PostCommand(cmd TCommand) {
    app.PostEvent(TEvent{
        Type:    EventCommand,
        Command: cmd,
    })
}
```

## Porting Patterns

### Pattern 1: Simple View

**C++ Original:**
```cpp
class TStaticText : public TView {
    const char* text;
    virtual void draw();
};
```

**Go Port:**
```go
type TStaticText struct {
    TViewCore
    text string
}

func NewTStaticText(bounds TRect, text string) *TStaticText {
    return &TStaticText{
        TViewCore: TViewCore{bounds: bounds},
        text:     text,
    }
}

func (s *TStaticText) Draw(ctx *TDrawContext) {
    // Simple and clean
    ctx.Surface.WriteStr(ctx, 0, 0, s.text, s.getStyle())
}
```

### Pattern 2: Interactive View

**C++ Original:**
```cpp
class TButton : public TView {
    const char* title;
    ushort command;
    virtual void draw();
    virtual void handleEvent(TEvent& event);
};
```

**Go Port:**
```go
type TButton struct {
    TViewCore
    title   string
    command TCommand
}

func NewTButton(bounds TRect, title string, cmd TCommand) *TButton {
    return &TButton{
        TViewCore: TViewCore{bounds: bounds},
        title:    title,
        command:  cmd,
    }
}

func (b *TButton) Draw(ctx *TDrawContext) {
    style := b.getStyle()
    ctx.Surface.WriteStr(ctx, 1, 0, b.title, style)
}

func (b *TButton) HandleEvent(event *TEvent) bool {
    switch event.Type {
    case EventMouseDown:
        if event.Mouse.Button == MouseLeft {
            b.press()
            return true
        }
    case EventKeyDown:
        if b.matchesHotkey(event.Key) {
            b.press()
            return true
        }
    }
    
    return b.TViewCore.HandleEvent(event)
}

func (b *TButton) press() {
    if app := GetTProgram(); app != nil {
        app.PostCommand(b.command)
    }
}
```

### Pattern 3: Container View

**Go Port:**
```go
type TWindow struct {
    TGroupCore
    title   string
    number  int
    flags   TWindowFlags
}

func NewTWindow(bounds TRect, title string) *TWindow {
    w := &TWindow{
        TGroupCore: TGroupCore{
            TViewCore: TViewCore{bounds: bounds},
        },
        title: title,
        flags: WinMoveable | WinCloseable,
    }
    
    // Add frame
    frame := NewTFrame(w.GetExtent())
    w.Insert(frame)
    
    return w
}

func (w *TWindow) Draw(ctx *TDrawContext) {
    // Draw frame
    w.drawFrame(ctx)
    
    // Draw title
    if w.title != "" {
        titleX := (w.bounds.Width() - len(w.title) - 4) / 2
        ctx.Surface.WriteStr(ctx, titleX, 0, " "+w.title+" ", w.getTitleStyle())
    }
    
    // Draw children (interior)
    w.TGroupCore.Draw(ctx)
}

func (w *TWindow) HandleEvent(event *TEvent) bool {
    // Check for window-specific events
    if event.Type == EventMouseDown && event.Mouse.Pos.Y == 0 {
        if event.Mouse.Pos.X >= 2 && event.Mouse.Pos.X <= 4 {
            // Close button
            w.close()
            return true
        } else {
            // Title bar - start drag (no local loop!)
            if app := GetTProgram(); app != nil {
                app.dragState = &TDragState{
                    View:   w,
                    Offset: event.Mouse.Pos,
                }
            }
            return true
        }
    }
    
    return w.TGroupCore.HandleEvent(event)
}
```

### Pattern 4: TDialog (No Local Loop!)

```go
type TDialog struct {
    TWindow
}

func NewTDialog(bounds TRect, title string) *TDialog {
    d := &TDialog{
        TWindow: *NewTWindow(bounds, title),
    }
    // Dialogs aren't moveable or resizable
    d.flags &^= (WinMoveable | WinResizable)
    return d
}

// Usage - no blocking!
func ShowOptionsDialog(app *TProgram) {
    dlg := NewTDialog(TCenteredRect(40, 10), "Options")
    
    input := NewTInputLine(TRect{Min: TPoint{2, 2}, Max: TPoint{38, 3}}, 128)
    okBtn := NewTButton(TRect{Min: TPoint{10, 5}, Max: TPoint{18, 7}}, "OK", CmdOK)
    cancelBtn := NewTButton(TRect{Min: TPoint{22, 5}, Max: TPoint{34, 7}}, "Cancel", CmdCancel)
    
    dlg.Insert(input)
    dlg.Insert(okBtn)
    dlg.Insert(cancelBtn)
    
    // Non-blocking modal execution
    result := app.ExecuteModal(dlg)
    
    // Can do other things or wait
    go func() {
        if cmd := <-result; cmd == CmdOK {
            value := input.GetText()
            app.PostEvent(TEvent{
                Type: EventDataReady,
                Data: value,
            })
        }
    }()
}
```

## Implementation Checklist

### Phase 1: Foundation
- [ ] Basic types (TPoint, TRect, TEvent)
- [ ] TViewCore with embedding pattern
- [ ] TView interface
- [ ] TDrawContext and TDrawSurface
- [ ] Basic TProgram with single event loop

### Phase 2: Core Views
- [ ] TGroupCore for containers
- [ ] TDeskTop (root container)
- [ ] TWindow
- [ ] TFrame
- [ ] Simple views (TStaticText, TButton)

### Phase 3: State Machines
- [ ] Modal state management (no local loops!)
- [ ] Drag state management
- [ ] Menu state management
- [ ] Focus management

### Phase 4: Interactive Views
- [ ] TInputLine
- [ ] TScrollBar
- [ ] TListViewer
- [ ] TMenuBar and TMenuPopup
- [ ] TDialog

### Phase 5: Complex Views
- [ ] TEditor (the big one)
- [ ] TFileDialog
- [ ] TColorSelector

## Key Decisions Summary

### DO:
✅ Use embedding for "inheritance"  
✅ Use slices instead of linked lists  
✅ Use state machines instead of local event loops  
✅ Use interfaces for polymorphism  
✅ Return errors instead of exceptions  
✅ Use simple factory functions  
✅ Keep the architecture simple and synchronous  

### DON'T:
❌ Don't use concurrent event loops  
❌ Don't use channels for normal event flow  
❌ Don't over-engineer the DrawContext  
❌ Don't add complex dirty region tracking  
❌ Don't try to replicate C++ patterns exactly  

### CONSIDER:
🤔 Use goroutines ONLY for actual async operations (file I/O, network)  
🤔 Add event queue for thread-safe async events  
🤔 Minimal DrawContext (just what's needed for coordinate transform)  

## Benefits of This Approach

1. **Simpler than the original** - One event loop, no nesting
2. **More flexible** - Can update UI from goroutines, show progress, etc.
3. **Idiomatic Go** - Uses composition, interfaces, and channels appropriately
4. **Same user experience** - Behaves exactly like Turbo Vision
5. **Easier to test** - Can inject events, no hidden state
6. **Easier to debug** - Single event flow, clear state

## Example: Complete TButton Implementation

```go
package tvision

import (
    "strings"
    "unicode"
)

type TButton struct {
    TViewCore
    title    string
    command  TCommand
    shortcut rune  // Extracted from title
}

func NewTButton(bounds TRect, title string, cmd TCommand) *TButton {
    b := &TButton{
        TViewCore: TViewCore{
            bounds: bounds,
            state:  StateVisible,
        },
        title:   title,
        command: cmd,
    }
    
    // Extract shortcut from title (e.g., "~O~K" -> 'O')
    if idx := strings.Index(title, "~"); idx >= 0 && idx+1 < len(title) {
        b.shortcut = unicode.ToUpper(rune(title[idx+1]))
    }
    
    return b
}

func (b *TButton) Draw(ctx *TDrawContext) {
    disabled := b.state&StateDisabled != 0
    focused := b.state&StateFocused != 0
    
    style := b.getStyle(disabled, focused)
    
    // Draw button with padding
    text := " " + b.cleanTitle() + " "
    ctx.Surface.WriteStr(ctx, 0, 0, text, style)
}

func (b *TButton) HandleEvent(event *TEvent) bool {
    if b.state&StateDisabled != 0 {
        return false
    }
    
    switch event.Type {
    case EventMouseDown:
        if event.Mouse.Button == MouseLeft {
            b.SetState(StateFocused, true)
            b.press()
            return true
        }
        
    case EventKeyDown:
        // Check shortcut
        if b.shortcut != 0 && 
           unicode.ToUpper(event.Key.Rune) == b.shortcut &&
           event.Key.Modifiers&ModAlt != 0 {
            b.press()
            return true
        }
        
        // Space or Enter when focused
        if b.state&StateFocused != 0 {
            if event.Key.Code == KeySpace || event.Key.Code == KeyEnter {
                b.press()
                return true
            }
        }
    }
    
    return b.TViewCore.HandleEvent(event)
}

func (b *TButton) press() {
    // Visual feedback
    b.SetState(StateSelected, true)
    
    // Post command after short delay for visual feedback
    go func() {
        time.Sleep(100 * time.Millisecond)
        
        if app := GetTProgram(); app != nil {
            app.PostCommand(b.command)
            app.PostEvent(TEvent{
                Type:   EventStateChange,
                Target: b,
            })
        }
    }()
}

func (b *TButton) cleanTitle() string {
    // Remove ~ markers
    return strings.ReplaceAll(b.title, "~", "")
}

func (b *TButton) getStyle(disabled, focused bool) TStyle {
    if disabled {
        return StyleButtonDisabled
    }
    if focused {
        return StyleButtonFocused
    }
    return StyleButtonNormal
}
```

## Conclusion

This approach gives us the best of both worlds:
- The elegant simplicity of the original Turbo Vision design
- The power and idioms of modern Go
- Improved architecture with state machines instead of local loops
- Clean, testable, maintainable code

The key is not to over-engineer. Turbo Vision's design is proven and elegant. We're just expressing it in Go's syntax while fixing the few architectural issues (like local event loops) that have become apparent over the decades.