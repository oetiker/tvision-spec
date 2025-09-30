# TVision Go Port - Architecture Decisions

## Core Architecture (2025-09-26)

### TProgram Refactoring: Interface + Helper Pattern

**Decision**: Removed `TProgram` struct entirely, converted to interface-based design matching TView/TGroup pattern.

**Before**:
```go
type TProgram struct {
    TProgramCore
}

type TApplication struct {
    *TProgram  // Pointer embedding
}
```

**After**:
```go
// TProgram interface in interfaces.go
type TProgram interface {
    TGroup
    GetMenuBar() *TMenuBar
    GetStatusLine() *TStatusLine
    GetDeskTop() *TDeskTop
}

// TProgramCore with helper methods
type TProgramCore struct {
    TGroupCore
    // ...
}

func (p *TProgramCore) executeHelper(actual TProgram) { /* ... */ }
func (p *TProgramCore) runHelper(actual TProgram) { /* ... */ }

// TApplication embeds by value
type TApplication struct {
    TProgramCore  // Value embedding, not pointer
}
```

**Rationale**:
1. **Consistency**: Matches established TViewCore/TGroupCore pattern
2. **Polymorphism**: Interface allows proper method dispatch (fixes Go's lack of virtual methods)
3. **C++ Alignment**: Maps exactly to C++ TView→TGroup→TProgram→TApplication hierarchy
4. **Go Enhancement**: Instance fields instead of C++ static globals (StatusLine, DeskTop, MenuBar)

**Architecture Validation**: Code-searcher analysis rated this:
- ✅ Perfect C++ hierarchy mapping (10/10)
- ⭐ Superior component ownership (12/10) - no globals
- ✅ Initialization pattern preserved (10/10)
- Overall: "Architecturally superior to the original C++ while maintaining perfect compatibility"

**Reference**: See CLAUDE-patterns.md for helper pattern details.

---

## Event Routing Architecture (2025-09-26)

### Keyboard Event Flow: TApplication → Desktop → Focused Control

**Decision**: TProgramCore MUST route EvKeyDown events to desktop hierarchy after handling program-level shortcuts (Alt+numbers).

**Implementation** (`tprogram_core.go` lines 1071-1080):
```go
// After Alt+number handling...

// Route other EvKeyDown events to desktop hierarchy
// WHY: Keyboard events should reach focused controls (buttons, inputs, etc.)
// This matches C++ TProgram behavior where unhandled events flow to children
if p.deskTop != nil {
    LogDebug("TProgram.HandleEvent: Routing EvKeyDown to desktop")
    if p.deskTop.HandleEvent(event) {
        return true
    }
}
```

**Event Flow Chain**:
1. **TApplication.HandleEvent** - Entry point
2. **TProgramCore.handleEventHelper** - Handles program-level shortcuts (Alt+1-9, Alt+0)
3. **→ Routes to TDeskTop** - If not program-level shortcut
4. **TDeskTop → TWindow** - Desktop routes to active window
5. **TWindow → TGroupCore** - Window routes to focused child
6. **TGroupCore → Focused TButton** - Group routes to current (focused) view
7. **TButton.HandleEvent** - Button checks focus + key, activates if Enter

**Key Principle**: Each level handles its own shortcuts/commands, then delegates to children.

**C++ Alignment**: Matches TProgram::handleEvent() behavior where unhandled keyboard events propagate to children.

**Bug Fixed**: Previously TProgramCore returned `false` for non-Alt+number keys, preventing events from reaching focused controls. See CLAUDE-troubleshooting.md "Button Not Receiving Enter Key Events (FIXED)".

---

## Component Ownership (Go Enhancement)

**Decision**: Use instance fields instead of C++ static members.

**C++ Original**:
```cpp
class TProgram : public TGroup {
    static TStatusLine *statusLine;  // Static global
    static TMenuBar *menuBar;         // Static global
    static TDeskTop *deskTop;         // Static global
};
```

**Go Port**:
```go
type TProgramCore struct {
    TGroupCore
    statusLine *TStatusLine  // Instance field
    menuBar    *TMenuBar     // Instance field
    deskTop    *TDeskTop     // Instance field
}
```

**Benefits**:
1. **Multi-instance support**: Can run multiple TApplications simultaneously
2. **No global state**: Easier testing, no cross-contamination
3. **Thread-safe**: Each instance isolated
4. **Modern Go**: Idiomatic design

**Trade-off**: Slightly more memory per instance, but negligible for typical use.

---

## Boilerplate Generation Strategy

**Decision**: All interface method boilerplate in `_gen.go` files, generated via `go generate`.

**Principle**: "If it's in the main file, it's custom. Otherwise, it's generated."

**Process**:
1. Define templates in core type comments (e.g., `tview_core.go`)
2. Run `go generate` in `/tvision/` directory
3. Generator (`gen_boilerplate_auto.go`) creates `*_gen.go` files
4. Generator skips methods already in main file (custom implementations)

**Why**:
- Eliminates ~3000+ lines of repetitive code
- Clear separation: main file = logic, gen file = boilerplate
- Easy to customize: just add method to main file, regenerate
- Type-safe: Compiler checks interface compliance

**Reference**: See CLAUDE-patterns.md "Boilerplate Generation System".

---

## Helper Method Pattern (Core Design)

**Decision**: Use helper methods with `actual` parameter for polymorphic dispatch.

**Problem**: Go embedding passes embedded type as receiver, not containing type.
```go
type TWindow struct {
    TGroupCore
}

// When TWindow.DrawView() calls embedded method, receiver is TGroupCore, not TWindow!
```

**Solution**: Explicit helper pattern
```go
// In core type
func (g *TGroupCore) drawViewHelper(actual TGroup) {
    // Calls methods on 'actual' for correct polymorphism
}

// In concrete type (generated)
func (w *TWindow) DrawView() {
    w.drawViewHelper(w)  // Pass self as actual
}
```

**Benefits**:
- Correct polymorphic behavior
- Matches C++ virtual method dispatch
- Clear intent: "actual" parameter signals polymorphism
- Type-safe: Compiler enforces interface

**Reference**: See CLAUDE-patterns.md "Helper Method Pattern".

---

## Visual Testing Framework

**Decision**: Snapshot-based visual regression testing for TUI rendering.

**Structure**:
- Tests in `*_visual_test.go` files
- Snapshots in `testname.snapshots/` directories
- Expected snapshots in main directory
- Failed snapshots in `failures/` subdirectory
- YAML format with text layer, style layer, and metadata

**Benefits**:
1. **Pixel-perfect validation**: Catches visual regressions
2. **Human-readable**: YAML with visual representation
3. **Version control**: Snapshots committed, changes visible in diffs
4. **Debug-friendly**: Can inspect exact visual output

**Debug Command**:
```bash
env TVISION_DEBUG=1 go test ./tvision -v -run TestName -timeout 10s
```

**Update Command**:
```bash
go test ./tvision -run TestName -update-snapshots
```

**Reference**: See CLAUDE-visual-testing-sync.md for synchronization architecture.

---

## Circular Linked List (C++ Fidelity)

**Decision**: Maintain exact C++ circular singly-linked list structure.

**Structure**:
- Only `next` pointers (no `prev` pointers)
- `last` pointer to last inserted view (top of z-order)
- Circular: `last.next == first`
- PrevView() requires O(n) traversal (matches C++)

**Key Operations**:
- **Insert**: Add to end (becomes topmost in z-order)
- **Remove**: Find predecessor, bridge gap (O(n))
- **Iterate**: Forward from first to last for mouse events

**Why Not Doubly-Linked?**
- C++ fidelity: Matches original TurboVision exactly
- Performance: Same big-O as C++ (O(n) for PrevView)
- Simplicity: Fewer pointers to maintain
- Compatibility: Algorithms match C++ behavior

**Reference**: See CLAUDE-patterns.md "Circular Linked List Management".

---

## Multi-Level Boilerplate & Pattern-Based Generator (2025-09-26)

**Decision**: Extended boilerplate system to handle deep inheritance chains (3+ levels) with pattern-based template detection.

### Problem
Types like `TFileDialog → TDialog → TWindow → TGroupCore` lost type information in generated boilerplate, causing:
- Infinite loops when navigating circular view lists
- Wrong receiver passed to helper methods
- Hangs in visual tests

### Solution

**1. Automatic Inheritance Chain Building**:
- Generator uses **first embedded field** to detect parent type
- Builds full chain: `TFileDialog → TDialog → TWindow → TGroupCore`
- Generates navigation paths: `fd.TDialog.TWindow.TGroupCore.helperMethod(fd)`
- Always preserves actual concrete type through entire chain

**2. Pattern-Based Template Detection** (Zero Hardcoding):
- Changed: `extractCoreTemplates()` → `extractAllTemplates()`
- Scans **ALL .go files**, not just `*_core.go`
- ANY type with `// boilerplate:MethodName` comments defines templates
- Template-defining types are automatically skipped during generation
- No hardcoded type names anywhere in generator

**3. Method Name Conflict Resolution**:
- Go lacks method overloading (unlike C++)
- `TOutline` needs both node ops (`GetNext(*TNode)`) and view ops (`NextView()`)
- Solution: Add "Node" suffix to all node methods
- Examples: `GetNextNode()`, `GetChildNode()`, `GetNodeText()`, `AdjustNode()`

### Implementation

**Generated Code Example**:
```go
// TFileDialog - preserves 'fd' through 3-level chain
func (fd *TFileDialog) SetState(flags StateFlags, enable bool) {
    fd.TDialog.TWindow.TGroupCore.setStateGroupHelper(fd, flags, enable)
}

// TDialog - navigates through 2 levels
func (d *TDialog) SetState(flags StateFlags, enable bool) {
    d.TWindow.TGroupCore.setStateGroupHelper(d, flags, enable)
}

// TWindow - can override helper for window-specific logic
func (w *TWindow) setStateHelper(actual TView, flags StateFlags, enable bool) {
    w.TGroupCore.setStateGroupHelper(actual, flags, enable)
    // Window-specific: sync frame state
    if (flags & SfSelected) != 0 && w.Frame != nil {
        w.Frame.SetState(SfActive, enable)
    }
}
```

**Generator Logic**:
```go
// Discover template-defining types by scanning for markers
func extractAllTemplates() (map[string]*CoreTemplates, error) {
    // Scans ALL .go files for // boilerplate: markers
    // Returns map of typeName → templates
}

// Skip template-defining types (they're incomplete by design)
if _, isTemplateDefiner := coreTemplates[typeSpec.Name.Name]; isTemplateDefiner {
    return true  // Skip generation
}

// Build chain using first embedded field
func buildInheritanceChain(typeName string, typeMap map[string]*TypeInfo,
                          typeAliases map[string]string) []InheritanceLink {
    // Walks up from type using first embedded field
    // Handles type aliases (TDialog → TBaseDialog)
    // Returns full path to core type
}
```

### Benefits
- ✅ **Type safety**: Actual type preserved through entire chain
- ✅ **Zero hardcoding**: No type names in generator logic
- ✅ **Extensible**: Can add template-defining types anywhere
- ✅ **Self-documenting**: `// boilerplate:` marks template definers
- ✅ **C++ fidelity**: Maintains inheritance semantics
- ✅ **Go adaptation**: Handles language constraints (no overloading)

### Trade-offs
- **Verbose navigation**: `fd.TDialog.TWindow.TGroupCore.helper()` is explicit but long
- **Convention-dependent**: Relies on first embedded field being parent type
- **Alternative considered**: Could use method promotion for shorter paths, but explicit is clearer for debugging

**Reference**: See CLAUDE-patterns.md "Multi-Level Inheritance Chains" and "Pattern-Based Template Detection".

---

## Tool Preferences

**Decision**: Use modern, fast alternatives to traditional Unix tools.

**Preferred Tools**:
- `rg` (ripgrep) instead of `grep`
- `fdfind` instead of `find`
- `perl` one-liners instead of complex shell scripts
- Internal Read/Write tools instead of `cat`/redirects

**Why**:
- **Faster**: ripgrep is 10-100x faster than grep
- **Better defaults**: Modern tools have sensible defaults
- **Cleaner**: Avoid shell quoting/escaping issues
- **Consistent**: Internal tools work across platforms

**Examples**:
```bash
# Search files
rg "pattern"                    # NOT: grep -r "pattern"

# Find files
fdfind "name"                   # NOT: find . -name "name"

# List files
rg --files                      # NOT: find . -type f
fdfind . -t f                   # OR this

# Transform
perl -pe 's/old/new/'          # NOT: sed 's/old/new/'
```

---

## Summary

These architectural decisions establish:
1. **C++ Fidelity**: Core algorithms match original TurboVision
2. **Go Idioms**: Interfaces, embedding, channels where appropriate
3. **Modern Enhancements**: No globals, async I/O, visual testing, Unicode
4. **Maintainability**: Generated boilerplate, clear patterns, comprehensive testing

The result is a Go port that is both faithful to the C++ original and idiomatic Go code.