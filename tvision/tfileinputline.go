package tvision

import (
	"os"
	"path/filepath"
	"strings"
)

// TFileInputLine is an input line specialized for entering file names
// It provides file name completion and validation
type TFileInputLine struct {
	*TInputLine
}

// NewTFileInputLine creates a new file input line
func NewTFileInputLine(bounds TRect, maxLen int) *TFileInputLine {
	f := &TFileInputLine{
		TInputLine: NewTInputLine(bounds, maxLen),
	}
	// No Self pointer needed!
	return f
}

// HandleEvent handles events with file-specific behavior
func (f *TFileInputLine) HandleEvent(event *TEvent) bool {
	// Handle Tab for auto-completion
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbTab {
		f.autoComplete()
		ClearEvent(event)
		f.DrawView()
		return true
	}
	
	// Let parent handle other events
	return f.TInputLine.HandleEvent(event)
}

// autoComplete attempts to complete the file name
func (f *TFileInputLine) autoComplete() {
	current := f.GetText()
	if current == "" {
		return
	}
	
	// Split into directory and file parts
	dir := filepath.Dir(current)
	base := filepath.Base(current)
	
	// If no directory specified, use current directory
	if dir == "." && !strings.Contains(current, string(os.PathSeparator)) {
		dir = "."
	}
	
	// Read directory entries
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	
	// Find matching entries
	var matches []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(base)) {
			if entry.IsDir() {
				name += string(os.PathSeparator)
			}
			matches = append(matches, name)
		}
	}
	
	// Handle matches
	if len(matches) == 1 {
		// Single match - complete it
		newPath := filepath.Join(dir, matches[0])
		f.SetText(newPath)
		f.CurPos = len(newPath)
		f.FirstPos = 0
		if f.CurPos > f.size.X-2 {
			f.FirstPos = f.CurPos - f.size.X + 2
		}
	} else if len(matches) > 1 {
		// Multiple matches - find common prefix
		commonPrefix := f.findCommonPrefix(matches)
		if len(commonPrefix) > len(base) {
			newPath := filepath.Join(dir, commonPrefix)
			f.SetText(newPath)
			f.CurPos = len(newPath)
			f.FirstPos = 0
			if f.CurPos > f.size.X-2 {
				f.FirstPos = f.CurPos - f.size.X + 2
			}
		}
		// TODO: Could show a list of matches
	}
}

// findCommonPrefix finds the longest common prefix of strings
func (f *TFileInputLine) findCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	
	// Start with the first string
	prefix := strs[0]
	
	// Compare with each other string
	for _, s := range strs[1:] {
		// Reduce prefix until it matches
		for !strings.HasPrefix(s, prefix) && len(prefix) > 0 {
			prefix = prefix[:len(prefix)-1]
		}
		if len(prefix) == 0 {
			break
		}
	}
	
	return prefix
}

// Valid checks if the entered file name is valid
func (f *TFileInputLine) Valid(command uint16) bool {
	if !f.TInputLine.Valid(command) {
		return false
	}
	
	// Additional file-specific validation could go here
	// For example, checking if file exists when required
	
	return true
}