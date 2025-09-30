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
	directory string   // Current directory
	pattern   string   // File pattern filter (e.g., "*.txt")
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
	
	// Set custom comparison for files (directories first, then alphabetical)
	f.SetCompareFunc(func(a, b string) int {
		// Extract directory indicator
		aIsDir := strings.HasSuffix(a, "/")
		bIsDir := strings.HasSuffix(b, "/")
		
		// Directories come first
		if aIsDir && !bIsDir {
			return -1
		}
		if !aIsDir && bIsDir {
			return 1
		}
		
		// Otherwise alphabetical
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	})
	
	// No Self pointer needed!
	
	// Load initial directory
	f.ReadDirectory(f.directory)
	
	return f
}

// ReadDirectory reads files from the specified directory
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
	
	// Add parent directory if not at root
	if absDir != "/" && absDir != filepath.VolumeName(absDir) {
		f.Items.Insert("../")
	}
	
	// Add entries
	for _, entry := range entries {
		name := entry.Name()
		
		// Check if it matches pattern (simple glob matching)
		if !f.matchesPattern(name, entry.IsDir()) {
			continue
		}
		
		// Format the name
		if entry.IsDir() {
			name += "/"
		}
		
		f.Items.Insert(name)
	}
	
	// Update directory
	f.directory = absDir
	
	// Sort the items
	f.sortItems()
	
	// Update the range to match item count
	f.SetRange(f.Items.GetCount())
	
	// Reset selection
	if f.Items.GetCount() > 0 {
		f.FocusItem(0)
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

// GetSelectedFile returns the currently selected file path
func (f *TFileList) GetSelectedFile() string {
	if f.Focused >= 0 && f.Focused < f.Items.GetCount() {
		if item, ok := f.Items.At(f.Focused).(string); ok {
			// Handle special case of parent directory
			if item == "../" {
				return filepath.Dir(f.directory)
			}
			
			// Build full path
			fullPath := filepath.Join(f.directory, item)
			
			// Remove trailing slash for directories
			if strings.HasSuffix(fullPath, "/") {
				fullPath = fullPath[:len(fullPath)-1]
			}
			
			return fullPath
		}
	}
	return ""
}

// HandleEvent handles events for the file list
func (f *TFileList) HandleEvent(event *TEvent) bool {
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