package tvision

// TMenuBuilder provides a fluent interface for building menus
type TMenuBuilder struct {
	items *TMenuItem
	last  *TMenuItem
}

// NewMenuBuilder creates a new menu builder
func NewMenuBuilder() *TMenuBuilder {
	return &TMenuBuilder{}
}

// AddItem adds a menu item
func (b *TMenuBuilder) AddItem(name string, command uint16, keyCode uint32, helpCtx uint16, param string) *TMenuBuilder {
	item := NewTMenuItem(name, command, keyCode, helpCtx, param, nil)
	b.appendItem(item)
	return b
}

// AddSubMenu adds a submenu
func (b *TMenuBuilder) AddSubMenu(name string, keyCode uint32, subMenu *TMenu, helpCtx uint16) *TMenuBuilder {
	item := NewTSubMenuItem(name, keyCode, subMenu, helpCtx, nil)
	b.appendItem(item)
	return b
}

// AddSeparator adds a separator line
func (b *TMenuBuilder) AddSeparator() *TMenuBuilder {
	item := NewLine()
	b.appendItem(item)
	return b
}

// Build creates the final TMenu
func (b *TMenuBuilder) Build() *TMenu {
	return NewTMenu(b.items)
}

// appendItem adds an item to the linked list
func (b *TMenuBuilder) appendItem(item *TMenuItem) {
	if b.items == nil {
		b.items = item
		b.last = item
	} else {
		b.last.Next = item
		b.last = item
	}
}

// TSubMenuBuilder provides a fluent interface for building submenus
type TSubMenuBuilder struct {
	submenu *TSubMenu
}

// NewSubMenuBuilder creates a new submenu builder
func NewSubMenuBuilder(name string, keyCode uint32, helpCtx uint16) *TSubMenuBuilder {
	return &TSubMenuBuilder{
		submenu: &TSubMenu{
			TMenuItem: &TMenuItem{
				Name:    name,
				KeyCode: keyCode,
				SubMenu: NewTMenu(nil),
				HelpCtx: helpCtx,
			},
		},
	}
}

// AddItem adds an item to the submenu
func (b *TSubMenuBuilder) AddItem(name string, command uint16, keyCode uint32, helpCtx uint16, param string) *TSubMenuBuilder {
	item := NewTMenuItem(name, command, keyCode, helpCtx, param, nil)
	b.submenu.Append(item)
	return b
}

// AddSubMenu adds a nested submenu to the submenu
func (b *TSubMenuBuilder) AddSubMenu(name string, keyCode uint32, subMenu *TMenu, helpCtx uint16) *TSubMenuBuilder {
	item := NewTSubMenuItem(name, keyCode, subMenu, helpCtx, nil)
	b.submenu.Append(item)
	return b
}

// AddSeparator adds a separator to the submenu
func (b *TSubMenuBuilder) AddSeparator() *TSubMenuBuilder {
	b.submenu.AppendSeparator()
	return b
}

// Build returns the built submenu
func (b *TSubMenuBuilder) Build() *TSubMenu {
	return b.submenu
}

// Helper functions for common menu items

// FileMenu creates a standard File menu
func FileMenu() *TSubMenu {
	return NewSubMenuBuilder("~F~ile", KbAltF, HcNoContext).
		AddItem("~N~ew", CmNew, KbCtrlN, HcNoContext, "Ctrl+N").
		AddItem("~O~pen...", CmOpen, KbF3, HcNoContext, "F3").
		AddItem("~S~ave", CmSave, KbF2, HcNoContext, "F2").
		AddItem("Save ~A~s...", CmSaveAs, 0, HcNoContext, "").
		AddSeparator().
		AddItem("E~x~it", CmQuit, KbAltX, HcNoContext, "Alt+X").
		Build()
}

// EditMenu creates a standard Edit menu
func EditMenu() *TSubMenu {
	return NewSubMenuBuilder("~E~dit", KbAltE, HcNoContext).
		AddItem("~U~ndo", CmUndo, KbCtrlZ, HcNoContext, "Ctrl+Z").
		AddSeparator().
		AddItem("Cu~t~", CmCut, KbShiftDel, HcNoContext, "Shift+Del").
		AddItem("~C~opy", CmCopy, KbCtrlIns, HcNoContext, "Ctrl+Ins").
		AddItem("~P~aste", CmPaste, KbShiftIns, HcNoContext, "Shift+Ins").
		AddItem("C~l~ear", CmClear, KbCtrlDel, HcNoContext, "Ctrl+Del").
		Build()
}

// WindowMenu creates a standard Window menu
func WindowMenu() *TSubMenu {
	return NewSubMenuBuilder("~W~indow", KbAltW, HcNoContext).
		AddItem("~S~ize/Move", CmResize, KbCtrlF5, HcNoContext, "Ctrl+F5").
		AddItem("~Z~oom", CmZoom, KbF5, HcNoContext, "F5").
		AddItem("~T~ile", CmTile, 0, HcNoContext, "").
		AddItem("C~a~scade", CmCascade, 0, HcNoContext, "").
		AddItem("~N~ext", CmNext, KbF6, HcNoContext, "F6").
		AddItem("~P~revious", CmPrev, KbShiftF6, HcNoContext, "Shift+F6").
		AddItem("~C~lose", CmClose, KbAltF3, HcNoContext, "Alt+F3").
		Build()
}

// StandardMenuBar creates a standard menu bar with File, Edit, and Window menus
func StandardMenuBar(bounds TRect) *TMenuBar {
	menu := NewMenuBuilder().
		AddSubMenu(FileMenu().Name, FileMenu().KeyCode, FileMenu().SubMenu, FileMenu().HelpCtx).
		AddSubMenu(EditMenu().Name, EditMenu().KeyCode, EditMenu().SubMenu, EditMenu().HelpCtx).
		AddSubMenu(WindowMenu().Name, WindowMenu().KeyCode, WindowMenu().SubMenu, WindowMenu().HelpCtx).
		Build()
	
	return NewTMenuBar(bounds, menu)
}