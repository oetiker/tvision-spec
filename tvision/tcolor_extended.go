package tvision

import (
	"github.com/gdamore/tcell/v2"
)

// Extended color support matching C++ tvision capabilities
// This adds support for RGB, xterm-256, and terminal default colors

// TColorRGB represents a 24-bit RGB color
// Can be initialized like: TColorRGB{127, 0, 187} or from hex: NewTColorRGB(0x7F00BB)
type TColorRGB struct {
	R uint8 // Red component (0-255)
	G uint8 // Green component (0-255)
	B uint8 // Blue component (0-255)
}

// NewTColorRGB creates a TColorRGB from a hex value (0xRRGGBB)
func NewTColorRGB(rgb uint32) TColorRGB {
	return TColorRGB{
		R: uint8((rgb >> 16) & 0xFF),
		G: uint8((rgb >> 8) & 0xFF),
		B: uint8(rgb & 0xFF),
	}
}

// ToUint32 converts TColorRGB to a 32-bit integer (0xRRGGBB)
func (c TColorRGB) ToUint32() uint32 {
	return (uint32(c.R) << 16) | (uint32(c.G) << 8) | uint32(c.B)
}

// TColorXTerm represents an index into the xterm-256 color palette
// Indices 0-15: same as BIOS colors
// Indices 16-231: 6x6x6 RGB cube
// Indices 232-255: 24 grayscale levels
type TColorXTerm struct {
	Index uint8
}

// TColorBIOS represents a 4-bit BIOS/DOS color
// This matches the original Turbo Vision color encoding
type TColorBIOS struct {
	Value uint8 // Only lower 4 bits used (0-15)
}

// TColorType identifies the type of color in TColorDesired
type TColorType uint8

const (
	ColorTypeDefault TColorType = iota // Terminal default color
	ColorTypeBIOS                       // 4-bit BIOS color
	ColorTypeRGB                        // 24-bit RGB color
	ColorTypeXTerm                      // xterm-256 palette index
)

// TColorDesired represents a color in one of multiple formats
// This is a tagged union that can hold BIOS, RGB, XTerm, or default colors
type TColorDesired struct {
	typ  TColorType
	data uint32 // Stores the color data based on typ
}

// NewColorDefault creates a TColorDesired with terminal default color
func NewColorDefault() TColorDesired {
	return TColorDesired{typ: ColorTypeDefault, data: 0}
}

// NewColorBIOS creates a TColorDesired from a BIOS color
func NewColorBIOS(bios uint8) TColorDesired {
	return TColorDesired{
		typ:  ColorTypeBIOS,
		data: uint32(bios & 0x0F),
	}
}

// NewColorRGB creates a TColorDesired from RGB values
func NewColorRGB(r, g, b uint8) TColorDesired {
	rgb := TColorRGB{r, g, b}
	return TColorDesired{
		typ:  ColorTypeRGB,
		data: rgb.ToUint32(),
	}
}

// NewColorRGBHex creates a TColorDesired from a hex RGB value
func NewColorRGBHex(rgb uint32) TColorDesired {
	return TColorDesired{
		typ:  ColorTypeRGB,
		data: rgb & 0xFFFFFF,
	}
}

// NewColorXTerm creates a TColorDesired from an xterm-256 palette index
func NewColorXTerm(index uint8) TColorDesired {
	return TColorDesired{
		typ:  ColorTypeXTerm,
		data: uint32(index),
	}
}

// Type returns the color type
func (c TColorDesired) Type() TColorType {
	return c.typ
}

// IsDefault returns true if this is a terminal default color
func (c TColorDesired) IsDefault() bool {
	return c.typ == ColorTypeDefault
}

// IsBIOS returns true if this is a BIOS color
func (c TColorDesired) IsBIOS() bool {
	return c.typ == ColorTypeBIOS
}

// IsRGB returns true if this is an RGB color
func (c TColorDesired) IsRGB() bool {
	return c.typ == ColorTypeRGB
}

// IsXTerm returns true if this is an xterm-256 color
func (c TColorDesired) IsXTerm() bool {
	return c.typ == ColorTypeXTerm
}

// AsBIOS returns the color as a BIOS color (only valid if IsBIOS() is true)
func (c TColorDesired) AsBIOS() TColorBIOS {
	return TColorBIOS{Value: uint8(c.data & 0x0F)}
}

// AsRGB returns the color as RGB (only valid if IsRGB() is true)
func (c TColorDesired) AsRGB() TColorRGB {
	return NewTColorRGB(c.data)
}

// AsXTerm returns the color as xterm-256 index (only valid if IsXTerm() is true)
func (c TColorDesired) AsXTerm() TColorXTerm {
	return TColorXTerm{Index: uint8(c.data)}
}

// ToBIOS converts any color type to BIOS through quantization
func (c TColorDesired) ToBIOS(isForeground bool) TColorBIOS {
	switch c.typ {
	case ColorTypeBIOS:
		return c.AsBIOS()
	case ColorTypeRGB:
		return RGBtoBIOS(c.AsRGB())
	case ColorTypeXTerm:
		idx := c.AsXTerm().Index
		if idx >= 16 {
			idx = XTerm256toXTerm16(idx)
		}
		return TColorBIOS{Value: XTerm16toBIOS(idx)}
	default: // ColorTypeDefault
		if isForeground {
			return TColorBIOS{Value: 0x07} // Light gray
		}
		return TColorBIOS{Value: 0x00} // Black
	}
}

// AsTcell converts TColorDesired to tcell.Color
func (c TColorDesired) AsTcell() tcell.Color {
	switch c.typ {
	case ColorTypeDefault:
		return tcell.ColorDefault
	case ColorTypeBIOS:
		// Map BIOS colors to tcell colors
		biosColor := uint8(c.data)
		return tcell.Color(biosColor)
	case ColorTypeXTerm:
		return tcell.Color(c.data)
	case ColorTypeRGB:
		r := uint8((c.data >> 16) & 0xFF)
		g := uint8((c.data >> 8) & 0xFF)
		b := uint8(c.data & 0xFF)
		return tcell.NewRGBColor(int32(r), int32(g), int32(b))
	default:
		return tcell.ColorDefault
	}
}

// Extended style flags for TColorAttr
const (
	StyleBold      uint16 = 1 << iota // Bold text
	StyleItalic                        // Italic text
	StyleUnderline                     // Underlined text
	StyleBlink                         // Blinking text
	StyleReverse                       // Reverse video
	StyleStrike                        // Strikethrough text
	_                                  // Reserved
	_                                  // Reserved
	_                                  // Reserved
	StyleNoShadow  uint16 = 1 << 9    // Don't draw window shadows over this cell (private)
)

// TColorAttr represents complete color attributes of a screen cell
// This is a 64-bit structure that can hold any color type plus extended styles
type TColorAttr struct {
	Style      uint16        // Style flags (bold, italic, etc.)
	Foreground TColorDesired // Foreground color in any format
	Background TColorDesired // Background color in any format
}

// NewColorAttr creates a TColorAttr with specified colors and style
func NewColorAttr(fg, bg TColorDesired, style uint16) TColorAttr {
	return TColorAttr{
		Style:      style,
		Foreground: fg,
		Background: bg,
	}
}

// NewColorAttrBIOS creates a TColorAttr from a traditional BIOS attribute byte
func NewColorAttrBIOS(bios uint8) TColorAttr {
	return TColorAttr{
		Style:      0,
		Foreground: NewColorBIOS(bios & 0x0F),
		Background: NewColorBIOS((bios >> 4) & 0x07),
	}
}

// NewColorAttrFromConstants creates a TColorAttr from color constants
// Usage: NewColorAttrFromConstants(ColorWhite, BgBlue)
func NewColorAttrFromConstants(fg, bg uint16) TColorAttr {
	// Extract the actual color values from the constants
	fgColor := uint8(fg & 0x0F)
	bgColor := uint8((bg >> 4) & 0x07)
	return NewColorAttrBIOS((bgColor << 4) | fgColor)
}

// IsBIOS returns true if both colors are BIOS and no extended styles
func (a TColorAttr) IsBIOS() bool {
	return a.Foreground.IsBIOS() && a.Background.IsBIOS() && a.Style == 0
}

// AsBIOS returns the attribute as a BIOS byte (only meaningful if IsBIOS() is true)
func (a TColorAttr) AsBIOS() uint8 {
	if !a.IsBIOS() {
		return 0x07 // Default to light gray on black
	}
	fg := a.Foreground.AsBIOS().Value
	bg := a.Background.AsBIOS().Value
	return (fg & 0x0F) | ((bg & 0x07) << 4)
}

// ToBIOS converts to BIOS attribute through quantization
func (a TColorAttr) ToBIOS() uint8 {
	fg := a.Foreground.ToBIOS(true).Value
	bg := a.Background.ToBIOS(false).Value
	return (fg & 0x0F) | ((bg & 0x07) << 4)
}

// GetFore returns the foreground color
func GetFore(attr TColorAttr) TColorDesired {
	return attr.Foreground
}

// GetBack returns the background color
func GetBack(attr TColorAttr) TColorDesired {
	return attr.Background
}

// GetStyle returns the style flags
func GetStyle(attr TColorAttr) uint16 {
	return attr.Style
}

// SetFore sets the foreground color
func SetFore(attr *TColorAttr, fg TColorDesired) {
	attr.Foreground = fg
}

// SetBack sets the background color
func SetBack(attr *TColorAttr, bg TColorDesired) {
	attr.Background = bg
}

// SetStyle sets the style flags
func SetStyle(attr *TColorAttr, style uint16) {
	attr.Style = style
}

// TColorDesiredFromTcell creates a TColorDesired from a tcell color
func TColorDesiredFromTcell(c tcell.Color) TColorDesired {
	if c == tcell.ColorDefault {
		return NewColorDefault()
	}
	
	// Check if it's a basic color
	if c >= 0 && c <= 255 {
		return NewColorXTerm(uint8(c))
	}
	
	// Otherwise treat as RGB
	r, g, b := c.RGB()
	return NewColorRGB(uint8(r), uint8(g), uint8(b))
}

// ReverseAttribute swaps foreground and background colors
func ReverseAttribute(attr TColorAttr) TColorAttr {
	return TColorAttr{
		Style:      attr.Style,
		Foreground: attr.Background,
		Background: attr.Foreground,
	}
}