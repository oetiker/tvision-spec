package tvision

import (
	"time"
	"github.com/gdamore/tcell/v2"
)

// EnableFunctionKeyWorkarounds controls whether Alt+number combinations are mapped to F-keys
// When true: Alt+1 through Alt+9 = F1-F9, Alt+0 = F10, Alt+- = F11, Alt+= = F12
// When false: Alt+number combinations are passed through as-is
var EnableFunctionKeyWorkarounds = true

// TKey provides key normalization for consistent comparisons
// This is the Go equivalent of the C++ TKey class
type TKey struct {
	keyCode uint32
}

// NewTKey creates a new TKey from a KeyDownEvent
func NewTKey(ev KeyDownEvent) TKey {
	return TKey{keyCode: normalizeKeyCode(ev.KeyCode, ev.ControlKeyState)}
}

// Equals checks if this key matches a given key code
func (k TKey) Equals(other uint32) bool {
	otherKey := TKey{keyCode: normalizeKeyCode(other, 0)}
	return k.keyCode == otherKey.keyCode
}

// KeyCode returns the normalized key code
func (k TKey) KeyCode() uint32 {
	return k.keyCode
}

// normalizeKeyCode normalizes a key code for consistent comparison
// This implements the logic from C++ TKey class
func normalizeKeyCode(keyCode uint32, controlState uint16) uint32 {
	// Extract scan code and char code
	scanCode := (keyCode >> 8) & 0xFF
	charCode := keyCode & 0xFF
	
	// Handle control keys (Ctrl+A through Ctrl+Z)
	if charCode >= 0x01 && charCode <= 0x1A {
		return keyCode // Already normalized
	}
	
	// Handle extended keys (keys with scan codes)
	if scanCode != 0 {
		// Look up in extended key table
		// For now, just return as-is since we define constants correctly
		return keyCode
	}
	
	// Handle printable characters
	if charCode >= 'a' && charCode <= 'z' {
		// Convert to uppercase for comparison
		return uint32(charCode - 'a' + 'A')
	}
	
	return keyCode
}

// KeyFallbackHandler provides ESC+X fallback for terminals with limited modifier support
type KeyFallbackHandler struct {
	escPressed bool
	escTime    time.Time
	escTimeout time.Duration
}

// NewKeyFallbackHandler creates a new fallback handler
func NewKeyFallbackHandler() *KeyFallbackHandler {
	return &KeyFallbackHandler{
		escTimeout: 500 * time.Millisecond,
	}
}

// Process handles ESC-based key sequences as fallbacks
func (h *KeyFallbackHandler) Process(ev *TEvent) bool {
	if ev.What != EvKeyDown {
		return false
	}
	
	// Check for ESC key
	if ev.KeyDown.KeyCode == KbEsc {
		if h.escPressed && time.Since(h.escTime) < h.escTimeout {
			// Double ESC = real ESC
			h.escPressed = false
			return false // Pass through the ESC
		}
		h.escPressed = true
		h.escTime = time.Now()
		ev.What = EvNothing // Consume first ESC
		return true
	}
	
	// Check if we're in ESC sequence mode
	if h.escPressed && time.Since(h.escTime) < h.escTimeout {
		h.escPressed = false
		
		// Map the ESC+key combination
		mapped := h.mapEscSequence(ev.KeyDown)
		if mapped.KeyCode != ev.KeyDown.KeyCode {
			ev.KeyDown = mapped
			return true
		}
	} else if h.escPressed && time.Since(h.escTime) >= h.escTimeout {
		// Timeout - treat the original ESC as a real ESC
		h.escPressed = false
		// Generate a delayed ESC event
		// This would need to be handled by the event queue
	}
	
	return false
}

// mapEscSequence maps ESC+key combinations to special keys
func (h *KeyFallbackHandler) mapEscSequence(ev KeyDownEvent) KeyDownEvent {
	keyCode := ev.KeyCode
	charCode := keyCode & 0xFF
	
	// ESC+1 through ESC+9 → F1-F9
	if charCode >= '1' && charCode <= '9' {
		return KeyDownEvent{
			KeyCode:         KbF1 + uint32(charCode - '1'),
			ControlKeyState: ev.ControlKeyState,
		}
	}
	
	// ESC+0 → F10
	if charCode == '0' {
		return KeyDownEvent{
			KeyCode:         KbF10,
			ControlKeyState: ev.ControlKeyState,
		}
	}
	
	// ESC+- → F11
	if charCode == '-' {
		return KeyDownEvent{
			KeyCode:         KbF11,
			ControlKeyState: ev.ControlKeyState,
		}
	}
	
	// ESC+= → F12
	if charCode == '=' {
		return KeyDownEvent{
			KeyCode:         KbF12,
			ControlKeyState: ev.ControlKeyState,
		}
	}
	
	// ESC+letter → Alt+letter
	if charCode >= 'a' && charCode <= 'z' {
		altKeyCode := h.lookupAltKey(charCode)
		return KeyDownEvent{
			KeyCode:         altKeyCode,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// ESC+LETTER → Alt+letter (uppercase)
	if charCode >= 'A' && charCode <= 'Z' {
		altKeyCode := h.lookupAltKey(charCode - 'A' + 'a')
		return KeyDownEvent{
			KeyCode:         altKeyCode,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// ESC+Tab → Alt+Tab (special case)
	if keyCode == KbTab {
		return KeyDownEvent{
			KeyCode:         KbAltTab,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// ESC+Enter → Alt+Enter
	if keyCode == KbEnter {
		return KeyDownEvent{
			KeyCode:         KbAltEnter,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// ESC+Space → Alt+Space
	if charCode == ' ' {
		return KeyDownEvent{
			KeyCode:         KbAltSpace,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// ESC+arrow keys → Alt+arrow
	switch keyCode {
	case KbUp:
		return KeyDownEvent{
			KeyCode:         KbAltUp,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbDown:
		return KeyDownEvent{
			KeyCode:         KbAltDown,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbLeft:
		return KeyDownEvent{
			KeyCode:         KbAltLeft,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbRight:
		return KeyDownEvent{
			KeyCode:         KbAltRight,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbHome:
		return KeyDownEvent{
			KeyCode:         KbAltHome,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbEnd:
		return KeyDownEvent{
			KeyCode:         KbAltEnd,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbPgUp:
		return KeyDownEvent{
			KeyCode:         KbAltPgUp,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	case KbPgDn:
		return KeyDownEvent{
			KeyCode:         KbAltPgDn,
			ControlKeyState: ev.ControlKeyState, // Alt is already encoded in the keyCode
		}
	}
	
	// No mapping found
	return ev
}

// lookupAltKey returns the Alt+letter key code for a given letter
func (h *KeyFallbackHandler) lookupAltKey(ch uint32) uint32 {
	switch ch {
	case 'a': return KbAltA
	case 'b': return KbAltB
	case 'c': return KbAltC
	case 'd': return KbAltD
	case 'e': return KbAltE
	case 'f': return KbAltF
	case 'g': return KbAltG
	case 'h': return KbAltH
	case 'i': return KbAltI
	case 'j': return KbAltJ
	case 'k': return KbAltK
	case 'l': return KbAltL
	case 'm': return KbAltM
	case 'n': return KbAltN
	case 'o': return KbAltO
	case 'p': return KbAltP
	case 'q': return KbAltQ
	case 'r': return KbAltR
	case 's': return KbAltS
	case 't': return KbAltT
	case 'u': return KbAltU
	case 'v': return KbAltV
	case 'w': return KbAltW
	case 'x': return KbAltX
	case 'y': return KbAltY
	case 'z': return KbAltZ
	default: return 0
	}
}

// MapTcellKeyEvent maps a tcell keyboard event to a Turbo Vision KeyDownEvent
// This is an enhanced version that handles modifiers properly
func MapTcellKeyEvent(ev *tcell.EventKey) KeyDownEvent {
	key := ev.Key()
	rune := ev.Rune()
	mods := ev.Modifiers()
	
	// Debug logging for F10
	if key == tcell.KeyF10 {
		LogDebug("MapTcellKeyEvent: Got tcell.KeyF10")
	}
	
	// Build control key state
	var controlState uint16
	if mods&tcell.ModShift != 0 {
		controlState |= KbShift
	}
	if mods&tcell.ModCtrl != 0 {
		controlState |= KbCtrlShift
	}
	if mods&tcell.ModAlt != 0 {
		controlState |= KbAltShift
	}
	
	// Handle special keys first
	if key != tcell.KeyRune {
		keyCode := mapSpecialKey(key, mods)
		if keyCode == KbF10 {
			LogDebug("MapTcellKeyEvent: mapSpecialKey returned KbF10")
		}
		if keyCode != 0 {
			return KeyDownEvent{
				KeyCode:         keyCode,
				ControlKeyState: controlState,
				Text:            "", // Special keys don't have text
			}
		}
	}
	
	// Handle regular characters
	if rune != 0 {
		// Check for Ctrl+letter combinations
		if mods&tcell.ModCtrl != 0 {
			if rune >= 1 && rune <= 26 {
				// Ctrl+A through Ctrl+Z
				return KeyDownEvent{
					KeyCode:         uint32(rune),
					ControlKeyState: controlState,
					Text:            "",
				}
			}
			// Other Ctrl combinations
			keyCode := mapCtrlCombination(rune)
			if keyCode != 0 {
				return KeyDownEvent{
					KeyCode:         keyCode,
					ControlKeyState: controlState,
					Text:            "",
				}
			}
		}
		
		// Check for Alt+number/symbol as F-key workaround
		if EnableFunctionKeyWorkarounds && mods&tcell.ModAlt != 0 {
			// Alt+1 through Alt+9 = F1-F9
			if rune >= '1' && rune <= '9' {
				fKey := KbF1 + uint32(rune-'1')
				return KeyDownEvent{
					KeyCode:         fKey,
					ControlKeyState: controlState &^ KbAltShift, // Remove Alt since it's now an F-key
					Text:            "",
				}
			}
			// Alt+0 = F10
			if rune == '0' {
				return KeyDownEvent{
					KeyCode:         KbF10,
					ControlKeyState: controlState &^ KbAltShift,
					Text:            "",
				}
			}
			// Alt+- = F11
			if rune == '-' {
				return KeyDownEvent{
					KeyCode:         KbF11,
					ControlKeyState: controlState &^ KbAltShift,
					Text:            "",
				}
			}
			// Alt+= = F12
			if rune == '=' {
				return KeyDownEvent{
					KeyCode:         KbF12,
					ControlKeyState: controlState &^ KbAltShift,
					Text:            "",
				}
			}
		}
		
		// Check for Alt+letter combinations
		if mods&tcell.ModAlt != 0 {
			if rune >= 'a' && rune <= 'z' {
				altKey := lookupAltKeyStatic(uint32(rune))
				if altKey != 0 {
					return KeyDownEvent{
						KeyCode:         altKey,
						ControlKeyState: controlState,
						Text:            "",
					}
				}
			}
			if rune >= 'A' && rune <= 'Z' {
				altKey := lookupAltKeyStatic(uint32(rune - 'A' + 'a'))
				if altKey != 0 {
					return KeyDownEvent{
						KeyCode:         altKey,
						ControlKeyState: controlState,
						Text:            "",
					}
				}
			}
			// Alt+number - only if workarounds are disabled
			if !EnableFunctionKeyWorkarounds && rune >= '0' && rune <= '9' {
				altKey := mapAltNumber(rune)
				if altKey != 0 {
					return KeyDownEvent{
						KeyCode:         altKey,
						ControlKeyState: controlState,
						Text:            "",
					}
				}
			}
		}
		
		// Regular character
		text := string(rune)
		// For regular keys, the keyCode is just the character in the low byte
		// with scan code 0 in the high byte
		keyCode := uint32(rune)
		
		// Some special cases for common keys
		switch rune {
		case ' ':
			keyCode = KbSpace
		case '\t':
			keyCode = KbTab
		case '\r', '\n':
			keyCode = KbEnter
		}
		
		return KeyDownEvent{
			KeyCode:         keyCode,
			ControlKeyState: controlState,
			Text:            text,
			CharCode:        uint16(rune),  // CharCode stays uint16 for Unicode
		}
	}
	
	// Fallback - no key
	return KeyDownEvent{
		KeyCode:         KbNoKey,
		ControlKeyState: controlState,
	}
}

// mapSpecialKey_OLD maps tcell special keys to Turbo Vision key codes
// DEPRECATED: Replaced with simpler version in tkeyboard_simple.go
func mapSpecialKey_OLD(key tcell.Key, mods tcell.ModMask) uint32 {
	// Function keys with modifiers
	if key >= tcell.KeyF1 && key <= tcell.KeyF12 {
		fNum := int(key - tcell.KeyF1)
		if mods&tcell.ModShift != 0 {
			switch fNum {
			case 0: return KbShiftF1
			case 1: return KbShiftF2
			case 2: return KbShiftF3
			case 3: return KbShiftF4
			case 4: return KbShiftF5
			case 5: return KbShiftF6
			case 6: return KbShiftF7
			case 7: return KbShiftF8
			case 8: return KbShiftF9
			case 9: return KbShiftF10
			case 10: return KbShiftF11
			case 11: return KbShiftF12
			}
		}
		if mods&tcell.ModCtrl != 0 {
			switch fNum {
			case 0: return KbCtrlF1
			case 1: return KbCtrlF2
			case 2: return KbCtrlF3
			case 3: return KbCtrlF4
			case 4: return KbCtrlF5
			case 5: return KbCtrlF6
			case 6: return KbCtrlF7
			case 7: return KbCtrlF8
			case 8: return KbCtrlF9
			case 9: return KbCtrlF10
			case 10: return KbCtrlF11
			case 11: return KbCtrlF12
			}
		}
		if mods&tcell.ModAlt != 0 {
			switch fNum {
			case 0: return KbAltF1
			case 1: return KbAltF2
			case 2: return KbAltF3
			case 3: return KbAltF4
			case 4: return KbAltF5
			case 5: return KbAltF6
			case 6: return KbAltF7
			case 7: return KbAltF8
			case 8: return KbAltF9
			case 9: return KbAltF10
			case 10: return KbAltF11
			case 11: return KbAltF12
			}
		}
		// Regular function keys
		switch fNum {
		case 0: return KbF1
		case 1: return KbF2
		case 2: return KbF3
		case 3: return KbF4
		case 4: return KbF5
		case 5: return KbF6
		case 6: return KbF7
		case 7: return KbF8
		case 8: return KbF9
		case 9: return KbF10
		case 10: return KbF11
		case 11: return KbF12
		}
	}
	
	// Navigation keys with modifiers
	switch key {
	case tcell.KeyUp:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlUp
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftUp
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltUp
		}
		return KbUp
		
	case tcell.KeyDown:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlDown
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftDown
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltDown
		}
		return KbDown
		
	case tcell.KeyLeft:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlLeft
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftLeft
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltLeft
		}
		return KbLeft
		
	case tcell.KeyRight:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlRight
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftRight
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltRight
		}
		return KbRight
		
	case tcell.KeyHome:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlHome
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltHome
		}
		return KbHome
		
	case tcell.KeyEnd:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlEnd
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltEnd
		}
		return KbEnd
		
	case tcell.KeyPgUp:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlPgUp
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltPgUp
		}
		return KbPgUp
		
	case tcell.KeyPgDn:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlPgDn
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltPgDn
		}
		return KbPgDn
		
	case tcell.KeyInsert:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlIns
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftIns
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltIns
		}
		return KbIns
		
	case tcell.KeyDelete:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlDel
		}
		if mods&tcell.ModShift != 0 {
			return KbShiftDel
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltDel
		}
		return KbDel
		
	case tcell.KeyTab:
		if mods&tcell.ModShift != 0 {
			return KbShiftTab
		}
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlTab
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltTab
		}
		return KbTab
		
	case tcell.KeyEnter:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlEnter
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltEnter
		}
		return KbEnter
		
	case tcell.KeyEscape:
		if mods&tcell.ModAlt != 0 {
			return KbAltEsc
		}
		return KbEsc
		
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlBack
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltBack
		}
		return KbBack
	}
	
	return 0
}

// mapCtrlCombination maps Ctrl+key combinations
func mapCtrlCombination(r rune) uint32 {
	// Ctrl+A through Ctrl+Z are handled elsewhere
	// This handles other Ctrl combinations
	switch r {
	case '\t':
		return KbCtrlTab
	case '\r', '\n':
		return KbCtrlEnter
	}
	return 0
}

// mapAltNumber maps Alt+number combinations
func mapAltNumber(r rune) uint32 {
	switch r {
	case '0': return KbAlt0
	case '1': return KbAlt1
	case '2': return KbAlt2
	case '3': return KbAlt3
	case '4': return KbAlt4
	case '5': return KbAlt5
	case '6': return KbAlt6
	case '7': return KbAlt7
	case '8': return KbAlt8
	case '9': return KbAlt9
	}
	return 0
}

// lookupAltKeyStatic is a static version of lookupAltKey for use in MapTcellKeyEvent
func lookupAltKeyStatic(ch uint32) uint32 {
	switch ch {
	case 'a': return KbAltA
	case 'b': return KbAltB
	case 'c': return KbAltC
	case 'd': return KbAltD
	case 'e': return KbAltE
	case 'f': return KbAltF
	case 'g': return KbAltG
	case 'h': return KbAltH
	case 'i': return KbAltI
	case 'j': return KbAltJ
	case 'k': return KbAltK
	case 'l': return KbAltL
	case 'm': return KbAltM
	case 'n': return KbAltN
	case 'o': return KbAltO
	case 'p': return KbAltP
	case 'q': return KbAltQ
	case 'r': return KbAltR
	case 's': return KbAltS
	case 't': return KbAltT
	case 'u': return KbAltU
	case 'v': return KbAltV
	case 'w': return KbAltW
	case 'x': return KbAltX
	case 'y': return KbAltY
	case 'z': return KbAltZ
	default: return 0
	}
}

// KeyCodeToString converts a key code to a display string for menu shortcuts
func KeyCodeToString(keyCode uint32) string {
	// Handle special keys
	switch keyCode {
	// Function keys
	case KbF1: return "F1"
	case KbF2: return "F2"
	case KbF3: return "F3"
	case KbF4: return "F4"
	case KbF5: return "F5"
	case KbF6: return "F6"
	case KbF7: return "F7"
	case KbF8: return "F8"
	case KbF9: return "F9"
	case KbF10: return "F10"
	case KbF11: return "F11"
	case KbF12: return "F12"
	
	// Shift+Function keys
	case KbShiftF1: return "Shift+F1"
	case KbShiftF2: return "Shift+F2"
	case KbShiftF3: return "Shift+F3"
	case KbShiftF4: return "Shift+F4"
	case KbShiftF5: return "Shift+F5"
	case KbShiftF6: return "Shift+F6"
	case KbShiftF7: return "Shift+F7"
	case KbShiftF8: return "Shift+F8"
	case KbShiftF9: return "Shift+F9"
	case KbShiftF10: return "Shift+F10"
	case KbShiftF11: return "Shift+F11"
	case KbShiftF12: return "Shift+F12"
	
	// Ctrl+Function keys
	case KbCtrlF1: return "Ctrl+F1"
	case KbCtrlF2: return "Ctrl+F2"
	case KbCtrlF3: return "Ctrl+F3"
	case KbCtrlF4: return "Ctrl+F4"
	case KbCtrlF5: return "Ctrl+F5"
	case KbCtrlF6: return "Ctrl+F6"
	case KbCtrlF7: return "Ctrl+F7"
	case KbCtrlF8: return "Ctrl+F8"
	case KbCtrlF9: return "Ctrl+F9"
	case KbCtrlF10: return "Ctrl+F10"
	case KbCtrlF11: return "Ctrl+F11"
	case KbCtrlF12: return "Ctrl+F12"
	
	// Alt+Function keys
	case KbAltF1: return "Alt+F1"
	case KbAltF2: return "Alt+F2"
	case KbAltF3: return "Alt+F3"
	case KbAltF4: return "Alt+F4"
	case KbAltF5: return "Alt+F5"
	case KbAltF6: return "Alt+F6"
	case KbAltF7: return "Alt+F7"
	case KbAltF8: return "Alt+F8"
	case KbAltF9: return "Alt+F9"
	case KbAltF10: return "Alt+F10"
	case KbAltF11: return "Alt+F11"
	case KbAltF12: return "Alt+F12"
	
	// Ctrl+Letter (A-Z)
	case KbCtrlA: return "Ctrl+A"
	case KbCtrlB: return "Ctrl+B"
	case KbCtrlC: return "Ctrl+C"
	case KbCtrlD: return "Ctrl+D"
	case KbCtrlE: return "Ctrl+E"
	case KbCtrlF: return "Ctrl+F"
	case KbCtrlG: return "Ctrl+G"
	// case KbCtrlH: return "Ctrl+H"  // Conflicts with KbBack (both are 8)
	// KbCtrlI conflicts with KbTab (both are 9)
	case KbCtrlJ: return "Ctrl+J"
	case KbCtrlK: return "Ctrl+K"
	case KbCtrlL: return "Ctrl+L"
	// KbCtrlM conflicts with KbEnter (both are 13)
	case KbCtrlN: return "Ctrl+N"
	case KbCtrlO: return "Ctrl+O"
	case KbCtrlP: return "Ctrl+P"
	case KbCtrlQ: return "Ctrl+Q"
	case KbCtrlR: return "Ctrl+R"
	case KbCtrlS: return "Ctrl+S"
	case KbCtrlT: return "Ctrl+T"
	case KbCtrlU: return "Ctrl+U"
	case KbCtrlV: return "Ctrl+V"
	case KbCtrlW: return "Ctrl+W"
	case KbCtrlX: return "Ctrl+X"
	case KbCtrlY: return "Ctrl+Y"
	case KbCtrlZ: return "Ctrl+Z"
	
	// Alt+Letter (A-Z)
	case KbAltA: return "Alt+A"
	case KbAltB: return "Alt+B"
	case KbAltC: return "Alt+C"
	case KbAltD: return "Alt+D"
	case KbAltE: return "Alt+E"
	case KbAltF: return "Alt+F"
	case KbAltG: return "Alt+G"
	case KbAltH: return "Alt+H"
	case KbAltI: return "Alt+I"
	case KbAltJ: return "Alt+J"
	case KbAltK: return "Alt+K"
	case KbAltL: return "Alt+L"
	case KbAltM: return "Alt+M"
	case KbAltN: return "Alt+N"
	case KbAltO: return "Alt+O"
	case KbAltP: return "Alt+P"
	case KbAltQ: return "Alt+Q"
	case KbAltR: return "Alt+R"
	case KbAltS: return "Alt+S"
	case KbAltT: return "Alt+T"
	case KbAltU: return "Alt+U"
	case KbAltV: return "Alt+V"
	case KbAltW: return "Alt+W"
	case KbAltX: return "Alt+X"
	case KbAltY: return "Alt+Y"
	case KbAltZ: return "Alt+Z"
	
	// Alt+Numbers
	case KbAlt0: return "Alt+0"
	case KbAlt1: return "Alt+1"
	case KbAlt2: return "Alt+2"
	case KbAlt3: return "Alt+3"
	case KbAlt4: return "Alt+4"
	case KbAlt5: return "Alt+5"
	case KbAlt6: return "Alt+6"
	case KbAlt7: return "Alt+7"
	case KbAlt8: return "Alt+8"
	case KbAlt9: return "Alt+9"
	
	// Navigation keys
	case KbUp: return "Up"
	case KbDown: return "Down"
	case KbLeft: return "Left"
	case KbRight: return "Right"
	case KbHome: return "Home"
	case KbEnd: return "End"
	case KbPgUp: return "PgUp"
	case KbPgDn: return "PgDn"
	
	// Shift+Navigation
	case KbShiftUp: return "Shift+Up"
	case KbShiftDown: return "Shift+Down"
	case KbShiftLeft: return "Shift+Left"
	case KbShiftRight: return "Shift+Right"
	
	// Ctrl+Navigation
	case KbCtrlUp: return "Ctrl+Up"
	case KbCtrlDown: return "Ctrl+Down"
	case KbCtrlLeft: return "Ctrl+Left"
	case KbCtrlRight: return "Ctrl+Right"
	case KbCtrlHome: return "Ctrl+Home"
	case KbCtrlEnd: return "Ctrl+End"
	case KbCtrlPgUp: return "Ctrl+PgUp"
	case KbCtrlPgDn: return "Ctrl+PgDn"
	
	// Alt+Navigation
	case KbAltUp: return "Alt+Up"
	case KbAltDown: return "Alt+Down"
	case KbAltHome: return "Alt+Home"
	case KbAltEnd: return "Alt+End"
	case KbAltPgUp: return "Alt+PgUp"
	case KbAltPgDn: return "Alt+PgDn"
	
	// Other special keys
	case KbIns: return "Ins"
	case KbDel: return "Del"
	case KbShiftIns: return "Shift+Ins"
	case KbShiftDel: return "Shift+Del"
	case KbCtrlIns: return "Ctrl+Ins"
	case KbCtrlDel: return "Ctrl+Del"
	case KbAltIns: return "Alt+Ins"
	case KbAltDel: return "Alt+Del"
	
	case KbTab: return "Tab"
	case KbShiftTab: return "Shift+Tab"
	case KbCtrlTab: return "Ctrl+Tab"
	case KbAltTab: return "Alt+Tab"
	
	case KbEnter: return "Enter"
	case KbCtrlEnter: return "Ctrl+Enter"
	case KbAltEnter: return "Alt+Enter"
	
	case KbEsc: return "Esc"
	case KbAltEsc: return "Alt+Esc"
	
	case KbBack: return "Backspace"
	case KbCtrlBack: return "Ctrl+Backspace"
	case KbAltBack: return "Alt+Backspace"
	
	case KbSpace: return "Space"
	case KbAltSpace: return "Alt+Space"
	
	default:
		// Check if it's a printable character
		if keyCode >= 32 && keyCode < 127 {
			return string(rune(keyCode))
		}
		return ""
	}
}

// GetAltChar extracts the Alt+letter character from a keyboard code
// Returns the uppercase letter if it's an Alt+letter combination, or 0 otherwise
func GetAltChar(keyCode uint32) byte {
	// Check for specific Alt+letter key codes
	switch keyCode {
	case KbAltA: return 'A'
	case KbAltB: return 'B'
	case KbAltC: return 'C'
	case KbAltD: return 'D'
	case KbAltE: return 'E'
	case KbAltF: return 'F'
	case KbAltG: return 'G'
	case KbAltH: return 'H'
	case KbAltI: return 'I'
	case KbAltJ: return 'J'
	case KbAltK: return 'K'
	case KbAltL: return 'L'
	case KbAltM: return 'M'
	case KbAltN: return 'N'
	case KbAltO: return 'O'
	case KbAltP: return 'P'
	case KbAltQ: return 'Q'
	case KbAltR: return 'R'
	case KbAltS: return 'S'
	case KbAltT: return 'T'
	case KbAltU: return 'U'
	case KbAltV: return 'V'
	case KbAltW: return 'W'
	case KbAltX: return 'X'
	case KbAltY: return 'Y'
	case KbAltZ: return 'Z'
	}
	return 0
}

// PasteDetector detects when multiple text events arrive rapidly (indicating paste)
type PasteDetector struct {
	events    []KeyDownEvent
	lastTime  time.Time
	threshold time.Duration
	minEvents int
}

// NewPasteDetector creates a new paste detector
func NewPasteDetector() *PasteDetector {
	return &PasteDetector{
		threshold: 10 * time.Millisecond,
		minEvents: 5,
		events:    make([]KeyDownEvent, 0, 10),
	}
}

// Process checks if an event is part of a paste operation
func (p *PasteDetector) Process(ev KeyDownEvent) KeyDownEvent {
	// Only consider events with text
	if len(ev.Text) == 0 {
		// Reset on non-text event
		p.events = p.events[:0]
		return ev
	}
	
	now := time.Now()
	
	// Check if this event is rapid enough to be part of a paste
	if len(p.events) > 0 && now.Sub(p.lastTime) > p.threshold {
		// Too slow - reset
		p.events = p.events[:0]
	}
	
	// Add this event
	p.events = append(p.events, ev)
	p.lastTime = now
	
	// Check if we've detected a paste
	if len(p.events) >= p.minEvents {
		// Mark as paste
		ev.ControlKeyState |= KbPaste
	}
	
	return ev
}

// Reset clears the paste detector state
func (p *PasteDetector) Reset() {
	p.events = p.events[:0]
}