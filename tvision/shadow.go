package tvision

// Shadow rendering helpers for TurboVision Go port
//
// This file provides helper functions for drawing shadows on windows, dialogs,
// and menu boxes. Shadows in the Go port use the theme-based color system
// rather than direct attribute manipulation.

// ApplyShadow applies shadow effect to an existing attribute
// This is a Go port of the C++ applyShadow() function from tvwrite.cpp.
//
// This function can be used for future optimizations where shadows need to be
// applied dynamically to existing screen content rather than drawn explicitly.
//
// Parameters:
//   - attr: The existing attribute to shadow
//   - shadowAttr: The shadow color attribute (from theme)
//
// Returns:
//   - The shadowed attribute
func ApplyShadow(attr TColorAttr, shadowAttr TColorAttr) TColorAttr {
	// Check if already shadowed
	if attr.Style&StyleNoShadow != 0 {
		return attr
	}

	// Check if background is black (BIOS color 0)
	// For non-black backgrounds, use shadow directly
	// For black backgrounds, reverse the shadow for visibility
	bg := attr.Background.ToBIOS(false)

	var result TColorAttr
	if bg.Value != 0 {
		// Non-black background: use shadow as-is
		result = shadowAttr
	} else {
		// Black background: reverse shadow for visibility
		result = ReverseAttribute(shadowAttr)
	}

	// Preserve original style flags and add NoShadow marker
	result.Style = attr.Style | StyleNoShadow

	return result
}

// GetShadowColorForView returns the appropriate shadow color for a view
// based on its parent container. This implements the "parent query" approach
// proven successful in TButton.
//
// Parameters:
//   - v: The view that needs a shadow
//   - baseShadowKey: The theme key for the base shadow color (e.g., ThemeWindowShadow)
//
// Returns:
//   - A TColorAttr with the shadow foreground and parent's background
func GetShadowColorForView(v TView, baseShadowKey string) TColorAttr {
	baseShadow := GetThemeColor(baseShadowKey)
	parentBg := baseShadow.Background // Default to base shadow's background

	// Walk owner chain to find the container
	owner := v.GetOwner()
	if owner != nil {
		// Check if owner is a desktop
		if _, ok := owner.(*TDeskTop); ok {
			parentBg = GetThemeColor(ThemeDesktopBackground).Background
		}
		// Add more container types as needed
	}

	// Create shadow with theme foreground + parent background
	return NewColorAttr(
		baseShadow.Foreground, // Shadow foreground from theme
		parentBg,              // Parent's background
		baseShadow.Style | StyleNoShadow, // Mark as shadowed
	)
}
