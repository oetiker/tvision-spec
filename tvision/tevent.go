package tvision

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
	InfoInt  int16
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