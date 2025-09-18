# Design Pattern Catalog

Standard C++ to Go translation patterns used in the TVision port.

---

## Pattern 1: Virtual Dispatch to Interface

**ID**: `virtual-to-interface`
**Frequency**: Very Common

### C++ Pattern
```cpp
class TView {
public:
    virtual void draw() = 0;
    virtual void handleEvent(TEvent& event);
};

class TButton : public TView {
public:
    void draw() override;
    void handleEvent(TEvent& event) override;
};
```

### Go Pattern
```go
type View interface {
    Draw()
    HandleEvent(event *Event)
}

type Button struct {
    ViewCore // embedded struct for shared behavior
}

func (b *Button) Draw() {
    // implementation
}

func (b *Button) HandleEvent(event *Event) {
    // implementation
}
```

### Usage Guidelines
- Pure virtual functions → Interface methods
- Virtual functions with default implementation → Embedded struct with methods
- Override keyword → Simply implement the interface method

---

## Pattern 2: Helper Function Pattern

**ID**: `method-to-helper`
**Frequency**: Common

### C++ Pattern
```cpp
class TView {
public:
    void draw() {
        // drawing logic
    }
};
```

### Go Pattern
```go
type View struct {
    // fields
}

func DrawView(v *View) {
    // drawing logic
}
```

### Usage Guidelines
- Use for operations that could apply to multiple types
- Keeps structs focused on data
- Enables more functional programming style

---

## Pattern 3: RAII to Defer

**ID**: `raii-to-defer`
**Frequency**: Common

### C++ Pattern
```cpp
{
    ResourceLock lock(resource);
    // use resource
} // automatically released
```

### Go Pattern
```go
resource.Lock()
defer resource.Unlock()
// use resource
```

### Usage Guidelines
- Destructor cleanup → defer statement
- Stack unwinding → defer execution order
- Resource management → explicit defer

---

## Pattern 4: Templates to Interfaces

**ID**: `template-to-interface`
**Frequency**: Moderate

### C++ Pattern
```cpp
template<typename T>
class Container {
    T* items;
public:
    void add(T item);
};
```

### Go Pattern
```go
type Container struct {
    items []interface{}
}

func (c *Container) Add(item interface{}) {
    c.items = append(c.items, item)
}

// Or with generics (Go 1.18+)
type Container[T any] struct {
    items []T
}

func (c *Container[T]) Add(item T) {
    c.items = append(c.items, item)
}
```

### Usage Guidelines
- Simple templates → interface{}
- Complex templates → Go generics
- Type constraints → interface definitions

---

## Pattern 5: Inheritance to Embedding

**ID**: `inheritance-to-embedding`
**Frequency**: Very Common

### C++ Pattern
```cpp
class TWindow : public TView {
protected:
    int width, height;
public:
    TWindow() : TView() {}
};
```

### Go Pattern
```go
type Window struct {
    View // embedded
    width, height int
}
```

### Usage Guidelines
- Base class → Embedded struct
- Protected members → Exported fields in embedded struct
- Constructor chaining → Composite literal initialization

---

## Pattern 6: Friend Classes to Package Privacy

**ID**: `friend-to-package`
**Frequency**: Rare

### C++ Pattern
```cpp
class A {
    friend class B;
private:
    int secret;
};
```

### Go Pattern
```go
// In same package
type A struct {
    secret int // unexported, but accessible within package
}

type B struct {
    // can access A.secret
}
```

### Usage Guidelines
- Friend access → Same package placement
- Private with friends → Package-private (unexported)

---

## Pattern 7: Operator Overloading to Methods

**ID**: `operator-to-method`
**Frequency**: Moderate

### C++ Pattern
```cpp
class Point {
public:
    Point operator+(const Point& other);
    bool operator==(const Point& other);
};
```

### Go Pattern
```go
type Point struct {
    X, Y int
}

func (p Point) Add(other Point) Point {
    return Point{X: p.X + other.X, Y: p.Y + other.Y}
}

func (p Point) Equals(other Point) bool {
    return p.X == other.X && p.Y == other.Y
}
```

### Usage Guidelines
- Arithmetic operators → Named methods (Add, Subtract, etc.)
- Comparison operators → Equals, LessThan, etc.
- Assignment operators → Set methods

---

## Pattern 8: Callbacks to Channels

**ID**: `callback-to-channel`
**Frequency**: Common (in event systems)

### C++ Pattern
```cpp
typedef void (*EventCallback)(TEvent&);

class EventManager {
    vector<EventCallback> callbacks;
public:
    void registerCallback(EventCallback cb);
    void fireEvent(TEvent& e);
};
```

### Go Pattern
```go
type EventManager struct {
    eventChan chan *Event
}

func (em *EventManager) Start() {
    go func() {
        for event := range em.eventChan {
            // process event
        }
    }()
}

func (em *EventManager) SendEvent(e *Event) {
    em.eventChan <- e
}
```

### Usage Guidelines
- Callback functions → Channel communication
- Event loops → Goroutine with channel select
- Synchronous callbacks → Synchronous channel operations

---

## Pattern 9: Static Methods to Package Functions

**ID**: `static-to-package`
**Frequency**: Common

### C++ Pattern
```cpp
class Utils {
public:
    static int calculate(int a, int b);
};
```

### Go Pattern
```go
// In utils package
func Calculate(a, b int) int {
    // implementation
}
```

### Usage Guidelines
- Static methods → Package-level functions
- Utility classes → Utility packages
- Class-level constants → Package-level constants

---

## Pattern 10: Enums to Constants

**ID**: `enum-to-const`
**Frequency**: Very Common

### C++ Pattern
```cpp
enum Color {
    RED = 1,
    GREEN = 2,
    BLUE = 3
};
```

### Go Pattern
```go
type Color int

const (
    Red Color = iota + 1
    Green
    Blue
)
```

### Usage Guidelines
- enum → Custom type with const
- enum values → iota for auto-increment
- enum class → Type-safe constants

---

## Pattern Application Checklist

When applying patterns, verify:

1. **Consistency**: Is the same pattern used for similar cases?
2. **Idiomatic**: Does it follow Go best practices?
3. **Maintainability**: Is the resulting code clear and maintainable?
4. **Performance**: Does the translation maintain performance characteristics?
5. **Correctness**: Does it preserve the original logic and behavior?

---

## Pattern 11: Global State to Package Variables

**ID**: `global-to-package`
**Frequency**: Moderate

### C++ Pattern
```cpp
// Scattered across multiple files
class TProgram {
    static int appPalette;
};

class TView {
    static Boolean showMarkers;
};

// Global variables
TPoint shadowSize;
```

### Go Pattern
```go
// Consolidated in globals.go
package tvision

var (
    AppPalette   int
    ShowMarkers  bool
    ShadowSize   TPoint
)

func InitDisplayMode() {
    // Initialize all globals consistently
}
```

### Usage Guidelines
- Consolidate related globals into package-level variables
- Provide explicit initialization functions
- Use exported names for public access
- Group related globals together

---

## Pattern 12: Bitset to Map

**ID**: `bitset-to-map`
**Frequency**: Rare

### C++ Pattern
```cpp
class TCommandSet {
    uchar cmds[32];           // 32 bytes = 256 bits
    int loc(int cmd) { return cmd / 8; }
    int mask(int cmd) { return masks[cmd & 0x07]; }
public:
    Boolean has(int cmd) {
        return (cmds[loc(cmd)] & mask(cmd)) != 0;
    }
};
```

### Go Pattern
```go
type TCommandSet struct {
    commands map[uint16]bool
}

func (cs *TCommandSet) Has(cmd uint16) bool {
    return cs.commands[cmd]
}
```

### Usage Guidelines
- Replace complex bitset operations with Go maps
- Trade memory for simplicity and clarity
- Use maps for sparse sets, consider bit operations for dense sets
- Maintain same API semantics

---

## Pattern 13: Builder Pattern for Complex Construction

**ID**: `constructor-to-builder`
**Frequency**: Rare (Go-specific enhancement)

### C++ Pattern
```cpp
TMenuBar *menuBar = new TMenuBar(bounds,
    *new TSubMenu("~F~ile", kbAltF) +
        *new TMenuItem("~N~ew", cmNew, kbCtrlN) +
        *new TMenuItem("~O~pen", cmOpen, kbF3) +
        newLine() +
        *new TMenuItem("E~x~it", cmQuit, kbAltX)
);
```

### Go Pattern
```go
menu := NewMenuBuilder().
    AddItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "Ctrl+N").
    AddItem("~O~pen...", CmOpen, KbF3, HcNoContext, "F3").
    AddSeparator().
    AddItem("E~x~it", CmQuit, KbAltX, HcNoContext, "Alt+X").
    Build()
```

### Usage Guidelines
- Use for complex nested object construction
- Provide fluent interface with method chaining
- Return builder for chaining, final object from Build()
- Consider for menu construction, dialog setup, etc.

---

## Pattern 14: Union Replacement with Struct Fields

**ID**: `union-to-struct`
**Frequency**: Common

### C++ Pattern
```cpp
struct TEvent {
    ushort what;
    union {
        MouseEventType mouse;
        KeyDownEvent keyDown;
        MessageEvent message;
    };
};
```

### Go Pattern
```go
type TEvent struct {
    What    uint16
    Mouse   MouseEvent
    KeyDown KeyDownEvent
    Message MessageEvent
}

func (e *TEvent) IsMouseEvent() bool {
    return e.What & EvMouse != 0
}
```

### Usage Guidelines
- Replace C unions with struct containing all field types
- Add type checking methods for safe field access
- Unused fields will be zero-valued (no memory waste concern)
- Use factory functions for type-safe construction

---

## Pattern 15: Modal Execution with Capture Stack

**ID**: `modal-loop-to-capture`
**Frequency**: Rare (specific to TVision)

### C++ Pattern
```cpp
ushort TDialog::execView() {
    // Local event loop blocks until dialog closes
    while (!finished) {
        getEvent(event);
        handleEvent(event);
    }
    return result;
}
```

### Go Pattern
```go
type TDialogCaptureHandler struct {
    dialog     *TDialog
    resultChan chan CommandCode
}

func (h *TDialogCaptureHandler) HandleEvent(event *TEvent) bool {
    // Non-blocking event interception
    if shouldClose(event) {
        h.EndModal(event.Message.Command)
        return true
    }
    return false
}
```

### Usage Guidelines
- Replace blocking loops with capture handlers
- Use channels for result communication
- Maintain event processing priorities
- Enable concurrent operation

---

## Pattern 16: Helper Functions for Interface Dispatch

**ID**: `helper-dispatch`
**Frequency**: Very Common (critical for Go port)

### C++ Pattern
```cpp
TButton *button = new TButton();
button->draw();  // Calls TButton::draw() via vtable
```

### Go Pattern
```go
type TButton struct {
    TViewCore
}

func (b *TButton) Draw() { /* implementation */ }

// CRITICAL: Use helper function for correct dispatch
func DrawView(v TView) {
    if v != nil && v.GetState(SfExposed) {
        v.Draw()  // Interface dispatch to correct method
    }
}

// Usage:
DrawView(button)  // NOT button.Draw() or button.TViewCore.Draw()
```

### Usage Guidelines
- Always use helper functions for polymorphic operations
- Ensures correct interface method dispatch
- Prevents calling embedded struct methods instead of interface methods
- Critical pattern for maintaining C++ virtual method behavior

---

## Pattern 17: Type-Safe Constants with Aliases

**ID**: `constants-to-typed`
**Frequency**: Very Common

### C++ Pattern
```cpp
const int sfVisible = 0x001;
const int sfActive  = 0x002;

void setState(ushort state, Boolean enable);
```

### Go Pattern
```go
type StateFlags = uint16

const (
    SfVisible StateFlags = 0x001
    SfActive  StateFlags = 0x002
)

func (v *TViewCore) SetState(flags StateFlags, enable bool) {
    // Type-safe flag operations
}
```

### Usage Guidelines
- Define semantic type aliases for different constant categories
- Group related constants with their type
- Use explicit types in function signatures
- Prevents mixing of different flag types

---

## Pattern 18: Coordinate System Preservation

**ID**: `geometry-preservation`
**Frequency**: Very Common

### C++ Pattern
```cpp
class TPoint {
    int x, y;
public:
    TPoint operator+(const TPoint& other);
    Boolean operator==(const TPoint& other);
};
```

### Go Pattern
```go
type TPoint struct {
    X, Y int
}

func (p TPoint) Add(other TPoint) TPoint {
    return TPoint{X: p.X + other.X, Y: p.Y + other.Y}
}

func (p TPoint) Equals(other TPoint) bool {
    return p.X == other.X && p.Y == other.Y
}
```

### Usage Guidelines
- Preserve identical coordinate system semantics
- Use value receivers for immutable operations
- Use pointer receivers for mutating operations
- Maintain same mathematical behavior exactly

---

## Pattern 19: Platform Abstraction Interface

**ID**: `platform-abstraction`
**Frequency**: Moderate

### C++ Pattern
```cpp
// Platform-specific implementations
#ifdef __DOS__
    // DOS screen access
#elif defined(_WIN32)
    // Windows console API
#endif
```

### Go Pattern
```go
type TerminalInterface interface {
    Init() error
    SetCell(x, y int, ch rune, attr TColorAttr)
    Refresh()
    GetSize() (int, int)
}

// Platform-specific implementations satisfy interface
var Screen TerminalInterface = &TcellTerminal{}
```

### Usage Guidelines
- Define clean interfaces for platform-dependent operations
- Use dependency injection or global interface variables
- Implement for each target platform
- Enable testing with mock implementations

---

## Pattern 20: Consolidation and Organization

**ID**: `consolidation-pattern`
**Frequency**: Common

### C++ Pattern
```cpp
// Constants scattered across multiple headers
// views.h: command constants
// system.h: event constants
// dialogs.h: dialog constants
// tkeys.h: keyboard constants
```

### Go Pattern
```go
// Single consolidated constants.go file
package tvision

// Command codes (lines 10-45)
const (
    CmValid   uint16 = 0
    CmQuit    uint16 = 1
    // ...
)

// State flags (lines 89-103)
const (
    SfVisible StateFlags = 0x001
    SfActive  StateFlags = 0x002
    // ...
)

// Event codes (lines 200-220)
const (
    EvMouseDown EventType = 0x0001
    EvKeyboard  EventType = 0x0002
    // ...
)
```

### Usage Guidelines
- Consolidate related definitions into single files
- Use clear section headers and comments
- Group by functionality rather than historical organization
- Improve maintainability and discoverability

---

## Enhanced Pattern Application Checklist

When applying patterns, verify:

1. **Consistency**: Is the same pattern used for similar cases?
2. **Idiomatic**: Does it follow Go best practices?
3. **Maintainability**: Is the resulting code clear and maintainable?
4. **Performance**: Does the translation maintain performance characteristics?
5. **Correctness**: Does it preserve the original logic and behavior?
6. **Interface Dispatch**: Are helper functions used for polymorphic operations?
7. **Type Safety**: Are strongly typed constants and flags used consistently?
8. **Platform Independence**: Are platform-specific concerns properly abstracted?
9. **Resource Management**: Are resources properly managed with Go patterns?
10. **Error Handling**: Are Go error handling patterns applied consistently?

---

## Enhanced Anti-Patterns to Avoid

1. **Literal Translation**: Don't translate C++ line-by-line
2. **Excessive Interfaces**: Don't create interfaces for single implementations
3. **Pointer Overuse**: Use values where appropriate in Go
4. **Ignoring Channels**: Don't replicate complex threading with mutexes when channels would be clearer
5. **Deep Embedding**: Avoid deeply nested struct embedding
6. **Direct Embedded Method Calls**: Never call embedded struct methods directly - use helper functions
7. **Mixed Flag Types**: Don't mix different types of flags (StateFlags, OptionFlags, etc.)
8. **Platform Assumptions**: Don't assume DOS/Windows-specific behavior in Go
9. **Manual Memory Management**: Don't try to replicate C++ memory patterns in Go
10. **Blocking Event Loops**: Use capture handlers and channels instead of blocking loops

---

*Pattern Catalog Version 2.0*