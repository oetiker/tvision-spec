package tvision

// Color conversion functions between different color formats
// Based on the C++ tvision implementation

// BIOStoXTerm16 converts a BIOS color to xterm-16 color
func BIOStoXTerm16(bios uint8) uint8 {
	// In BIOS colors: bit 0 is blue, bit 1 is green, bit 2 is red
	// In xterm-16: bit 0 is red, bit 1 is green, bit 2 is blue
	// So we need to swap the red and blue bits
	b := (bios & 0x01) != 0
	g := (bios & 0x02) != 0
	r := (bios & 0x04) != 0
	bright := (bios & 0x08) != 0
	
	result := uint8(0)
	if r {
		result |= 0x01
	}
	if g {
		result |= 0x02
	}
	if b {
		result |= 0x04
	}
	if bright {
		result |= 0x08
	}
	return result
}

// XTerm16toBIOS converts an xterm-16 color to BIOS color
func XTerm16toBIOS(xterm uint8) uint8 {
	// Reverse of BIOStoXTerm16
	r := (xterm & 0x01) != 0
	g := (xterm & 0x02) != 0
	b := (xterm & 0x04) != 0
	bright := (xterm & 0x08) != 0
	
	result := uint8(0)
	if b {
		result |= 0x01
	}
	if g {
		result |= 0x02
	}
	if r {
		result |= 0x04
	}
	if bright {
		result |= 0x08
	}
	return result
}

// RGBtoBIOS converts an RGB color to the nearest BIOS color
func RGBtoBIOS(rgb TColorRGB) TColorBIOS {
	xterm16 := RGBtoXTerm16(rgb)
	bios := XTerm16toBIOS(xterm16)
	return TColorBIOS{Value: bios}
}

// RGBtoXTerm16 converts an RGB color to the nearest xterm-16 color
func RGBtoXTerm16(rgb TColorRGB) uint8 {
	// Find the nearest color in the 16-color palette
	// This is a simplified version - the C++ version has more sophisticated logic
	
	// Determine if this is a bright color
	maxComponent := rgb.R
	if rgb.G > maxComponent {
		maxComponent = rgb.G
	}
	if rgb.B > maxComponent {
		maxComponent = rgb.B
	}
	
	bright := maxComponent > 127
	
	// Quantize each component to 0 or 1
	r := rgb.R > 64
	g := rgb.G > 64
	b := rgb.B > 64
	
	// Special case for gray colors
	if almostEqual(rgb.R, rgb.G, 32) && almostEqual(rgb.G, rgb.B, 32) {
		if maxComponent < 48 {
			return 0 // Black
		} else if maxComponent < 96 {
			return 8 // Dark gray
		} else if maxComponent < 192 {
			return 7 // Light gray
		} else {
			return 15 // White
		}
	}
	
	result := uint8(0)
	if r {
		result |= 0x01
	}
	if g {
		result |= 0x02
	}
	if b {
		result |= 0x04
	}
	if bright {
		result |= 0x08
	}
	
	return result
}

// almostEqual checks if two values are within a threshold
func almostEqual(a, b uint8, threshold uint8) bool {
	if a > b {
		return (a - b) <= threshold
	}
	return (b - a) <= threshold
}

// RGBtoXTerm256 converts an RGB color to the nearest xterm-256 color
func RGBtoXTerm256(rgb TColorRGB) uint8 {
	// The xterm-256 palette consists of:
	// * [0..15]: 16 colors as in xterm-16
	// * [16..231]: 216 colors in a 6x6x6 cube
	// * [232..255]: 24 grayscale colors
	
	// Check if it's a grayscale color
	isGray := almostEqual(rgb.R, rgb.G, 12) && almostEqual(rgb.G, rgb.B, 12)
	
	if isGray {
		// Use grayscale palette
		gray := (uint16(rgb.R) + uint16(rgb.G) + uint16(rgb.B)) / 3
		
		if gray < 8 {
			return 16 // Near black, use color cube minimum
		}
		if gray >= 238 {
			return 231 // Near white, use color cube maximum
		}
		
		// Map to grayscale range [232..255]
		// Each step is approximately 10.74 (256/24)
		idx := (gray - 3) / 10
		if idx > 23 {
			idx = 23
		}
		return 232 + uint8(idx)
	}
	
	// Map to 6x6x6 color cube [16..231]
	// The cube uses values: 0, 95, 135, 175, 215, 255
	// We need to find the nearest value for each component
	
	mapComponent := func(c uint8) uint8 {
		// Adjust mapping to better represent dark colors
		if c < 75 {
			// For values < 75, we check if they're closer to 0 or 95
			if c < 48 {
				return 0
			}
			// Allow values [55..74] to map to 1 for better dark color representation
			if c >= 55 {
				return 1
			}
			return 0
		}
		
		// Standard mapping for other values
		adjusted := c + 20
		if adjusted < 95 {
			return 0
		}
		return (adjusted - 55) / 40
	}
	
	r := mapComponent(rgb.R)
	g := mapComponent(rgb.G)
	b := mapComponent(rgb.B)
	
	// Prevent pure black in the color cube when there's some color
	// This preserves details that would otherwise be lost
	if r == 0 && g == 0 && b == 0 {
		maxComp := rgb.R
		if rgb.G > maxComp {
			maxComp = rgb.G
		}
		if rgb.B > maxComp {
			maxComp = rgb.B
		}
		
		// If there's any significant color, use grayscale instead
		if maxComp > 12 {
			return RGBtoXTerm256(TColorRGB{maxComp, maxComp, maxComp})
		}
	}
	
	return 16 + r*36 + g*6 + b
}

// XTerm256toRGB converts an xterm-256 palette index to RGB
func XTerm256toRGB(idx uint8) TColorRGB {
	// Handle the 16 ANSI colors
	if idx < 16 {
		return xterm16ToRGB(idx)
	}
	
	// Handle the 6x6x6 color cube [16..231]
	if idx < 232 {
		cubeIdx := idx - 16
		b := cubeIdx % 6
		g := (cubeIdx / 6) % 6
		r := cubeIdx / 36
		
		// Map cube indices to RGB values
		mapValue := func(i uint8) uint8 {
			if i == 0 {
				return 0
			}
			return 55 + i*40
		}
		
		return TColorRGB{
			R: mapValue(r),
			G: mapValue(g),
			B: mapValue(b),
		}
	}
	
	// Handle grayscale [232..255]
	gray := 8 + (idx-232)*10
	return TColorRGB{R: gray, G: gray, B: gray}
}

// xterm16ToRGB converts an xterm-16 color to RGB
func xterm16ToRGB(idx uint8) TColorRGB {
	// Standard 16-color ANSI palette
	switch idx {
	case 0:  return TColorRGB{0, 0, 0}       // Black
	case 1:  return TColorRGB{128, 0, 0}     // Red
	case 2:  return TColorRGB{0, 128, 0}     // Green
	case 3:  return TColorRGB{128, 128, 0}   // Yellow
	case 4:  return TColorRGB{0, 0, 128}     // Blue
	case 5:  return TColorRGB{128, 0, 128}   // Magenta
	case 6:  return TColorRGB{0, 128, 128}   // Cyan
	case 7:  return TColorRGB{192, 192, 192} // Light Gray
	case 8:  return TColorRGB{128, 128, 128} // Dark Gray
	case 9:  return TColorRGB{255, 0, 0}     // Light Red
	case 10: return TColorRGB{0, 255, 0}     // Light Green
	case 11: return TColorRGB{255, 255, 0}   // Light Yellow
	case 12: return TColorRGB{0, 0, 255}     // Light Blue
	case 13: return TColorRGB{255, 0, 255}   // Light Magenta
	case 14: return TColorRGB{0, 255, 255}   // Light Cyan
	case 15: return TColorRGB{255, 255, 255} // White
	default: return TColorRGB{0, 0, 0}
	}
}

// XTerm256toXTerm16 converts an xterm-256 color to xterm-16
func XTerm256toXTerm16(idx uint8) uint8 {
	// First 16 colors are the same
	if idx < 16 {
		return idx
	}
	
	// Convert to RGB and then to xterm-16
	rgb := XTerm256toRGB(idx)
	return RGBtoXTerm16(rgb)
}

// Compatibility functions for existing TAttribute type

/* REMOVED - No longer using TAttribute
// TAttributeToColorAttr converts old TAttribute to new TColorAttr
func TAttributeToColorAttr(attr TAttribute) TColorAttr {
	fg := NewColorBIOS(uint8(attr & 0x0F))
	bg := NewColorBIOS(uint8((attr >> 4) & 0x07))
	
	style := uint16(0)
	if (attr & AttrBold) != 0 {
		style |= StyleBold
	}
	if (attr & AttrUnderline) != 0 {
		style |= StyleUnderline
	}
	if (attr & AttrReverse) != 0 {
		style |= StyleReverse
	}
	if (attr & AttrBlink) != 0 {
		style |= StyleBlink
	}
	
	return NewColorAttr(fg, bg, style)
}

/* REMOVED - No longer using TAttribute  
// ColorAttrToTAttribute converts new TColorAttr to old TAttribute (with quantization)
func ColorAttrToTAttribute(attr TColorAttr) TAttribute {
	biosAttr := attr.ToBIOS()
	result := TAttribute(biosAttr)
	
	// Add style bits
	if (attr.Style & StyleBold) != 0 {
		result |= AttrBold
	}
	if (attr.Style & StyleUnderline) != 0 {
		result |= AttrUnderline
	}
	if (attr.Style & StyleReverse) != 0 {
		result |= AttrReverse
	}
	if (attr.Style & StyleBlink) != 0 {
		result |= AttrBlink
	}
	
	return result
}
*/