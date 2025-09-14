package tvision

import "github.com/gdamore/tcell/v2"

// mapSpecialKey maps tcell special keys to Turbo Vision key codes
// Simplified version that uses tcell codes directly for base keys
func mapSpecialKey(key tcell.Key, mods tcell.ModMask) uint32 {
	// Handle modified navigation keys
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
	case tcell.KeyHome:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlHome
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltHome
		}
	case tcell.KeyEnd:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlEnd
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltEnd
		}
	case tcell.KeyPgUp:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlPgUp
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltPgUp
		}
	case tcell.KeyPgDn:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlPgDn
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltPgDn
		}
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
	case tcell.KeyTab:
		if mods&tcell.ModShift != 0 || mods&tcell.ModAlt != 0 {
			return KbShiftTab  // Backtab
		}
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlTab
		}
	case tcell.KeyEnter:
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlEnter
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltEnter
		}
	case tcell.KeyBackspace:
		if mods&tcell.ModAlt != 0 {
			return KbAltBack
		}
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlBack
		}
	}
	
	// Handle function keys with modifiers
	if key >= tcell.KeyF1 && key <= tcell.KeyF12 {
		fNum := int(key - tcell.KeyF1)
		if mods&tcell.ModShift != 0 {
			return KbShiftF1 + uint32(fNum)
		}
		if mods&tcell.ModCtrl != 0 {
			return KbCtrlF1 + uint32(fNum)
		}
		if mods&tcell.ModAlt != 0 {
			return KbAltF1 + uint32(fNum)
		}
		// Regular function keys now use tcell codes directly
		return uint32(key)
	}
	
	// For all other keys, just cast the tcell key to uint32
	// This works because we now use tcell key codes directly
	return uint32(key)
}