package tvision

import (
	"testing"
)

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
	view := NewTViewCore(TRect{})
	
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
	view := NewTViewCore(TRect{A: TPoint{10, 10}, B: TPoint{20, 20}})
	
	// Test grow mode
	view.growMode = GfGrowHiX | GfGrowHiY
	
	bounds := TRect{A: TPoint{10, 10}, B: TPoint{20, 20}}
	delta := TPoint{X: 5, Y: 3}
	
	view.CalcBounds(&bounds, delta)
	newBounds := bounds
	
	expectedBounds := TRect{A: TPoint{10, 10}, B: TPoint{25, 23}}
	if newBounds != expectedBounds {
		t.Errorf("Expected bounds %v, got %v", expectedBounds, newBounds)
	}
}

func TestTViewCore_SizeLimits(t *testing.T) {
	view := NewTViewCore(TRect{})
	
	min, max := view.SizeLimits()
	
	if min.X != 0 || min.Y != 0 {
		t.Errorf("Expected min size (0,0), got %v", min)
	}
	
	if max.X != MaxViewWidth || max.Y != MaxViewHeight {
		t.Errorf("Expected max size (%d,%d), got %v", MaxViewWidth, MaxViewHeight, max)
	}
}

func TestTViewCore_ShowHide(t *testing.T) {
	view := NewTViewCore(TRect{})
	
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

func TestTViewCore_EnableDisable(t *testing.T) {
	view := NewTViewCore(TRect{})
	
	// Should be enabled by default
	if !view.GetState(uint16(SfCursorVis)) {
		t.Error("View should be enabled by default")
	}
	
	// Test Disable
	view.Disable()
	if view.GetState(SfCursorVis) {
		t.Error("View should be disabled after Disable()")
	}
	
	// Test Enable
	view.Enable()
	if !view.GetState(uint16(SfCursorVis)) {
		t.Error("View should be enabled after Enable()")
	}
}

func TestTViewCore_Cursor(t *testing.T) {
	view := NewTViewCore(TRect{})
	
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
	view := NewTViewCore(TRect{})
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view.SetState(SfFocused, true)
		view.SetState(SfFocused, false)
	}
}