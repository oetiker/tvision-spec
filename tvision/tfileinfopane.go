package tvision

import (
	"fmt"
)

// TFileInfoPane displays information about the currently selected file
// C++ reference: stddlg.cpp lines 219-326
type TFileInfoPane struct {
	TViewCore
	f *TSearchRec // Current file info
}

// NewTFileInfoPane creates a new file info pane
// C++ reference: stddlg.cpp lines 298-302
func NewTFileInfoPane(bounds TRect) *TFileInfoPane {
	pane := &TFileInfoPane{
		TViewCore: NewTViewCore(bounds),
		f:         nil,
	}
	// Set eventMask to listen for broadcasts (C++ line 301)
	pane.eventMask |= EvBroadcast
	return pane
}

// handleEventViewHelper listens for cmFileFocused broadcasts
// C++ reference: stddlg.cpp lines 307-318
func (p *TFileInfoPane) handleEventViewHelper(actual TView, event *TEvent) bool {
	// First let parent handle the event
	handled := p.TViewCore.handleEventViewHelper(actual, event)

	// Listen for cmFileFocused broadcasts (C++ lines 310-313)
	if event.What == EvBroadcast && event.Message.Command == CmFileFocused {
		// Update file info pointer (C++ line 312)
		if searchRec, ok := event.Message.InfoPtr.(*TSearchRec); ok {
			p.f = searchRec
			// Redraw to show new file info (C++ line 313)
			p.DrawView()
		}
	}

	return handled
}

// drawViewHelper renders the file info pane
// C++ reference: stddlg.cpp lines 320-299
func (p *TFileInfoPane) drawViewHelper(actual TView) {
	color := GetThemeColor(ThemeListNormal)
	size := p.bounds.Size()
	b := NewTDrawBuffer(size.X)

	// Line 1: Display directory path and wildcard (C++ lines 229-236)
	path := ""
	if dialog, ok := p.owner.(*TFileDialog); ok {
		path = fexpand(dialog.directory+"/"+dialog.wildCard, "")
	}

	b.MoveChar(0, ' ', color, size.X)
	b.MoveStr(1, path, color)
	p.WriteBuf(0, 0, size.X, 1, b)

	// Line 2: Display file name, size, and timestamp (C++ lines 238-296)
	b.MoveChar(0, ' ', color, size.X)

	if p.f != nil && p.f.Name != "" {
		// File name (C++ line 239)
		b.MoveStr(1, p.f.Name, color)

		// File size (C++ lines 244-246)
		sizeStr := fmt.Sprintf("%d", p.f.Size)
		b.MoveStr(size.X-38, sizeStr, color)

		// File timestamp formatting (C++ lines 248-294)
		if !p.f.Time.IsZero() {
			// Month name (C++ lines 249-258)
			months := []string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun",
				"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
			monthStr := months[p.f.Time.Month()]
			b.MoveStr(size.X-22, monthStr, color)

			// Day (C++ lines 251-258)
			dayStr := fmt.Sprintf("%02d", p.f.Time.Day())
			b.MoveStr(size.X-18, dayStr, color)

			// Comma separator (C++ line 260)
			b.PutChar(size.X-16, ',')

			// Year (C++ lines 262-263)
			yearStr := fmt.Sprintf("%d", p.f.Time.Year())
			b.MoveStr(size.X-15, yearStr, color)

			// Hour (12-hour format, C++ lines 265-278)
			hour := p.f.Time.Hour()
			isPM := hour >= 12
			hour = hour % 12
			if hour == 0 {
				hour = 12
			}
			hourStr := fmt.Sprintf("%02d", hour)
			b.MoveStr(size.X-9, hourStr, color)

			// Colon separator (C++ line 279)
			b.PutChar(size.X-7, ':')

			// Minutes (C++ lines 281-288)
			minStr := fmt.Sprintf("%02d", p.f.Time.Minute())
			b.MoveStr(size.X-6, minStr, color)

			// AM/PM indicator (C++ lines 290-293)
			if isPM {
				b.MoveStr(size.X-4, "p", color)
			} else {
				b.MoveStr(size.X-4, "a", color)
			}
		}
	}

	p.WriteBuf(0, 1, size.X, 1, b)

	// Line 3: Empty line (C++ lines 297-298)
	b.MoveChar(0, ' ', color, size.X)
	p.WriteBuf(0, 2, size.X, size.Y-2, b)
}

// Select implements TView.Select
func (p *TFileInfoPane) Select(mode SelectMode) {
	p.selectBasic(p, mode)
}

// SetState implements TView.SetState
func (p *TFileInfoPane) SetState(flags StateFlags, enable bool) {
	p.setStateViewHelper(p, flags, enable)
}

// GetPalette returns the palette for the file info pane
// C++ reference: stddlg.cpp lines 301-305
// Note: Palette system not fully implemented in Go port, using theme system instead
// cpInfoPane = "\x1E" in C++
