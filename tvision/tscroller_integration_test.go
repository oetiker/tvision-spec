package tvision

import (
	"testing"
)

// TestScrollerScrollBarIntegration tests that TScroller properly integrates with scrollbars
func TestScrollerScrollBarIntegration(t *testing.T) {
	// Create a basic scroller with scrollbars
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 50, Y: 20}}

	// Create scrollbars
	vScrollBar := NewTScrollBar(TRect{A: TPoint{X: 49, Y: 1}, B: TPoint{X: 50, Y: 19}})
	hScrollBar := NewTScrollBar(TRect{A: TPoint{X: 1, Y: 19}, B: TPoint{X: 49, Y: 20}})

	// Create scroller with the scrollbars
	scroller := NewTScroller(bounds, hScrollBar, vScrollBar)

	// Set content limits larger than view
	scroller.SetLimit(100, 50) // Content is 100x50, view is 50x20

	// Test 1: Initial state
	if scroller.Delta.X != 0 || scroller.Delta.Y != 0 {
		t.Errorf("Initial delta should be (0,0), got (%d,%d)", scroller.Delta.X, scroller.Delta.Y)
	}
	if vScrollBar.Value != 0 {
		t.Errorf("Initial vScrollBar value should be 0, got %d", vScrollBar.Value)
	}
	if hScrollBar.Value != 0 {
		t.Errorf("Initial hScrollBar value should be 0, got %d", hScrollBar.Value)
	}

	// Test 2: ScrollTo updates scrollbars
	scroller.ScrollTo(10, 5)
	if scroller.Delta.X != 10 || scroller.Delta.Y != 5 {
		t.Errorf("Delta after ScrollTo(10,5) should be (10,5), got (%d,%d)", scroller.Delta.X, scroller.Delta.Y)
	}
	if vScrollBar.Value != 5 {
		t.Errorf("vScrollBar value after ScrollTo should be 5, got %d", vScrollBar.Value)
	}
	if hScrollBar.Value != 10 {
		t.Errorf("hScrollBar value after ScrollTo should be 10, got %d", hScrollBar.Value)
	}

	// Test 3: Scrollbar changes update scroller (via ScrollDraw)
	vScrollBar.SetValue(15)
	ScrollDraw(scroller) // Pull values from scrollbars
	if scroller.Delta.Y != 15 {
		t.Errorf("Delta.Y after vScrollBar.SetValue(15) and ScrollDraw should be 15, got %d", scroller.Delta.Y)
	}

	hScrollBar.SetValue(25)
	ScrollDraw(scroller)
	if scroller.Delta.X != 25 {
		t.Errorf("Delta.X after hScrollBar.SetValue(25) and ScrollDraw should be 25, got %d", scroller.Delta.X)
	}

	// Test 4: Scrollbar range is set correctly
	if vScrollBar.Min != 0 || vScrollBar.Max != 30 { // 50 (limit) - 20 (view height)
		t.Errorf("vScrollBar range should be 0-30, got %d-%d", vScrollBar.Min, vScrollBar.Max)
	}
	if hScrollBar.Min != 0 || hScrollBar.Max != 50 { // 100 (limit) - 50 (view width)
		t.Errorf("hScrollBar range should be 0-50, got %d-%d", hScrollBar.Min, hScrollBar.Max)
	}

	// Test 5: Boundary conditions - can't scroll beyond limits
	scroller.ScrollTo(200, 200) // Try to scroll way beyond limits
	maxX := scroller.Limit.X - bounds.Size().X
	maxY := scroller.Limit.Y - bounds.Size().Y
	if scroller.Delta.X != maxX || scroller.Delta.Y != maxY {
		t.Errorf("ScrollTo beyond limits should clamp to (%d,%d), got (%d,%d)", maxX, maxY, scroller.Delta.X, scroller.Delta.Y)
	}

	// Test 6: Negative scroll positions clamp to 0
	scroller.ScrollTo(-10, -10)
	if scroller.Delta.X != 0 || scroller.Delta.Y != 0 {
		t.Errorf("Negative ScrollTo should clamp to (0,0), got (%d,%d)", scroller.Delta.X, scroller.Delta.Y)
	}

	// Test 7: Event handling - scrollbar change events
	event := TEvent{
		What: EvBroadcast,
		Message: MessageEvent{
			Command: CmScrollBarChanged,
			InfoPtr: vScrollBar,
		},
	}
	vScrollBar.SetValue(20)
	handled := scroller.HandleEvent(&event)
	if !handled {
		t.Error("Scroller should handle CmScrollBarChanged event from its scrollbar")
	}
	if scroller.Delta.Y != 20 {
		t.Errorf("Delta.Y after handling scrollbar event should be 20, got %d", scroller.Delta.Y)
	}
}

// TestScrollBarValueChanges tests that scrollbar values change correctly
func TestScrollBarValueChanges(t *testing.T) {
	sb := NewTScrollBar(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 1, Y: 10}})
	sb.SetParams(0, 0, 100, 10, 1)

	tests := []struct {
		name     string
		setValue int
		expected int
	}{
		{"Set to 50", 50, 50},
		{"Set to 0", 0, 0},
		{"Set to 100", 100, 100},
		{"Set beyond max", 150, 100},
		{"Set below min", -10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sb.SetValue(tt.setValue)
			if sb.Value != tt.expected {
				t.Errorf("Expected value %d, got %d", tt.expected, sb.Value)
			}
		})
	}
}

// TestScrollBarMouseInteraction tests mouse clicks on scrollbar parts
func TestScrollBarMouseInteraction(t *testing.T) {
	sb := NewTScrollBar(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 1, Y: 10}})
	sb.SetParams(50, 0, 100, 10, 5)
	sb.origin = TPoint{X: 0, Y: 0} // Set origin for coordinate conversion

	// Test up arrow click
	event := TEvent{
		What: EvMouseDown,
		Mouse: MouseEvent{
			Where:   TPoint{X: 0, Y: 0}, // Top of vertical scrollbar
			Buttons: MbLeftButton,
		},
	}
	oldValue := sb.Value
	sb.HandleEvent(&event)
	if sb.Value != oldValue-sb.ArStep {
		t.Errorf("Up arrow click should decrease value by ArStep (%d), changed from %d to %d",
			sb.ArStep, oldValue, sb.Value)
	}

	// Test down arrow click - need a new event since the previous one was cleared
	event2 := TEvent{
		What: EvMouseDown,
		Mouse: MouseEvent{
			Where:   TPoint{X: 0, Y: 9}, // Bottom of vertical scrollbar
			Buttons: MbLeftButton,
		},
	}
	oldValue = sb.Value
	sb.HandleEvent(&event2)
	if sb.Value != oldValue+sb.ArStep {
		t.Errorf("Down arrow click should increase value by ArStep (%d), changed from %d to %d",
			sb.ArStep, oldValue, sb.Value)
	}
}

// TestScrollBarKeyboardNavigation tests keyboard input on scrollbars
func TestScrollBarKeyboardNavigation(t *testing.T) {
	sb := NewTScrollBar(TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 1, Y: 10}})
	sb.SetParams(50, 0, 100, 10, 5)
	sb.SetState(SfVisible, true) // Must be visible for keyboard input

	tests := []struct {
		name     string
		key      uint32
		expected int
	}{
		{"Up key", KbUp, 45},    // 50 - 5 (ArStep)
		{"Down key", KbDown, 50}, // 45 + 5
		{"Page Up", KbPgUp, 40},  // 50 - 10 (PgStep)
		{"Page Down", KbPgDn, 50}, // 40 + 10
		{"Home", KbHome, 0},
		{"End", KbEnd, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := TEvent{
				What: EvKeyDown,
				KeyDown: KeyDownEvent{
					KeyCode: tt.key,
				},
			}
			sb.HandleEvent(&event)
			if sb.Value != tt.expected {
				t.Errorf("After %s, expected value %d, got %d", tt.name, tt.expected, sb.Value)
			}
		})
	}
}