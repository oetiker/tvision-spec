package tvision

import "strings"

// TDrawBuffer represents an off-screen buffer for efficient drawing
// In Turbo Vision, this is used to prepare a line of characters before
// writing to the screen all at once, reducing flicker
type TDrawBuffer struct {
	data []TScreenCell
	size int
}

// NewTDrawBuffer creates a new draw buffer with the specified size
func NewTDrawBuffer(size int) *TDrawBuffer {
	return &TDrawBuffer{
		data: make([]TScreenCell, size),
		size: size,
	}
}

// moveChar fills n cells starting at offset with the character ch and attribute attr
func (b *TDrawBuffer) MoveChar(offset int, ch rune, attr TColorAttr, count int) {
	// Protect against negative offset
	if offset < 0 {
		return
	}
	
	for i := 0; i < count; i++ {
		idx := offset + i
		if idx < 0 || idx >= b.size {
			break
		}
		b.data[idx] = TScreenCell{
			Ch:   ch,
			Attr: attr,
		}
	}
}

// moveStr copies a string into the buffer starting at offset with the given attribute
func (b *TDrawBuffer) MoveStr(offset int, str string, attr TColorAttr) {
	// Protect against negative offset
	if offset < 0 {
		return
	}
	
	runes := []rune(str)
	for i, ch := range runes {
		idx := offset + i
		if idx < 0 || idx >= b.size {
			break
		}
		b.data[idx] = TScreenCell{
			Ch:   ch,
			Attr: attr,
		}
	}
}

// MoveCStr copies a string with tilde-marked hotkeys into the buffer  
// The '~' character toggles between normal and hotkey attributes.
// For example, "~F~ile" will highlight 'F' with the hotkey color.
// For example, "~Alt-X~ Exit" will highlight 'Alt-X' with the hotkey color.
// This matches the C++ version which takes a TAttrPair (two attributes).
func (b *TDrawBuffer) MoveCStr(offset int, str string, normalAttr, hotkeyAttr TColorAttr) {
	// The first '~' switches to hotkey attr, the second switches back to normal
	i := 0
	useHotkey := false
	runes := []rune(str)
	
	for j := 0; j < len(runes) && offset+i < b.size; j++ {
		if runes[j] == '~' {
			// Toggle between normal and hotkey attributes
			useHotkey = !useHotkey
			continue // Skip the tilde itself
		}
		
		// Use the current attribute state (stays until next ~)
		attr := normalAttr
		if useHotkey {
			attr = hotkeyAttr
		}
		
		b.data[offset+i] = TScreenCell{
			Ch:   runes[j],
			Attr: attr,
		}
		i++
	}
}

// moveBuf copies data from another buffer
func (b *TDrawBuffer) MoveBuf(offset int, source []TScreenCell, attr TColorAttr, count int) {
	// Check if attr is non-default by checking if any fields are set
	// Compare with zero value of TColorAttr
	var zeroAttr TColorAttr
	overrideAttr := attr != zeroAttr
	
	for i := 0; i < count && offset+i < b.size && i < len(source); i++ {
		b.data[offset+i] = source[i]
		if overrideAttr {
			// Override attribute if specified
			b.data[offset+i].Attr = attr
		}
	}
}

// putAttribute sets the attribute for n cells starting at offset
func (b *TDrawBuffer) PutAttribute(offset int, attr TColorAttr, count int) {
	for i := 0; i < count && offset+i < b.size; i++ {
		b.data[offset+i].Attr = attr
	}
}

// PutChar sets a single character at the given offset
func (b *TDrawBuffer) PutChar(offset int, ch rune) {
	if offset >= 0 && offset < b.size {
		b.data[offset].Ch = ch
	}
}

// getData returns the internal buffer data
func (b *TDrawBuffer) GetData() []TScreenCell {
	return b.data
}

// clear fills the buffer with spaces and the default attribute
func (b *TDrawBuffer) Clear() {
	for i := range b.data {
		b.data[i] = TScreenCell{
			Ch:   ' ',
			Attr: NewColorAttrBIOS(0x07),
		}
	}
}

// CStrLen returns the display length of a string containing tilde-marked hotkeys.
// The '~' characters are not counted as they are used to mark hotkeys.
// This matches the C++ cstrlen function in Turbo Vision.
func CStrLen(str string) int {
	return len(strings.Replace(str, "~", "", -1))
}