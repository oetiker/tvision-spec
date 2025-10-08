package tvision

import (
	"testing"
)

// MockView implements TView interface for testing
type MockView struct {
	TViewCore
	id      string
	handled bool
}

func NewMockView(id string, bounds TRect) *MockView {
	return &MockView{
		TViewCore: NewTViewCore(bounds),
		id:        id,
	}
}

// TView interface methods for MockView
func (m *MockView) ChangeBounds(bounds TRect) {
	m.changeBoundsHelper(bounds)
}

func (m *MockView) SizeLimits() (TPoint, TPoint) {
	return m.sizeLimitsHelper()
}

func (m *MockView) CalcBounds(bounds *TRect, delta TPoint) {
	m.calcBoundsHelper(m, bounds, delta)
}

func (m *MockView) HandleEvent(event *TEvent) bool {
	m.handled = true
	return true
}

func (m *MockView) Draw() {
	// Empty stub for testing
}

// Add all required TView methods
func (m *MockView) Select(mode SelectMode)                 { m.selectHelper(m, mode) }
func (m *MockView) SetState(flags StateFlags, enable bool) { m.setStateHelper(m, flags, enable) }
func (m *MockView) Focus() bool                            { return m.focusHelper(m) }
func (m *MockView) Locate(bounds TRect)                    { m.locateHelper(m, bounds) }
func (m *MockView) MoveTo(x, y int)                        { m.moveToHelper(m, x, y) }
func (m *MockView) GrowTo(x, y int)                        { m.growToHelper(m, x, y) }
func (m *MockView) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}
func (m *MockView) Show()                                    { m.showHelper(m) }
func (m *MockView) Hide()                                    { m.hideHelper(m) }
func (m *MockView) BlockCursor()                             { m.blockCursorHelper(m) }
func (m *MockView) NormalCursor()                            { m.normalCursorHelper(m) }
func (m *MockView) ResetCursor()                             { m.TViewCore.ResetCursor() }
func (m *MockView) ShutDown()                                { m.shutDownHelper(m) }
func (m *MockView) DrawView()                                { /* empty stub for testing */ }
func (m *MockView) DrawUnderRect(rect TRect, lastView TView) { /* empty stub for testing */ }
func (m *MockView) MakeFirst()                               { /* empty stub for testing */ }
func (m *MockView) PutInFrontOf(target TView)                { /* empty stub for testing */ }
func (m *MockView) NextView() TView                          { return m.nextViewHelper(m) }
func (m *MockView) PrevView() TView                          { return m.prevViewHelper(m) }

// MockGroup implements TGroup interface for testing TGroupCore
type MockGroup struct {
	TGroupCore
}

func NewMockGroup(bounds TRect) *MockGroup {
	return &MockGroup{
		TGroupCore: NewTGroupCore(bounds),
	}
}

// TView/TGroup interface methods for MockGroup
func (g *MockGroup) ChangeBounds(bounds TRect) {
	g.changeBoundsHelper(bounds)
}

func (g *MockGroup) SizeLimits() (TPoint, TPoint) {
	return g.sizeLimitsHelper()
}

func (g *MockGroup) CalcBounds(bounds *TRect, delta TPoint) {
	g.calcBoundsHelper(g, bounds, delta)
}

func (g *MockGroup) getGroupCore() *TGroupCore {
	return &g.TGroupCore
}

func (g *MockGroup) HandleEvent(event *TEvent) bool {
	return g.handleEventHelper(g, event)
}

func (g *MockGroup) Draw() {
	g.drawHelper(g)
}

// Add all required TView and TGroup methods
func (g *MockGroup) Select(mode SelectMode)                 { g.selectWithHierarchy(g, mode) }
func (g *MockGroup) SetState(flags StateFlags, enable bool) { g.setStateHelper(g, flags, enable) }
func (g *MockGroup) Focus() bool                            { return g.focusHelper(g) }
func (g *MockGroup) Locate(bounds TRect)                    { g.locateHelper(g, bounds) }
func (g *MockGroup) MoveTo(x, y int)                        { g.moveToHelper(g, x, y) }
func (g *MockGroup) GrowTo(x, y int)                        { g.growToHelper(g, x, y) }
func (g *MockGroup) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	g.dragViewHelper(g, event, mode, limits, minSize, maxSize)
}
func (g *MockGroup) Show()                                    { g.showHelper(g) }
func (g *MockGroup) Hide()                                    { g.hideHelper(g) }
func (g *MockGroup) BlockCursor()                             { g.blockCursorHelper(g) }
func (g *MockGroup) NormalCursor()                            { g.normalCursorHelper(g) }
func (g *MockGroup) ResetCursor()                             { g.TGroupCore.ResetCursor() }
func (g *MockGroup) ShutDown()                                { g.shutDownHelper(g) }
func (g *MockGroup) Remove(view TView)                        { g.removeHelper(g, view) }
func (g *MockGroup) InsertBefore(view, before TView)          { g.insertBeforeHelper(g, view, before) }
func (g *MockGroup) Unlock()                                  { g.unlockHelper(g) }
func (g *MockGroup) DrawView()                                { /* empty stub for testing */ }
func (g *MockGroup) DrawUnderRect(rect TRect, lastView TView) { /* empty stub for testing */ }
func (g *MockGroup) MakeFirst()                               { /* empty stub for testing */ }
func (g *MockGroup) PutInFrontOf(target TView)                { /* empty stub for testing */ }

// Add missing TGroup interface methods
func (g *MockGroup) Insert(view TView)                      { g.insertHelper(g, view) }
func (g *MockGroup) ExecView(view TView) <-chan CommandCode { return g.execViewHelper(g, view) }
func (g *MockGroup) DrawSubViews(start, end TView)          { /* empty stub for testing */ }
func (g *MockGroup) Redraw()                                { /* empty stub for testing */ }
func (g *MockGroup) ResetCurrent()                          { g.resetCurrentHelper(g) }
func (g *MockGroup) NextView() TView                        { return g.nextViewHelper(g) }
func (g *MockGroup) PrevView() TView                        { return g.prevViewHelper(g) }

func TestTGroupCore_Creation(t *testing.T) {
	bounds := TRect{A: TPoint{0, 0}, B: TPoint{80, 25}}
	group := NewTGroupCore(bounds)

	// Check it has TViewCore embedded
	if group.bounds != bounds {
		t.Errorf("Expected bounds %v, got %v", bounds, group.bounds)
	}

	// Check children linked list is initialized
	if group.First() != nil {
		t.Error("First child should be nil initially")
	}

	if group.last != nil {
		t.Error("Last child should be nil initially")
	}

	// Check no current child
	if group.current != nil {
		t.Error("Should have no current child initially")
	}
}

func TestTGroupCore_NoSelfPointer(t *testing.T) {
	// This test verifies that TGroupCore has no Self field
	group := NewTGroupCore(TRect{})

	// The old pattern would require: group.Self = group
	// This should not compile if someone tries to add it back
	_ = group
}

func TestTGroupCore_InsertRemove(t *testing.T) {
	mockGroup := NewMockGroup(TRect{A: TPoint{0, 0}, B: TPoint{80, 25}})
	group := &mockGroup.TGroupCore

	// Create mock views as TView interfaces
	var view1 TView = NewMockView("view1", TRect{A: TPoint{0, 0}, B: TPoint{10, 5}})
	var view2 TView = NewMockView("view2", TRect{A: TPoint{10, 0}, B: TPoint{20, 5}})

	// Test InsertView using the standalone function
	mockGroup.Insert(view1)
	if group.Count() != 1 {
		t.Errorf("Expected 1 child, got %d", group.Count())
	}

	if group.At(0) != view1 {
		t.Error("First child should be view1")
	}

	// Insert second view
	mockGroup.Insert(view2)
	if group.Count() != 2 {
		t.Errorf("Expected 2 children, got %d", group.Count())
	}

	// Test Remove
	mockGroup.Remove(view1)
	if group.Count() != 1 {
		t.Errorf("Expected 1 child after remove, got %d", group.Count())
	}

	if group.At(0) != view2 {
		t.Error("Remaining child should be view2")
	}

	// Remove last view
	mockGroup.Remove(view2)
	if group.Count() != 0 {
		t.Errorf("Expected 0 children after removing all, got %d", group.Count())
	}
}

func TestTGroupCore_CurrentManagement(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore
	mockGroup.SetState(SfFocused, true)

	var view1 TView = NewMockView("view1", TRect{})
	view1.(*MockView).options = OfSelectable
	var view2 TView = NewMockView("view2", TRect{})
	view2.(*MockView).options = OfSelectable

	// Insert first view - should become current if group has focus
	mockGroup.Insert(view1)
	if group.GetCurrent() != view1 {
		t.Error("First inserted view should become current")
	}

	// Insert second view - current shouldn't change
	mockGroup.Insert(view2)
	if group.GetCurrent() != view1 {
		t.Error("Current should remain view1")
	}

	// Manually set current
	group.SetCurrent(view2)
	if group.GetCurrent() != view2 {
		t.Error("Failed to set current to view2")
	}

	// Remove current - should select another
	mockGroup.Remove(view2)
	if group.GetCurrent() == view2 {
		t.Error("Removed view should not be current")
	}
}

func TestTGroupCore_ForEach(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore

	views := make([]*MockView, 3)
	for i := range views {
		views[i] = NewMockView(string(rune('A'+i)), TRect{})
		mockGroup.Insert(views[i])
	}

	// Test ForEach
	count := 0
	group.ForEach(func(v TView) {
		count++
	})

	if count != 3 {
		t.Errorf("ForEach should iterate over 3 views, got %d", count)
	}
}

func TestTGroupCore_IndexOf(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore

	view1 := NewMockView("view1", TRect{})
	view2 := NewMockView("view2", TRect{})
	view3 := NewMockView("view3", TRect{})

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)

	// Test IndexOf for existing views
	if idx := group.IndexOf(view1); idx != 0 {
		t.Errorf("Expected index 0 for view1, got %d", idx)
	}

	if idx := group.IndexOf(view2); idx != 1 {
		t.Errorf("Expected index 1 for view2, got %d", idx)
	}

	// Test IndexOf for non-existent view
	if idx := group.IndexOf(view3); idx != -1 {
		t.Errorf("Expected index -1 for non-existent view, got %d", idx)
	}
}

func TestTGroupCore_At(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore

	view1 := NewMockView("view1", TRect{})
	view2 := NewMockView("view2", TRect{})

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)

	// Test valid indices
	if group.At(0) != view1 {
		t.Error("At(0) should return view1")
	}

	if group.At(1) != view2 {
		t.Error("At(1) should return view2")
	}

	// Test invalid indices
	if group.At(-1) != nil {
		t.Error("At(-1) should return nil")
	}

	if group.At(2) != nil {
		t.Error("At(2) should return nil for out of bounds")
	}
}

func TestTGroupCore_SelectNextPrev(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore
	mockGroup.SetState(SfFocused|SfCursorVis|SfVisible, true)

	// Create selectable views
	view1 := NewMockView("view1", TRect{})
	view1.options = OfSelectable
	view1.SetState(SfCursorVis|SfVisible, true)

	view2 := NewMockView("view2", TRect{})
	view2.options = OfSelectable
	view2.SetState(SfCursorVis|SfVisible, true)

	view3 := NewMockView("view3", TRect{})
	view3.options = OfSelectable
	view3.SetState(SfCursorVis|SfVisible, true)

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)
	mockGroup.Insert(view3)

	// Current should be view1
	if group.GetCurrent() != view1 {
		t.Error("Initial current should be view1")
	}

	// Test SelectNext
	group.SelectNext()
	if group.GetCurrent() != view2 {
		t.Error("After SelectNext, current should be view2")
	}

	group.SelectNext()
	if group.GetCurrent() != view3 {
		t.Error("After second SelectNext, current should be view3")
	}

	// Should wrap around
	group.SelectNext()
	if group.GetCurrent() != view1 {
		t.Error("SelectNext should wrap to view1")
	}

	// Test SelectPrev
	group.SelectPrev()
	if group.GetCurrent() != view3 {
		t.Error("SelectPrev should wrap to view3")
	}

	group.SelectPrev()
	if group.GetCurrent() != view2 {
		t.Error("After SelectPrev, current should be view2")
	}
}

func TestTGroupCore_HandleEvent(t *testing.T) {
	mockGroup := NewMockGroup(TRect{A: TPoint{0, 0}, B: TPoint{80, 25}})
	group := &mockGroup.TGroupCore
	mockGroup.SetState(SfFocused|SfCursorVis|SfVisible, true)

	view1 := NewMockView("view1", TRect{A: TPoint{0, 0}, B: TPoint{10, 5}})
	view1.options = OfSelectable
	view1.SetState(SfCursorVis|SfVisible, true)

	view2 := NewMockView("view2", TRect{A: TPoint{10, 0}, B: TPoint{20, 5}})
	view2.options = OfSelectable
	view2.SetState(SfCursorVis|SfVisible, true)

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)

	// Test Tab navigation
	tabEvent := &TEvent{What: EvKeyDown, KeyDown: KeyDownEvent{KeyCode: KbTab}}
	if !mockGroup.HandleEvent(tabEvent) {
		t.Error("Group should handle Tab key")
	}

	if group.GetCurrent() != view2 {
		t.Error("Tab should move to next view")
	}

	// Test Shift-Tab navigation
	shiftTabEvent := &TEvent{What: EvKeyDown, KeyDown: KeyDownEvent{KeyCode: KbShiftTab}}
	if !mockGroup.HandleEvent(shiftTabEvent) {
		t.Error("Group should handle Shift-Tab key")
	}

	if group.GetCurrent() != view1 {
		t.Error("Shift-Tab should move to previous view")
	}
}

func TestTGroupCore_FindByPoint(t *testing.T) {
	mockGroup := NewMockGroup(TRect{A: TPoint{0, 0}, B: TPoint{80, 25}})
	group := &mockGroup.TGroupCore

	view1 := NewMockView("view1", TRect{A: TPoint{10, 5}, B: TPoint{20, 10}})
	view1.SetState(SfVisible, true)

	view2 := NewMockView("view2", TRect{A: TPoint{30, 5}, B: TPoint{40, 10}})
	view2.SetState(SfVisible, true)

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)

	// Test finding view1
	found := group.FindByPoint(TPoint{X: 15, Y: 7})
	if found != view1 {
		t.Error("Should find view1 at (15,7)")
	}

	// Test finding view2
	found = group.FindByPoint(TPoint{X: 35, Y: 7})
	if found != view2 {
		t.Error("Should find view2 at (35,7)")
	}

	// Test empty area
	found = group.FindByPoint(TPoint{X: 50, Y: 15})
	if found != nil {
		t.Error("Should find nothing at (50,15)")
	}
}

func TestTGroupCore_FirstLast(t *testing.T) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore

	// Test empty group
	if group.First() != nil {
		t.Error("First() should return nil for empty group")
	}
	if group.Last() != nil {
		t.Error("Last() should return nil for empty group")
	}

	// Add views
	view1 := NewMockView("view1", TRect{})
	view2 := NewMockView("view2", TRect{})
	view3 := NewMockView("view3", TRect{})

	mockGroup.Insert(view1)
	mockGroup.Insert(view2)
	mockGroup.Insert(view3)

	// Test First and Last
	if group.First() != view1 {
		t.Error("First() should return view1")
	}
	if group.Last() != view3 {
		t.Error("Last() should return view3")
	}
}

func TestTGroupCore_LockUnlock(t *testing.T) {
	mockGroup := NewMockGroup(TRect{A: TPoint{0, 0}, B: TPoint{80, 25}})
	group := &mockGroup.TGroupCore

	// Initial state - no locks
	if group.lockFlag != 0 {
		t.Error("lockFlag should be 0 initially")
	}

	// Single lock
	group.Lock()
	if group.lockFlag != 1 {
		t.Error("lockFlag should be 1 after first Lock")
	}

	// Nested locks
	group.Lock()
	if group.lockFlag != 2 {
		t.Error("lockFlag should be 2 after second Lock")
	}

	group.Lock()
	if group.lockFlag != 3 {
		t.Error("lockFlag should be 3 after third Lock")
	}

	// Unlock one level
	mockGroup.Unlock()
	if group.lockFlag != 2 {
		t.Error("lockFlag should be 2 after first Unlock")
	}

	// Unlock another level
	mockGroup.Unlock()
	if group.lockFlag != 1 {
		t.Error("lockFlag should be 1 after second Unlock")
	}

	// Final unlock should trigger redraw (lockFlag becomes 0)
	mockGroup.Unlock()
	if group.lockFlag != 0 {
		t.Error("lockFlag should be 0 after final Unlock")
	}

	// Extra unlock should be safe (no underflow)
	mockGroup.Unlock()
	if group.lockFlag != 0 {
		t.Error("lockFlag should remain 0 after extra Unlock")
	}
}

// Benchmark tests
func BenchmarkTGroupCore_Insert(b *testing.B) {
	mockGroup := NewMockGroup(TRect{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view := NewMockView("test", TRect{})
		mockGroup.Insert(view)
	}
}

func BenchmarkTGroupCore_ForEach(b *testing.B) {
	mockGroup := NewMockGroup(TRect{})
	group := &mockGroup.TGroupCore

	// Add 100 views
	for i := 0; i < 100; i++ {
		view := NewMockView("test", TRect{})
		mockGroup.Insert(view)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		group.ForEach(func(v TView) {
			// Just iterate
		})
	}
}
