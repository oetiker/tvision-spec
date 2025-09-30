# Visual Testing Synchronization Architecture

## Problem Statement

Visual testing needs to know when the application has finished processing user input and all resulting screen updates are complete. Current issues:
- Arbitrary sleep times are unreliable
- Competing event loops cause race conditions
- No way to detect when event cascades complete
- Button animations use blocking `time.Sleep()`
- Tests capture screens mid-redraw

## Solution: Pending Visual Update Registry

Components manage their own animations internally but register pending visual updates with the event system. This enables accurate testing synchronization without complex event routing.

## Architecture

### 1. Event Queue Enhancement

Replace single `pending TEvent` field with proper event queue:

```go
type TProgramCore struct {
    // DELETE: pending TEvent

    // NEW: Event queue and visual update tracking
    eventQueue           []QueuedEvent
    eventQueueMu         sync.Mutex
    pendingVisualUpdates map[uint64]PendingVisualUpdate
    visualUpdateMu       sync.Mutex
    nextVisualUpdateID   uint64

    // Event source tracking for diagnostics
    userEventActive      bool
    userEventTime        time.Time
    internalEventCount   int
}

type QueuedEvent struct {
    Event        TEvent
    QueuedAt     time.Time
    Source       EventSource
}

type PendingVisualUpdate struct {
    ID           uint64
    ScheduledFor time.Time
    Description  string  // For debugging
    Component    string  // Component type/name
}

type EventSource int
const (
    EventFromUser     EventSource = iota  // Terminal/test input
    EventFromInternal                      // PutEvent calls
    EventFromTimer                         // Timer expiration
)
```

### 2. Visual Update Registration API

Components register their pending visual changes:

```go
// Register that a visual update will occur
func (p *TProgramCore) RegisterPendingVisualUpdate(delay time.Duration, description string) VisualUpdateHandle {
    p.visualUpdateMu.Lock()
    defer p.visualUpdateMu.Unlock()

    id := p.nextVisualUpdateID
    p.nextVisualUpdateID++

    update := PendingVisualUpdate{
        ID:           id,
        ScheduledFor: time.Now().Add(delay),
        Description:  description,
        Component:    getCallerInfo(),  // For debugging
    }

    p.pendingVisualUpdates[id] = update

    return VisualUpdateHandle{
        id:         id,
        expireTime: update.ScheduledFor,
    }
}

// Cancel a pending update (if component destroyed)
func (p *TProgramCore) CancelVisualUpdate(handle VisualUpdateHandle) {
    p.visualUpdateMu.Lock()
    defer p.visualUpdateMu.Unlock()
    delete(p.pendingVisualUpdates, handle.id)
}

// Check if updates are pending
func (p *TProgramCore) HasPendingVisualUpdates() bool {
    p.visualUpdateMu.Lock()
    defer p.visualUpdateMu.Unlock()

    now := time.Now()
    for _, update := range p.pendingVisualUpdates {
        if update.ScheduledFor.After(now) {
            return true
        }
    }
    return false
}

// Get next update time for testing
func (p *TProgramCore) GetNextVisualUpdateTime() (time.Time, bool) {
    p.visualUpdateMu.Lock()
    defer p.visualUpdateMu.Unlock()

    var earliest time.Time
    found := false
    now := time.Now()

    for _, update := range p.pendingVisualUpdates {
        if update.ScheduledFor.After(now) {
            if !found || update.ScheduledFor.Before(earliest) {
                earliest = update.ScheduledFor
                found = true
            }
        }
    }

    return earliest, found
}
```

### 3. Button Animation Implementation

Button manages its own state but coordinates with event system:

```go
type TButton struct {
    // ... existing fields ...

    // Animation state
    releaseTime       time.Time
    animationHandle   VisualUpdateHandle
}

func (b *TButton) HandleEvent(event *TEvent) bool {
    case EvKeyDown:
        if event.KeyDown.KeyCode == KbEnter || event.KeyDown.KeyCode == KbSpace {
            // Visual feedback - show pressed immediately
            b.pressed = true
            b.DrawView()

            // Fire command immediately (not on release)
            owner.PutEvent(&TEvent{
                What: EvCommand,
                Message: MessageEvent{Command: b.command},
            })

            // Schedule visual release
            b.releaseTime = time.Now().Add(AnimationDurationMs)

            // Register pending visual update
            if p := GetProgram(b); p != nil {
                b.animationHandle = p.RegisterPendingVisualUpdate(
                    AnimationDurationMs,
                    fmt.Sprintf("Button '%s' release animation", b.title),
                )
            }

            ClearEvent(event)
            return true
        }

    case EvIdle:
        // Check if animation complete
        if b.CheckAnimationState() {
            b.DrawView()
        }
}

// Called during idle processing
func (b *TButton) CheckAnimationState() bool {
    if !b.releaseTime.IsZero() && time.Now().After(b.releaseTime) {
        b.pressed = false
        b.releaseTime = time.Time{}
        b.animationHandle = VisualUpdateHandle{}  // Clear handle
        return true  // Needs redraw
    }
    return false
}

// Clean up on destruction
func (b *TButton) Destroy() {
    if b.animationHandle.id != 0 {
        if p := GetProgram(b); p != nil {
            p.CancelVisualUpdate(b.animationHandle)
        }
    }
}
```

### 4. Event Loop Integration

The event loop cleans up expired updates and triggers animation checks:

```go
func (p *TProgramCore) Execute() uint16 {
    var event TEvent

    for p.EndState == 0 {
        p.GetEvent(&event)

        if event.What != EvNothing {
            // Track event source
            if isUserEvent(event) {
                p.userEventActive = true
                p.userEventTime = time.Now()
                p.internalEventCount = 0
            } else if p.userEventActive {
                p.internalEventCount++
            }

            // Process event
            if !p.RouteToCapture(&event) {
                p.HandleEvent(&event)
            }
        } else {
            // Idle processing
            p.Idle()

            // Mark user event complete if queue empty
            if p.userEventActive && !p.hasQueuedEvents() {
                p.userEventActive = false
            }

            time.Sleep(10 * time.Millisecond)
        }
    }

    return p.EndState
}

func (p *TProgramCore) Idle() {
    // Clean expired visual update registrations
    p.cleanExpiredVisualUpdates()

    // Trigger animation checks in views
    p.checkComponentAnimations()

    // Application-specific idle processing
    // ... override in TApplication
}

func (p *TProgramCore) cleanExpiredVisualUpdates() {
    p.visualUpdateMu.Lock()
    defer p.visualUpdateMu.Unlock()

    now := time.Now()
    for id, update := range p.pendingVisualUpdates {
        if update.ScheduledFor.Before(now) {
            delete(p.pendingVisualUpdates, id)
        }
    }
}
```

### 5. Testing Diagnostic API

Provide comprehensive state information for tests:

```go
type EventDiagnostics struct {
    // Event processing state
    UserEventActive       bool
    TimeSinceUserEvent    time.Duration
    InternalEventCount    int
    EventQueueDepth       int

    // Visual update state
    PendingVisualUpdates  bool
    NextVisualUpdateTime  time.Time
    VisualUpdateCount     int

    // Capture stack state
    CaptureStackDepth     int
    ModalActive           bool
}

func (p *TProgramCore) GetEventDiagnostics() EventDiagnostics {
    nextUpdate, hasUpdate := p.GetNextVisualUpdateTime()

    return EventDiagnostics{
        UserEventActive:      p.userEventActive,
        TimeSinceUserEvent:   time.Since(p.userEventTime),
        InternalEventCount:   p.internalEventCount,
        EventQueueDepth:      len(p.eventQueue),
        PendingVisualUpdates: hasUpdate,
        NextVisualUpdateTime: nextUpdate,
        VisualUpdateCount:    len(p.pendingVisualUpdates),
        CaptureStackDepth:    p.captureStack.Depth(),
        ModalActive:          p.captureStack.Depth() > 0,
    }
}
```

### 6. Visual Testing Synchronization

Tests wait for true stability:

```go
func (vt *VisualTest) WaitForStable(timeout time.Duration) error {
    deadline := time.Now().Add(timeout)

    for time.Now().Before(deadline) {
        diag := vt.app.GetEventDiagnostics()

        // Check for complete stability
        if !diag.UserEventActive &&           // No user event processing
           diag.EventQueueDepth == 0 &&        // No queued events
           !diag.PendingVisualUpdates &&       // No pending animations
           !diag.ModalActive {                 // No modal dialogs

            // Additional screen stability check
            if vt.checkScreenStable(50 * time.Millisecond) {
                return nil  // Truly stable!
            }
        }

        // If visual updates pending, wait for them
        if diag.PendingVisualUpdates {
            waitTime := time.Until(diag.NextVisualUpdateTime)
            if waitTime > 0 {
                time.Sleep(min(waitTime + 5*time.Millisecond, 20*time.Millisecond))
            }
        } else {
            time.Sleep(10 * time.Millisecond)
        }
    }

    return fmt.Errorf("timeout waiting for stability after %v", timeout)
}

// Helper to detect screen changes
func (vt *VisualTest) checkScreenStable(duration time.Duration) bool {
    hash1 := vt.getScreenHash()
    time.Sleep(duration)
    hash2 := vt.getScreenHash()
    return hash1 == hash2
}

// Test usage
func TestMenuSystemVisual(t *testing.T) {
    vt := NewVisualTest(t, 80, 25)
    app := vt.NewTApplication(...)

    // Send input
    vt.SendKey(KbEnter)

    // Wait for all consequences
    if err := vt.WaitForStable(1 * time.Second); err != nil {
        t.Fatal(err)
    }

    // Assert on stable state
    vt.AssertSnapshot("button_pressed_and_released")
}
```

## Key Benefits

1. **No Complex Event Routing** - Components manage their own animation state
2. **No Unsafe Pointers** - Just time-based registration
3. **Clean Separation** - Animation logic stays in components
4. **Accurate Testing** - Tests know exactly when updates are pending
5. **Debuggable** - Can log what updates are scheduled and why
6. **Fail-Safe** - Stale registrations are automatically cleaned
7. **Realistic Testing** - App runs normally with background event loop
8. **Fast Tests** - No arbitrary sleeps, wait exactly as long as needed

## Implementation Priority

1. **Phase 1**: Event queue and diagnostics (foundation)
2. **Phase 2**: Visual update registry (coordination)
3. **Phase 3**: Button animation conversion (proof of concept)
4. **Phase 4**: Visual testing synchronization (payoff)
5. **Phase 5**: Documentation and testing

## Migration Strategy

- Existing code continues to work (blocking animations still function)
- Convert components incrementally to use registry
- Tests can use new synchronization immediately
- Full benefits realized as more components adopt pattern

## Future Extensions

- Support for continuous animations (spinners, progress bars)
- Animation cancellation on user interruption
- Performance metrics (time spent in animations)
- Visual update batching for efficiency