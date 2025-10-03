package tvision

import "strings"

// TMenuItem represents a menu item
type TMenuItem struct {
	Name     string
	Command  uint16
	KeyCode  uint32  // Changed to uint32 for new key encoding
	HelpCtx  uint16
	Disabled bool
	Next     *TMenuItem
	SubMenu  *TMenu
	Param    string // Additional parameter for menu item
}

// NewTMenuItem creates a new menu item
func NewTMenuItem(name string, command uint16, keyCode uint32, helpCtx uint16, param string, next *TMenuItem) *TMenuItem {
	return &TMenuItem{
		Name:     name,
		Command:  command,
		KeyCode:  keyCode,
		HelpCtx:  helpCtx,
		Param:    param,
		Next:     next,
		Disabled: false,
	}
}

// NewTSubMenuItem creates a new submenu item
func NewTSubMenuItem(name string, keyCode uint32, subMenu *TMenu, helpCtx uint16, next *TMenuItem) *TMenuItem {
	return &TMenuItem{
		Name:    name,
		KeyCode: keyCode,
		SubMenu: subMenu,
		HelpCtx: helpCtx,
		Next:    next,
	}
}

// NewLine creates a separator menu item
func NewLine() *TMenuItem {
	return &TMenuItem{}
}

// TSubMenu is a helper type for creating submenus
type TSubMenu struct {
	*TMenuItem
}

// NewTSubMenu creates a new submenu
func NewTSubMenu(name string, keyCode uint32) *TSubMenu {
	return &TSubMenu{
		TMenuItem: &TMenuItem{
			Name:    name,
			KeyCode: keyCode,
			SubMenu: NewTMenu(nil),
			HelpCtx: HcNoContext,
		},
	}
}

// Append adds a menu item to this submenu
func (s *TSubMenu) Append(item *TMenuItem) {
	if s.SubMenu == nil {
		s.SubMenu = NewTMenu(nil)
	}
	if s.SubMenu.Items == nil {
		s.SubMenu.Items = item
		s.SubMenu.Default = item
	} else {
		cur := s.SubMenu.Items
		for cur.Next != nil {
			cur = cur.Next
		}
		cur.Next = item
	}
}

// AppendSeparator adds a separator line to this submenu
func (s *TSubMenu) AppendSeparator() {
	s.Append(NewLine())
}

// Append appends a menu item to this one
func (m *TMenuItem) Append(next *TMenuItem) {
	m.Next = next
}

// TMenu represents a menu
type TMenu struct {
	Items   *TMenuItem
	Default *TMenuItem
}

// NewTMenu creates a new menu
func NewTMenu(items *TMenuItem) *TMenu {
	return &TMenu{
		Items:   items,
		Default: items,
	}
}

// NewTMenuWithDefault creates a new menu with a default item
func NewTMenuWithDefault(items *TMenuItem, deflt *TMenuItem) *TMenu {
	return &TMenu{
		Items:   items,
		Default: deflt,
	}
}

// TMenuView is the base class for menu views
type TMenuView struct {
	TViewCore  // Value embedding, no pointer
	Menu               *TMenu
	ParentMenu         *TMenuView
	Current            *TMenuItem
	putClickEventOnExit bool   // C++ line 169: Whether to put click event on exit
}

// NewTMenuView creates a new menu view
func NewTMenuView(bounds TRect, menu *TMenu, parent *TMenuView) *TMenuView {
	m := &TMenuView{
		TViewCore:           NewTViewCore(bounds),
		Menu:                menu,
		ParentMenu:          parent,
		putClickEventOnExit: true,  // C++ default
	}
	m.eventMask |= EvBroadcast
	// No Self pointer needed!
	
	return m
}

// Select implements TView interface
// selectHelper - Menu views don't participate in selection
func (m *TMenuView) selectViewHelper(actual TView, mode SelectMode) {
	m.selectBasic(m, mode)
}

// drawViewHelper passes through to TViewCore (will be overridden by TMenuBar and TMenuBox)

// FindItem finds a menu item by its shortcut character
func (m *TMenuView) FindItem(ch byte) *TMenuItem {
	if m.Menu == nil {
		return nil
	}
	
	for item := m.Menu.Items; item != nil; item = item.Next {
		if item.Name != "" {
			// Find the shortcut character (marked with ~)
			if idx := strings.Index(item.Name, "~"); idx != -1 && idx+1 < len(item.Name) {
				shortcut := item.Name[idx+1]
				// Case insensitive comparison
				if shortcut == ch || 
				   (shortcut >= 'A' && shortcut <= 'Z' && shortcut+32 == ch) ||
				   (shortcut >= 'a' && shortcut <= 'z' && shortcut-32 == ch) {
					return item
				}
			}
		}
	}
	return nil
}

// HotKey finds a menu item by its hotkey
func (m *TMenuView) HotKey(key uint32) *TMenuItem {
	if m.Menu == nil {
		return nil
	}
	
	for item := m.Menu.Items; item != nil; item = item.Next {
		if item.KeyCode == key && !item.Disabled {
			return item
		}
		if item.SubMenu != nil {
			// Check submenu items
			if subItem := m.findHotKey(item.SubMenu.Items, key); subItem != nil {
				return subItem
			}
		}
	}
	return nil
}

// findHotKey is a helper to recursively find hotkeys
func (m *TMenuView) findHotKey(items *TMenuItem, key uint32) *TMenuItem {
	for item := items; item != nil; item = item.Next {
		if item.KeyCode == key && !item.Disabled {
			return item
		}
		if item.SubMenu != nil {
			if subItem := m.findHotKey(item.SubMenu.Items, key); subItem != nil {
				return subItem
			}
		}
	}
	return nil
}

// GetItemRect gets the rectangle for a menu item
func (m *TMenuView) GetItemRect(item *TMenuItem) TRect {
	// This will be overridden by TMenuBar and TMenuBox
	return NewTRect(0, 0, 0, 0)
}

// getItemRectVirtual calls GetItemRect through virtual dispatch
func (m *TMenuView) getItemRectVirtual(item *TMenuItem) TRect {
	// In idiomatic Go, we use interface methods instead of type assertions
	// This should be handled by the concrete type's GetItemRect method
	return m.GetItemRect(item)
}

// Helper functions for menu system

// GetMenuItemRect returns the rectangle for a menu item, handling polymorphism correctly
// This is needed because Go doesn't have virtual methods like C++
func GetMenuItemRect(view TView, item *TMenuItem) TRect {
	switch v := view.(type) {
	case *TMenuBar:
		return v.GetItemRect(item)
	case *TMenuBox:
		return v.GetItemRect(item)
	case *TMenuPopup:
		// TMenuPopup embeds TMenuBox, so use its method
		return v.TMenuBox.GetItemRect(item)
	case *TMenuView:
		// Check if this is a menubar (height = 1)
		if v.bounds.Size().Y == 1 {
			// This is a menubar - calculate horizontal position
			r := NewTRect(1, 0, 1, 1)
			for menuItem := v.Menu.Items; menuItem != nil; menuItem = menuItem.Next {
				r.A.X = r.B.X
				if menuItem.Name != "" {
					r.B.X += CStrLen(menuItem.Name) + 2
				}
				if menuItem == item {
					LogDebug("GetMenuItemRect: Found menubar item %s at %v", item.Name, r)
					return r
				}
			}
		}
		// Default TMenuView handling
		return v.GetItemRect(item)
	default:
		LogDebug("GetMenuItemRect: Unknown type %T, returning zero rect", view)
		return NewTRect(0, 0, 0, 0)
	}
}

// MouseInView checks if a point is within the view's bounds
func (m *TMenuView) MouseInView(p TPoint) bool {
	localP := MakeLocal(p, m.origin)
	r := m.GetExtent()
	return r.Contains(localP)
}

// trackMouse updates the current menu item based on mouse position (C++ tmnuview.cpp:96-108)
func (m *TMenuView) trackMouse(event *TEvent, mouseActive *bool) {
	if m.Menu == nil {
		return
	}

	localMouse := MakeLocal(event.Mouse.Where, m.origin)

	// Iterate through menu items to find which one contains the mouse
	for item := m.Menu.Items; item != nil; item = item.Next {
		itemRect := GetMenuItemRect(m, item)
		if itemRect.Contains(localMouse) {
			m.Current = item
			*mouseActive = true
			return
		}
	}
}

// CommandEnabled checks if a command is enabled
func CommandEnabled(command uint16) bool {
	// Check if command is valid
	if command == 0 {
		return false
	}
	
	// Get the application's command state
	// This would normally check with TView::commandEnabled
	// which broadcasts to the application
	return IsCommandEnabled(command)
}

// IsCommandEnabled is the global command state checker
// Applications can override this or use EnableCommand/DisableCommand
var IsCommandEnabled = defaultCommandEnabled

// Command enable/disable state tracking
var disabledCommands = make(map[uint16]bool)

// defaultCommandEnabled is the default command state checker
func defaultCommandEnabled(command uint16) bool {
	// Check if explicitly disabled
	if disabled, exists := disabledCommands[command]; exists && disabled {
		return false
	}
	
	// Standard commands that might be disabled
	switch command {
	case CmUndo, CmCut, CmCopy, CmPaste, CmClear:
		// These depend on having a focused editor/input
		// For now, enable them
		return true
	case CmSave, CmSaveAs:
		// These depend on having something to save
		return true
	default:
		return true
	}
}

// EnableCommand enables a specific command
func EnableCommand(command uint16) {
	delete(disabledCommands, command)
	// TODO: Trigger menu update
}

// DisableCommand disables a specific command
func DisableCommand(command uint16) {
	disabledCommands[command] = true
	// TODO: Trigger menu update
}

// SetCommandState sets the enabled state of a command
func SetCommandState(command uint16, enabled bool) {
	if enabled {
		EnableCommand(command)
	} else {
		DisableCommand(command)
	}
}

// UpdateMenu updates the menu item states based on current command states
func (m *TMenuView) UpdateMenu() {
	if m.Menu == nil {
		return
	}
	
	changed := false
	for item := m.Menu.Items; item != nil; item = item.Next {
		if item.Command != 0 {
			// Check if command state changed
			shouldBeDisabled := !CommandEnabled(item.Command)
			if item.Disabled != shouldBeDisabled {
				item.Disabled = shouldBeDisabled
				changed = true
			}
		}
		
		// Recursively update submenus
		if item.SubMenu != nil {
			// Create a temporary menu view to update the submenu
			tempView := &TMenuView{Menu: item.SubMenu}
			tempView.UpdateMenu()
		}
	}
	
	// Redraw if anything changed
	if changed {
		m.DrawView()
	}
}

// handleEventHelper handles events for TMenuView (matching C++ lines 501-536)
func (m *TMenuView) handleEventViewHelper(actual TView, event *TEvent) bool {
	if m.Menu == nil {
		return false
	}

	LogDebug("TMenuView.HandleEvent (%T): event.What=%d, receiver=%p", m, event.What, m)

	if event.What == EvMouseDown {
		LogDebug("TMenuView.HandleEvent: MouseDown at global %v, local %v",
			event.Mouse.Where, MakeLocal(event.Mouse.Where, m.origin))
	}
	
	switch event.What {
	case EvMouseDown:
		m.doASelect(event)
		return true
		
	case EvKeyDown:
		// C++ lines 509-523
		altChar := GetAltChar(event.KeyDown.KeyCode)
		if altChar != 0 {
			LogDebug("TMenuView.HandleEvent: KeyDown event, KeyCode=%d, AltChar=%c", event.KeyDown.KeyCode, altChar)
		} else {
			LogDebug("TMenuView.HandleEvent: KeyDown event, KeyCode=%d (not an Alt+letter key)", event.KeyDown.KeyCode)
		}
		if altChar != 0 && m.FindItem(altChar) != nil {
			LogDebug("TMenuView.HandleEvent: Found menu item for Alt+%c, calling doASelect", altChar)
			m.doASelect(event)
			return true
		} else {
			p := m.HotKey(event.KeyDown.KeyCode)
			if p != nil && CommandEnabled(p.Command) {
				event.What = EvCommand
				event.Message.Command = p.Command
				event.Message.InfoPtr = nil  // C++ line 519
				m.PutEvent(event)
				ClearEvent(event)
				return true
			}
		}
		
	case EvCommand:
		LogDebug("TMenuView.HandleEvent: Got command %d (CmMenu=%d)", event.Message.Command, CmMenu)
		if event.Message.Command == CmMenu {
			LogDebug("TMenuView.HandleEvent: Processing CmMenu command")
			m.doASelect(event)
			return true
		}
		
	case EvBroadcast:
		if event.Message.Command == CmCommandSetChanged {
			m.UpdateMenu()
		}
	}
	
	return false
}

// doASelect enters modal menu execution (matching C++ lines 488-499)
func (m *TMenuView) doASelect(event *TEvent) {
	LogDebug("TMenuView.doASelect: Menu activation, event.What=%d, receiver type=%T", event.What, m)

	// Find which menu item was clicked/activated
	var targetItem *TMenuItem
	var itemRect TRect  // Store the calculated item rectangle for later use

	// Get the program early so we can use it throughout
	prog := GetProgram(m)
	
	if event.What == EvCommand && event.Message.Command == CmMenu {
		// F10 pressed - select first menu item if none selected
		LogDebug("TMenuView.doASelect: CmMenu command - selecting first item")
		if m.Current == nil && m.Menu != nil && m.Menu.Items != nil {
			// Select the first non-separator item
			for item := m.Menu.Items; item != nil; item = item.Next {
				if item.Name != "" && item.SubMenu != nil {
					targetItem = item
					LogDebug("TMenuView.doASelect: Selected first menu item: %s", item.Name)
					break
				}
			}
		} else if m.Current != nil {
			// Already have a current item, use it
			targetItem = m.Current
			LogDebug("TMenuView.doASelect: Using current item: %s", targetItem.Name)
		}
	} else if event.What == EvKeyDown {
		// Alt+letter pressed - find matching menu item
		altChar := GetAltChar(event.KeyDown.KeyCode)
		LogDebug("TMenuView.doASelect: Alt+key pressed, char=%c", altChar)
		if altChar != 0 {
			targetItem = m.FindItem(altChar)
			if targetItem != nil {
				LogDebug("TMenuView.doASelect: Found menu item for Alt+%c: %s", altChar, targetItem.Name)
			}
		}
	} else if event.What == EvMouseDown {
		LogDebug("TMenuView.doASelect: Mouse click at global %v, origin %v", event.Mouse.Where, m.origin)
		localMouse := MakeLocal(event.Mouse.Where, m.origin)
		LogDebug("TMenuView.doASelect: Local mouse position %v", localMouse)
		
		// We need to call the correct GetItemRect method based on the actual type
		// Since this doASelect method is called from TMenuBar.HandleEvent but runs on the embedded TMenuView,
		// we need to walk up to find the containing TMenuBar
		LogDebug("TMenuView.doASelect: receiver m is type %T", m)
		
		
		// Check if this TMenuView is embedded in a TMenuBar by looking at the bounds
		// Menu bars have height 1, menu boxes have height > 1
		if m.bounds.Size().Y == 1 {
			// This is likely a menu bar - we need to simulate TMenuBar.GetItemRect
			// Let's implement the menu bar logic directly here
			r := NewTRect(1, 0, 1, 1)
			for item := m.Menu.Items; item != nil; item = item.Next {
				r.A.X = r.B.X
				if item.Name != "" {
					r.B.X += CStrLen(item.Name) + 2
				}
				LogDebug("TMenuView.doASelect: Checking item %s at rect %v", item.Name, r)
				if r.Contains(localMouse) {
					targetItem = item
					itemRect = r  // Save the rectangle for later use
					LogDebug("TMenuView.doASelect: Found target item %s at rect %v", item.Name, r)
					break
				}
			}
		} else {
			// This is a menu box - use the menu box logic
			LogDebug("TMenuView.doASelect: Using menu box item detection")
			// For now, fall back to the original logic
			for item := m.Menu.Items; item != nil; item = item.Next {
				if item.Name == "" {
					continue // Skip separators
				}
				rect := m.GetItemRect(item)
				LogDebug("TMenuView.doASelect: Checking item %s at rect %v", item.Name, rect)
				if rect.Contains(localMouse) {
					targetItem = item
					LogDebug("TMenuView.doASelect: Found target item %s", item.Name)
					break
				}
			}
		}
		if targetItem == nil {
			LogDebug("TMenuView.doASelect: No item found at local position %v", localMouse)
		}
	}
	
	// Only create capture handler if we're opening a submenu
	if targetItem != nil && targetItem.SubMenu != nil {
		LogDebug("TMenuView.doASelect: Opening submenu for %s", targetItem.Name)

		if prog == nil {
			LogDebug("TMenuView.doASelect: ERROR - GetProgram returned nil")
			return
		}

		// CRITICAL FIX: Close any existing menu handlers first
		// We must remove ALL menu views from display BEFORE opening the new one
		if prog.GetCaptureStack() != nil {
			stack := prog.GetCaptureStack()
			if stack.Depth() > 0 {
				// Get all handlers on the stack (LIFO order)
				allHandlers := stack.GetHandlers()
				var handlersToClose []*TMenuCaptureHandler

				// Collect all menu handlers
				for _, handler := range allHandlers {
					if menuHandler, ok := handler.(*TMenuCaptureHandler); ok {
						handlersToClose = append(handlersToClose, menuHandler)
					}
				}

				// STEP 1: Remove all menu views from the display (without individual redraws)
				for _, handler := range handlersToClose {
					if handler.menuBox != nil {
						owner := handler.menuBox.GetOwner()
						if owner != nil {
							LogDebug("TMenuView.doASelect: Removing menu view for handler %s", handler.GetID())
							owner.Remove(handler.menuBox)
						}
					}
				}

				// STEP 2: Pop all handlers from the stack
				for len(handlersToClose) > 0 {
					if stack.Depth() > 0 {
						stack.Pop()
						handlersToClose = handlersToClose[:len(handlersToClose)-1]
					} else {
						break
					}
				}

				// STEP 3: Force a single complete redraw AFTER all menus are removed
				prog.DrawView()
				LogDebug("TMenuView.doASelect: All old menus removed and screen redrawn")
			}
		}

		// Set current item for visual feedback
		LogDebug("TMenuView.doASelect: Setting Current from %v to %v, receiver type=%T", m.Current, targetItem, m)
		m.Current = targetItem

		// For menubars, we need to redraw the actual TMenuBar, not just the embedded TMenuView
		isMenuBar := m.bounds.Size().Y == 1
		if isMenuBar && m.owner != nil {
			// This is likely an embedded TMenuView in a TMenuBar
			// Find the actual menubar in the owner's children
			LogDebug("TMenuView.doASelect: Looking for menubar to redraw")
			if _, ok := m.owner.(*TApplication); ok {
				menuBar := GetMenuBar(m)
				if menuBar != nil {
					LogDebug("TMenuView.doASelect: Redrawing menubar %T", menuBar)
					menuBar.DrawView()
				}
			} else {
				LogDebug("TMenuView.doASelect: Redrawing menu view")
				m.DrawView()
			}
		} else {
			LogDebug("TMenuView.doASelect: Redrawing menu view")
			m.DrawView()
		}

		// Calculate submenu bounds (matching C++ implementation exactly)
		// Use the itemRect we calculated earlier if it's valid (for menubar case)
		// Otherwise call GetItemRect (for menubox case)
		r := itemRect
		if r.IsEmpty() && targetItem != nil {
			// For menu boxes or if we didn't find itemRect earlier
			// Use the helper function that handles polymorphism correctly
			r = GetMenuItemRect(m, targetItem)
			LogDebug("TMenuView.doASelect: GetMenuItemRect returned %v", r)
		}
		LogDebug("TMenuView.doASelect: Using item rect %v", r)
		LogDebug("TMenuView.doASelect: origin=%v, bounds=%v", m.origin, m.bounds)
		
		// C++: r.a.x = r.a.x + origin.x;
		r.A.X = r.A.X + m.origin.X
		
		// C++: r.a.y = r.b.y + origin.y;
		r.A.Y = r.B.Y + m.origin.Y
		
		// C++: r.b = owner->size;
		if m.owner != nil {
			ownerSize := m.owner.GetExtent().Size()
			r.B = ownerSize
		}
		
		// C++: if( size.y == 1 ) r.a.x--;
		if m.bounds.Size().Y == 1 {
			r.A.X--
		}
		
		LogDebug("TMenuView.doASelect: Final submenu bounds=%v", r)
		
		// Create the submenu view
		submenuView := m.newSubView(r, targetItem.SubMenu, m)
		
		// Insert the submenu into the application so it gets drawn
		if m.owner != nil {
			m.owner.Insert(submenuView)
			submenuView.SetState(SfVisible|SfExposed, true)  // Ensure the menu is visible and exposed for drawing
			submenuView.DrawView()  // Draw immediately to ensure it's visible
			LogDebug("TMenuView.doASelect: Inserted submenu into owner, visible=%v, exposed=%v",
				submenuView.GetState(SfVisible), submenuView.GetState(SfExposed))
		}
		
		// Get the menu view to work with - keep the actual view type intact
		var menuView *TMenuView
		if box, ok := submenuView.(*TMenuBox); ok {
			// Use the TMenuBox's embedded TMenuView for menu operations
			// but keep submenuView as TMenuBox for drawing
			menuView = box.TMenuView
		} else if view, ok := submenuView.(*TMenuView); ok {
			menuView = view
		} else {
			LogDebug("TMenuView.doASelect: ERROR - submenuView is neither *TMenuBox nor *TMenuView, got %T", submenuView)
			return
		}

		// FIX 2: UNCONDITIONALLY initialize current from menu.Default (C++ tmnuview.cpp:193)
		// The C++ code does NOT check if current == nil before setting it
		if menuView.Menu != nil {
			menuView.Current = menuView.Menu.Default
			// If Default is nil, find first enabled item
			if menuView.Current == nil && menuView.Menu.Items != nil {
				for item := menuView.Menu.Items; item != nil; item = item.Next {
					if item.Name != "" && !item.Disabled {
						menuView.Current = item
						LogDebug("TMenuView.doASelect: Set current to first enabled item %s", item.Name)
						break
					}
				}
			} else {
				LogDebug("TMenuView.doASelect: Set current from menu.Default to %v", menuView.Current)
			}
			// Draw the submenu to ensure it's visible
			submenuView.DrawView()
		}

		// NOW create capture handler for the submenu - use menuView for menu logic
		// but the handler will draw through menuBox which has the proper drawHelper
		handler := NewTMenuCaptureHandler(menuView, false)
		handler.menuBox = submenuView // Store reference to the actual view for removal and drawing
		handler.current = menuView.Current // Set handler's current to match menu view
		
		// Log whether this is a nested submenu or top-level dropdown
		if m.ParentMenu != nil {
			LogDebug("TMenuView.doASelect: Pushing nested submenu handler")
		} else {
			LogDebug("TMenuView.doASelect: Pushing top-level dropdown handler")
		}

		if prog != nil {
			prog.PushCaptureHandler(handler)
		}
		LogDebug("TMenuView.doASelect: Created capture handler for submenu")
		
	} else if targetItem != nil && targetItem.Command != 0 {
		// Direct command - execute it
		LogDebug("TMenuView.doASelect: Executing command %d for %s", targetItem.Command, targetItem.Name)
		event.What = EvCommand
		event.Message.Command = targetItem.Command
		m.PutEvent(event)
	} else {
		LogDebug("TMenuView.doASelect: No valid target item found")
	}
	
	ClearEvent(event)
}

// CreateCaptureHandler creates a custom capture handler for menu execution
// This allows ExecView to use menu-specific navigation and behavior
func (m *TMenuView) CreateCaptureHandler(group TGroup) TCaptureHandler {
	isMenuBar := (m.bounds.Size().Y == 1)
	return NewTMenuCaptureHandler(m, isMenuBar)
}

// Execute executes the menu using the unified ExecView pattern
// Returns a channel that will receive the selected command when the menu closes
func (m *TMenuView) Execute() <-chan CommandCode {
	owner := m.GetOwner()
	if owner == nil {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// Use the unified ExecView from owner group
	group, ok := owner.(TGroup)
	if !ok {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// ExecView will call our CreateCaptureHandler method
	return group.ExecView(m)
}
// Menu action enumeration
type menuAction int

const (
	doNothing menuAction = iota
	doSelect
	doReturn
)

// newSubView creates a new submenu view
func (m *TMenuView) newSubView(bounds TRect, menu *TMenu, parent *TMenuView) TView {
	LogDebug("TMenuView.newSubView: Input bounds=%v, Owner=%T", bounds, m.owner)
	
	// Get owner's extent for bounds checking
	if m.owner != nil {
		ownerExtent := m.owner.GetExtent()
		LogDebug("TMenuView.newSubView: Owner extent=%v", ownerExtent)
		
		// Calculate proper bounds for the submenu
		if bounds.B.X > ownerExtent.B.X {
			width := bounds.B.X - bounds.A.X
			bounds.A.X = ownerExtent.B.X - width
			bounds.B.X = ownerExtent.B.X
		}
		if bounds.B.Y > ownerExtent.B.Y {
			bounds.B.Y = ownerExtent.B.Y
		}
	}
	LogDebug("TMenuView.newSubView: Adjusted bounds=%v", bounds)
	
	// Create menu box for the submenu
	box := NewTMenuBox(bounds, menu, parent)
	return box
}

// TMenuBar represents the menu bar at the top of the screen
type TMenuBar struct {
	*TMenuView
}

// NextView implements TView interface with proper receiver
func (m *TMenuBar) NextView() TView {
	return m.TMenuView.nextViewHelper(m)
}

// PrevView implements TView interface with proper receiver
func (m *TMenuBar) PrevView() TView {
	return m.TMenuView.prevViewHelper(m)
}

// NewTMenuBar creates a new menu bar
func NewTMenuBar(bounds TRect, menu *TMenu) *TMenuBar {
	m := &TMenuBar{
		TMenuView: NewTMenuView(bounds, menu, nil),
	}
	m.options = OfPreProcess
	m.eventMask = EvMouseDown | EvKeyDown | EvCommand | EvBroadcast
	m.growMode = GfGrowHiX
	// No Self pointer needed!
	
	return m
}

// Select implements TView interface
func (m *TMenuBar) Select(mode SelectMode) {
	m.selectBasic(m, mode)
}

// drawHelper implements the helper pattern for TMenuBar drawing
func (m *TMenuBar) drawHelper(actual TView) {
	// Get size from bounds
	size := m.bounds.Size()

	// Clear the menu bar with theme color
	buf := NewTDrawBuffer(size.X)
	color := GetThemeColor(ThemeMenuBar)
	buf.MoveChar(0, ' ', color, size.X)
	m.WriteBuf(0, 0, size.X, 1, buf)

	if m.Menu == nil {
		return
	}

	// Draw menu items
	x := 1
	for item := m.Menu.Items; item != nil; item = item.Next {
		if item.Name == "" {
			continue // Skip separators in menu bar
		}

		name := item.Name
		if item.Disabled {
			color = GetThemeColor(ThemeMenuDisabled)
		} else if item == m.Current {
			color = GetThemeColor(ThemeMenuBarSelected)
		} else {
			color = GetThemeColor(ThemeMenuBar)
		}

		// Calculate display length (without tildes)
		displayLen := CStrLen(name)

		// Create buffer for menu item
		itemBuf := NewTDrawBuffer(displayLen)
		hotkeyColor := GetThemeColor(ThemeMenuHotkey)

		// Use the MoveCStr method to handle tilde-marked hotkeys
		itemBuf.MoveCStr(0, name, color, hotkeyColor)

		// Write the item buffer to screen
		if x+displayLen <= size.X {
			m.WriteBuf(x, 0, displayLen, 1, itemBuf)
			x += displayLen + 2 // Add spacing between items
		}
	}
}


// GetItemRect returns the rectangle for a menu item in the menu bar
func (m *TMenuBar) GetItemRect(item *TMenuItem) TRect {
	if m.Menu == nil {
		LogDebug("TMenuBar.GetItemRect: m.Menu is nil")
		return NewTRect(0, 0, 0, 0)
	}
	
	LogDebug("TMenuBar.GetItemRect: Looking for item %p with name %s", item, item.Name)
	
	// Match C++ implementation which starts at (1,0,1,1)
	r := NewTRect(1, 0, 1, 1)
	
	for current := m.Menu.Items; current != nil; current = current.Next {
		r.A.X = r.B.X
		if current.Name != "" {
			r.B.X += CStrLen(current.Name) + 2
		}
		LogDebug("TMenuBar.GetItemRect: Checking current %p with name %s, r=%v", current, current.Name, r)
		if current == item {
			LogDebug("TMenuBar.GetItemRect: Found match! Returning %v", r)
			return r
		}
	}
	
	LogDebug("TMenuBar.GetItemRect: No match found, returning zero rect")
	return NewTRect(0, 0, 0, 0)
}

// HandleEvent handles menu bar events
func (m *TMenuBar) HandleEvent(event *TEvent) bool {
	// TMenuBar doesn't override HandleEvent in C++
	// Just call the base class
	return m.TMenuView.HandleEvent(event)
}

// Execute runs the menu bar modally
func (m *TMenuBar) Execute() <-chan CommandCode {
	// TMenuBar uses the base TMenuView.Execute implementation
	// which handles horizontal navigation and submenu opening
	return m.TMenuView.Execute()
}

// SetState implements TView interface
func (m *TMenuBar) SetState(flags StateFlags, enable bool) {
	m.setStateViewHelper(m, flags, enable)
}

// Focus implements TView interface
func (m *TMenuBar) Focus() bool {
	return m.focusHelper(m)
}

// Locate implements TView interface
func (m *TMenuBar) Locate(bounds TRect) {
	m.locateHelper(m, bounds)
}

// DragView implements TView interface
func (m *TMenuBar) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	m.dragViewHelper(m, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (m *TMenuBar) Show() {
	m.showHelper(m)
}

// Hide implements TView interface
func (m *TMenuBar) Hide() {
	m.hideHelper(m)
}

// BlockCursor implements TView interface
func (m *TMenuBar) BlockCursor() {
	m.blockCursorHelper(m)
}

// NormalCursor implements TView interface
func (m *TMenuBar) NormalCursor() {
	m.normalCursorHelper(m)
}

// ShutDown implements TView interface
func (m *TMenuBar) ShutDown() {
	m.shutDownHelper(m)
}


// MakeFirst implements TView interface
func (m *TMenuBar) MakeFirst() {
	m.makeFirstHelper(m)
}

// PutInFrontOf implements TView interface
func (m *TMenuBar) PutInFrontOf(target TView) {
	m.putInFrontOfHelper(m, target)
}

// TMenuBox represents a dropdown menu box
type TMenuBox struct {
	*TMenuView
}

// getMenuBoxBounds calculates the proper bounds for a menu box
func getMenuBoxBounds(bounds TRect, menu *TMenu) TRect {
	w := 10 // minimum width
	h := 2  // top and bottom borders

	if menu != nil {
		// Calculate required width and height
		for item := menu.Items; item != nil; item = item.Next {
			if item.Name != "" {
				l := CStrLen(item.Name) + 6 // margins and potential arrow
				if item.Command == 0 {
					l += 3 // submenu arrow
				} else if item.Param != "" {
					l += len(item.Param) + 2
				}
				if l > w {
					w = l
				}
			}
			h++
		}
	}

	// Adjust bounds to fit
	r := bounds
	if r.A.X+w < r.B.X {
		r.B.X = r.A.X + w
	} else {
		r.A.X = r.B.X - w
	}

	if r.A.Y+h < r.B.Y {
		r.B.Y = r.A.Y + h
	} else {
		r.A.Y = r.B.Y - h
	}

	return r
}

// NewTMenuBox creates a new menu box
func NewTMenuBox(bounds TRect, menu *TMenu, parentMenu *TMenuView) *TMenuBox {
	// Auto-size the menu box based on content
	bounds = getMenuBoxBounds(bounds, menu)
	
	m := &TMenuBox{
		TMenuView: NewTMenuView(bounds, menu, parentMenu),
	}
	m.state |= SfShadow // Menu boxes have shadows
	m.options = OfPreProcess
	m.eventMask = EvMouseDown | EvMouseUp | EvMouseMove | EvKeyDown
	
	// No Self pointer needed!
	
	return m
}
// prevViewHelper implements TView interface
func (m *TMenuBox) prevViewViewHelper(actual TView) TView {
	if m.next == nil {
		return nil
	}
	if m.next == actual {
		return actual // Single node points to itself
	}
	// Traverse the circular list to find predecessor
	prev := m.next
	for prev.NextView() != actual {
		prev = prev.NextView()
		if prev == nil {
			return nil // Safety check
		}
	}
	return prev
}


// drawHelper draws the menu box
func (m *TMenuBox) drawHelper(actual TView) {
	// Draw shadow if enabled
	if m.GetState(SfShadow) && m.GetState(SfVisible) {
		m.DrawShadow()
	}

	// Draw frame
	m.drawFrame()

	if m.Menu == nil {
		return
	}

	// Draw menu items
	y := 1
	for item := m.Menu.Items; item != nil; item = item.Next {
		if item.Name == "" {
			// Draw separator line
			m.drawSeparator(y)
		} else {
			// Draw menu item
			m.drawItem(y, item)
		}
		y++
	}

	// Screen will be flushed automatically in event loop
}

// DrawShadow draws the shadow for the menu box
func (m *TMenuBox) DrawShadow() {
	// Get shadow color using parent-query approach
	shadowColor := GetShadowColorForView(m, ThemeMenuBoxShadow)

	// Get menu box bounds
	bounds := m.GetBounds()
	size := bounds.Size()

	// Draw right edge shadow (vertical line)
	// Starts at Y=ShadowSize.Y (skips top-right corner)
	// Extends down the full height of the view
	if ShadowSize.X > 0 {
		buf := NewTDrawBuffer(ShadowSize.X)
		for y := ShadowSize.Y; y < size.Y; y++ {
			// Read existing cells and preserve characters
			for x := 0; x < ShadowSize.X; x++ {
				ch, _ := m.ReadScreenCell(size.X+x, y)
				buf.MoveChar(x, ch, shadowColor, 1)
			}
			m.WriteBuf(size.X, y, ShadowSize.X, 1, buf)
		}
	}

	// Draw bottom edge shadow (horizontal line)
	// Starts at X=ShadowSize.X (skips bottom-left corner)
	// Extends across the full width plus shadow width
	if ShadowSize.Y > 0 {
		width := size.X + ShadowSize.X - ShadowSize.X
		buf := NewTDrawBuffer(width)
		for y := 0; y < ShadowSize.Y; y++ {
			// Read existing cells and preserve characters
			for x := 0; x < width; x++ {
				ch, _ := m.ReadScreenCell(ShadowSize.X+x, size.Y+y)
				buf.MoveChar(x, ch, shadowColor, 1)
			}
			m.WriteBuf(ShadowSize.X, size.Y+y, width, 1, buf)
		}
	}
}

// drawFrame draws the menu box frame
func (m *TMenuBox) drawFrame() {
	size := m.bounds.Size()
	color := GetThemeColor(ThemeMenuNormal)
	
	// Get frame characters from theme
	frameChars := GetCurrentTheme().Chars.FrameSingle
	
	// Top border
	buf := NewTDrawBuffer(size.X)
	buf.MoveChar(0, frameChars.TopLeft, color, 1)  // Top-left corner
	buf.MoveChar(1, frameChars.Horizontal, color, size.X-2)  // Horizontal line
	buf.MoveChar(size.X-1, frameChars.TopRight, color, 1)  // Top-right corner
	m.WriteBuf(0, 0, size.X, 1, buf)
	
	// Bottom border
	bottomBuf := NewTDrawBuffer(size.X)
	bottomBuf.MoveChar(0, frameChars.BottomLeft, color, 1)  // Bottom-left corner
	bottomBuf.MoveChar(1, frameChars.Horizontal, color, size.X-2)  // Horizontal line
	bottomBuf.MoveChar(size.X-1, frameChars.BottomRight, color, 1)  // Bottom-right corner
	m.WriteBuf(0, m.bounds.Size().Y-1, size.X, 1, bottomBuf)
}

// drawSeparator draws a separator line
func (m *TMenuBox) drawSeparator(y int) {
	size := m.bounds.Size()
	color := GetThemeColor(ThemeMenuNormal)
	
	// Get frame characters from theme
	frameChars := GetCurrentTheme().Chars.FrameSingle
	
	buf := NewTDrawBuffer(size.X)
	buf.MoveChar(0, frameChars.LeftConnect, color, 1)          // Left tee
	buf.MoveChar(1, frameChars.Horizontal, color, size.X-2)  // Horizontal line
	buf.MoveChar(size.X-1, frameChars.RightConnect, color, 1) // Right tee
	m.WriteBuf(0, y, size.X, 1, buf)
}

// drawItem draws a menu item
func (m *TMenuBox) drawItem(y int, item *TMenuItem) {
	size := m.bounds.Size()
	var attr TColorAttr
	if item.Disabled {
		attr = GetThemeColor(ThemeMenuDisabled)
	} else if item == m.Current {
		attr = GetThemeColor(ThemeMenuSelected)
	} else {
		attr = GetThemeColor(ThemeMenuNormal)
	}
	
	// Get frame characters from theme
	frameChars := GetCurrentTheme().Chars.FrameSingle
	
	// Create draw buffer for entire line
	buf := NewTDrawBuffer(size.X)
	
	// Draw left border
	buf.MoveChar(0, frameChars.Vertical, GetThemeColor(ThemeMenuNormal), 1)
	
	// Fill content area with spaces
	buf.MoveChar(1, ' ', attr, size.X-2)
	
	// Add the menu item text with hotkey support
	// Hotkeys should always be visible with a different color
	hotkeyAttr := GetThemeColor(ThemeMenuHotkey)
	if item.Disabled {
		// For disabled items, use the same color for both text and hotkey
		hotkeyAttr = attr
	}
	
	// Use MoveCStr to handle tilde-marked hotkeys
	buf.MoveCStr(2, item.Name, attr, hotkeyAttr)
	
	// Add submenu arrow or parameter text
	if item.Command == 0 && item.SubMenu != nil {
		// Draw submenu arrow from theme
		buf.MoveChar(size.X-3, GetCurrentTheme().Chars.MenuSubmenuArrow, attr, 1)
	} else if item.Param != "" {
		// Draw parameter text (e.g., "Alt-X") right-aligned  
		paramStart := size.X - 3 - len(item.Param)
		if paramStart > 2+CStrLen(item.Name)+1 {
			buf.MoveStr(paramStart, item.Param, attr)
		}
	}
	
	// Draw right border
	buf.MoveChar(size.X-1, frameChars.Vertical, GetThemeColor(ThemeMenuNormal), 1)
	
	m.WriteBuf(0, y, size.X, 1, buf)
}

// GetItemRect returns the rectangle for a menu item in the menu box
func (m *TMenuBox) GetItemRect(item *TMenuItem) TRect {
	if m.Menu == nil {
		return NewTRect(0, 0, 0, 0)
	}
	
	size := m.bounds.Size()
	y := 1
	for current := m.Menu.Items; current != nil; current = current.Next {
		if current == item {
			return NewTRect(1, y, size.X-1, y+1)
		}
		y++
	}
	
	return NewTRect(0, 0, 0, 0)
}

// TMenuPopup represents a popup menu
type TMenuPopup struct {
	*TMenuBox
}

// NewTMenuPopup creates a new popup menu
func NewTMenuPopup(bounds TRect, menu *TMenu) *TMenuPopup {
	// Auto-size the popup based on content
	bounds = getMenuBoxBounds(bounds, menu)
	
	p := &TMenuPopup{
		TMenuBox: NewTMenuBox(bounds, menu, nil),
	}
	
	// Popup menus should be topmost and modal
	p.state |= SfModal
	p.options |= OfCentered
	
	// No Self pointer needed!
	
	return p
}

// Execute executes the popup menu and returns the selected command via channel
func (p *TMenuPopup) Execute() <-chan CommandCode {
	// Execute the menu and return the result channel
	return p.TMenuBox.Execute()
}

// HandleEvent handles popup menu events
func (p *TMenuPopup) HandleEvent(event *TEvent) bool {
	// Special handling for popup menus
	switch event.What {
	case EvMouseDown:
		// Click outside closes popup immediately
		if !p.MouseInView(event.Mouse.Where) {
			event.What = EvCommand
			event.Message.Command = CmCancel
			p.PutEvent(event)
			ClearEvent(event)
			return true
		}
		
	case EvKeyDown:
		// Check for direct hotkey selection (C++ tmenupop.cpp:42-55)
		var item *TMenuItem

		// First try Ctrl+char
		if ch := GetCtrlChar(event.KeyDown.KeyCode); ch != 0 {
			item = p.FindItem(ch)
		}

		// Then try hotkey
		if item == nil {
			item = p.HotKey(event.KeyDown.KeyCode)
		}

		// If item found and command is enabled, execute it directly
		if item != nil && item.Command != 0 && CommandEnabled(item.Command) {
			event.What = EvCommand
			event.Message.Command = item.Command
			event.Message.InfoPtr = nil
			p.PutEvent(event)
			ClearEvent(event)
			// Fall through to base class to finish handling
		} else if GetAltChar(event.KeyDown.KeyCode) != 0 {
			// Alt+char but no matching item, just clear event
			ClearEvent(event)
		} else {
			// Handle navigation and ESC keys
			switch event.KeyDown.KeyCode {
			case KbUp, KbDown, KbLeft, KbRight, KbHome, KbEnd, KbEnter:
				// Let base class handle navigation
			case KbEsc:
				// Close popup
				event.What = EvCommand
				event.Message.Command = CmCancel
				p.PutEvent(event)
				ClearEvent(event)
				return true
			default:
				// Other key, close popup
				event.What = EvCommand
				event.Message.Command = CmCancel
				p.PutEvent(event)
				ClearEvent(event)
				return true
			}
		}
	}
	
	// Let base class handle the event
	return p.TMenuBox.HandleEvent(event)
}

// ShowPopupMenu shows a popup menu at the specified position and returns selected command
// This is a blocking convenience function that waits for the menu result
func ShowPopupMenu(menu *TMenu, where TPoint) CommandCode {
	// Calculate bounds for popup at the specified position
	bounds := NewTRect(where.X, where.Y, where.X+20, where.Y+10)

	// Create and execute the popup
	popup := NewTMenuPopup(bounds, menu)

	// Execute the popup and wait for result
	resultChan := popup.Execute()
	return <-resultChan
}

// MenuAction represents the current action state in a menu
type MenuAction int

// TMenuCaptureHandler handles menu navigation and selection through capture stack
// This replaces the local event loop in C++ TMenuView::execute()
type TMenuCaptureHandler struct {
	TCaptureHandlerCore

	// View references
	menuView      *TMenuView             // The menu view being handled
	menuBox       TView                  // The actual menu box view (for removal)
	parentHandler TCaptureHandler        // Parent menu (if submenu)

	// Result handling
	resultChan chan CommandCode          // Channel to return selected command
	result     CommandCode               // The selected command code

	// State machine - preserves C++ logic exactly
	action         MenuAction            // Current action (doNothing, doSelect, doReturn)
	current        *TMenuItem            // Currently highlighted item
	lastTargetItem *TMenuItem            // Last opened submenu (prevents immediate reopen)
	itemShown      *TMenuItem            // Last drawn item (for redraw optimization)

	// Behavior flags - from C++ implementation
	autoSelect  bool                    // Auto-open submenus on hover
	firstEvent  bool                    // First event protection flag
	mouseActive bool                    // Mouse interaction occurred

	// Configuration
	isMenuBar bool                      // Horizontal menu bar vs vertical popup
}

// NewTMenuCaptureHandler creates a new menu capture handler
func NewTMenuCaptureHandler(menuView *TMenuView, isMenuBar bool) *TMenuCaptureHandler {
	h := &TMenuCaptureHandler{
		TCaptureHandlerCore: NewTCaptureHandlerCore(menuView),
		menuView:           menuView,
		isMenuBar:          isMenuBar,
		resultChan:         make(chan CommandCode, 1),
		action:             MenuDoNothing,
		firstEvent:         true,  // Protect against immediate close
		autoSelect:         false, // Disabled initially, enabled after first interaction
	}

	// FIX 1: Initialize current from menu.Default (C++ tmnuview.cpp:193)
	// This is UNCONDITIONAL to match C++ behavior
	if menuView != nil && menuView.Menu != nil {
		h.current = menuView.Menu.Default
		// If Default is nil, find first enabled item
		if h.current == nil {
			for item := menuView.Menu.Items; item != nil; item = item.Next {
				if item.Name != "" && !item.Disabled {
					h.current = item
					break
				}
			}
		}
		LogDebug("NewTMenuCaptureHandler: Initialized current from menu.Default to %v", h.current)
	}

	return h
}

// HandleEvent processes menu events
func (h *TMenuCaptureHandler) HandleEvent(event *TEvent) bool {
	LogDebug("TMenuCaptureHandler.HandleEvent: Handler %s got event What=%d",
		h.GetID(), event.What)
	
	// Preserve exact C++ menu logic from TMenuView::execute()
	
	switch event.What {
	case EvKeyDown:
		LogDebug("TMenuCaptureHandler.HandleEvent: Calling handleKeyDown for handler %s", h.GetID())
		return h.handleKeyDown(event)
	case EvMouseDown:
		LogDebug("TMenuCaptureHandler.HandleEvent: Calling handleMouseDown")
		return h.handleMouseDown(event)
	case EvMouseMove:
		return h.handleMouseMove(event)
	case EvMouseUp:
		return h.handleMouseUp(event)
	case EvCommand:
		return h.handleCommand(event)
	}
	
	return false
}

// handleKeyDown processes keyboard navigation
func (h *TMenuCaptureHandler) handleKeyDown(event *TEvent) bool {
	key := event.KeyDown.KeyCode
	LogDebug("TMenuCaptureHandler.handleKeyDown: Handler %s got key %d (KbUp=%d, KbDown=%d, KbLeft=%d, KbRight=%d)", 
		h.GetID(), key, KbUp, KbDown, KbLeft, KbRight)
	
	switch key {
	case KbEsc:
		// ESC closes menu
		LogDebug("TMenuCaptureHandler.handleKeyDown: ESC pressed, calling closeMenu()")
		h.closeMenu()
		LogDebug("TMenuCaptureHandler.handleKeyDown: closeMenu() completed, action=%v", h.action)
		// The handler will be popped from the stack when action == MenuDoReturn
		return true
		
	case KbEnter:
		// Select current item
		if h.current != nil && !h.current.Disabled {
			h.selectItem(h.current)
			return true
		}
		
	case KbUp:
		if !h.isMenuBar {
			h.navigateUp()
			return true
		}
		
	case KbDown:
		if h.isMenuBar {
			// Down opens submenu in menu bar
			if h.current != nil && h.current.SubMenu != nil {
				h.openSubmenu(h.current)
				return true
			}
		} else {
			h.navigateDown()
			return true
		}
		
	case KbLeft:
		LogDebug("TMenuCaptureHandler.handleKeyDown: KbLeft pressed, isMenuBar=%v", h.isMenuBar)
		if h.isMenuBar {
			LogDebug("TMenuCaptureHandler.handleKeyDown: Calling navigateLeft for menubar")
			h.navigateLeft()
			return true
		} else if h.parentHandler != nil {
			// In submenu, left returns to parent (cascade menu behavior)
			LogDebug("TMenuCaptureHandler.handleKeyDown: In submenu with parent handler, closing submenu")
			LogDebug("TMenuCaptureHandler.handleKeyDown: Parent handler type: %T", h.parentHandler)
			h.action = MenuDoReturn

			// Close the submenu view from the display
			if h.menuBox != nil {
				owner := h.menuBox.GetOwner()
				if owner != nil {
					owner.Remove(h.menuBox)
					owner.DrawView()
					LogDebug("TMenuCaptureHandler.handleKeyDown: Removed submenu from display")
				}
			}

			// Pop from capture stack
			if h.stack != nil {
				h.stack.Pop()
				LogDebug("TMenuCaptureHandler.handleKeyDown: Popped submenu handler from stack")
			}
			return true
		} else {
			// In dropdown, navigate the parent menubar directly
			// C++ uses event putback + execute() return, but Go's capture stack requires direct navigation
			LogDebug("TMenuCaptureHandler.handleKeyDown: In dropdown, navigating left on parent menubar")
			if h.menuView != nil && h.menuView.ParentMenu != nil {
				// Get the parent menubar items to navigate
				items := h.getParentMenuBarItems()
				if len(items) == 0 {
					return true
				}

				// Find which menubar item opened this dropdown
				currentMenubarItem := h.menuView.ParentMenu.Current
				currentIdx := h.findMenuBarItemInList(currentMenubarItem, items)

				if currentIdx >= 0 && len(items) > 1 {
					// Calculate previous menu item (with wrapping)
					prevIdx := (currentIdx - 1 + len(items)) % len(items)
					nextItem := items[prevIdx]

					LogDebug("TMenuCaptureHandler.handleKeyDown: Moving from %s to %s", currentMenubarItem.Name, nextItem.Name)

					// Remove current dropdown from display
					if h.menuBox != nil {
						owner := h.menuBox.GetOwner()
						if owner != nil {
							LogDebug("TMenuCaptureHandler.handleKeyDown: Removing dropdown from display")
							owner.Remove(h.menuBox)
							// Force immediate redraw to clear old menu
							owner.DrawView()
						}
					}

					// Pop this handler from stack
					if h.stack != nil {
						h.stack.Pop()
					}

					// Now directly trigger opening the new menu by calling doASelect on the parent menubar
					// This simulates what C++ does when the menubar's execute() receives the event
					h.menuView.ParentMenu.Current = nextItem
					h.menuView.ParentMenu.doASelect(&TEvent{
						What: EvMouseDown,
						Mouse: MouseEvent{
							Where: TPoint{X: 0, Y: 0}, // Dummy coordinates, not used for keyboard navigation
						},
					})

					return true
				}
			}
		}

	case KbRight:
		LogDebug("TMenuCaptureHandler.handleKeyDown: KbRight pressed, isMenuBar=%v, current=%v",
			h.isMenuBar, h.current)
		if h.isMenuBar {
			LogDebug("TMenuCaptureHandler.handleKeyDown: Calling navigateRight for menubar")
			h.navigateRight()
			return true
		} else if h.current != nil && h.current.SubMenu != nil {
			// In vertical menu, right opens submenu
			LogDebug("TMenuCaptureHandler.handleKeyDown: Opening submenu for %s", h.current.Name)
			h.openSubmenu(h.current)
			return true
		} else {
			// In dropdown, navigate the parent menubar directly
			// C++ uses event putback + execute() return, but Go's capture stack requires direct navigation
			LogDebug("TMenuCaptureHandler.handleKeyDown: In dropdown, navigating right on parent menubar")
			if h.menuView != nil && h.menuView.ParentMenu != nil {
				// Get the parent menubar items to navigate
				items := h.getParentMenuBarItems()
				if len(items) == 0 {
					return true
				}

				// Find which menubar item opened this dropdown
				currentMenubarItem := h.menuView.ParentMenu.Current
				currentIdx := h.findMenuBarItemInList(currentMenubarItem, items)

				if currentIdx >= 0 && len(items) > 1 {
					// Calculate next menu item (with wrapping)
					nextIdx := (currentIdx + 1) % len(items)
					nextItem := items[nextIdx]

					LogDebug("TMenuCaptureHandler.handleKeyDown: Moving from %s to %s", currentMenubarItem.Name, nextItem.Name)

					// Remove current dropdown from display
					if h.menuBox != nil {
						owner := h.menuBox.GetOwner()
						if owner != nil {
							LogDebug("TMenuCaptureHandler.handleKeyDown: Removing dropdown from display")
							owner.Remove(h.menuBox)
							// Force immediate redraw to clear old menu
							owner.DrawView()
						}
					}

					// Pop this handler from stack
					if h.stack != nil {
						h.stack.Pop()
					}

					// Now directly trigger opening the new menu by calling doASelect on the parent menubar
					// This simulates what C++ does when the menubar's execute() receives the event
					h.menuView.ParentMenu.Current = nextItem
					h.menuView.ParentMenu.doASelect(&TEvent{
						What: EvMouseDown,
						Mouse: MouseEvent{
							Where: TPoint{X: 0, Y: 0}, // Dummy coordinates, not used for keyboard navigation
						},
					})

					return true
				}
			}
		}
	}
	
	// Check for hotkey
	if h.checkHotkey(event) {
		return true
	}
	
	return false
}

// handleMouseDown processes mouse clicks
func (h *TMenuCaptureHandler) handleMouseDown(event *TEvent) bool {
	if h.menuView == nil {
		LogDebug("TMenuCaptureHandler.handleMouseDown: menuView is nil")
		return false
	}
	
	LogDebug("TMenuCaptureHandler.handleMouseDown: mouse at %v, menuView bounds=%v", event.Mouse.Where, h.menuView.GetBounds())
	h.mouseActive = true
	
	// Check if click is within menu bounds
	if !h.menuView.MouseInView(event.Mouse.Where) {
		LogDebug("TMenuCaptureHandler.handleMouseDown: Click outside menu bounds")

		// Check if click is on the parent menubar (to open a different menu)
		// For top-level menus opened from menubar
		if h.menuView.ParentMenu != nil && h.menuView.ParentMenu.bounds.Size().Y == 1 {
			// Parent is a menubar (height = 1)
			// Check if click is on menubar (y == 0)
			if event.Mouse.Where.Y == 0 {
				LogDebug("TMenuCaptureHandler.handleMouseDown: Click on menubar while dropdown open")
				// Find which menubar item was clicked
				localMouse := MakeLocal(event.Mouse.Where, h.menuView.ParentMenu.origin)
				var clickedItem *TMenuItem
				r := NewTRect(1, 0, 1, 1)
				for item := h.menuView.ParentMenu.Menu.Items; item != nil; item = item.Next {
					r.A.X = r.B.X
					if item.Name != "" {
						r.B.X += CStrLen(item.Name) + 2
					}
					if r.Contains(localMouse) {
						clickedItem = item
						break
					}
				}

				// If clicked on the SAME menu header that's currently open, just keep it open
				// Check if the clicked menubar item is the one whose submenu is currently showing
				if clickedItem != nil && h.menuView.ParentMenu != nil {
					currentMenuItem := h.menuView.ParentMenu.Current
					LogDebug("TMenuCaptureHandler.handleMouseDown: Clicked item: %s (%p), Current item: %s (%p)",
						clickedItem.Name, clickedItem,
						func() string { if currentMenuItem != nil { return currentMenuItem.Name } else { return "nil" } }(),
						currentMenuItem)
					if currentMenuItem == clickedItem {
						LogDebug("TMenuCaptureHandler.handleMouseDown: Click on current menu header %s, keeping menu open", clickedItem.Name)
						// Clear mouseActive so the subsequent MouseUp doesn't close the menu
						h.mouseActive = false
						h.current = nil
						return true // Consume event but don't close
					}
				}

				LogDebug("TMenuCaptureHandler.handleMouseDown: Click on different menubar item, closing current menu and passing event")
				// Close this menu and let the menubar handle the click
				h.closeMenu()
				// Don't consume the event - let it bubble to menubar
				return false
			}
		}

		// Click outside menu closes it
		if !h.firstEvent {
			h.action = MenuDoReturn
			if h.stack != nil {
				h.stack.Pop()
			}
			return true
		}
	}
	
	// Find item under mouse
	item := h.findItemAtPoint(event.Mouse.Where)
	LogDebug("TMenuCaptureHandler.handleMouseDown: Found item: %v", item)
	if item != nil && !item.Disabled {
		// Set autoSelect for menu bar (C++ tmnuview.cpp:209-210)
		if h.isMenuBar {
			h.autoSelect = (h.current == nil || h.lastTargetItem != item)
			LogDebug("TMenuCaptureHandler.handleMouseDown: Set autoSelect=%v (isMenuBar, current=%v, lastTargetItem=%v)",
				h.autoSelect, h.current, h.lastTargetItem)
		}

		h.current = item
		h.menuView.Current = item  // Update menu's current item for highlighting
		LogDebug("TMenuCaptureHandler.handleMouseDown: Set current to %s", item.Name)

		// Don't call DrawView directly during event processing - let the main loop handle it

		if item.SubMenu != nil {
			h.openSubmenu(item)
		} else {
			h.selectItem(item)
		}
		return true
	}
	
	// Clear first event flag after processing
	h.firstEvent = false
	return true // Event was processed
}

// handleMouseMove processes mouse hover
func (h *TMenuCaptureHandler) handleMouseMove(event *TEvent) bool {
	if h.menuView == nil {
		return false
	}

	// Check if mouse is in the menu view
	if !h.menuView.MouseInView(event.Mouse.Where) {
		// Mouse is outside current menu - check if it's on the parent menubar (C++ tmnuview.cpp:266-274)
		if h.menuView.ParentMenu != nil && h.menuView.ParentMenu.bounds.Size().Y == 1 && event.Mouse.Where.Y == 0 {
			// Mouse is on the menubar while a dropdown is open
			// Find which menubar item the mouse is over
			localMouse := MakeLocal(event.Mouse.Where, h.menuView.ParentMenu.origin)
			var hoveredItem *TMenuItem
			r := NewTRect(1, 0, 1, 1)
			for item := h.menuView.ParentMenu.Menu.Items; item != nil; item = item.Next {
				r.A.X = r.B.X
				if item.Name != "" {
					r.B.X += CStrLen(item.Name) + 2
				}
				if r.Contains(localMouse) {
					hoveredItem = item
					break
				}
			}

			// If hovering over a different menubar item, switch menus (C++ auto-select behavior)
			if hoveredItem != nil && hoveredItem != h.menuView.ParentMenu.Current && hoveredItem.SubMenu != nil {
				LogDebug("TMenuCaptureHandler.handleMouseMove: Hovering over different menubar item %s, switching menus", hoveredItem.Name)

				// Close current menu first
				h.closeMenuInternal()
				if h.stack != nil {
					h.stack.Pop()
				}

				// Update parent menubar's Current
				h.menuView.ParentMenu.Current = hoveredItem
				h.menuView.ParentMenu.DrawView()

				// Open new menu via menubar's doASelect
				h.menuView.ParentMenu.doASelect(&TEvent{
					What:  EvMouseDown,
					Mouse: event.Mouse,
				})
				return true
			}
		}
		return false
	}

	item := h.findItemAtPoint(event.Mouse.Where)
	if item != nil && item != h.current && !item.Disabled {
		// Set autoSelect for menu bar on mouse drag (C++ tmnuview.cpp:273-274)
		if h.isMenuBar && h.mouseActive && item != h.lastTargetItem {
			h.autoSelect = true
			LogDebug("TMenuCaptureHandler.handleMouseMove: Set autoSelect=true (menu bar drag)")
		}

		h.current = item

		// Update the menu's current item so it gets highlighted on redraw
		h.menuView.Current = item

		// Don't call DrawView directly during event processing - let the main loop handle it

		// Auto-select submenu if enabled
		if h.autoSelect && item.SubMenu != nil && item != h.lastTargetItem {
			h.openSubmenu(item)
		}
	}

	return true
}

// handleMouseUp processes mouse release
func (h *TMenuCaptureHandler) handleMouseUp(event *TEvent) bool {
	LogDebug("TMenuCaptureHandler.handleMouseUp: mouseActive=%v, current=%v", h.mouseActive, h.current)
	if h.mouseActive && h.current != nil && !h.current.Disabled {
		if h.current.SubMenu == nil {
			h.selectItem(h.current)
			return true
		}
	}
	// Always handle mouse up events to prevent them from propagating
	return true
}

// handleCommand processes menu commands
func (h *TMenuCaptureHandler) handleCommand(event *TEvent) bool {
	LogDebug("TMenuCaptureHandler.handleCommand: command=%d", event.Message.Command)
	// Check if command matches any menu item
	if h.findCommandItem(event.Message.Command) != nil {
		LogDebug("TMenuCaptureHandler.handleCommand: Command matches menu item, closing menu")
		// Command will be handled by regular command routing
		h.action = MenuDoReturn
		// Remove the menu box from the view hierarchy
		if h.menuBox != nil && h.menuView != nil && h.menuView.owner != nil {
			h.menuView.owner.Remove(h.menuBox)
		}
		if h.stack != nil {
			h.stack.Pop()
		}
		return false // Let command propagate
	}
	LogDebug("TMenuCaptureHandler.handleCommand: Command not found in menu")
	return false
}

// selectItem selects a menu item and executes its command
func (h *TMenuCaptureHandler) selectItem(item *TMenuItem) {
	if item == nil || item.Disabled {
		return
	}

	h.action = MenuDoSelect

	// Execute command if not a submenu
	if item.SubMenu == nil && item.Command != 0 {
		// Save command and target to post after menu is closed
		command := item.Command
		itemName := item.Name

		// Store result for channel
		h.result = command

		// Send result to channel (non-blocking)
		select {
		case h.resultChan <- command:
			LogDebug("TMenuCaptureHandler.selectItem: Sent command %d to result channel", command)
		default:
			LogDebug("TMenuCaptureHandler.selectItem: Result channel full, command %d not sent", command)
		}

		// Get the application to post the command to
		// We need this before closing the menu as the menuView loses its owner
		var target TView
		if h.menuView != nil && h.menuView.GetOwner() != nil {
			target = h.menuView.GetOwner()
		}

		// Close menu first so the handler doesn't intercept the command
		h.closeMenu()

		// Now post command event after menu is closed (preserves C++ behavior)
		if target != nil {
			event := &TEvent{What: EvCommand}
			event.Message.Command = command
			target.PutEvent(event)
			LogDebug("TMenuCaptureHandler.selectItem: Posted command %d for item %s to %T", command, itemName, target)
		} else {
			LogDebug("TMenuCaptureHandler.selectItem: No target to post command %d for item %s", command, itemName)
		}
	}
}

// openSubmenu opens a submenu
func (h *TMenuCaptureHandler) openSubmenu(item *TMenuItem) {
	if item == nil || item.SubMenu == nil || h.menuView == nil {
		return
	}
	
	// Check if this submenu is already open by comparing with lastTargetItem
	if h.lastTargetItem == item {
		LogDebug("TMenuCaptureHandler.openSubmenu: Submenu for %s already open, skipping", item.Name)
		return
	}
	
	LogDebug("TMenuCaptureHandler.openSubmenu: Opening submenu for %s", item.Name)
	
	// Calculate submenu position using the same logic as doASelect
	itemRect := GetMenuItemRect(h.menuBox, item)
	if itemRect.IsEmpty() {
		LogDebug("TMenuCaptureHandler.openSubmenu: Could not get item rect for %s", item.Name)
		return
	}
	
	// Position submenu to the right of the item (for cascade menus)
	r := itemRect
	r.A.X = r.B.X + h.menuView.origin.X // Position to the right of the item
	r.A.Y = r.A.Y + h.menuView.origin.Y // Align with the item's top
	
	if h.menuView.owner != nil {
		ownerSize := h.menuView.owner.GetExtent().Size()
		r.B = ownerSize
	}
	
	// Create the submenu view
	submenuView := h.menuView.newSubView(r, item.SubMenu, h.menuView)
	
	// Insert the submenu into the application so it gets drawn
	if h.menuView.owner != nil {
		h.menuView.owner.Insert(submenuView)
		submenuView.SetState(SfVisible|SfExposed, true)
		// Don't call DrawView directly during event processing - let the main loop handle it
		LogDebug("TMenuCaptureHandler.openSubmenu: Inserted submenu into owner")
	}
	
	// Extract the embedded TMenuView from the returned view
	var submenuMenuView *TMenuView
	if box, ok := submenuView.(*TMenuBox); ok {
		submenuMenuView = box.TMenuView
	} else if view, ok := submenuView.(*TMenuView); ok {
		submenuMenuView = view
	} else {
		LogDebug("TMenuCaptureHandler.openSubmenu: ERROR - submenuView is neither *TMenuBox nor *TMenuView, got %T", submenuView)
		return
	}
	
	// FIX 3: UNCONDITIONALLY initialize current from menu.Default (C++ tmnuview.cpp:193)
	if submenuMenuView.Menu != nil {
		submenuMenuView.Current = submenuMenuView.Menu.Default
		// If Default is nil, find first enabled item
		if submenuMenuView.Current == nil && submenuMenuView.Menu.Items != nil {
			for item := submenuMenuView.Menu.Items; item != nil; item = item.Next {
				if item.Name != "" && !item.Disabled {
					submenuMenuView.Current = item
					LogDebug("TMenuCaptureHandler.openSubmenu: Set current to first enabled item %s", item.Name)
					break
				}
			}
		} else {
			LogDebug("TMenuCaptureHandler.openSubmenu: Set current from menu.Default to %v", submenuMenuView.Current)
		}
		// Don't call DrawView directly during event processing - let the main loop handle it
	}
	
	// Create submenu handler with the actual menu view
	submenuHandler := NewTMenuCaptureHandler(submenuMenuView, false)
	submenuHandler.parentHandler = h
	submenuHandler.autoSelect = h.autoSelect // Inherit auto-select
	submenuHandler.menuBox = submenuView     // Store reference for removal
	submenuHandler.current = submenuMenuView.Current // Set handler's current to match menu view
	
	// Log that we're pushing a cascade submenu
	LogDebug("TMenuCaptureHandler.openSubmenu: Pushing cascade submenu handler")
	
	// Push submenu handler
	if h.stack != nil {
		h.stack.Push(submenuHandler)
	}
	
	h.lastTargetItem = item
}

// closeMenu closes the menu and all parent menus
func (h *TMenuCaptureHandler) closeMenu() {
	h.action = MenuDoReturn

	// FIX 4: Save current back to menu.Default when closing (C++ tmnuview.cpp:385, 407)
	if h.menuView != nil && h.menuView.Menu != nil && h.current != nil {
		h.menuView.Menu.Default = h.current
		LogDebug("TMenuCaptureHandler.closeMenu: Saved current %v back to menu.Default", h.current)
	}

	// If no result was set, send CmCancel (menu closed without selection)
	if h.result == 0 {
		h.result = CmCancel
		select {
		case h.resultChan <- CmCancel:
			LogDebug("TMenuCaptureHandler.closeMenu: Sent CmCancel to result channel")
		default:
			LogDebug("TMenuCaptureHandler.closeMenu: Result channel full or already populated")
		}
	}

	LogDebug("TMenuCaptureHandler.closeMenu: Starting closeMenu for handler %s", h.GetID())

	// If this is a top-level menu from a menubar, clear the menubar's current
	if h.menuView != nil && h.menuView.ParentMenu != nil && h.menuView.ParentMenu.bounds.Size().Y == 1 {
		// Parent is a menubar, clear its current selection
		LogDebug("TMenuCaptureHandler.closeMenu: Clearing menubar current selection (was %v)", h.menuView.ParentMenu.Current)
		h.menuView.ParentMenu.Current = nil
		
		// Need to redraw the actual TMenuBar, not just the embedded TMenuView
		if h.menuView.ParentMenu.owner != nil {
			if _, ok := h.menuView.ParentMenu.owner.(*TApplication); ok {
				menuBar := GetMenuBar(h.menuView)
				if menuBar != nil {
					menuBar.DrawView()
				}
			} else {
				h.menuView.ParentMenu.DrawView()
			}
		}
	}
	
	// Remove the menu box from the view hierarchy if it exists
	if h.menuBox != nil {
		// Get the actual owner of the menuBox (not menuView)
		owner := h.menuBox.GetOwner()
		LogDebug("TMenuCaptureHandler.closeMenu: menuBox owner is %T", owner)
		if owner != nil {
			owner.Remove(h.menuBox)
			LogDebug("TMenuCaptureHandler.closeMenu: Called Remove on menu box")
			// Redraw the owner to clear the menu from screen
			owner.DrawView()
		} else {
			LogDebug("TMenuCaptureHandler.closeMenu: No owner found for menu box")
		}
	}
	
	// First, close all child menus that might be on the stack above us
	if h.stack != nil {
		LogDebug("TMenuCaptureHandler.closeMenu: Stack depth before cleanup: %d", h.stack.Depth())
		// Keep popping handlers until we find ourselves or the stack is empty
		for h.stack.Depth() > 0 {
			if topHandler, ok := h.stack.Peek().(*TMenuCaptureHandler); ok {
				if topHandler == h {
					// Found ourselves, pop and break
					LogDebug("TMenuCaptureHandler.closeMenu: Found self %s, popping from stack", h.GetID())
					h.stack.Pop()
					// Note: OnPop sets h.stack to nil, so we can't access it after Pop()
					break
				} else {
					// This is a child menu, close it
					LogDebug("TMenuCaptureHandler.closeMenu: Closing child menu %s", topHandler.GetID())
					// Remove the child menu's view from the application
					if topHandler.menuBox != nil {
						owner := topHandler.menuBox.GetOwner()
						if owner != nil {
							LogDebug("TMenuCaptureHandler.closeMenu: Removing child menu view from owner")
							owner.Remove(topHandler.menuBox)
						}
					}
					topHandler.closeMenuInternal()
					h.stack.Pop()
				}
			} else {
				// Non-menu handler, just pop it
				h.stack.Pop()
			}
		}
	}

	// Don't close parent - that would cascade upwards incorrectly
	// The parent will handle its own closure if needed
}

// closeMenuInternal closes just this menu without recursively closing parents
func (h *TMenuCaptureHandler) closeMenuInternal() {
	h.action = MenuDoReturn
	
	// Remove the menu box from the view hierarchy if it exists
	if h.menuBox != nil {
		// Get the actual owner of the menuBox (not menuView)
		owner := h.menuBox.GetOwner()
		LogDebug("TMenuCaptureHandler.closeMenuInternal: menuBox owner is %T", owner)
		if owner != nil {
			owner.Remove(h.menuBox)
			LogDebug("TMenuCaptureHandler.closeMenuInternal: Called Remove on menu box")
			// Redraw the owner to clear the menu from screen
			owner.DrawView()
		}
	}
}

// Navigation helpers
func (h *TMenuCaptureHandler) navigateUp() {
	// Move to previous enabled item
	LogDebug("TMenuCaptureHandler.navigateUp: Starting navigation")
	items := h.getMenuItems()
	if len(items) == 0 {
		LogDebug("TMenuCaptureHandler.navigateUp: No menu items found")
		return
	}
	
	currentIdx := h.findItemIndex(h.current)
	if currentIdx < 0 {
		h.current = h.findFirstEnabled(items)
		return
	}
	
	// Find previous enabled item (with wrapping)
	for i := 1; i <= len(items); i++ {
		idx := (currentIdx - i + len(items)) % len(items)
		if !items[idx].Disabled && items[idx].Name != "" { // Skip separators and disabled items
			h.current = items[idx]
			h.menuView.Current = items[idx]  // Update menu's current for proper drawing
			LogDebug("TMenuCaptureHandler.navigateUp: Moved to item %s", items[idx].Name)
			// Don't call DrawView directly during event processing - let the main loop handle it
			break
		}
	}
}

func (h *TMenuCaptureHandler) navigateDown() {
	// Move to next enabled item
	LogDebug("TMenuCaptureHandler.navigateDown: Starting navigation")
	items := h.getMenuItems()
	if len(items) == 0 {
		LogDebug("TMenuCaptureHandler.navigateDown: No menu items found")
		return
	}
	
	currentIdx := h.findItemIndex(h.current)
	if currentIdx < 0 {
		h.current = h.findFirstEnabled(items)
		return
	}
	
	// Find next enabled item (with wrapping)
	for i := 1; i <= len(items); i++ {
		idx := (currentIdx + i) % len(items)
		if !items[idx].Disabled && items[idx].Name != "" { // Skip separators and disabled items
			h.current = items[idx]
			h.menuView.Current = items[idx]  // Update menu's current for proper drawing
			LogDebug("TMenuCaptureHandler.navigateDown: Moved to item %s", items[idx].Name)
			h.menuBox.DrawView()  // Redraw to show selection
			break
		}
	}
}

func (h *TMenuCaptureHandler) navigateLeft() {
	LogDebug("TMenuCaptureHandler.navigateLeft: Starting, isMenuBar=%v", h.isMenuBar)
	if h.isMenuBar {
		// Navigate to previous menu in menu bar
		if h.menuView != nil && h.menuView.Menu != nil {
			items := h.getMenuBarItems()
			currentIdx := h.findMenuBarItemIndex(h.current)
			if currentIdx >= 0 && len(items) > 1 {
				// Find previous menu item (with wrapping)
				prevIdx := (currentIdx - 1 + len(items)) % len(items)
				h.current = items[prevIdx]
				h.menuView.Current = items[prevIdx]
				LogDebug("TMenuCaptureHandler.navigateLeft: Moved to menu item %s", h.current.Name)
				
				// Close current menu and open the new one
				h.closeCurrentMenu()
				if h.autoSelect {
					h.openMenu(h.current)
				}
				h.updateDisplay()
			}
		}
		
		// Enable auto-select after navigation
		h.autoSelect = true
	}
}

func (h *TMenuCaptureHandler) navigateRight() {
	LogDebug("TMenuCaptureHandler.navigateRight: Starting, isMenuBar=%v", h.isMenuBar)
	if h.isMenuBar {
		// Navigate to next menu in menu bar
		if h.menuView != nil && h.menuView.Menu != nil {
			items := h.getMenuBarItems()
			currentIdx := h.findMenuBarItemIndex(h.current)
			if currentIdx >= 0 && len(items) > 1 {
				// Find next menu item (with wrapping)
				nextIdx := (currentIdx + 1) % len(items)
				h.current = items[nextIdx]
				h.menuView.Current = items[nextIdx]
				LogDebug("TMenuCaptureHandler.navigateRight: Moved to menu item %s", h.current.Name)
				
				// Close current menu and open the new one
				h.closeCurrentMenu()
				if h.autoSelect {
					h.openMenu(h.current)
				}
				h.updateDisplay()
			}
		}
		
		// Enable auto-select after navigation
		h.autoSelect = true
	}
}

// Helper methods for menubar navigation
func (h *TMenuCaptureHandler) getMenuBarItems() []*TMenuItem {
	if h.menuView == nil || h.menuView.Menu == nil {
		return []*TMenuItem{}
	}
	
	var items []*TMenuItem
	for item := h.menuView.Menu.Items; item != nil; item = item.Next {
		if item.Name != "" && !item.Disabled { // Only include named, enabled items (skip separators and disabled)
			items = append(items, item)
		}
	}
	return items
}

func (h *TMenuCaptureHandler) findMenuBarItemIndex(item *TMenuItem) int {
	items := h.getMenuBarItems()
	for i, it := range items {
		if it == item {
			return i
		}
	}
	return -1
}

func (h *TMenuCaptureHandler) closeCurrentMenu() {
	// Close ALL open submenus by repeatedly closing the top handler
	// until only the menubar handler remains
	if h.stack != nil {
		LogDebug("TMenuCaptureHandler.closeCurrentMenu: Starting, stack depth=%d", h.stack.Depth())

		// Keep closing the top handler until we're back to just the menubar
		for h.stack.Depth() > 1 {
			if topHandler, ok := h.stack.Peek().(*TMenuCaptureHandler); ok && topHandler != h {
				LogDebug("TMenuCaptureHandler.closeCurrentMenu: Closing submenu handler, current depth=%d", h.stack.Depth())
				topHandler.closeMenu()
				// closeMenu() pops itself from the stack, so the depth decreases
				// We'll check the new top in the next iteration
			} else {
				// Not a menu handler or it's ourselves, stop
				break
			}
		}

		LogDebug("TMenuCaptureHandler.closeCurrentMenu: Finished, final stack depth=%d", h.stack.Depth())
	}
}

func (h *TMenuCaptureHandler) openMenu(item *TMenuItem) {
	if item == nil || item.SubMenu == nil {
		return
	}
	
	LogDebug("TMenuCaptureHandler.openMenu: Opening submenu for %s", item.Name)
	h.openSubmenu(item)
}

func (h *TMenuCaptureHandler) updateDisplay() {
	// Update the menubar display
	if h.menuView != nil {
		// For menubars, we need to redraw the actual TMenuBar, not just the embedded TMenuView
		if h.menuView.bounds.Size().Y == 1 && h.menuView.owner != nil {
			if _, ok := h.menuView.owner.(*TApplication); ok {
				menuBar := GetMenuBar(h.menuView)
				if menuBar != nil {
					LogDebug("TMenuCaptureHandler.updateDisplay: Redrawing menubar")
					menuBar.DrawView()
				}
			} else {
				// This shouldn't happen for menubar
				LogDebug("TMenuCaptureHandler.updateDisplay: WARNING - menubar without Application owner")
			}
		} else {
			// For dropdown/popup menus, draw the menuBox which has the proper drawHelper
			if h.menuBox != nil {
				h.menuBox.DrawView()
			} else {
				LogDebug("TMenuCaptureHandler.updateDisplay: ERROR - non-menubar handler without menuBox")
			}
		}
	}
}

func (h *TMenuCaptureHandler) findItemAtPoint(p TPoint) *TMenuItem {
	if h.menuView == nil || h.menuView.Menu == nil {
		return nil
	}
	
	// Check each menu item's rectangle
	for item := h.menuView.Menu.Items; item != nil; item = item.Next {
		if item.Name == "" {
			continue // Skip separators
		}
		// Use the helper function to get the correct item rect based on actual type
		rect := GetMenuItemRect(h.menuBox, item)
		if rect.Contains(MakeLocal(p, h.menuView.origin)) {
			LogDebug("TMenuCaptureHandler.findItemAtPoint: Found item %s at point %v", item.Name, p)
			return item
		}
	}
	return nil
}

func (h *TMenuCaptureHandler) findCommandItem(command CommandCode) *TMenuItem {
	items := h.getMenuItems()
	for _, item := range items {
		if item.Command == command {
			return item
		}
	}
	return nil
}

func (h *TMenuCaptureHandler) findItemIndex(item *TMenuItem) int {
	items := h.getMenuItems()
	for i, it := range items {
		if it == item {
			return i
		}
	}
	return -1
}

func (h *TMenuCaptureHandler) findFirstEnabled(items []*TMenuItem) *TMenuItem {
	for _, item := range items {
		if !item.Disabled && item.Name != "" { // Skip separators and disabled items
			return item
		}
	}
	return nil
}

func (h *TMenuCaptureHandler) getMenuItems() []*TMenuItem {
	if h.menuView == nil || h.menuView.Menu == nil {
		return []*TMenuItem{}
	}
	
	var items []*TMenuItem
	for item := h.menuView.Menu.Items; item != nil; item = item.Next {
		items = append(items, item)
	}
	return items
}

func (h *TMenuCaptureHandler) drawItem(item *TMenuItem, selected bool) {
	// Draw menu item with selection state
	// This would interact with the actual TMenuView drawing
	// Implementation depends on TMenuView structure
}

func (h *TMenuCaptureHandler) checkHotkey(event *TEvent) bool {
	if event.What != EvKeyDown {
		return false
	}
	
	key := event.KeyDown.KeyCode
	var ch byte
	
	// Check if it's an Alt+letter combination
	altChar := GetAltChar(key)
	if altChar != 0 {
		ch = altChar
		LogDebug("TMenuCaptureHandler.checkHotkey: Alt+%c pressed", ch)
	} else if key >= 'A' && key <= 'Z' {
		// Direct uppercase letter key
		ch = byte(key)
		LogDebug("TMenuCaptureHandler.checkHotkey: Letter %c pressed", ch)
	} else if key >= 'a' && key <= 'z' {
		// Lowercase letter - convert to uppercase
		ch = byte(key - 32)
		LogDebug("TMenuCaptureHandler.checkHotkey: Letter %c pressed", ch)
	}
	
	// Find and select item with this hotkey
	if ch != 0 && h.menuView != nil {
		item := h.menuView.FindItem(ch)
		if item != nil {
			LogDebug("TMenuCaptureHandler.checkHotkey: Found item %s for hotkey %c", item.Name, ch)
			h.current = item
			h.menuView.Current = item
			// Don't call DrawView directly during event processing - let the main loop handle it

			// If it's a submenu, open it; otherwise select it
			if item.SubMenu != nil {
				h.openSubmenu(item)
			} else {
				h.selectItem(item)
			}
			return true
		}
	}
	
	return false
}

// GetResult returns the result channel for menu selection
// This allows ExecView to return the selected command code
func (h *TMenuCaptureHandler) GetResult() <-chan CommandCode {
	return h.resultChan
}

// OnPush is called when handler is pushed to stack
func (h *TMenuCaptureHandler) OnPush(stack *TCaptureStack) {
	h.stack = stack
	h.firstEvent = true

	// Draw menu
	if h.isMenuBar {
		// For menubar, menuView is actually a TMenuBar with its own drawHelper
		if h.menuView != nil {
			h.menuView.DrawView()
		}
	} else {
		// For dropdown/popup menus, must draw the menuBox which has the proper drawHelper
		// (menuView here is an extracted TMenuView without drawHelper)
		if h.menuBox != nil {
			h.menuBox.DrawView()
		} else {
			LogDebug("TMenuCaptureHandler.OnPush: ERROR - non-menubar handler without menuBox")
		}
	}
}

// OnPop is called when handler is popped from stack
func (h *TMenuCaptureHandler) OnPop(stack *TCaptureStack) {
	// Restore focus or redraw parent
	if h.parentHandler != nil {
		// Parent menu may need redraw
		if parentMenu, ok := h.parentHandler.(*TMenuCaptureHandler); ok {
			parentMenu.lastTargetItem = nil // Clear submenu tracking
		}
	}
	
	h.stack = nil
}

// GetCurrentItem returns the currently selected menu item
func (h *TMenuCaptureHandler) GetCurrentItem() *TMenuItem {
	return h.current
}

// SetCurrentItem sets the currently selected menu item
func (h *TMenuCaptureHandler) SetCurrentItem(item *TMenuItem) {
	h.current = item
}

// IsAutoSelectEnabled returns true if auto-select is active
func (h *TMenuCaptureHandler) IsAutoSelectEnabled() bool {
	return h.autoSelect
}

// SetAutoSelect enables or disables auto-select mode
func (h *TMenuCaptureHandler) SetAutoSelect(enabled bool) {
	h.autoSelect = enabled
}

// GetMenuView returns the associated menu view
func (h *TMenuCaptureHandler) GetMenuView() *TMenuView {
	return h.menuView
}

// GetAction returns the menu action state (for internal use)
func (h *TMenuCaptureHandler) GetAction() MenuAction {
	return h.action
}

// getParentMenuBarItems returns the menu items from the parent menubar
func (h *TMenuCaptureHandler) getParentMenuBarItems() []*TMenuItem {
	if h.menuView == nil || h.menuView.ParentMenu == nil || h.menuView.ParentMenu.Menu == nil {
		return []*TMenuItem{}
	}

	var items []*TMenuItem
	for item := h.menuView.ParentMenu.Menu.Items; item != nil; item = item.Next {
		if item.Name != "" && !item.Disabled && item.SubMenu != nil { // Only include named, enabled items with submenus
			items = append(items, item)
		}
	}
	return items
}

// findMenuBarItemInList finds the index of an item in a list
func (h *TMenuCaptureHandler) findMenuBarItemInList(item *TMenuItem, items []*TMenuItem) int {
	for i, it := range items {
		if it == item {
			return i
		}
	}
	return -1
}