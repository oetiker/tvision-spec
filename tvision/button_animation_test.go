package tvision

import (
	"testing"
	"time"
)

// TestButtonAnimationVisual verifies that button animation actually happens
// WHY: We need to ensure buttons show pressed state during animation, not just
// schedule it and never show it.
func TestButtonAnimationVisual(t *testing.T) {
	vt := NewVisualTest(t, 30, 10)

	// Create app with a single window containing a button
	app := vt.NewTApplication(
		nil, // No status line
		nil, // No menu bar
		func(bounds TRect) *TDeskTop {
			desktop := NewTDeskTop(bounds)

			// For now, use TWindow to avoid initialization issues
			// TODO: Fix TDialog initialization loop and use TDialog for proper C++ compliance
			// Note: In C++, only TDialog converts Enter to CmDefault, not TWindow
			window := NewTWindow(NewTRect(5, 2, 25, 7), "Test Window", WnNoNumber)

			// Create button that will animate
			button := NewTButton(
				NewTRect(2, 2, 12, 4),
				"~O~K",
				CmOK,
				BfDefault,
			)
			window.Insert(button)
			desktop.Insert(window)

			// Window should automatically be selected when inserted

			// Debug: Check what is the current view
			// Note: desktop.current is an embedded field from TGroupCore
			// We need to use a method or direct access if available

			return desktop
		},
	)

	// Step 1: Capture initial state (button not pressed)
	vt.AssertSnapshot("button_animation/01_initial",
		"Window with OK button in normal (unpressed) state")

	// Debug: Check focus chain from app down
	t.Logf("App focused=%v, current=%p", app.GetState(SfFocused), app.current)
	desktop := GetDeskTop(app)
	if desktop != nil {
		t.Logf("Desktop focused=%v, selected=%v, current=%p",
			desktop.GetState(SfFocused), desktop.GetState(SfSelected), desktop.current)
		// Check if window is selected
		windowCount := 0
		desktop.ForEach(func(v TView) {
			if w, ok := v.(*TWindow); ok {
				windowCount++
				t.Logf("  Window '%s' selected=%v, active=%v, focused=%v, current=%p",
					w.Title, w.GetState(SfSelected), w.GetState(SfActive), w.GetState(SfFocused), w.current)
				// Check button focus state inside the window
				w.ForEach(func(child TView) {
					if b, ok := child.(*TButton); ok {
						t.Logf("    Button focused=%v, selected=%v, default=%v",
							b.GetState(SfFocused), b.GetState(SfSelected), b.Flags&BfDefault != 0)
					}
				})
			}
		})
		t.Logf("  Total windows in desktop: %d", windowCount)
	} else {
		t.Logf("Desktop is nil")
	}

	// Ensure the button has focus by calling SelectNext on the window
	// This should move focus from the window to its first selectable child (the button)
	desktop.ForEach(func(v TView) {
		if w, ok := v.(*TWindow); ok {
			t.Logf("Calling SelectNext on window to focus button")
			w.SelectNext()
			// Check button focus state after SelectNext
			w.ForEach(func(child TView) {
				if b, ok := child.(*TButton); ok {
					t.Logf("  After SelectNext: Button focused=%v, selected=%v",
						b.GetState(SfFocused), b.GetState(SfSelected))
				}
			})
		}
	})

	// Step 2: Press Enter to activate the default button
	// Use SendKey which properly routes the event through the application
	t.Logf("Sending Enter key")
	vt.SendKey(KbEnter)

	// Step 3: Capture pressed state during animation (should show pressed)
	// Use AssertSnapshotImmediate to capture without waiting for stability
	vt.AssertSnapshotImmediate("button_animation/02_pressed_during_animation",
		"OK button should appear pressed/highlighted during animation")

	// Step 4: Wait for animation to complete (100ms + buffer)
	time.Sleep(110 * time.Millisecond)

	// Step 5: Capture released state after animation
	vt.AssertSnapshot("button_animation/03_released_after_animation",
		"OK button should return to normal (unpressed) state after animation completes")

	// Verify using our new WaitForStable - should be immediate since animation is done
	start := time.Now()
	if err := vt.WaitForStable(1 * time.Second); err != nil {
		t.Errorf("Failed to reach stability: %v", err)
	}
	elapsed := time.Since(start)

	// Should be nearly instant since animation is already complete
	if elapsed > 50*time.Millisecond {
		t.Logf("WaitForStable took %v - expected near-instant", elapsed)
	}

	_ = app // Avoid unused variable warning
}

// TestButtonMouseInteraction verifies mouse interaction behavior for buttons
// WHY: Buttons must respond properly to mouse down/up/move events with correct visual feedback
func TestButtonMouseInteraction(t *testing.T) {
	vt := NewVisualTest(t, 30, 10)

	// Create app with a single window containing a button
	var button *TButton
	app := vt.NewTApplication(
		nil, // No status line
		nil, // No menu bar
		func(bounds TRect) *TDeskTop {
			desktop := NewTDeskTop(bounds)
			window := NewTWindow(NewTRect(5, 2, 25, 7), "Mouse Test", WnNoNumber)

			// Create button for mouse testing
			button = NewTButton(
				NewTRect(2, 2, 12, 4), // Button at (2,2) to (11,3) within window
				"~T~est",
				CmOK,
				BfDefault,
			)
			window.Insert(button)
			desktop.Insert(window)

			// Focus the button
			window.SelectNext()
			return desktop
		},
	)

	// Step 1: Initial state
	vt.AssertSnapshot("button_mouse/01_initial",
		"Window with Test button in normal state")

	// Calculate button coordinates in screen space
	// Window is at (5,2), button is at (2,2) within window
	// So button screen coordinates are (5+2, 2+2) = (7,4) to (7+10-1, 4+2-1) = (16, 5)
	buttonCenterX := 7 + 5 // Middle of button text area
	buttonCenterY := 4     // Middle of button

	// Step 2: Test mouse down - should show pressed state immediately
	vt.SendMouseDown(buttonCenterX, buttonCenterY)

	// Capture pressed state immediately (should show button pressed)
	vt.AssertSnapshotImmediate("button_mouse/02_mouse_down_pressed",
		"Button should appear pressed immediately when mouse is down")

	// Step 3: Move mouse away while still holding down - button should release visually
	vt.SendMouseMove(buttonCenterX + 10, buttonCenterY) // Move outside button

	vt.AssertSnapshotImmediate("button_mouse/03_mouse_away_released",
		"Button should appear released when mouse moves away while held down")

	// Step 4: Move mouse back over button - should press again
	vt.SendMouseMove(buttonCenterX, buttonCenterY) // Move back over button

	vt.AssertSnapshotImmediate("button_mouse/04_mouse_back_pressed",
		"Button should appear pressed again when mouse returns over button")

	// Step 5: Release mouse over button - should trigger action and return to normal
	vt.SendMouseUp(buttonCenterX, buttonCenterY)

	vt.AssertSnapshotImmediate("button_mouse/05_mouse_up_normal",
		"Button should return to normal state after mouse up over button")

	// Step 6: Test click outside button - should not affect button
	vt.Click(buttonCenterX + 10, buttonCenterY) // Click outside

	vt.AssertSnapshot("button_mouse/06_click_outside_unaffected",
		"Button should be unaffected by clicks outside its area")

	// Step 7: Test mouse down outside button - should not press button
	vt.SendMouseDown(1, 1) // Click in corner

	vt.AssertSnapshotImmediate("button_mouse/07_down_outside_no_effect",
		"Mouse down outside button should not affect button state")

	vt.SendMouseUp(1, 1) // Complete the click
	vt.AssertSnapshot("button_mouse/08_up_outside_still_normal",
		"Button should remain normal after mouse up outside")

	_ = app    // Avoid unused variable warning
	_ = button // Avoid unused variable warning
}

// TestButtonAnimationTiming verifies the animation timing is correct
func TestButtonAnimationTiming(t *testing.T) {
	vt := NewVisualTest(t, 30, 10)

	app := vt.NewTApplication(
		nil, nil,
		func(bounds TRect) *TDeskTop {
			desktop := NewTDeskTop(bounds)
			// TODO: Use dialog for C++ compliance - only dialogs convert Enter to CmDefault
			window := NewTWindow(NewTRect(5, 2, 25, 7), "Test", WnNoNumber)
			button := NewTButton(NewTRect(2, 2, 12, 4), "Test", CmOK, BfDefault)
			window.Insert(button)
			desktop.Insert(window)
			return desktop
		},
	)

	// Send key press
	vt.terminal.QueueKeyEvent(KbEnter, 0, false, false)

	// Immediately check diagnostics - should show pending visual update
	diag := app.GetEventDiagnostics()
	if !diag.PendingVisualUpdates {
		t.Error("Expected pending visual updates immediately after button press")
	}

	// Wait for animation duration
	time.Sleep(time.Duration(AnimationDurationMs) * time.Millisecond)

	// Small buffer for processing
	time.Sleep(20 * time.Millisecond)

	// Check again - should be no pending updates
	diag = app.GetEventDiagnostics()
	if diag.PendingVisualUpdates {
		t.Error("Expected no pending visual updates after animation duration")
	}
}