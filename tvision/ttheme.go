package tvision

// TTheme represents a complete color theme for the application
type TTheme struct {
	Name        string
	Description string
	Colors      map[string]TColorAttr
	Chars       TThemeChars // Decoration characters
}

// TThemeChars contains all decoration characters for UI elements
type TThemeChars struct {
	// Scrollbar characters [5]rune:
	// [0] first arrow (up/left)
	// [1] second arrow (down/right)
	// [2] page area (active)
	// [3] indicator/thumb
	// [4] page area (inactive)
	ScrollbarVertical   [5]rune
	ScrollbarHorizontal [5]rune
	
	// Window decoration characters
	WindowClose         string // Close button with brackets, e.g. "[✕]"
	WindowZoom          string // Zoom button with brackets, e.g. "[△]"
	WindowUnzoom        string // Unzoom button with brackets, e.g. "[▽]"
	WindowResizeLeft    string // Left resize corner with line, e.g. "└─"
	WindowResizeRight   string // Right resize corner with line, e.g. "─┘"
	
	// Frame drawing characters
	FrameSingle         TFrameChars // Single-line frame
	FrameDouble         TFrameChars // Double-line frame
	
	// Menu characters
	MenuSubmenuArrow    rune   // Arrow indicating submenu, e.g. '►'
	
	// Other UI elements
	CheckboxChecked     rune
	CheckboxUnchecked   rune
	RadioSelected       rune
	RadioUnselected     rune
	DesktopPattern      rune
}

// TFrameChars contains characters for drawing frames
type TFrameChars struct {
	TopLeft     rune
	TopRight    rune
	BottomLeft  rune
	BottomRight rune
	Horizontal  rune
	Vertical    rune
	// For connecting scrollbars to frames
	LeftConnect  rune // ├
	RightConnect rune // ┤
	TopConnect   rune // ┬
	BottomConnect rune // ┴
}

// Theme color keys - semantic names instead of palette indices
const (
	// Window colors
	ThemeWindowFrame         = "window.frame"
	ThemeWindowFrameActive   = "window.frame.active"
	ThemeWindowFrameDrag     = "window.frame.drag"
	ThemeWindowTitle         = "window.title"
	ThemeWindowTitleActive   = "window.title.active"
	ThemeWindowTitleDrag     = "window.title.drag"
	ThemeWindowShadow        = "window.shadow"
	// Note: Windows don't have their own background - they show the frame's background

	// Desktop colors
	ThemeDesktopBackground   = "desktop.background"
	ThemeDesktopPattern      = "desktop.pattern"
	
	// Menu colors
	ThemeMenuNormal          = "menu.normal"
	ThemeMenuSelected        = "menu.selected"
	ThemeMenuDisabled        = "menu.disabled"
	ThemeMenuBar             = "menu.bar"
	ThemeMenuBarSelected     = "menu.bar.selected"
	ThemeMenuHotkey          = "menu.hotkey"
	ThemeMenuBoxShadow       = "menu.box.shadow"

	// Dialog colors  
	ThemeDialogBackground    = "dialog.background"
	ThemeDialogFrame         = "dialog.frame"
	ThemeDialogTitle         = "dialog.title"
	ThemeDialogText          = "dialog.text"
	ThemeDialogShadow        = "dialog.shadow"

	// Button colors
	ThemeButtonNormal        = "button.normal"
	ThemeButtonFocused       = "button.focused"
	ThemeButtonSelected      = "button.selected"
	ThemeButtonDisabled      = "button.disabled"
	ThemeButtonShadow        = "button.shadow"
	ThemeButtonHotkey        = "button.hotkey"
	
	// Input field colors
	ThemeInputNormal         = "input.normal"
	ThemeInputFocused        = "input.focused"
	ThemeInputSelected       = "input.selected"
	ThemeInputDisabled       = "input.disabled"
	
	// List/viewer colors
	ThemeListNormal          = "list.normal"
	ThemeListFocused         = "list.focused"
	ThemeListSelected        = "list.selected"
	ThemeListSelectedFocused = "list.selected.focused"
	
	// Editor colors
	ThemeEditorNormal        = "editor.normal"
	ThemeEditorHighlight     = "editor.highlight"
	ThemeEditorKeyword       = "editor.keyword"
	ThemeEditorString        = "editor.string"
	ThemeEditorComment       = "editor.comment"
	ThemeEditorLineNumber    = "editor.lineNumber"
	
	// Scrollbar colors
	ThemeScrollbarPage       = "scrollbar.page"
	ThemeScrollbarControls   = "scrollbar.controls"
	ThemeScrollbarIndicator  = "scrollbar.indicator"
	
	// Status line colors
	ThemeStatusNormal        = "status.normal"
	ThemeStatusKey           = "status.key"
	ThemeStatusInfo          = "status.info"
	
	// Label colors
	ThemeLabelNormal         = "label.normal"
	ThemeLabelHighlight      = "label.highlight"
	ThemeLabelShortcut       = "label.shortcut"
	
	// Static text colors
	ThemeStaticText          = "static.text"
	
	// Checkbox colors
	ThemeCheckboxNormal      = "checkbox.normal"
	ThemeCheckboxFocused     = "checkbox.focused"
	ThemeCheckboxDisabled    = "checkbox.disabled"
	ThemeCheckboxPressed     = "checkbox.pressed"
	ThemeCheckboxHotkey      = "checkbox.hotkey"
	
	// Radio button colors
	ThemeRadioNormal         = "radio.normal"
	ThemeRadioFocused        = "radio.focused"
	ThemeRadioDisabled       = "radio.disabled"
	ThemeRadioPressed        = "radio.pressed"
	ThemeRadioButtonHotkey   = "radio.hotkey"
	
	// Indicator colors
	ThemeIndicatorNormal     = "indicator.normal"
	ThemeIndicatorModified   = "indicator.modified"
	
	// Memo/text editor colors
	ThemeMemoNormal          = "memo.normal"
	ThemeMemoSelected        = "memo.selected"
	ThemeMemoFocused         = "memo.focused"
	
	// Outline colors
	ThemeOutlineNormal       = "outline.normal"
	ThemeOutlineSelected     = "outline.selected"
	ThemeOutlineFocused      = "outline.focused"
	ThemeOutlineLeaf         = "outline.leaf"
	ThemeOutlineNode         = "outline.node"
	
	// Multi-checkbox colors
	ThemeMultiCheckNormal    = "multicheck.normal"
	ThemeMultiCheckSelected  = "multicheck.selected"
	ThemeMultiCheckDisabled  = "multicheck.disabled"
	
	// History colors
	ThemeHistoryNormal       = "history.normal"
	ThemeHistorySelected     = "history.selected"
	ThemeHistoryArrow        = "history.arrow"
	
	// Error/warning/info colors
	ThemeErrorText           = "error.text"
	ThemeErrorBackground     = "error.background"
	ThemeWarningText         = "warning.text"
	ThemeWarningBackground   = "warning.background"
	ThemeInfoText            = "info.text"
	ThemeInfoBackground      = "info.background"
	ThemeSuccessText         = "success.text"
	ThemeSuccessBackground   = "success.background"
)

// NewTTheme creates a new theme with the given name
func NewTTheme(name string) *TTheme {
	return &TTheme{
		Name:   name,
		Colors: make(map[string]TColorAttr),
	}
}

// SetColor sets a theme color by key
func (t *TTheme) SetColor(key string, attr TColorAttr) {
	t.Colors[key] = attr
}

// GetColor gets a theme color by key, returns default if not found
func (t *TTheme) GetColor(key string) TColorAttr {
	if attr, ok := t.Colors[key]; ok {
		return attr
	}
	// Return default colors if not found
	return NewColorAttr(
		NewColorDefault(),
		NewColorDefault(),
		0,
	)
}

// CreateClassicTheme creates a theme that matches classic Turbo Vision colors
func CreateClassicTheme() *TTheme {
	theme := NewTTheme("Classic")
	theme.Description = "Classic Turbo Vision color scheme"
	
	// Initialize decoration characters
	theme.Chars = TThemeChars{
		// Small triangles for scrollbars
		ScrollbarVertical:   [5]rune{'▴', '▾', ':', '▪', ':'},
		ScrollbarHorizontal: [5]rune{'◂', '▸', '·', '▪', '·'},
		
		// Window decorations - complete strings including brackets/lines
		WindowClose:       "[✕]",  // Close button with brackets
		WindowZoom:        "[△]",  // Zoom button with brackets
		WindowUnzoom:      "[▽]",  // Unzoom button with brackets
		WindowResizeLeft:  "└─",   // Left resize corner with line
		WindowResizeRight: "─┘",   // Right resize corner with line
		
		// Single-line frame
		FrameSingle: TFrameChars{
			TopLeft:      '┌',
			TopRight:     '┐',
			BottomLeft:   '└',
			BottomRight:  '┘',
			Horizontal:   '─',
			Vertical:     '│',
			LeftConnect:  '├',
			RightConnect: '┤',
			TopConnect:   '┬',
			BottomConnect: '┴',
		},
		
		// Double-line frame
		FrameDouble: TFrameChars{
			TopLeft:      '╔',
			TopRight:     '╗',
			BottomLeft:   '╚',
			BottomRight:  '╝',
			Horizontal:   '═',
			Vertical:     '║',
			LeftConnect:  '╠',
			RightConnect: '╣',
			TopConnect:   '╦',
			BottomConnect: '╩',
		},
		
		// Menu characters
		MenuSubmenuArrow:  '►',
		
		// Other UI elements
		CheckboxChecked:   '☑',
		CheckboxUnchecked: '☐',
		RadioSelected:     '◉',
		RadioUnselected:   '○',
		DesktopPattern:    '░',
	}
	
	// Window colors - Classic Turbo Vision scheme
	// Windows have cyan background with black/white text
	theme.SetColor(ThemeWindowFrame, NewColorAttr(
		NewColorBIOS(0x00), // Black frame for inactive
		NewColorBIOS(0x03), // Cyan background
		0,
	))
	theme.SetColor(ThemeWindowFrameActive, NewColorAttr(
		NewColorBIOS(0x0F), // White frame for active
		NewColorBIOS(0x03), // Cyan background
		0,
	))
	theme.SetColor(ThemeWindowFrameDrag, NewColorAttr(
		NewColorBIOS(0x0F), // White frame for dragging
		NewColorBIOS(0x05), // Magenta background
		StyleBold,
	))
	theme.SetColor(ThemeWindowTitle, NewColorAttr(
		NewColorBIOS(0x00), // Black text
		NewColorBIOS(0x03), // Cyan background
		0,
	))
	theme.SetColor(ThemeWindowTitleActive, NewColorAttr(
		NewColorBIOS(0x0F), // White text
		NewColorBIOS(0x03), // Cyan background
		StyleBold,
	))
	theme.SetColor(ThemeWindowTitleDrag, NewColorAttr(
		NewColorBIOS(0x00), // Black text for dragging title (0x0005 in C++)
		NewColorBIOS(0x05), // Magenta background
		0,
	))
	theme.SetColor(ThemeWindowShadow, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray foreground (matches C++ shadowAttr)
		NewColorBIOS(0x01), // Blue background (desktop color)
		0,
	))
	// Note: No ThemeWindowBackground - windows show their frame's background

	// Desktop colors
	theme.SetColor(ThemeDesktopBackground, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeDesktopPattern, NewColorAttr(
		NewColorBIOS(0x03), // Cyan
		NewColorBIOS(0x01), // Blue
		0,
	))
	
	// Menu colors
	theme.SetColor(ThemeMenuNormal, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeMenuSelected, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeMenuDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeMenuHotkey, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x07), // Light gray
		StyleUnderline,
	))
	theme.SetColor(ThemeMenuBar, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeMenuBarSelected, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x02), // Green
		0,
	))
	theme.SetColor(ThemeMenuBoxShadow, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray foreground (matches C++ shadowAttr)
		NewColorBIOS(0x01), // Blue background (desktop color)
		0,
	))

	// Dialog colors
	theme.SetColor(ThemeDialogBackground, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeDialogFrame, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeDialogTitle, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x07), // Light gray
		StyleBold,
	))
	theme.SetColor(ThemeDialogText, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeDialogShadow, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray foreground (matches C++ shadowAttr)
		NewColorBIOS(0x01), // Blue background (desktop color)
		0,
	))

	// Button colors
	theme.SetColor(ThemeButtonNormal, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x02), // Green
		0,
	))
	theme.SetColor(ThemeButtonFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x02), // Green
		StyleBold,
	))
	theme.SetColor(ThemeButtonSelected, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x02), // Green
		0,
	))
	theme.SetColor(ThemeButtonDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x07), // Light gray
		0,
	))
	// Button shadow - uses dialog background since buttons typically appear in dialogs
	theme.SetColor(ThemeButtonShadow, NewColorAttr(
		NewColorBIOS(0x00), // Black (shadow foreground)
		NewColorBIOS(0x07), // Light gray (same as dialog background)
		0,
	))
	theme.SetColor(ThemeButtonHotkey, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x07), // Light gray
		StyleUnderline,
	))
	
	// Input field colors
	theme.SetColor(ThemeInputNormal, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeInputFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x00), // Black
		0,
	))
	theme.SetColor(ThemeInputSelected, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeInputDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x07), // Light gray
		0,
	))
	
	// List colors
	theme.SetColor(ThemeListNormal, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x07), // Light gray
		0,
	))
	theme.SetColor(ThemeListFocused, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeListSelected, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeListSelectedFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	
	// Scrollbar colors
	theme.SetColor(ThemeScrollbarPage, NewColorAttr(
		NewColorBIOS(0x0F), // White (match window frame)
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeScrollbarControls, NewColorAttr(
		NewColorBIOS(0x0F), // White (match active window frame)
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeScrollbarIndicator, NewColorAttr(
		NewColorBIOS(0x0F), // White (match window frame)
		NewColorBIOS(0x03), // Cyan
		0,
	))
	
	// Status line colors
	theme.SetColor(ThemeStatusNormal, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeStatusKey, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x03), // Cyan
		StyleBold,
	))
	theme.SetColor(ThemeStatusInfo, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x02), // Green
		0,
	))
	
	// Label colors
	theme.SetColor(ThemeLabelNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x00), // Black
		0,
	))
	theme.SetColor(ThemeLabelHighlight, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x00), // Black
		StyleBold,
	))
	theme.SetColor(ThemeLabelShortcut, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x00), // Black
		StyleUnderline,
	))
	
	// Static text
	theme.SetColor(ThemeStaticText, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	
	// Checkbox colors
	theme.SetColor(ThemeCheckboxNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeCheckboxFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	theme.SetColor(ThemeCheckboxDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeCheckboxPressed, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeCheckboxHotkey, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		StyleUnderline,
	))
	
	// Radio button colors (same as checkbox)
	theme.SetColor(ThemeRadioNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeRadioFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	theme.SetColor(ThemeRadioDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeRadioPressed, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeRadioButtonHotkey, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		StyleUnderline,
	))
	
	// Indicator colors
	theme.SetColor(ThemeIndicatorNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeIndicatorModified, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	
	// Memo colors
	theme.SetColor(ThemeMemoNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeMemoSelected, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeMemoFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	
	// Outline colors
	theme.SetColor(ThemeOutlineNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeOutlineSelected, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeOutlineFocused, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	theme.SetColor(ThemeOutlineLeaf, NewColorAttr(
		NewColorBIOS(0x02), // Green
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeOutlineNode, NewColorAttr(
		NewColorBIOS(0x0E), // Yellow
		NewColorBIOS(0x01), // Blue
		0,
	))
	
	// Multi-checkbox colors
	theme.SetColor(ThemeMultiCheckNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	theme.SetColor(ThemeMultiCheckSelected, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x01), // Blue
		StyleBold,
	))
	theme.SetColor(ThemeMultiCheckDisabled, NewColorAttr(
		NewColorBIOS(0x08), // Dark gray
		NewColorBIOS(0x01), // Blue
		0,
	))
	
	// History colors
	theme.SetColor(ThemeHistoryNormal, NewColorAttr(
		NewColorBIOS(0x07), // Light gray
		NewColorBIOS(0x03), // Cyan
		0,
	))
	theme.SetColor(ThemeHistorySelected, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x03), // Cyan
		StyleBold,
	))
	theme.SetColor(ThemeHistoryArrow, NewColorAttr(
		NewColorBIOS(0x02), // Green
		NewColorBIOS(0x03), // Cyan
		0,
	))
	
	// Error/warning/info colors
	theme.SetColor(ThemeErrorText, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x04), // Red
		StyleBold,
	))
	theme.SetColor(ThemeWarningText, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x0E), // Yellow
		0,
	))
	theme.SetColor(ThemeInfoText, NewColorAttr(
		NewColorBIOS(0x00), // Black
		NewColorBIOS(0x0B), // Light cyan
		0,
	))
	theme.SetColor(ThemeSuccessText, NewColorAttr(
		NewColorBIOS(0x0F), // White
		NewColorBIOS(0x02), // Green
		StyleBold,
	))
	
	return theme
}

// CreateDarkTheme creates a modern dark theme
func CreateDarkTheme() *TTheme {
	theme := NewTTheme("Dark")
	theme.Description = "Modern dark theme with better contrast"
	
	// Initialize decoration characters (same as classic for now)
	theme.Chars = TThemeChars{
		ScrollbarVertical:   [5]rune{'▴', '▾', ':', '▪', ':'},
		ScrollbarHorizontal: [5]rune{'◂', '▸', '·', '▪', '·'},
		WindowClose:       "[✕]",
		WindowZoom:        "[△]",
		WindowUnzoom:      "[▽]",
		WindowResizeLeft:  "└─",
		WindowResizeRight: "─┘",
		FrameSingle: TFrameChars{
			TopLeft:      '┌',
			TopRight:     '┐',
			BottomLeft:   '└',
			BottomRight:  '┘',
			Horizontal:   '─',
			Vertical:     '│',
			LeftConnect:  '├',
			RightConnect: '┤',
			TopConnect:   '┬',
			BottomConnect: '┴',
		},
		FrameDouble: TFrameChars{
			TopLeft:      '╔',
			TopRight:     '╗',
			BottomLeft:   '╚',
			BottomRight:  '╝',
			Horizontal:   '═',
			Vertical:     '║',
			LeftConnect:  '╠',
			RightConnect: '╣',
			TopConnect:   '╦',
			BottomConnect: '╩',
		},
		MenuSubmenuArrow:  '►',
		CheckboxChecked:   '☑',
		CheckboxUnchecked: '☐',
		RadioSelected:     '◉',
		RadioUnselected:   '○',
		DesktopPattern:    '░',
	}
	
	// Window colors
	theme.SetColor(ThemeWindowFrame, NewColorAttr(
		NewColorRGB(128, 128, 128), // Gray
		NewColorRGB(32, 32, 32),    // Dark gray
		0,
	))
	theme.SetColor(ThemeWindowFrameActive, NewColorAttr(
		NewColorRGB(255, 255, 255), // White
		NewColorRGB(32, 32, 32),    // Dark gray  
		StyleBold,
	))
	theme.SetColor(ThemeWindowFrameDrag, NewColorAttr(
		NewColorRGB(255, 128, 255), // Light magenta frame for dragging
		NewColorRGB(128, 0, 128),   // Dark magenta background
		StyleBold,
	))
	theme.SetColor(ThemeWindowTitle, NewColorAttr(
		NewColorRGB(192, 192, 192), // Light gray
		NewColorRGB(32, 32, 32),    // Dark gray
		0,
	))
	theme.SetColor(ThemeWindowTitleActive, NewColorAttr(
		NewColorRGB(255, 255, 255), // White
		NewColorRGB(32, 32, 32),    // Dark gray
		StyleBold,
	))
	theme.SetColor(ThemeWindowTitleDrag, NewColorAttr(
		NewColorRGB(255, 255, 255), // White text for dragging title
		NewColorRGB(128, 0, 128),   // Dark magenta background
		StyleBold,
	))
	// Note: No ThemeWindowBackground - windows show their frame's background
	
	// Desktop colors
	theme.SetColor(ThemeDesktopBackground, NewColorAttr(
		NewColorRGB(64, 64, 96),    // Dark blue-gray
		NewColorRGB(0, 0, 0),       // Black
		0,
	))
	theme.SetColor(ThemeWindowShadow, NewColorAttr(
		NewColorRGB(64, 64, 64),    // Medium gray foreground (visible on black)
		NewColorRGB(0, 0, 0),       // Black background (desktop color)
		0,
	))

	// Menu colors
	theme.SetColor(ThemeMenuBoxShadow, NewColorAttr(
		NewColorRGB(64, 64, 64),    // Medium gray foreground (visible on black)
		NewColorRGB(0, 0, 0),       // Black background (desktop color)
		0,
	))

	// Dialog colors
	theme.SetColor(ThemeDialogShadow, NewColorAttr(
		NewColorRGB(64, 64, 64),    // Medium gray foreground (visible on black)
		NewColorRGB(0, 0, 0),       // Black background (desktop color)
		0,
	))

	// Add more dark theme colors...
	// This is a starting point - you can expand this
	
	return theme
}

// Global theme management
var (
	currentTheme *TTheme
	themes       map[string]*TTheme
)

func init() {
	themes = make(map[string]*TTheme)
	
	// Register built-in themes
	RegisterTheme(CreateClassicTheme())
	RegisterTheme(CreateDarkTheme())
	
	// Set classic as default
	SetTheme("Classic")
}

// RegisterTheme registers a theme for use
func RegisterTheme(theme *TTheme) {
	themes[theme.Name] = theme
}

// SetTheme sets the current theme by name
func SetTheme(name string) bool {
	if theme, ok := themes[name]; ok {
		currentTheme = theme
		return true
	}
	return false
}

// GetCurrentTheme returns the current theme
func GetCurrentTheme() *TTheme {
	if currentTheme == nil {
		currentTheme = CreateClassicTheme()
	}
	return currentTheme
}

// GetThemeColor gets a color from the current theme
func GetThemeColor(key string) TColorAttr {
	return GetCurrentTheme().GetColor(key)
}

// ListThemes returns the names of all registered themes
func ListThemes() []string {
	names := make([]string, 0, len(themes))
	for name := range themes {
		names = append(names, name)
	}
	return names
}