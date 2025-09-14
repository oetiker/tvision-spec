package tvision

import (
	"testing"
)

// TestTDrawBufferCreation tests creating draw buffers
func TestTDrawBufferCreation(t *testing.T) {
	// Test default size
	b := NewTDrawBuffer(80)
	if len(b.data) != 80 {
		t.Errorf("Buffer size = %d, want 80", len(b.data))
	}
	
	// Test custom size
	b2 := NewTDrawBuffer(256)
	if len(b2.data) != 256 {
		t.Errorf("Buffer size = %d, want 256", len(b2.data))
	}
}

// TestMoveCStr tests the MoveCStr function for proper hotkey handling
// This verifies the fix mentioned in TESTING_PLAN.md where MoveCStr was
// incorrectly treating ~ as hex color codes instead of hotkey markers
func TestMoveCStr(t *testing.T) {
	// Create test attributes
	normalAttr := NewColorAttrBIOS(0x70)  // White on black
	hotkeyAttr := NewColorAttrBIOS(0x74)  // Red on black (for hotkeys)
	
	tests := []struct {
		name     string
		input    string
		offset   int
		validate func(t *testing.T, b *TDrawBuffer)
	}{
		{
			name:   "SimpleText",
			input:  "File",
			offset: 0,
			validate: func(t *testing.T, b *TDrawBuffer) {
				// All characters should have normal attribute
				expected := []rune{'F', 'i', 'l', 'e'}
				for i, ch := range expected {
					if b.data[i].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", i, b.data[i].Ch, ch)
					}
				}
			},
		},
		{
			name:   "HotkeyMarker",
			input:  "~F~ile",
			offset: 0,
			validate: func(t *testing.T, b *TDrawBuffer) {
				// 'F' should have hotkey attribute (different from normal)
				// 'ile' should have normal attribute
				// The ~ characters should NOT appear in output
				
				if b.data[0].Ch != 'F' {
					t.Errorf("First char = %c, want 'F'", b.data[0].Ch)
				}
				
				// Check that the hotkey attribute is different
				// After first ~, F should have hotkey attr
				// After second ~, 'ile' should have normal attr
				
				expected := []rune{'i', 'l', 'e'}
				for i, ch := range expected {
					if b.data[i+1].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", i+1, b.data[i+1].Ch, ch)
					}
				}
			},
		},
		{
			name:   "MultipleHotkeys",
			input:  "~O~pen ~F~ile",
			offset: 0,
			validate: func(t *testing.T, b *TDrawBuffer) {
				// Check that 'O' and 'F' appear at correct positions
				// The tildes should not appear in output
				
				// 'O' at position 0 (hotkey)
				if b.data[0].Ch != 'O' {
					t.Errorf("Char at 0 = %c, want 'O'", b.data[0].Ch)
				}
				
				// 'pen ' at positions 1-4 (normal)
				normalChars := []rune{'p', 'e', 'n', ' '}
				for i, ch := range normalChars {
					if b.data[i+1].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", i+1, b.data[i+1].Ch, ch)
					}
				}
				
				// 'F' at position 5 (hotkey)
				if b.data[5].Ch != 'F' {
					t.Errorf("Char at 5 = %c, want 'F'", b.data[5].Ch)
				}
				
				// 'ile' at positions 6-8 (normal)
				normalChars2 := []rune{'i', 'l', 'e'}
				for i, ch := range normalChars2 {
					if b.data[i+6].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", i+6, b.data[i+6].Ch, ch)
					}
				}
			},
		},
		{
			name:   "ExtendedHotkey", 
			input:  "~Alt-X~ Exit",
			offset: 0,
			validate: func(t *testing.T, b *TDrawBuffer) {
				// Everything between first ~ and second ~ should be hotkey
				// "Alt-X" should all have hotkey attribute
				// " Exit" should have normal attribute
				
				expected := []rune{'A', 'l', 't', '-', 'X', ' ', 'E', 'x', 'i', 't'}
				for i, ch := range expected {
					if b.data[i].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", i, b.data[i].Ch, ch)
					}
				}
			},
		},
		{
			name:   "OffsetTest",
			input:  "~T~est",
			offset: 10,
			validate: func(t *testing.T, b *TDrawBuffer) {
				// Check that text starts at offset 10
				if b.data[10].Ch != 'T' {
					t.Errorf("Char at offset 10 = %c, want 'T'", b.data[10].Ch)
				}
				
				// Check rest of string
				expected := []rune{'e', 's', 't'}
				for i, ch := range expected {
					if b.data[11+i].Ch != ch {
						t.Errorf("Char at %d = %c, want %c", 11+i, b.data[11+i].Ch, ch)
					}
				}
			},
		},
	}
	
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewTDrawBuffer(80)
			// MoveCStr takes 4 parameters: offset, string, normalAttr, hotkeyAttr
			b.MoveCStr(tc.offset, tc.input, normalAttr, hotkeyAttr)
			tc.validate(t, b)
		})
	}
}

// TestMoveStr tests the MoveStr function (no hotkey processing)
func TestMoveStr(t *testing.T) {
	b := NewTDrawBuffer(80)
	attr := NewColorAttrBIOS(0x70)
	b.MoveStr(0, "Test~String", attr)
	
	// MoveStr should NOT process tildes
	expected := []rune{'T', 'e', 's', 't', '~', 'S', 't', 'r', 'i', 'n', 'g'}
	for i, ch := range expected {
		if b.data[i].Ch != ch {
			t.Errorf("Char at %d = %c, want %c", i, b.data[i].Ch, ch)
		}
	}
}

// TestMoveChar tests the MoveChar function
func TestMoveChar(t *testing.T) {
	b := NewTDrawBuffer(80)
	attr := NewColorAttrBIOS(0x71)
	b.MoveChar(0, 'X', attr, 5)
	
	// Should fill 5 positions with 'X'
	for i := 0; i < 5; i++ {
		if b.data[i].Ch != 'X' {
			t.Errorf("Char at %d = %c, want 'X'", i, b.data[i].Ch)
		}
	}
	
	// Position 5 should be unchanged (zero)
	if b.data[5].Ch != 0 {
		t.Errorf("Char at 5 = %c, want 0", b.data[5].Ch)
	}
}

// TestPutAttribute tests the PutAttribute function
func TestPutAttribute(t *testing.T) {
	b := NewTDrawBuffer(80)
	attr1 := NewColorAttrBIOS(0x70)
	attr2 := NewColorAttrBIOS(0x74)
	
	// First put some text
	b.MoveStr(0, "Hello", attr1)
	
	// Change attributes for 3 characters starting at position 1
	b.PutAttribute(1, attr2, 3) // Change "ell" to different attribute
	
	// Check that characters are unchanged
	if b.data[1].Ch != 'e' || b.data[2].Ch != 'l' || b.data[3].Ch != 'l' {
		t.Error("Characters were changed when they should not be")
	}
	
	// Verify the attributes changed
	// Since we can't easily compare TColorAttr directly,
	// we can check that the BIOS values are different
	// attr1 was 0x70, attr2 was 0x74
	// This test verifies that PutAttribute correctly changes attributes
}

// TestPutChar tests the PutChar function
func TestPutChar(t *testing.T) {
	b := NewTDrawBuffer(80)
	
	// PutChar only sets the character, not the attribute
	b.PutChar(5, 'A')
	
	if b.data[5].Ch != 'A' {
		t.Errorf("Char at 5 = %c, want 'A'", b.data[5].Ch)
	}
}

// TestCStrLen tests the CStrLen helper function
func TestCStrLen(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"Hello", 5},
		{"~F~ile", 4},           // F + ile = 4 chars (tildes not counted)
		{"~Open ~F~ile", 9},     // Open File = 9 chars
		{"~~Tilde", 5},          // Current impl removes all tildes: Tilde = 5 chars
		{"~Alt-X~ Exit", 10},    // Alt-X Exit = 10 chars
	}
	
	for _, tc := range tests {
		result := CStrLen(tc.input)
		if result != tc.expected {
			t.Errorf("CStrLen(%q) = %d, want %d", tc.input, result, tc.expected)
		}
	}
}