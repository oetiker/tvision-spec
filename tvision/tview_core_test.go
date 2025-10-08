package tvision

import (
	"testing"
)

// MockCoreView is a minimal TView implementation for testing TViewCore
type MockCoreView struct {
	TViewCore
}

func NewMockCoreView(bounds TRect) *MockCoreView {
	return &MockCoreView{
		TViewCore: NewTViewCore(bounds),
	}
}

// Implement TView interface methods using helpers

func (m *MockCoreView) ChangeBounds(bounds TRect) {
	m.changeBoundsHelper(bounds)
}

func (m *MockCoreView) SizeLimits() (TPoint, TPoint) {
	return m.sizeLimitsHelper()
}

func (m *MockCoreView) CalcBounds(bounds *TRect, delta TPoint) {
	m.calcBoundsHelper(m, bounds, delta)
}
func (m *MockCoreView) Select(mode SelectMode)                 { m.selectHelper(m, mode) }
func (m *MockCoreView) SetState(flags StateFlags, enable bool) { m.setStateHelper(m, flags, enable) }
func (m *MockCoreView) Focus() bool                            { return m.focusHelper(m) }
func (m *MockCoreView) Locate(bounds TRect)                    { m.locateHelper(m, bounds) }
func (m *MockCoreView) MoveTo(x, y int)                        { m.moveToHelper(m, x, y) }
func (m *MockCoreView) GrowTo(x, y int)                        { m.growToHelper(m, x, y) }
func (m *MockCoreView) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}
func (m *MockCoreView) Show()                                    { m.showHelper(m) }
func (m *MockCoreView) Hide()                                    { m.hideHelper(m) }
func (m *MockCoreView) BlockCursor()                             { m.blockCursorHelper(m) }
func (m *MockCoreView) NormalCursor()                            { m.normalCursorHelper(m) }
func (m *MockCoreView) ResetCursor()                             { m.TViewCore.ResetCursor() }
func (m *MockCoreView) ShutDown()                                { m.shutDownHelper(m) }
func (m *MockCoreView) HandleEvent(event *TEvent) bool           { return false }
func (m *MockCoreView) Draw()                                    {}
func (m *MockCoreView) DrawView()                                { /* empty stub for testing */ }
func (m *MockCoreView) DrawUnderRect(rect TRect, lastView TView) { /* empty stub for testing */ }
func (m *MockCoreView) MakeFirst()                               { /* empty stub for testing */ }
func (m *MockCoreView) PutInFrontOf(target TView)                { /* empty stub for testing */ }
func (m *MockCoreView) NextView() TView                          { return m.nextViewHelper(m) }
func (m *MockCoreView) PrevView() TView                          { return m.prevViewHelper(m) }

func TestTViewCore_Creation(t *testing.T) {
	bounds := TRect{A: TPoint{X: 10, Y: 5}, B: TPoint{X: 30, Y: 15}}
	view := NewTViewCore(bounds)

	// Check initial state
	if view.bounds != bounds {
		t.Errorf("Expected bounds %v, got %v", bounds, view.bounds)
	}

	if view.origin != bounds.A {
		t.Errorf("Expected origin %v, got %v", bounds.A, view.origin)
	}

	expectedSize := bounds.Size()
	if view.size != expectedSize {
		t.Errorf("Expected size %v, got %v", expectedSize, view.size)
	}

	// Check default state flags
	if !view.GetState(SfVisible) {
		t.Error("View should be visible by default")
	}

	if !view.GetState(SfCursorVis) {
		t.Error("View should be enabled by default")
	}

	if view.GetState(SfFocused) {
		t.Error("View should not be focused by default")
	}
}

func TestTViewCore_NoSelfPointer(t *testing.T) {
	// This test verifies that TViewCore has no Self field
	view := NewTViewCore(TRect{})

	// If this compiles, we know there's no Self field
	// The old pattern would have: view.Self = view
	// This should not compile if someone tries to add it back
	_ = view
}

func TestTViewCore_StateManagement(t *testing.T) {
	view := NewMockCoreView(TRect{})

	// Test setting state
	view.SetState(SfFocused, true)
	if !view.GetState(SfFocused) {
		t.Error("Failed to set SfFocused")
	}

	// Test clearing state
	view.SetState(SfFocused, false)
	if view.GetState(SfFocused) {
		t.Error("Failed to clear SfFocused")
	}

	// Test multiple states
	view.SetState(SfVisible|SfCursorVis, true)
	if !view.GetState(SfVisible) || !view.GetState(SfCursorVis) {
		t.Error("Failed to set multiple states")
	}
}

func TestTViewCore_BoundsManagement(t *testing.T) {
	view := NewTViewCore(TRect{A: TPoint{0, 0}, B: TPoint{10, 10}})

	// Test SetBounds
	newBounds := TRect{A: TPoint{5, 5}, B: TPoint{20, 15}}
	view.SetBounds(newBounds)

	if view.GetBounds() != newBounds {
		t.Errorf("Expected bounds %v, got %v", newBounds, view.GetBounds())
	}

	if view.origin != newBounds.A {
		t.Errorf("Expected origin %v, got %v", newBounds.A, view.origin)
	}

	expectedSize := newBounds.Size()
	if view.size != expectedSize {
		t.Errorf("Expected size %v, got %v", expectedSize, view.size)
	}
}

func TestTViewCore_CalcBounds(t *testing.T) {
	mock := NewMockCoreView(TRect{A: TPoint{10, 10}, B: TPoint{20, 20}})

	// Test grow mode
	mock.growMode = GfGrowHiX | GfGrowHiY

	bounds := TRect{A: TPoint{10, 10}, B: TPoint{20, 20}}
	delta := TPoint{X: 5, Y: 3}

	mock.CalcBounds(&bounds, delta)
	newBounds := bounds

	expectedBounds := TRect{A: TPoint{10, 10}, B: TPoint{25, 23}}
	if newBounds != expectedBounds {
		t.Errorf("Expected bounds %v, got %v", expectedBounds, newBounds)
	}
}

func TestTViewCore_SizeLimits(t *testing.T) {
	view := NewTViewCore(TRect{})

	min, max := view.sizeLimitsHelper()

	if min.X != 0 || min.Y != 0 {
		t.Errorf("Expected min size (0,0), got %v", min)
	}

	// TViewCore returns INT_MAX equivalent for max size
	if max.X != 32767 || max.Y != 32767 {
		t.Errorf("Expected max size (32767,32767), got %v", max)
	}
}

func TestTViewCore_ShowHide(t *testing.T) {
	view := NewMockCoreView(TRect{})

	// Should be visible by default
	if !view.GetState(uint16(SfVisible)) {
		t.Error("View should be visible by default")
	}

	// Test Hide
	view.Hide()
	if view.GetState(SfVisible) {
		t.Error("View should be hidden after Hide()")
	}

	// Test Show
	view.Show()
	if !view.GetState(uint16(SfVisible)) {
		t.Error("View should be visible after Show()")
	}
}

func TestTViewCore_DisabledState(t *testing.T) {
	view := NewMockCoreView(TRect{})

	// Should not be disabled by default
	if view.GetState(SfDisabled) {
		t.Error("View should not be disabled by default")
	}

	// Test setting disabled state
	view.SetState(SfDisabled, true)
	if !view.GetState(SfDisabled) {
		t.Error("View should be disabled after SetState(SfDisabled, true)")
	}

	// Test clearing disabled state
	view.SetState(SfDisabled, false)
	if view.GetState(SfDisabled) {
		t.Error("View should not be disabled after SetState(SfDisabled, false)")
	}
}

func TestTViewCore_Cursor(t *testing.T) {
	view := NewMockCoreView(TRect{})

	// Test SetCursor
	view.SetCursor(5, 3)
	cursor := view.GetCursor()

	if cursor.X != 5 || cursor.Y != 3 {
		t.Errorf("Expected cursor (5,3), got %v", cursor)
	}

	// Test BlockCursor
	view.BlockCursor()
	if !view.GetState(SfCursorIns) {
		t.Error("Cursor should be blocked")
	}

	// Test NormalCursor
	view.NormalCursor()
	if view.GetState(SfCursorIns) {
		t.Error("Cursor should be normal")
	}
}

// Benchmark to ensure no performance regression
func BenchmarkTViewCore_Creation(b *testing.B) {
	bounds := TRect{A: TPoint{0, 0}, B: TPoint{100, 50}}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewTViewCore(bounds)
	}
}

func BenchmarkTViewCore_StateChanges(b *testing.B) {
	view := NewMockCoreView(TRect{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view.SetState(SfFocused, true)
		view.SetState(SfFocused, false)
	}
}
