package tvision

// Global display settings that affect rendering across all views
// Note: Application components (Application, MenuBar, StatusLine, DeskTop) are no longer global.
// Use GetProgram(), GetMenuBar(), GetStatusLine(), GetDeskTop() helper functions instead.

var (
	// ShowMarkers determines whether to use text markers for UI elements
	// or graphical shadows. Set to true for monochrome displays where
	// shadows aren't visible, false for color displays.
	// In monochrome mode:
	//   - Buttons use [ ] markers to show focus
	//   - No shadow characters are drawn
	// In color mode:
	//   - Buttons use shadow characters for 3D effect
	//   - Focus is shown through color changes
	ShowMarkers bool = false

	// ShadowSize defines the size of shadows for UI elements
	// Typically (2, 1) for color displays, (0, 0) for monochrome
	ShadowSize TPoint = TPoint{X: 2, Y: 1}

	// AppPalette defines the current color palette
	AppPalette int = ApColor
)

// Palette constants
const (
	ApColor      = 0  // Standard color palette
	ApBlackWhite = 1  // Black and white palette 
	ApMonochrome = 2  // Monochrome palette
)

// Special characters used for UI elements
var (
	// SpecialChars for button indicators in monochrome mode
	// Used in pairs: [0,1] for selected, [2,3] for default, [4,5] for normal
	SpecialChars = []rune{
		'[', ']',  // Selected button markers
		'<', '>',  // Default button markers  
		' ', ' ',  // Normal button markers
	}
	
	// Shadow characters for 3D effect in color mode
	// [0] = top/right corner, [1] = right edge, [2] = bottom edge
	Shadows = []rune{
		'▄',  // Lower half block for top-right corner (U+2584)
		'█',  // Full block for right edge (U+2588)
		'▀',  // Upper half block for bottom edge (U+2580)
	}
	
	// Marker characters for focus indication
	Markers = []rune{'[', ']'}
)

// InitDisplayMode initializes the display mode based on terminal capabilities
func InitDisplayMode() {
	// Check terminal capabilities
	// This should be called by TProgram during initialization
	
	// For now, default to color mode with shadows
	// In a full implementation, this would detect:
	// - Color capability (TERM environment variable)
	// - Number of colors available
	// - Terminal type
	
	if IsMonochromeTerminal() {
		ShowMarkers = true
		ShadowSize = TPoint{X: 0, Y: 0}
		AppPalette = ApMonochrome
	} else {
		ShowMarkers = false
		ShadowSize = TPoint{X: 2, Y: 1}
		if IsBlackWhiteTerminal() {
			AppPalette = ApBlackWhite
		} else {
			AppPalette = ApColor
		}
	}
}

// IsMonochromeTerminal checks if the terminal is monochrome
func IsMonochromeTerminal() bool {
	// In a full implementation, this would check:
	// - TERM environment variable for "mono" or "dumb"
	// - terminfo capabilities
	// - Color count from terminal
	
	// For now, return false (assume color support)
	return false
}

// IsBlackWhiteTerminal checks if the terminal supports only black/white
func IsBlackWhiteTerminal() bool {
	// Check for limited color terminals
	// For now, return false
	return false
}