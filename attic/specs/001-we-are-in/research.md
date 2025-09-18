# Research Document: TVision Go Port Idiomatic Migration

## Overview
This document consolidates research findings for migrating the TVision Go port from non-idiomatic patterns to idiomatic Go patterns.

## Key Decisions

### 1. Self Pointer Elimination Strategy
**Decision**: Replace TBaseView/TBaseGroup with TViewCore/TGroupCore using value embedding
**Rationale**: 
- Value embedding is the idiomatic Go approach for composition
- Eliminates manual Self pointer management
- Reduces error-prone SetSelf() calls
- Simplifies constructor patterns
**Alternatives considered**:
- Keep pointer embedding: Rejected - still requires Self management
- Interface-only approach: Rejected - loses shared implementation benefits

### 2. Event Loop Architecture
**Decision**: Single main event loop with generic capture stack
**Rationale**:
- Eliminates blocking local event loops
- Supports all capture scenarios (modals, menus, drag) with one mechanism
- Natural support for nested captures
- Simpler than multiple state machines
**Alternatives considered**:
- Keep multiple event loops: Rejected - not idiomatic Go, complex state management
- Separate state machines per feature: Rejected - more complex than generic stack

### 3. Event Capture Implementation
**Decision**: Stack-based capture with top-priority routing
**Rationale**:
- Simple push/pop semantics
- Clear precedence (top of stack gets events first)
- Easy cleanup when views are removed
- Supports filtering (keyboard-only, mouse-only, etc.)
**Alternatives considered**:
- Priority queue: Rejected - unnecessarily complex
- Observer pattern: Rejected - doesn't guarantee exclusive capture

### 4. Migration Approach
**Decision**: Phased migration with reversibility at each step
**Rationale**:
- Minimizes risk of breaking changes
- Allows validation at each phase
- Can rollback if issues discovered
- Maintains working system throughout
**Alternatives considered**:
- Big bang rewrite: Rejected - too risky for large codebase
- Parallel implementation: Rejected - doubles maintenance burden

## Technical Patterns

### Go Interface Implementation Pattern
```go
// Before (with Self)
type TButton struct {
    *TBaseView  // Pointer embedding
}
func (b *TButton) Draw() { /* uses b.Self */ }

// After (idiomatic)
type TButton struct {
    TViewCore  // Value embedding
}
func (b *TButton) Draw() { /* direct implementation */ }
```

### Event Capture Pattern (with Go 1.23+ generics)
```go
// Generic capture stack for type safety
type CaptureStack[T TView] struct {
    items []T
}

func (s *CaptureStack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *CaptureStack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

// Event capture with filtering
type EventCapture struct {
    View TView
    Mode CaptureMode  // All, KeyboardOnly, MouseOnly
}

// Simple stack operations
func (app *TProgram) PushCapture(view TView)
func (app *TProgram) PopCapture()
```

### Modal Dialog Pattern (Channel-based)
```go
// Modal dialogs return channels for async operation
func (p *TProgram) ExecuteDialog(dialog TView, data interface{}) <-chan CommandCode {
    // Setup dialog
    p.DeskTop.Insert(dialog)
    dialog.SetState(SfModal, true)
    
    // Create handler with result channel
    handler := NewModalDialogHandler(dialog, p)
    
    // Push onto capture stack
    p.PushCapture(dialog)
    p.PushCapture(handler)
    
    // Return channel immediately (no blocking)
    return handler.Result()
}

// Usage patterns:
// 1. Simple blocking wait:
result := <-p.ExecuteDialog(dialog, nil)

// 2. Select with timeout:
select {
case result := <-p.ExecuteDialog(dialog, nil):
    handleResult(result)
case <-time.After(30 * time.Second):
    handleTimeout()
}

// 3. Non-blocking check:
resultChan := p.ExecuteDialog(dialog, nil)
// Continue with other work...
// Later check if dialog completed:
select {
case result := <-resultChan:
    handleResult(result)
default:
    // Dialog still open
}
```

### View Hierarchy Pattern
```go
// Core types with value semantics
type TViewCore struct {
    bounds    TRect
    state     ViewState
    parent    TView  // Interface reference
}

type TGroupCore struct {
    TViewCore         // Embedded value
    children  []TView // Slice instead of linked list
}
```

## Implementation Risks & Mitigations

### Risk: Method Set Changes
**Impact**: Embedding values vs pointers changes method sets
**Mitigation**: 
- Ensure all interface methods have pointer receivers
- Test interface satisfaction at compile time
- Use `var _ TView = (*TButton)(nil)` assertions

### Risk: Initialization Order
**Impact**: Value embedding requires different initialization
**Mitigation**:
- Clear constructor patterns in documentation
- Consistent initialization order across components
- Compiler catches uninitialized fields

### Risk: Event Capture Leaks
**Impact**: Views removed while holding capture
**Mitigation**:
- Automatic cleanup in view removal code
- Capture stack validation on each operation
- Debug logging for capture stack changes

## Performance Considerations

### Memory Usage
- Value embedding reduces allocations (one per component vs two)
- Slice-based children more cache-friendly than linked lists
- Stack-based captures have minimal overhead

### Event Routing
- Single dispatch path (no Self indirection)
- Direct method calls instead of virtual dispatch
- Capture stack check is O(1) for top capture

## Testing Strategy

### Phase Validation
1. Create parallel test suite before migration
2. Run tests after each component migration
3. Visual tests ensure UI behavior unchanged
4. Performance benchmarks track any regression

### Capture Stack Testing
- Unit tests for push/pop operations
- Integration tests for nested captures
- Edge case tests for removal during capture
- Stress tests for deep capture nesting

## Documentation Updates

### API Documentation
- Update all constructor examples
- Remove Self/SetSelf references
- Add capture stack usage examples
- Migration guide for external users

### Internal Documentation
- Architecture diagrams for new structure
- Event flow diagrams with capture stack
- Component hierarchy documentation
- Debug/troubleshooting guides

## Conclusion

The migration to idiomatic Go patterns will:
1. Simplify the codebase significantly
2. Reduce error-prone manual pointer management
3. Provide a more flexible event handling system
4. Align with Go community best practices

All technical unknowns have been resolved through this research phase.