package tvision

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// TSearchRec represents file information for directory listings
// Corresponds to C++ TSearchRec from stddlg.h
type TSearchRec struct {
	Attr uint8     // File attributes (FaDirec, FaRdonly, etc.)
	Time time.Time // File timestamp
	Size int64     // File size
	Name string    // Filename
}

// TFileList displays a list of files from a directory
type TFileList struct {
	*TSortedListBox
	directory string // Current directory
	pattern   string // File pattern filter (e.g., "*.txt")
}

// drawHelper renders the file list with proper file names
func (f *TFileList) drawHelper(actual TView) {
	numItems := f.Range

	// Calculate visible items
	size := f.GetBounds().Size()
	visibleRows := size.Y

	// Draw each visible row
	for y := 0; y < visibleRows; y++ {
		// Calculate item index for this row
		item := f.TopItem + y

		if item < numItems {
			// Get text for this item using OUR GetText (TFileList.GetText)
			text := make([]byte, size.X)
			f.GetText(text, item, size.X)

			// Determine color based on focus/selection using theme colors
			var attr TColorAttr
			if item == f.Focused && f.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListSelectedFocused)
			} else if f.IsSelected(item) {
				attr = GetThemeColor(ThemeListSelected)
			} else if f.GetState(SfFocused) {
				attr = GetThemeColor(ThemeListFocused)
			} else {
				attr = GetThemeColor(ThemeListNormal)
			}

			// Create draw buffer
			buf := NewTDrawBuffer(size.X)
			for i := 0; i < size.X; i++ {
				buf.MoveChar(i, rune(text[i]), attr, 1)
			}

			f.WriteBuf(0, y, size.X, 1, buf)
		} else {
			// Clear empty rows
			attr := GetThemeColor(ThemeListNormal)
			buf := NewTDrawBuffer(size.X)
			buf.MoveChar(0, ' ', attr, size.X)
			f.WriteBuf(0, y, size.X, 1, buf)
		}
	}

	// Update cursor position if visible
	if f.GetState(SfFocused) && f.Focused >= f.TopItem && f.Focused < f.TopItem+visibleRows {
		f.SetCursor(0, f.Focused-f.TopItem)
	}
}

// FileInfo represents information about a file
type FileInfo struct {
	Name  string
	Size  int64
	IsDir bool
}

// NewTFileList creates a new file list
func NewTFileList(bounds TRect, scrollBar *TScrollBar) *TFileList {
	f := &TFileList{
		TSortedListBox: NewTSortedListBox(bounds, 1, scrollBar),
		directory:      ".",
		pattern:        "*",
	}

	// Note: TSortedListBox sorting is currently string-based.
	// The TSearchRec items will be sorted by their Name field automatically
	// when they are inserted into the sorted collection.
	// For proper C++ behavior, we would need to enhance TSortedListBox
	// to support custom comparison functions for arbitrary types.

	// Load initial directory
	f.ReadDirectory(f.directory)

	return f
}

// ReadDirectory reads files from the specified directory
// C++ reference: tfillist.cpp lines 159-240
func (f *TFileList) ReadDirectory(dir string) error {
	// Clean up the path
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	// Read directory contents
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return err
	}

	// Clear current items
	f.Items.RemoveAll()

	// First pass: Read regular files matching wildcard (C++ lines 173-187)
	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip directories in first pass
		}

		name := entry.Name()
		// Check if it matches pattern
		if !f.matchesPattern(name, false) {
			continue
		}

		// Get file info
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Create TSearchRec
		rec := &TSearchRec{
			Attr: 0, // Regular file
			Time: info.ModTime(),
			Size: info.Size(),
			Name: name,
		}

		f.Items.Insert(rec)
	}

	// Second pass: Read directories (C++ lines 193-206)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // Skip regular files in second pass
		}

		name := entry.Name()
		// Skip hidden directories starting with '.'
		if name[0] == '.' && name != ".." {
			continue
		}

		// Get file info
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Create TSearchRec for directory
		rec := &TSearchRec{
			Attr: FaDirec,
			Time: info.ModTime(),
			Size: 0, // Directories have no size
			Name: name,
		}

		f.Items.Insert(rec)
	}

	// Add ".." parent directory entry if not at root (C++ lines 208-228)
	if absDir != "/" && absDir != filepath.VolumeName(absDir)+"/" && absDir != filepath.VolumeName(absDir)+"\\" {
		parentRec := &TSearchRec{
			Attr: FaDirec,
			Time: time.Time{}, // Zero time
			Size: 0,
			Name: "..",
		}
		f.Items.Insert(parentRec)
	}

	// Update directory
	f.directory = absDir

	// Sort the items (already handled by TSortedListBox)
	// No need to call sortItems() manually

	// Update the range to match item count
	f.SetRange(f.Items.GetCount())

	// Send cmFileFocused broadcast for first item (C++ lines 233-239)
	// Only send if we have an owner (file list has been inserted into a dialog)
	owner := f.GetOwner()
	if owner != nil {
		if f.Items.GetCount() > 0 {
			f.FocusItem(0)
			rec := f.Items.At(0).(*TSearchRec)
			event := &TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmFileFocused,
					InfoPtr: rec,
				},
			}
			owner.HandleEvent(event)
		} else {
			// Send empty TSearchRec if no files
			emptyRec := &TSearchRec{}
			event := &TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmFileFocused,
					InfoPtr: emptyRec,
				},
			}
			owner.HandleEvent(event)
		}
	}

	return nil
}

// matchesPattern checks if a filename matches the current pattern
func (f *TFileList) matchesPattern(name string, isDir bool) bool {
	// Directories are always shown
	if isDir {
		return true
	}

	// Simple pattern matching (just * wildcard for now)
	if f.pattern == "*" || f.pattern == "" {
		return true
	}

	// Convert pattern to simple glob
	pattern := strings.ReplaceAll(f.pattern, ".", "\\.")
	pattern = strings.ReplaceAll(pattern, "*", ".*")

	// For now, use simple suffix matching for extensions
	if strings.HasPrefix(f.pattern, "*.") {
		ext := f.pattern[1:] // Get extension including dot
		return strings.HasSuffix(strings.ToLower(name), strings.ToLower(ext))
	}

	return true
}

// GetDirectory returns the current directory
func (f *TFileList) GetDirectory() string {
	return f.directory
}

// SetDirectory changes the current directory
func (f *TFileList) SetDirectory(dir string) error {
	return f.ReadDirectory(dir)
}

// GetPattern returns the current file pattern filter
func (f *TFileList) GetPattern() string {
	return f.pattern
}

// SetPattern sets the file pattern filter
func (f *TFileList) SetPattern(pattern string) {
	if pattern != f.pattern {
		f.pattern = pattern
		f.ReadDirectory(f.directory)
	}
}

// GetText returns the text representation of a file entry
// C++ reference: tfillist.cpp lines 113-121
// This overrides TListViewer.GetText()
func (f *TFileList) GetText(dest []byte, item int, maxLen int) {
	text := ""

	list := f.List()
	if item >= 0 && item < list.GetCount() {
		rec, ok := list.At(item).(*TSearchRec)
		if ok {
			// C++ adds "\\" for directories, we use "/" for platform compatibility
			if rec.Attr&FaDirec != 0 {
				text = rec.Name + "/"
			} else {
				text = rec.Name
			}
		}
	}

	// Copy to destination buffer (fill with spaces if text is shorter than maxLen)
	for i := 0; i < maxLen; i++ {
		if i < len(text) {
			dest[i] = text[i]
		} else {
			dest[i] = ' '
		}
	}
}

// GetSelectedFile returns the currently selected file path
func (f *TFileList) GetSelectedFile() string {
	if f.Focused >= 0 && f.Focused < f.Items.GetCount() {
		rec, ok := f.Items.At(f.Focused).(*TSearchRec)
		if !ok {
			return ""
		}

		// Handle special case of parent directory
		if rec.Name == ".." {
			return filepath.Dir(f.directory)
		}

		// Build full path
		fullPath := filepath.Join(f.directory, rec.Name)
		return fullPath
	}
	return ""
}

// focusItemListBoxHelper sends cmFileFocused broadcast when item is focused
// C++ reference: tfillist.cpp lines 74-78
func (f *TFileList) focusItemListBoxHelper(actual TListBox, item int) {
	// Note: The actual focus change is handled by the public FocusItem method
	// which calls this helper. We just need to send the broadcast.

	// Send cmFileFocused broadcast with TSearchRec pointer (only if we have an owner)
	owner := f.GetOwner()
	if owner == nil {
		return
	}

	list := f.List()
	if item >= 0 && item < list.GetCount() {
		rec := list.At(item)
		if searchRec, ok := rec.(*TSearchRec); ok {
			event := &TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmFileFocused,
					InfoPtr: searchRec,
				},
			}
			owner.HandleEvent(event)
		}
	}
}

// selectItemListBoxHelper sends cmFileDoubleClicked broadcast when item is double-clicked
// C++ reference: tfillist.cpp lines 80-83
func (f *TFileList) selectItemListBoxHelper(actual TListBox, item int) {
	// Send cmFileDoubleClicked broadcast with TSearchRec pointer (only if we have an owner)
	owner := f.GetOwner()
	if owner == nil {
		return
	}

	list := f.List()
	if item >= 0 && item < list.GetCount() {
		rec := list.At(item)
		if searchRec, ok := rec.(*TSearchRec); ok {
			event := &TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmFileDoubleClicked,
					InfoPtr: searchRec,
				},
			}
			owner.HandleEvent(event)
		}
	}
}

// HandleEvent handles events for the file list
func (f *TFileList) handleEventHelper(actual TView, event *TEvent) bool {
	// Let the base class handle most events
	if f.TSortedListBox.HandleEvent(event) {
		return true
	}

	// Handle Enter key to change directories
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbEnter {
		selected := f.GetSelectedFile()
		if selected != "" {
			info, err := os.Stat(selected)
			if err == nil && info.IsDir() {
				// Change to the selected directory
				f.ReadDirectory(selected)
				ClearEvent(event)
				return true
			}
		}
	}

	return false
}

// TDirEntry represents a directory entry in the file collection
type TDirEntry struct {
	Name string
	Attr os.FileMode
	Size int64
}

// TFileCollection holds a collection of file entries
type TFileCollection struct {
	*TCollection
	directory string
}

// NewTFileCollection creates a new file collection
func NewTFileCollection(directory string, pattern string) *TFileCollection {
	fc := &TFileCollection{
		TCollection: NewTCollection(10, 10),
		directory:   directory,
	}
	fc.ReadDirectory(directory, pattern)
	return fc
}

// ReadDirectory reads files into the collection
func (fc *TFileCollection) ReadDirectory(directory string, pattern string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	fc.RemoveAll()
	fc.directory = directory

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Simple pattern matching
		if pattern != "*" && !strings.Contains(pattern, "*") {
			if !strings.Contains(entry.Name(), pattern) {
				continue
			}
		}

		dirEntry := &TDirEntry{
			Name: entry.Name(),
			Attr: info.Mode(),
			Size: info.Size(),
		}
		fc.Insert(dirEntry)
	}

	// Sort entries
	fc.sortEntries()

	return nil
}

// sortEntries sorts the file entries (directories first, then by name)
func (fc *TFileCollection) sortEntries() {
	items := make([]*TDirEntry, 0, fc.GetCount())
	for i := 0; i < fc.GetCount(); i++ {
		if entry, ok := fc.At(i).(*TDirEntry); ok {
			items = append(items, entry)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		// Directories first
		iIsDir := items[i].Attr.IsDir()
		jIsDir := items[j].Attr.IsDir()

		if iIsDir && !jIsDir {
			return true
		}
		if !iIsDir && jIsDir {
			return false
		}

		// Then alphabetical
		return items[i].Name < items[j].Name
	})

	// Rebuild collection
	fc.RemoveAll()
	for _, item := range items {
		fc.Insert(item)
	}
}

// GetFileName builds a file name from an entry
func (fc *TFileCollection) GetFileName(entry *TDirEntry) string {
	if fc.directory == "" {
		return entry.Name
	}
	return filepath.Join(fc.directory, entry.Name)
}
