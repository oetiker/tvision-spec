package tvision

import (
	"time"
)

// Event constants are defined in constants.go
// This file just contains the event structures

type MouseEvent struct {
	Where            TPoint
	EventFlags       uint16
	ControlKeyState  uint16
	Buttons          uint8
	Wheel            uint8
}

type KeyDownEvent struct {
	KeyCode          uint32  // Changed to uint32 to include modifier bits in upper 16 bits
	ControlKeyState  uint16
	Text             string
	CharCode         uint16  // Character code for the key (uint16 for Unicode)
	ShiftState       uint8   // Shift/Ctrl/Alt state
}

type MessageEvent struct {
	Command  uint16
	InfoPtr  interface{}
	InfoLong int32
	InfoWord uint16
	InfoInt  int
	InfoByte uint8
	InfoChar int8
}

type TEvent struct {
	What    uint16
	Mouse   MouseEvent
	KeyDown KeyDownEvent
	Message MessageEvent
}

func NewMouseEvent(what uint16, where TPoint, buttons uint8) TEvent {
	return TEvent{
		What: what,
		Mouse: MouseEvent{
			Where:   where,
			Buttons: buttons,
		},
	}
}

func NewKeyDownEvent(keyCode uint32, controlState uint16, text string) TEvent {
	return TEvent{
		What: EvKeyDown,
		KeyDown: KeyDownEvent{
			KeyCode:         keyCode,
			ControlKeyState: controlState,
			Text:            text,
		},
	}
}

func NewCommandEvent(command uint16) TEvent {
	return TEvent{
		What: EvCommand,
		Message: MessageEvent{
			Command: command,
		},
	}
}

func (e *TEvent) Clear() {
	e.What = EvNothing
	e.Mouse = MouseEvent{}
	e.KeyDown = KeyDownEvent{}
	e.Message = MessageEvent{}
}

func (e TEvent) IsMouseEvent() bool {
	return (e.What & EvMouse) != 0
}

func (e TEvent) IsKeyEvent() bool {
	return (e.What & EvKeyboard) != 0
}

func (e TEvent) IsMessageEvent() bool {
	return (e.What & EvMessage) != 0
}

// ClearEvent clears the event
func ClearEvent(event *TEvent) {
	event.What = EvNothing
}

// Standard commands moved to constants.go

// ============================================================================
// Event Queue Enhancement Types
// ============================================================================

// EventSource identifies where an event originated from.
// WHY: Visual testing needs to distinguish between user-initiated events (from tests)
// and internal events (from PutEvent calls) to know when event cascades are complete.
type EventSource int

const (
	EventFromUser     EventSource = iota // Terminal/test input
	EventFromInternal                     // PutEvent calls within components
	EventFromTimer                        // Timer expiration events
)

// QueuedEvent wraps a TEvent with metadata about when and where it came from.
// WHY: The single pending field loses events when multiple PutEvent calls happen.
// A proper queue preserves all events and their order, preventing event loss.
// HOW: Events are tagged with source and timestamp for debugging and testing.
type QueuedEvent struct {
	Event     TEvent
	QueuedAt  time.Time
	Source    EventSource
}

// PendingVisualUpdate tracks a future visual change that will occur.
// WHY: Components need to schedule visual updates (like button release animations)
// without blocking the event loop. The testing framework needs to know about
// these pending changes to wait for true stability.
// GOTCHA: Components must cancel their updates if destroyed before the update fires.
type PendingVisualUpdate struct {
	ID           uint64
	ScheduledFor time.Time
	Description  string // For debugging - what is updating
	Component    string // Component type/name that scheduled this
}

// VisualUpdateHandle is returned when registering a visual update.
// WHY: Components need a way to cancel pending updates if they're destroyed.
// Using an opaque handle avoids exposing internal registry details.
// HOW: Contains just the ID and expiry time for validation.
type VisualUpdateHandle struct {
	id         uint64
	expireTime time.Time
}

// IsValid checks if the handle is still valid (not expired)
func (h VisualUpdateHandle) IsValid() bool {
	return h.id != 0 && time.Now().Before(h.expireTime)
}

// EventDiagnostics provides comprehensive event system state for testing.
// WHY: Visual tests need to know when the application is truly stable -
// no pending events, no animations, no modal dialogs. This struct provides
// all the information needed to make that determination.
type EventDiagnostics struct {
	// Event processing state
	UserEventActive    bool          // Currently processing user-initiated event cascade
	TimeSinceUserEvent time.Duration // How long since last user event started
	InternalEventCount int           // Number of internal events in current cascade
	EventQueueDepth    int           // Number of events waiting in queue

	// Visual update state
	PendingVisualUpdates bool      // Are there any pending visual updates?
	NextVisualUpdateTime time.Time // When is the next update scheduled?
	VisualUpdateCount    int       // How many updates are pending?

	// Capture stack state
	CaptureStackDepth int  // Depth of capture handler stack
	ModalActive       bool // Is a modal dialog active?
}