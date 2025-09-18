package tvision

import (
	"github.com/gdamore/tcell/v2"
)

// TEventQueue handles event processing and mouse state tracking
// This matches the C++ TEventQueue class that abstracts event handling
// away from TProgram
type TEventQueue struct {
	// Mouse state tracking (like C++ TEventQueue)
	lastMouse    MouseEvent      // Last mouse event state
	curMouse     MouseEvent      // Current mouse event state  
	downMouse    MouseEvent      // Mouse state when button went down
	downTicks    uint16          // Time when button went down
	
	// For detecting pending mouse up events
	pendingMouseUp bool
	
	// Configuration
	doubleDelay  uint16 // Ticks between clicks for double-click
	repeatDelay  uint16 // Initial delay before auto-repeat
	autoTicks    uint16 // Last auto-repeat time
	autoDelay    uint16 // Current auto-repeat delay
	
	// tcell specific - track button state changes
	lastTcellButtons tcell.ButtonMask
}

// NewTEventQueue creates a new event queue
func NewTEventQueue() *TEventQueue {
	return &TEventQueue{
		doubleDelay: 8,  // Default double-click delay
		repeatDelay: 8,  // Default repeat delay
	}
}

// GetMouseEvent processes raw tcell mouse event into Turbo Vision mouse event
// This implements the logic from C++ TEventQueue::getMouseEvent
func (eq *TEventQueue) GetMouseEvent(tcellEv *tcell.EventMouse, ev *TEvent) {
	x, y := tcellEv.Position()
	buttons := tcellEv.Buttons()
	
	// Debug: Uncomment to see what tcell is sending
	//fmt.Printf("TCELL: buttons=%v, lastButtons=%v, pos=(%d,%d) ", buttons, eq.lastTcellButtons, x, y)
	
	// Check for wheel events first - these are special and shouldn't be treated as button presses
	if buttons&tcell.WheelUp != 0 {
		ev.What = EvMouseWheel
		ev.Mouse = MouseEvent{
			Where: TPoint{X: x, Y: y},
			Wheel: MwUp,
		}
		return
	}
	if buttons&tcell.WheelDown != 0 {
		ev.What = EvMouseWheel
		ev.Mouse = MouseEvent{
			Where: TPoint{X: x, Y: y},
			Wheel: MwDown,
		}
		return
	}
	// Note: WheelLeft and WheelRight would go here if tcell supports them
	
	// Create current mouse state (excluding wheel events)
	eq.curMouse = MouseEvent{
		Where:   TPoint{X: x, Y: y},
		Buttons: mapTcellButtons(buttons),
		EventFlags: 0,
	}
	
	// Handle pending mouse up event
	if eq.pendingMouseUp {
		ev.What = EvMouseUp
		ev.Mouse = eq.lastMouse
		eq.lastMouse.Buttons = 0
		eq.pendingMouseUp = false
		eq.lastTcellButtons = buttons
		LogDebug("EventQueue: Delivering pending MouseUp at (%d,%d)", ev.Mouse.Where.X, ev.Mouse.Where.Y)
		return
	}
	
	// Detect button state changes - MUST check this before position changes!
	// Check for button press FIRST (before anything else)
	if buttons != tcell.ButtonNone && eq.lastTcellButtons == tcell.ButtonNone {
		// Button was just pressed - ALWAYS generate MouseDown, regardless of position
		eq.downMouse = eq.curMouse
		eq.autoDelay = eq.repeatDelay
		
		ev.What = EvMouseDown
		ev.Mouse = eq.curMouse
		eq.lastMouse = eq.curMouse
		eq.lastTcellButtons = buttons
		return
	}
	
	if buttons == tcell.ButtonNone && eq.lastTcellButtons != tcell.ButtonNone {
		// Button was released - generate MouseUp
		if eq.curMouse.Where == eq.lastMouse.Where {
			// Simple mouse up at same position
			ev.What = EvMouseUp
			eq.lastMouse = eq.curMouse
			ev.Mouse = eq.curMouse
			ev.Mouse.Buttons = 0  // MouseUp always has buttons=0 since button is released
			LogDebug("EventQueue: Generated immediate MouseUp at (%d,%d)", ev.Mouse.Where.X, ev.Mouse.Where.Y)
		} else {
			// Mouse moved before button release
			ev.What = EvMouseMove
			up := eq.curMouse
			where := up.Where
			ev.Mouse = eq.lastMouse
			ev.Mouse.Where = where
			ev.Mouse.EventFlags |= MeMouseMoved
			up.Buttons = eq.lastMouse.Buttons
			eq.lastMouse = up
			eq.pendingMouseUp = true
		}
		eq.lastTcellButtons = buttons
		// fmt.Println("-> MouseUp")
		return
	}
	
	// Only check for mouse movement if button state hasn't changed
	if eq.curMouse.Where != eq.lastMouse.Where {
		ev.What = EvMouseMove
		ev.Mouse = eq.curMouse
		ev.Mouse.Buttons = eq.curMouse.Buttons // Use current button state
		ev.Mouse.EventFlags |= MeMouseMoved
		eq.lastMouse = eq.curMouse
		eq.lastTcellButtons = buttons
		// fmt.Println("-> MouseMove (pos changed)")
		return
	}
	
	// Check for auto-repeat when button is held at same position
	if buttons != tcell.ButtonNone {
		// TODO: Implement auto-repeat with proper tick counting
		// For now, just report as mouse move to keep button held state visible
		ev.What = EvMouseMove
		ev.Mouse = eq.curMouse
		eq.lastMouse = eq.curMouse
		eq.lastTcellButtons = buttons
		return
	}
	
	// No significant event
	ev.What = EvNothing
	eq.lastTcellButtons = buttons
	// fmt.Println("-> Nothing")
}

// Helper function to map tcell buttons to Turbo Vision buttons
func mapTcellButtons(buttons tcell.ButtonMask) uint8 {
	var result uint8
	if buttons&tcell.Button1 != 0 {
		result |= MbLeftButton
	}
	if buttons&tcell.Button2 != 0 {
		result |= MbRightButton
	}
	if buttons&tcell.Button3 != 0 {
		result |= MbMiddleButton
	}
	return result
}