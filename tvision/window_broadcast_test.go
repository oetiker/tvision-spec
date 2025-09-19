package tvision

import (
	"testing"
)

func TestWindowBroadcastMechanism(t *testing.T) {
	// Create a simple test without the visual framework to isolate the issue

	// Create a minimal application
	bounds := TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 25}}
	desktop := NewTDeskTop(bounds)

	// Create the program
	programCore := &TProgramCore{}
	programCore.TGroupCore = NewTGroupCore(bounds)
	programCore.deskTop = desktop

	app := &TApplication{
		TProgramCore: programCore,
	}

	// Insert desktop into app
	InsertView(app, desktop)

	// Create numbered windows
	window1 := NewTWindow(NewTRect(5, 2, 35, 10), "Window 1", 1)
	window2 := NewTWindow(NewTRect(15, 5, 45, 13), "Window 2", 2)
	window3 := NewTWindow(NewTRect(25, 8, 55, 16), "Window 3", 3)

	InsertView(desktop, window1)
	InsertView(desktop, window2)
	InsertView(desktop, window3)

	// Initially select window 3
	window3.Select(SelectEnable)

	// Verify initial state
	if !window3.GetState(SfSelected) {
		t.Error("Window 3 should be initially selected")
	}
	if window1.GetState(SfSelected) || window2.GetState(SfSelected) {
		t.Error("Windows 1 and 2 should not be selected initially")
	}

	t.Log("Initial state OK: Window 3 is selected")

	// Test 1: Send broadcast directly to desktop to select window 1
	broadcastEvent := &TEvent{
		What: EvBroadcast,
		Message: MessageEvent{
			Command: CmSelectWindowNum,
			InfoInt: 1,
		},
	}

	t.Log("Sending broadcast to select window 1...")
	handled := desktop.HandleEvent(broadcastEvent)

	if !handled {
		t.Error("Broadcast event was not handled")
	}

	// Check if window 1 is now selected
	if !window1.GetState(SfSelected) {
		t.Error("Window 1 should be selected after broadcast")
	}
	if !window1.GetState(SfActive) {
		t.Error("Window 1 should be active after broadcast")
	}
	if window2.GetState(SfSelected) || window3.GetState(SfSelected) {
		t.Error("Windows 2 and 3 should not be selected after selecting window 1")
	}

	t.Log("Broadcast test 1 OK: Window 1 is now selected")

	// Test 2: Send broadcast to select window 2
	broadcastEvent.What = EvBroadcast  // Make sure event type is still set
	broadcastEvent.Message.InfoInt = 2
	t.Log("Sending broadcast to select window 2...")
	t.Logf("Window numbers: w1=%d, w2=%d, w3=%d", window1.Number, window2.Number, window3.Number)
	t.Logf("Before broadcast: w1.selected=%v, w2.selected=%v, w3.selected=%v",
		window1.GetState(SfSelected), window2.GetState(SfSelected), window3.GetState(SfSelected))
	handled2 := desktop.HandleEvent(broadcastEvent)
	t.Logf("Broadcast handled=%v", handled2)
	t.Logf("After broadcast: w1.selected=%v, w2.selected=%v, w3.selected=%v",
		window1.GetState(SfSelected), window2.GetState(SfSelected), window3.GetState(SfSelected))

	if !window2.GetState(SfSelected) {
		t.Errorf("Window 2 should be selected after broadcast (state=%v)", window2.GetState(SfSelected))
	}
	if window1.GetState(SfSelected) || window3.GetState(SfSelected) {
		t.Error("Windows 1 and 3 should not be selected after selecting window 2")
	}

	t.Log("Broadcast test 2 OK: Window 2 is now selected")

	// Test 3: Send broadcast with non-existent window number
	broadcastEvent.What = EvBroadcast  // Make sure event type is still set
	broadcastEvent.Message.InfoInt = 99
	t.Log("Sending broadcast for non-existent window 99...")
	desktop.HandleEvent(broadcastEvent)

	// Window 2 should still be selected
	if !window2.GetState(SfSelected) {
		t.Error("Window 2 should still be selected after invalid broadcast")
	}

	t.Log("Broadcast test 3 OK: Invalid window number ignored")

	// Test 4: Test Alt+key through TProgram.HandleEvent
	keyEvent := &TEvent{
		What: EvKeyDown,
		KeyDown: KeyDownEvent{
			KeyCode: KbAlt1,
		},
	}

	t.Log("Sending Alt+1 key event to app...")
	handled = app.HandleEvent(keyEvent)

	if !handled {
		t.Error("Alt+1 event was not handled by app")
	}

	// Check if window 1 is now selected
	if !window1.GetState(SfSelected) {
		t.Error("Window 1 should be selected after Alt+1")
	}
	if window2.GetState(SfSelected) || window3.GetState(SfSelected) {
		t.Error("Windows 2 and 3 should not be selected after Alt+1")
	}

	t.Log("Alt+key test OK: Window 1 selected via Alt+1")

	// Test 5: Test with window that has OfSelectable disabled
	window2.options &= ^OfSelectable

	broadcastEvent.What = EvBroadcast  // Make sure event type is still set
	broadcastEvent.Message.InfoInt = 2
	t.Log("Sending broadcast to non-selectable window 2...")
	desktop.HandleEvent(broadcastEvent)

	// Window 1 should still be selected (window 2 can't be selected)
	if !window1.GetState(SfSelected) {
		t.Error("Window 1 should still be selected when trying to select non-selectable window")
	}
	if window2.GetState(SfSelected) {
		t.Error("Non-selectable window 2 should not be selected")
	}

	t.Log("Non-selectable test OK: Window 2 not selected when OfSelectable is disabled")

	// Test passed
	t.Log("All window broadcast tests passed")
}