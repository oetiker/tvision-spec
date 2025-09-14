package tvision

import (
	"strings"
	"unicode"
)

// MakeLocal converts a global point to local coordinates
func MakeLocal(global, origin TPoint) TPoint {
	return TPoint{
		X: global.X - origin.X,
		Y: global.Y - origin.Y,
	}
}

// MakeGlobal converts a local point to global coordinates
func MakeGlobal(local, origin TPoint) TPoint {
	return TPoint{
		X: local.X + origin.X,
		Y: local.Y + origin.Y,
	}
}

// HotKey extracts the hotkey character from a string with ~ markers
// For example: "~F~ile" returns 'F' (just the character)
func HotKey(s string) uint16 {
	idx := strings.Index(s, "~")
	if idx >= 0 && idx < len(s)-1 {
		nextIdx := idx + 1
		if nextIdx < len(s) && s[nextIdx] != '~' {
			// Return the uppercase character after ~
			ch := unicode.ToUpper(rune(s[nextIdx]))
			return uint16(ch)
		}
	}
	return 0
}

// GetAltCode returns the Alt+key code for a character
// This matches the C++ getAltCode function behavior
func GetAltCode(c uint16) uint32 {
	if c == 0 {
		return 0
	}
	
	// Convert to uppercase
	if c >= 'a' && c <= 'z' {
		c = c - 'a' + 'A'
	}
	
	// Map characters to their Alt key codes
	switch c {
	case 'A': return KbAltA
	case 'B': return KbAltB
	case 'C': return KbAltC
	case 'D': return KbAltD
	case 'E': return KbAltE
	case 'F': return KbAltF
	case 'G': return KbAltG
	case 'H': return KbAltH
	case 'I': return KbAltI
	case 'J': return KbAltJ
	case 'K': return KbAltK
	case 'L': return KbAltL
	case 'M': return KbAltM
	case 'N': return KbAltN
	case 'O': return KbAltO
	case 'P': return KbAltP
	case 'Q': return KbAltQ
	case 'R': return KbAltR
	case 'S': return KbAltS
	case 'T': return KbAltT
	case 'U': return KbAltU
	case 'V': return KbAltV
	case 'W': return KbAltW
	case 'X': return KbAltX
	case 'Y': return KbAltY
	case 'Z': return KbAltZ
	case '1': return KbAlt1
	case '2': return KbAlt2
	case '3': return KbAlt3
	case '4': return KbAlt4
	case '5': return KbAlt5
	case '6': return KbAlt6
	case '7': return KbAlt7
	case '8': return KbAlt8
	case '9': return KbAlt9
	case '0': return KbAlt0
	case '-': return KbAltMinus
	case '=': return KbAltEqual
	case ' ': return KbAltSpace
	}
	
	return 0
}

// UpCase converts a byte to uppercase
func UpCase(ch byte) byte {
	if ch >= 'a' && ch <= 'z' {
		return ch - 'a' + 'A'
	}
	return ch
}

// LowCase converts a byte to lowercase
func LowCase(ch byte) byte {
	if ch >= 'A' && ch <= 'Z' {
		return ch - 'A' + 'a'
	}
	return ch
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Range limits a value between min and max
func Range(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}