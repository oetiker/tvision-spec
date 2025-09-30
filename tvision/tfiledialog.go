// Package tvision provides a file dialog implementation.
//
// Usage:
// File dialogs can be created using helper functions and executed explicitly:
//
//   prog := GetProgram(someView)
//   resultChan := prog.ExecuteDialog(OpenFileDialog("*.txt"), nil)
//   result := <-resultChan
//   if result != CmCancel {
//       fileName := dialog.GetFileName()
//       // Use the selected file
//   }
//
// Or created manually for full control:
//
//   dialog := NewTFileDialog("*.txt", "Open File", "~N~ame", FdOpenButton|FdCancelButton, 0)
//   resultChan := prog.ExecuteDialog(dialog, nil)
//
// The helper functions (OpenFileDialog, SaveFileDialog, etc.) return configured
// dialogs ready for execution, but don't execute them. This allows the application
// to maintain control over the dialog lifecycle while providing convenience.
package tvision

import (
	"os"
	"path/filepath"
	"strings"
)

// File dialog options

// TFileDialog is a dialog for selecting files
type TFileDialog struct {
	*TDialog
	fileName    *TFileInputLine
	fileList    *TFileList
	directory   string
	wildCard    string
	options     uint16
}

// NewTFileDialog creates a new file dialog
func NewTFileDialog(v TView, wildCard string, title string, inputLabel string,
	options uint16, historyId uint8) *TFileDialog {
	
	// Calculate dialog size
	bounds := NewTRect(15, 1, 64, 20)
	
	// Create base dialog
	d := &TFileDialog{
		TDialog:   NewTDialog(v, bounds, title),
		wildCard:  wildCard,
		options:   options,
		directory: ".",
	}
	// No Self pointer needed!
	LogDebug("TFileDialog created")
	
	// Get current directory
	if cwd, err := os.Getwd(); err == nil {
		d.directory = cwd
	}
	
	// Add input label
	labelBounds := NewTRect(3, 3, 12, 4)
	label := NewTLabel(labelBounds, inputLabel, nil)
	d.Insert(label)
	
	// Add file input line (grows horizontally with dialog)
	inputBounds := NewTRect(3, 4, bounds.B.X-bounds.A.X-3, 5)
	d.fileName = NewTFileInputLine(inputBounds, 79)
	d.fileName.growMode = GfGrowHiX  // Grow horizontally
	d.Insert(d.fileName)
	label.Link = d.fileName
	
	// Add file list (grows both horizontally and vertically)
	listBounds := NewTRect(3, 6, bounds.B.X-bounds.A.X-3, bounds.B.Y-bounds.A.Y-4)
	scrollBar := NewTScrollBar(NewTRect(listBounds.B.X-1, listBounds.A.Y, 
		listBounds.B.X, listBounds.B.Y))
	scrollBar.growMode = GfGrowLoX | GfGrowHiX | GfGrowHiY  // Move with right edge, grow vertically
	d.Insert(scrollBar)
	
	d.fileList = NewTFileList(listBounds, scrollBar)
	d.fileList.SetPattern(wildCard)
	d.fileList.growMode = GfGrowHiX | GfGrowHiY  // Grow in both dimensions
	d.Insert(d.fileList)
	
	// Add directory label (grows horizontally, moves vertically)
	dirLabelBounds := NewTRect(3, listBounds.B.Y, listBounds.B.X, listBounds.B.Y+1)
	dirLabel := NewTStaticText(dirLabelBounds, d.getShortDirectory())
	dirLabel.growMode = GfGrowLoY | GfGrowHiX | GfGrowHiY  // Move down with bottom, grow horizontally
	d.Insert(dirLabel)
	
	// Add buttons
	buttonY := bounds.B.Y - bounds.A.Y - 3
	buttonX := bounds.B.X - bounds.A.X - 3
	
	if options&FdOkButton != 0 {
		okBounds := NewTRect(buttonX-12, buttonY, buttonX-2, buttonY+2)
		okBtn := NewTButton(okBounds, "~O~K", CmFileOpen, BfDefault)
		okBtn.growMode = GfGrowLoX | GfGrowHiX | GfGrowLoY | GfGrowHiY  // Move with bottom-right corner
		d.Insert(okBtn)
		buttonX -= 14
	}
	
	if options&FdCancelButton != 0 {
		cancelBounds := NewTRect(buttonX-12, buttonY, buttonX-2, buttonY+2)
		cancelBtn := NewTButton(cancelBounds, "~C~ancel", CmCancel, BfNormal)
		cancelBtn.growMode = GfGrowLoX | GfGrowHiX | GfGrowLoY | GfGrowHiY  // Move with bottom-right corner
		d.Insert(cancelBtn)
		buttonX -= 14
	}
	
	if options&FdHelpButton != 0 {
		helpBounds := NewTRect(buttonX-12, buttonY, buttonX-2, buttonY+2)
		helpBtn := NewTButton(helpBounds, "~H~elp", CmHelp, BfNormal)
		helpBtn.growMode = GfGrowLoX | GfGrowHiX | GfGrowLoY | GfGrowHiY  // Move with bottom-right corner
		d.Insert(helpBtn)
	}
	
	// Load initial directory
	if options&FdNoLoadDir == 0 {
		d.ReadDirectory()
	}
	
	// Select the input line
	d.SelectNext()
	
	return d
}

// SizeLimits returns the minimum and maximum size for the file dialog
func (d *TFileDialog) SizeLimits() (min, max TPoint) {
	// Get base limits from parent
	min, max = d.TDialog.SizeLimits()

	// File dialogs need more space for the file list and controls
	// Match C++ TFileDialog::sizeLimits which sets min to (49, 19)
	min.X = 49
	min.Y = 19

	LogDebug("TFileDialog.SizeLimits called: returning min=%v, max=%v", min, max)
	return min, max
}

// ChangeBounds overrides to ensure proper size limits are applied
func (d *TFileDialog) ChangeBounds(bounds TRect) {
	LogDebug("TFileDialog.ChangeBounds: Called with bounds (%d,%d)-(%d,%d)",
		bounds.A.X, bounds.A.Y, bounds.B.X, bounds.B.Y)

	// Apply our size limits
	newBounds := bounds
	minLim, maxLim := d.SizeLimits()

	// Use the same fitting logic as TWindow
	size := newBounds.Size()
	if size.X < minLim.X {
		newBounds.B.X = newBounds.A.X + minLim.X
	}
	if size.Y < minLim.Y {
		newBounds.B.Y = newBounds.A.Y + minLim.Y
	}
	if size.X > maxLim.X {
		newBounds.B.X = newBounds.A.X + maxLim.X
	}
	if size.Y > maxLim.Y {
		newBounds.B.Y = newBounds.A.Y + maxLim.Y
	}

	LogDebug("TFileDialog.ChangeBounds: Size limits applied, new bounds (%d,%d)-(%d,%d)",
		newBounds.A.X, newBounds.A.Y, newBounds.B.X, newBounds.B.Y)

	// Call parent implementation with validated bounds
	d.TDialog.ChangeBounds(newBounds)
}

// getShortDirectory returns a shortened version of the directory path
func (d *TFileDialog) getShortDirectory() string {
	dir := d.directory
	maxLen := d.size.X - 6
	
	if len(dir) <= maxLen {
		return dir
	}
	
	// Shorten the path
	parts := strings.Split(dir, string(os.PathSeparator))
	if len(parts) > 3 {
		return "..." + string(os.PathSeparator) + 
			strings.Join(parts[len(parts)-2:], string(os.PathSeparator))
	}
	
	return "..." + dir[len(dir)-maxLen+3:]
}

// ReadDirectory loads the current directory
func (d *TFileDialog) ReadDirectory() {
	if d.fileList != nil {
		d.fileList.ReadDirectory(d.directory)
		
		// Update directory label if present
		// TODO: Find and update the directory static text
	}
}

// HandleEvent handles dialog events
func (d *TFileDialog) HandleEvent(event *TEvent) bool {
	if d.TDialog.HandleEvent(event) {
		return true
	}
	
	switch event.What {
	case EvCommand:
		switch event.Message.Command {
		case CmFileOpen, CmFileReplace:
			// Get selected file
			selected := d.GetFileName()
			if selected != "" {
				d.fileName.SetText(selected)
				// End modal state with appropriate command
				EndModal(event.Message.Command)
				ClearEvent(event)
				return true
			}
			
		case CmListItemSelected:
			// File list double-clicked
			selected := d.fileList.GetSelectedFile()
			if selected != "" {
				info, err := os.Stat(selected)
				if err == nil {
					if info.IsDir() {
						// Change directory
						d.directory = selected
						d.ReadDirectory()
					} else {
						// Select the file
						d.fileName.SetText(selected)
						EndModal(CmFileOpen)
					}
					ClearEvent(event)
					return true
				}
			}
		}
		
	case EvBroadcast:
		if event.Message.Command == CmListItemSelected {
			// Single click on file list - update input line
			selected := d.fileList.GetSelectedFile()
			if selected != "" {
				info, err := os.Stat(selected)
				if err == nil && !info.IsDir() {
					d.fileName.SetText(selected)
					return true
				}
			}
		}
	}
	
	return false
}

// NextView implements TView interface with proper receiver
func (d *TFileDialog) NextView() TView {
	return d.TDialog.NextView()
}

// PrevView implements TView interface with proper receiver
func (d *TFileDialog) PrevView() TView {
	return d.TDialog.PrevView()
}

// GetFileName returns the selected file name
func (d *TFileDialog) GetFileName() string {
	text := d.fileName.GetText()
	if text == "" {
		// Try to get from file list
		return d.fileList.GetSelectedFile()
	}

	// Make absolute path if relative
	if !filepath.IsAbs(text) {
		text = filepath.Join(d.directory, text)
	}

	return text
}

// SetDirectory changes the current directory
func (d *TFileDialog) SetDirectory(dir string) {
	absDir, err := filepath.Abs(dir)
	if err == nil {
		d.directory = absDir
		d.ReadDirectory()
	}
}

// Valid validates the dialog
func (d *TFileDialog) Valid(command uint16) bool {
	if !d.TDialog.Valid(command) {
		return false
	}

	if command == CmFileOpen || command == CmFileReplace {
		fileName := d.GetFileName()
		if fileName == "" {
			// Show error message
			dialog := MessageBox(d, "Please enter a file name", MfError | MfOkButton)
			<-dialog.Execute()
			return false
		}

		// Check if file exists for replace/save dialog
		if command == CmFileReplace {
			if _, err := os.Stat(fileName); err == nil {
				// File exists - ask for confirmation
				dialog := MessageBox(d, "File exists. Overwrite?", MfWarning | MfYesButton | MfNoButton)
				result := <-dialog.Execute()
				if result != CmYes {
					return false
				}
			}
		}
	}

	return true
}

// Helper functions for creating pre-configured file dialogs

// StdFileDialog creates a standard file dialog ready for execution
func StdFileDialog(v TView, title, wildCard string, options uint16) *TFileDialog {
	return NewTFileDialog(v, wildCard, title, "~N~ame",
		options|FdOkButton|FdCancelButton, 0)
}

// OpenFileDialog creates an open file dialog ready for execution
func OpenFileDialog(v TView, wildCard string) *TFileDialog {
	return StdFileDialog(v, "Open File", wildCard, FdOpenButton)
}

// SaveFileDialog creates a save file dialog ready for execution
func SaveFileDialog(v TView, wildCard string) *TFileDialog {
	return StdFileDialog(v, "Save File As", wildCard, FdSaveButton)
}

// These command constants should be imported from constants.go
// The correct mapping per C++ source is:
// CmFileOpen    = 1001
// CmFileReplace = 1002
// CmFileClear   = 1003
// CmFileInit    = 1004
// CmChangeDir   = 1005