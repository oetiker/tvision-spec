package tvision

import (
	"testing"
)

// TestEventConstants verifies that event constants have correct values
// This tests the fix for the EvKeyboard issue mentioned in TESTING_PLAN.md
func TestEventConstants(t *testing.T) {
	// According to TESTING_PLAN.md, EvKeyboard should be 0x0010 (same as EvKeyDown)
	// In C++ Turbo Vision, evKeyboard and evKeyDown are aliases
	if EvKeyboard != 0x0010 {
		t.Errorf("EvKeyboard = 0x%04x, want 0x0010", EvKeyboard)
	}
	
	if EvKeyDown != 0x0010 {
		t.Errorf("EvKeyDown = 0x%04x, want 0x0010", EvKeyDown)
	}
	
	// They should be equal (aliases)
	if EvKeyboard != EvKeyDown {
		t.Error("EvKeyboard and EvKeyDown should be equal (aliases in C++)")
	}
	
	// Test other event constants
	expectedValues := map[string]uint16{
		"EvMouseDown":   0x0001,
		"EvMouseUp":     0x0002,
		"EvMouseMove":   0x0004,
		"EvMouseAuto":   0x0008,
		"EvKeyboard":    0x0010,
		"EvCommand":     0x0100,
		"EvBroadcast":   0x0200,
	}
	
	actualValues := map[string]uint16{
		"EvMouseDown":   EvMouseDown,
		"EvMouseUp":     EvMouseUp,
		"EvMouseMove":   EvMouseMove,
		"EvMouseAuto":   EvMouseAuto,
		"EvKeyboard":    EvKeyboard,
		"EvCommand":     EvCommand,
		"EvBroadcast":   EvBroadcast,
	}
	
	for name, expected := range expectedValues {
		if actual := actualValues[name]; actual != expected {
			t.Errorf("%s = 0x%04x, want 0x%04x", name, actual, expected)
		}
	}
}

// TestEventCreation tests creating different types of events
func TestEventCreation(t *testing.T) {
	tests := []struct {
		name  string
		event TEvent
		check func(t *testing.T, e TEvent)
	}{
		{
			name: "KeyboardEvent",
			event: TEvent{
				What: EvKeyboard,
				KeyDown: KeyDownEvent{
					KeyCode: KbEsc,
				},
			},
			check: func(t *testing.T, e TEvent) {
				if e.What != EvKeyboard {
					t.Errorf("What = 0x%04x, want 0x%04x (EvKeyboard)", e.What, EvKeyboard)
				}
				if e.KeyDown.KeyCode != KbEsc {
					t.Errorf("KeyCode = 0x%04x, want 0x%04x (KbEsc)", e.KeyDown.KeyCode, KbEsc)
				}
			},
		},
		{
			name: "MouseEvent",
			event: TEvent{
				What: EvMouseDown,
				Mouse: MouseEvent{
					Where:   TPoint{X: 10, Y: 20},
					Buttons: MbLeftButton,
				},
			},
			check: func(t *testing.T, e TEvent) {
				if e.What != EvMouseDown {
					t.Errorf("What = 0x%04x, want 0x%04x (EvMouseDown)", e.What, EvMouseDown)
				}
				if e.Mouse.Where.X != 10 || e.Mouse.Where.Y != 20 {
					t.Errorf("Where = (%d, %d), want (10, 20)", e.Mouse.Where.X, e.Mouse.Where.Y)
				}
				if e.Mouse.Buttons != MbLeftButton {
					t.Errorf("Buttons = %d, want %d (MbLeftButton)", e.Mouse.Buttons, MbLeftButton)
				}
			},
		},
		{
			name: "MessageEvent",
			event: TEvent{
				What: EvCommand,
				Message: MessageEvent{
					Command: CmQuit,
				},
			},
			check: func(t *testing.T, e TEvent) {
				if e.What != EvCommand {
					t.Errorf("What = 0x%04x, want 0x%04x (EvCommand)", e.What, EvCommand)
				}
				if e.Message.Command != CmQuit {
					t.Errorf("Command = %d, want %d (CmQuit)", e.Message.Command, CmQuit)
				}
			},
		},
	}
	
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, tc.event)
		})
	}
}

// TestEventClear tests clearing events
func TestEventClear(t *testing.T) {
	e := TEvent{
		What: EvKeyboard,
		KeyDown: KeyDownEvent{
			KeyCode: KbEnter,
		},
	}
	
	ClearEvent(&e)
	
	if e.What != EvNothing {
		t.Errorf("After ClearEvent(), What = 0x%04x, want 0x%04x (EvNothing)", e.What, EvNothing)
	}
}

// TestKeyConstants tests keyboard constants
func TestKeyConstants(t *testing.T) {
	// Test some common key constants with new encoding
	// Now using tcell key codes with modifier bits in upper 16 bits
	expectedKeys := map[string]uint32{
		"KbEsc":    27,      // tcell.KeyEsc
		"KbEnter":  13,      // tcell.KeyEnter
		"KbTab":    9,       // tcell.KeyTab
		"KbUp":     257,     // tcell.KeyUp
		"KbDown":   258,     // tcell.KeyDown
		"KbLeft":   260,     // tcell.KeyLeft
		"KbRight":  259,     // tcell.KeyRight
		"KbF1":     279,     // tcell.KeyF1
		"KbF10":    288,     // tcell.KeyF10
		"KbAltX":   0x40078, // 'x' | KbModAlt (0x40000)
	}
	
	actualKeys := map[string]uint32{
		"KbEsc":    KbEsc,
		"KbEnter":  KbEnter,
		"KbTab":    KbTab,
		"KbUp":     KbUp,
		"KbDown":   KbDown,
		"KbLeft":   KbLeft,
		"KbRight":  KbRight,
		"KbF1":     KbF1,
		"KbF10":    KbF10,
		"KbAltX":   KbAltX,
	}
	
	for name, expected := range expectedKeys {
		if actual := actualKeys[name]; actual != expected {
			t.Errorf("%s = 0x%08x, want 0x%08x", name, actual, expected)
		}
	}
}

// TestMouseConstants tests mouse button constants
func TestMouseConstants(t *testing.T) {
	expectedButtons := map[string]uint8{
		"MbLeftButton":   0x01,
		"MbRightButton":  0x02,
		"MbMiddleButton": 0x04,
	}
	
	actualButtons := map[string]uint8{
		"MbLeftButton":   MbLeftButton,
		"MbRightButton":  MbRightButton,
		"MbMiddleButton": MbMiddleButton,
	}
	
	for name, expected := range expectedButtons {
		if actual := actualButtons[name]; actual != expected {
			t.Errorf("%s = 0x%02x, want 0x%02x", name, actual, expected)
		}
	}
}

// TestCommandConstants tests command constants
func TestCommandConstants(t *testing.T) {
	// Test CmQuit exists and has expected value
	if CmQuit != 1 {
		t.Errorf("CmQuit = %d, want 1", CmQuit)
	}
	
	// Test that OK and Cancel are standard dialog commands
	if CmOK != 10 {
		t.Errorf("CmOK = %d, want 10", CmOK)
	}
	
	if CmCancel != 11 {
		t.Errorf("CmCancel = %d, want 11", CmCancel)
	}
}