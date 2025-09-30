package tvision

import (
	"testing"
)

// TestMenuCaptureIntegration tests basic menu capture handler creation and properties
func TestMenuCaptureIntegration(t *testing.T) {
	// Create menu structure
	fileMenu := NewTMenu(
		NewTMenuItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "",
			NewTMenuItem("~O~pen", CmOpen, KbCtrlO, HcNoContext, "",
				NewTMenuItem("~S~ave", CmSave, KbCtrlS, HcNoContext, "", nil))))

	menuBar := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 80, 1)),
		Menu:      NewTMenu(NewTSubMenuItem("~F~ile", 0, fileMenu, HcNoContext, nil)),
	}

	// Create menu capture handler
	menuHandler := NewTMenuCaptureHandler(menuBar, true) // isMenuBar = true

	// Verify handler was created
	if menuHandler == nil {
		t.Fatal("Failed to create menu capture handler")
	}

	// Verify handler properties
	if menuHandler.menuView != menuBar {
		t.Error("Handler menuView not set correctly")
	}

	if !menuHandler.isMenuBar {
		t.Error("Handler isMenuBar should be true")
	}

	if !menuHandler.firstEvent {
		t.Error("Handler firstEvent should be true initially")
	}

	if menuHandler.autoSelect {
		t.Error("Handler autoSelect should be false initially")
	}
}

// TestMenuAutoSelect tests auto-select behavior for menu bars
func TestMenuAutoSelect(t *testing.T) {
	// Create a menu bar handler
	menuBar := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 80, 1)),
		Menu:      NewTMenu(NewTMenuItem("~F~ile", 0, 0, HcNoContext, "", nil)),
	}

	handler := NewTMenuCaptureHandler(menuBar, true)

	// Initially autoSelect should be false
	if handler.autoSelect {
		t.Error("autoSelect should be false initially")
	}

	// Menu bars should enable autoSelect after mouse interaction (tested in visual tests)
	// This is verified through the handleMouseDown and handleMouseMove logic
}

// TestMenuMouseTracking tests mouse interaction properties
func TestMenuMouseTracking(t *testing.T) {
	// Create menu with items
	menu := NewTMenu(
		NewTMenuItem("Item 1", CmNew, 0, HcNoContext, "",
			NewTMenuItem("Item 2", CmOpen, 0, HcNoContext, "", nil)))

	menuView := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 20, 5)),
		Menu:      menu,
	}

	handler := NewTMenuCaptureHandler(menuView, false)

	// Verify mouseActive starts false
	if handler.mouseActive {
		t.Error("mouseActive should be false initially")
	}

	// Actual mouse tracking is tested in visual tests
}

// TestMenuKeyboardShortcuts tests hotkey handling properties
func TestMenuKeyboardShortcuts(t *testing.T) {
	// Create menu with hotkeys
	menu := NewTMenu(
		NewTMenuItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "",
			NewTMenuItem("~O~pen", CmOpen, KbCtrlO, HcNoContext, "", nil)))

	menuView := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 20, 5)),
		Menu:      menu,
	}

	// Test FindItem (hotkey lookup)
	item := menuView.FindItem('N')
	if item == nil || item.Command != CmNew {
		t.Error("FindItem should find item by hotkey character")
	}

	item = menuView.FindItem('n') // Test case insensitive
	if item == nil || item.Command != CmNew {
		t.Error("FindItem should be case insensitive")
	}

	// Test HotKey (full key code lookup) is tested in visual tests
}

// TestMenuSubmenuTransitions tests submenu handler properties
func TestMenuSubmenuTransitions(t *testing.T) {
	// Create menu with submenu
	submenu := NewTMenu(
		NewTMenuItem("Sub Item 1", CmNew, 0, HcNoContext, "", nil))

	menu := NewTMenu(
		NewTSubMenuItem("~F~ile", 0, submenu, HcNoContext, nil))

	menuView := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 20, 3)),
		Menu:      menu,
	}

	handler := NewTMenuCaptureHandler(menuView, false)

	// Verify lastTargetItem starts nil
	if handler.lastTargetItem != nil {
		t.Error("lastTargetItem should be nil initially")
	}

	// Actual submenu transitions are tested in visual tests
}

// TestMenuFirstEventProtection tests first event flag behavior
func TestMenuFirstEventProtection(t *testing.T) {
	menu := NewTMenu(
		NewTMenuItem("Item 1", CmNew, 0, HcNoContext, "", nil))

	menuView := &TMenuView{
		TViewCore: NewTViewCore(NewTRect(0, 0, 20, 3)),
		Menu:      menu,
	}

	handler := NewTMenuCaptureHandler(menuView, false)

	// Verify firstEvent starts true
	if !handler.firstEvent {
		t.Error("firstEvent should be true initially to prevent immediate close")
	}

	// The firstEvent flag prevents the first mouse down from closing the menu
	// This is tested in visual tests
}

// TestGetCtrlChar tests the new Ctrl+char extraction function
func TestGetCtrlChar(t *testing.T) {
	tests := []struct {
		keyCode  uint32
		expected byte
	}{
		{1, 'A'},   // Ctrl+A
		{2, 'B'},   // Ctrl+B
		{26, 'Z'},  // Ctrl+Z
		{0, 0},     // No ctrl char
		{27, 0},    // ESC (not a ctrl+letter)
		{100, 0},   // Random key
	}

	for _, tt := range tests {
		result := GetCtrlChar(tt.keyCode)
		if result != tt.expected {
			t.Errorf("GetCtrlChar(%d) = %d, want %d", tt.keyCode, result, tt.expected)
		}
	}
}