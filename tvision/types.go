package tvision

// Type-safe aliases for better code clarity and IDE support
// These provide semantic meaning while maintaining compatibility with constants

// StateFlags represents view state flags (Sf* constants)
type StateFlags = uint16

// OptionFlags represents view option flags (Of* constants)  
type OptionFlags = uint16

// GrowModeFlags represents grow mode flags (Gf* constants)
type GrowModeFlags = uint16

// DragModeFlags represents drag mode flags (Dm* constants)
type DragModeFlags = uint8

// EventMask represents which events a view wants to receive
type EventMask = uint16

// HelpCtx represents context-sensitive help ID
type HelpCtx = uint16

// CommandCode represents command codes (Cm* constants)
type CommandCode = uint16

// EventType represents event type flags (Ev* constants)
type EventType = uint16