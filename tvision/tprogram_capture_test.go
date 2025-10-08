package tvision

import (
	"testing"
)

// TestCaptureStack tests just the capture stack functionality
// Note: Full TProgram testing will be done after all components are migrated

// MockCaptureView implements TView for testing capture stack
type MockCaptureView struct {
	TViewCore
	id           string
	eventHandled bool
	handleResult bool // What HandleEvent should return
}

func NewMockCaptureView(id string, handleResult bool) *MockCaptureView {
	return &MockCaptureView{
		TViewCore:    NewTViewCore(TRect{}),
		id:           id,
		handleResult: handleResult,
	}
}

// TView interface methods for MockCaptureView
func (m *MockCaptureView) ChangeBounds(bounds TRect) {
	m.changeBoundsHelper(bounds)
}

func (m *MockCaptureView) SizeLimits() (TPoint, TPoint) {
	return m.sizeLimitsHelper()
}

func (m *MockCaptureView) CalcBounds(bounds *TRect, delta TPoint) {
	m.calcBoundsHelper(m, bounds, delta)
}

func (m *MockCaptureView) HandleEvent(event *TEvent) bool {
	m.eventHandled = true
	return m.handleResult
}

func (m *MockCaptureView) Draw() {
	// Empty stub for testing
}

// Add all required TView methods
func (m *MockCaptureView) Select(mode SelectMode)                 { m.selectHelper(m, mode) }
func (m *MockCaptureView) SetState(flags StateFlags, enable bool) { m.setStateHelper(m, flags, enable) }
func (m *MockCaptureView) Focus() bool                            { return m.focusHelper(m) }
func (m *MockCaptureView) Locate(bounds TRect)                    { m.locateHelper(m, bounds) }
func (m *MockCaptureView) MoveTo(x, y int)                        { m.moveToHelper(m, x, y) }
func (m *MockCaptureView) GrowTo(x, y int)                        { m.growToHelper(m, x, y) }
func (m *MockCaptureView) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}
func (m *MockCaptureView) Show()                                    { m.showHelper(m) }
func (m *MockCaptureView) Hide()                                    { m.hideHelper(m) }
func (m *MockCaptureView) BlockCursor()                             { m.blockCursorHelper(m) }
func (m *MockCaptureView) NormalCursor()                            { m.normalCursorHelper(m) }
func (m *MockCaptureView) ResetCursor()                             { m.TViewCore.ResetCursor() }
func (m *MockCaptureView) ShutDown()                                { m.shutDownHelper(m) }
func (m *MockCaptureView) DrawView()                                { /* empty stub for testing */ }
func (m *MockCaptureView) DrawUnderRect(rect TRect, lastView TView) { /* empty stub for testing */ }
func (m *MockCaptureView) MakeFirst()                               { /* empty stub for testing */ }
func (m *MockCaptureView) PutInFrontOf(target TView)                { /* empty stub for testing */ }
func (m *MockCaptureView) NextView() TView                          { return m.nextViewHelper(m) }
func (m *MockCaptureView) PrevView() TView                          { return m.prevViewHelper(m) }

func TestTProgram_CaptureStackBasics(t *testing.T) {
	// Create a minimal TApplication for testing
	app := NewTApplication(
		nil, // screen
		nil, // status line
		nil, // menu bar
		func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) },
	)

	// Test empty stack
	if app.PeekCapture() != nil {
		t.Error("PeekCapture should return nil for empty stack")
	}

	if app.PopCapture() != nil {
		t.Error("PopCapture should return nil for empty stack")
	}

	// Test push
	view1 := NewMockCaptureView("view1", true)
	app.PushCapture(view1)

	if app.PeekCapture() != view1 {
		t.Error("PeekCapture should return view1")
	}

	// Push another
	view2 := NewMockCaptureView("view2", true)
	app.PushCapture(view2)

	if app.PeekCapture() != view2 {
		t.Error("PeekCapture should return view2 (top of stack)")
	}

	// Test pop
	popped := app.PopCapture()
	if popped != view2 {
		t.Error("PopCapture should return view2")
	}

	if app.PeekCapture() != view1 {
		t.Error("After pop, PeekCapture should return view1")
	}

	// Pop last item
	popped = app.PopCapture()
	if popped != view1 {
		t.Error("PopCapture should return view1")
	}

	if app.PeekCapture() != nil {
		t.Error("Stack should be empty after popping all items")
	}
}

func TestTProgram_PushCaptureNil(t *testing.T) {
	app := NewTApplication(
		nil, // screen
		nil, // status line
		nil, // menu bar
		func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) },
	)

	// Pushing nil should be safe (no-op)
	app.PushCapture(nil)

	if app.GetCaptureStack().Depth() != 0 {
		t.Error("Pushing nil should not add to stack")
	}
}

func TestTProgram_RouteToCapture(t *testing.T) {
	app := NewTApplication(nil, nil, nil, func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) })

	// Create test event
	event := &TEvent{What: EvKeyDown}

	// Empty stack should not handle
	if app.RouteToCapture(event) {
		t.Error("Empty capture stack should not handle events")
	}

	// Add view that doesn't handle events
	view1 := NewMockCaptureView("view1", false)
	app.PushCapture(view1)

	if app.RouteToCapture(event) {
		t.Error("Should return false when view doesn't handle event")
	}

	if !view1.eventHandled {
		t.Error("View should have received the event")
	}

	// Add view that handles events
	view2 := NewMockCaptureView("view2", true)
	app.PushCapture(view2)

	// Reset view1
	view1.eventHandled = false

	if !app.RouteToCapture(event) {
		t.Error("Should return true when view handles event")
	}

	if !view2.eventHandled {
		t.Error("View2 should have received the event")
	}

	if view1.eventHandled {
		t.Error("View1 should not have received event (view2 handled it)")
	}
}

func TestTProgram_RouteToCapture_Order(t *testing.T) {
	app := NewTApplication(nil, nil, nil, func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) })

	// Push three views
	view1 := NewMockCaptureView("view1", false) // doesn't handle
	view2 := NewMockCaptureView("view2", true)  // handles
	view3 := NewMockCaptureView("view3", true)  // handles

	app.PushCapture(view1)
	app.PushCapture(view2)
	app.PushCapture(view3)

	event := &TEvent{What: EvKeyDown}

	if !app.RouteToCapture(event) {
		t.Error("Should return true when top view handles event")
	}

	// Only view3 (top) should have handled it
	if !view3.eventHandled {
		t.Error("View3 (top) should have handled the event")
	}

	if view2.eventHandled {
		t.Error("View2 should not have received event")
	}

	if view1.eventHandled {
		t.Error("View1 should not have received event")
	}
}

func TestTProgram_ClearCapture(t *testing.T) {
	app := NewTApplication(nil, nil, nil, func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) })

	// Add some views
	app.PushCapture(NewMockCaptureView("view1", true))
	app.PushCapture(NewMockCaptureView("view2", true))
	app.PushCapture(NewMockCaptureView("view3", true))

	if app.captureStack.Depth() != 3 {
		t.Error("Should have 3 views on stack")
	}

	// Clear the stack
	app.ClearCapture()

	if app.captureStack != nil {
		t.Error("Stack should be nil after clear")
	}

	if app.PeekCapture() != nil {
		t.Error("PeekCapture should return nil after clear")
	}
}

// Benchmark capture stack operations
func BenchmarkTProgram_PushPopCapture(b *testing.B) {
	app := NewTApplication(nil, nil, nil, func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) })

	view := NewMockCaptureView("bench", true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app.PushCapture(view)
		app.PopCapture()
	}
}

func BenchmarkTProgram_RouteToCapture(b *testing.B) {
	app := NewTApplication(nil, nil, nil, func(bounds TRect) *TDeskTop { return NewTDeskTop(bounds) })

	// Create a stack with 5 views
	for i := 0; i < 5; i++ {
		app.PushCapture(NewMockCaptureView("view", false))
	}

	event := &TEvent{What: EvKeyDown}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app.RouteToCapture(event)
	}
}
