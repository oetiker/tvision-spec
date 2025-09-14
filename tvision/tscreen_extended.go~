package tvision

// Extended screen cell with full color support
// This provides an alternative to TScreenCell with extended color capabilities

// TScreenCellEx represents a screen cell with extended color support
type TScreenCellEx struct {
	Ch   rune       // Unicode character
	Attr TColorAttr // Extended color attributes
}

// ToBasicCell converts extended cell to basic cell (no conversion needed now)
func (c TScreenCellEx) ToBasicCell() TScreenCell {
	return TScreenCell{
		Ch:   c.Ch,
		Attr: c.Attr, // Both use TColorAttr now
	}
}

// FromBasicCell creates an extended cell from a basic cell
func FromBasicCell(c TScreenCell) TScreenCellEx {
	return TScreenCellEx{
		Ch:   c.Ch,
		Attr: c.Attr, // Both use TColorAttr now
	}
}

// TDrawBufferEx represents an extended draw buffer with full color support
type TDrawBufferEx struct {
	data []TScreenCellEx
	size int
}

// NewTDrawBufferEx creates a new extended draw buffer
func NewTDrawBufferEx(size int) *TDrawBufferEx {
	return &TDrawBufferEx{
		data: make([]TScreenCellEx, size),
		size: size,
	}
}

// MoveChar fills n cells with a character and extended attributes
func (b *TDrawBufferEx) MoveChar(offset int, ch rune, attr TColorAttr, count int) {
	for i := 0; i < count && offset+i < b.size; i++ {
		b.data[offset+i] = TScreenCellEx{
			Ch:   ch,
			Attr: attr,
		}
	}
}

// MoveStr copies a string with extended attributes
func (b *TDrawBufferEx) MoveStr(offset int, str string, attr TColorAttr) {
	runes := []rune(str)
	for i, ch := range runes {
		if offset+i >= b.size {
			break
		}
		b.data[offset+i] = TScreenCellEx{
			Ch:   ch,
			Attr: attr,
		}
	}
}

// MoveRGB copies a string with RGB foreground on default background
func (buf *TDrawBufferEx) MoveRGB(offset int, str string, r, g, b uint8) {
	attr := NewColorAttr(
		NewColorRGB(r, g, b),
		NewColorDefault(),
		0,
	)
	buf.MoveStr(offset, str, attr)
}

// MoveGradient creates a color gradient effect
func (b *TDrawBufferEx) MoveGradient(offset int, str string, startRGB, endRGB TColorRGB, bg TColorDesired) {
	runes := []rune(str)
	length := len(runes)
	if length == 0 {
		return
	}
	
	for i, ch := range runes {
		if offset+i >= b.size {
			break
		}
		
		// Calculate interpolated color
		t := float32(i) / float32(length-1)
		if length == 1 {
			t = 0
		}
		
		interpR := uint8(float32(startRGB.R)*(1-t) + float32(endRGB.R)*t)
		interpG := uint8(float32(startRGB.G)*(1-t) + float32(endRGB.G)*t)
		interpB := uint8(float32(startRGB.B)*(1-t) + float32(endRGB.B)*t)
		
		attr := NewColorAttr(NewColorRGB(interpR, interpG, interpB), bg, 0)
		b.data[offset+i] = TScreenCellEx{
			Ch:   ch,
			Attr: attr,
		}
	}
}

// PutAttribute sets extended attributes for n cells
func (b *TDrawBufferEx) PutAttribute(offset int, attr TColorAttr, count int) {
	for i := 0; i < count && offset+i < b.size; i++ {
		b.data[offset+i].Attr = attr
	}
}

// PutStyle adds or removes style flags for n cells
func (b *TDrawBufferEx) PutStyle(offset int, style uint16, add bool, count int) {
	for i := 0; i < count && offset+i < b.size; i++ {
		if add {
			b.data[offset+i].Attr.Style |= style
		} else {
			b.data[offset+i].Attr.Style &^= style
		}
	}
}

// GetData returns the internal buffer data
func (b *TDrawBufferEx) GetData() []TScreenCellEx {
	return b.data
}

// ToBasicBuffer converts to a basic TDrawBuffer (with color quantization)
func (b *TDrawBufferEx) ToBasicBuffer() *TDrawBuffer {
	basic := NewTDrawBuffer(b.size)
	for i := 0; i < b.size; i++ {
		cell := b.data[i].ToBasicCell()
		basic.GetData()[i] = cell
	}
	return basic
}

// Extended palette management

// TPaletteEx represents an extended palette with RGB support
type TPaletteEx struct {
	entries []TColorAttr
}

// NewTPaletteEx creates a new extended palette
func NewTPaletteEx(entries []TColorAttr) *TPaletteEx {
	return &TPaletteEx{
		entries: entries,
	}
}

// GetColor returns the color at the specified index
func (p *TPaletteEx) GetColor(index int) TColorAttr {
	if index >= 0 && index < len(p.entries) {
		return p.entries[index]
	}
	// Return default colors if index out of range
	return NewColorAttr(
		NewColorDefault(),
		NewColorDefault(),
		0,
	)
}

// SetColor sets the color at the specified index
func (p *TPaletteEx) SetColor(index int, attr TColorAttr) {
	if index >= 0 && index < len(p.entries) {
		p.entries[index] = attr
	}
}

// Size returns the number of entries in the palette
func (p *TPaletteEx) Size() int {
	return len(p.entries)
}

// CreateModernPalette creates a palette with modern terminal colors
func CreateModernPalette() *TPaletteEx {
	return NewTPaletteEx([]TColorAttr{
		// 0: Normal text (terminal defaults)
		NewColorAttr(NewColorDefault(), NewColorDefault(), 0),
		
		// 1: Highlighted text (bold white on default)
		NewColorAttr(NewColorRGB(255, 255, 255), NewColorDefault(), StyleBold),
		
		// 2: Selected (reverse video)
		NewColorAttr(NewColorDefault(), NewColorDefault(), StyleReverse),
		
		// 3: Error (red)
		NewColorAttr(NewColorRGB(255, 85, 85), NewColorDefault(), 0),
		
		// 4: Warning (yellow)
		NewColorAttr(NewColorRGB(255, 255, 85), NewColorDefault(), 0),
		
		// 5: Success (green)
		NewColorAttr(NewColorRGB(85, 255, 85), NewColorDefault(), 0),
		
		// 6: Info (cyan)
		NewColorAttr(NewColorRGB(85, 255, 255), NewColorDefault(), 0),
		
		// 7: Dimmed (gray)
		NewColorAttr(NewColorRGB(128, 128, 128), NewColorDefault(), 0),
		
		// 8: Window frame active (blue gradient)
		NewColorAttr(NewColorRGB(85, 85, 255), NewColorRGB(32, 32, 64), 0),
		
		// 9: Window frame inactive (gray)
		NewColorAttr(NewColorRGB(192, 192, 192), NewColorRGB(64, 64, 64), 0),
		
		// 10: Button normal (3D effect with gradient)
		NewColorAttr(NewColorBIOS(0x07), NewColorRGB(96, 96, 96), 0),
		
		// 11: Button focused (highlighted)
		NewColorAttr(NewColorBIOS(0x0F), NewColorRGB(64, 64, 128), StyleBold),
		
		// 12: Input field (white on dark blue)
		NewColorAttr(NewColorRGB(255, 255, 255), NewColorRGB(0, 0, 64), 0),
		
		// 13: Menu bar (black on light gray)
		NewColorAttr(NewColorBIOS(0x00), NewColorRGB(192, 192, 192), 0),
		
		// 14: Menu selected (white on blue)
		NewColorAttr(NewColorRGB(255, 255, 255), NewColorRGB(0, 0, 128), StyleBold),
		
		// 15: Status bar (black on cyan)
		NewColorAttr(NewColorBIOS(0x00), NewColorRGB(0, 192, 192), 0),
	})
}

// Helper functions for common color combinations

// MakeRGBAttr creates a TColorAttr with RGB foreground and background
func MakeRGBAttr(fgR, fgG, fgB, bgR, bgG, bgB uint8) TColorAttr {
	return NewColorAttr(
		NewColorRGB(fgR, fgG, fgB),
		NewColorRGB(bgR, bgG, bgB),
		0,
	)
}

// MakeXTermAttr creates a TColorAttr with xterm-256 colors
func MakeXTermAttr(fgIndex, bgIndex uint8) TColorAttr {
	return NewColorAttr(
		NewColorXTerm(fgIndex),
		NewColorXTerm(bgIndex),
		0,
	)
}

// MakeDefaultAttr creates a TColorAttr with terminal default colors
func MakeDefaultAttr() TColorAttr {
	return NewColorAttr(
		NewColorDefault(),
		NewColorDefault(),
		0,
	)
}