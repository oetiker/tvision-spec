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
//   dialog := NewTFileDialog("*.txt", "Open File", "~N~ame", FdOpenButton, 0)
//   resultChan := prog.ExecuteDialog(dialog, nil)
//
// The helper functions (OpenFileDialog, SaveFileDialog, etc.) return configured
// dialogs ready for execution, but don't execute them. This allows the application
// to maintain control over the dialog lifecycle while providing convenience.
package tvision

import (
	"fmt"
	"os"
	"path/filepath"
)

// File dialog options

// TFileDialog is a dialog for selecting files
type TFileDialog struct {
	*TDialog
	fileName *TFileInputLine
	fileList *TFileList
	fileInfo *TFileInfoPane
	directory   string
	wildCard    string
	options     uint16
}

// NewTFileDialog creates a new file dialog
// C++ reference: tfildlg.cpp lines 51-170
func NewTFileDialog(v TView, wildCard string, title string, inputLabel string,
	options uint16, historyId uint8) *TFileDialog {

	// Initial dialog bounds (C++ line 58)
	bounds := NewTRect(15, 1, 64, 20)

	// Create base dialog
	d := &TFileDialog{
		TDialog:   NewTDialog(v, bounds, title),
		wildCard:  wildCard,
		options:   options,
		directory: "",
	}

	// Set options and flags (C++ lines 61-62)
	d.TDialog.options |= OfCentered
	d.Flags |= WfGrow

	LogDebug("TFileDialog created")

	// Get current directory
	if cwd, err := os.Getwd(); err == nil {
		d.directory = cwd
	}

	// 1. TFileInputLine (C++ lines 65-68)
	d.fileName = NewTFileInputLine(NewTRect(3, 3, 31, 4), 79)
	d.fileName.SetText(wildCard)
	d.fileName.growMode = GfGrowHiX
	d.Insert(d.fileName)

	// 2. TLabel for input (C++ lines 70-74)
	label := NewTLabel(NewTRect(2, 2, 2+len(inputLabel), 3), inputLabel, d.fileName)
	label.growMode = 0
	d.Insert(label)

	// 3. THistory - skipping for now as it may not be implemented (C++ lines 75-76)
	// TODO: Add THistory when implemented
	// history := NewTHistory(NewTRect(31, 3, 34, 4), d.fileName, historyId)
	// history.growMode = GfGrowLoX | GfGrowHiX
	// d.Insert(history)

	// 4. TScrollBar for file list (C++ lines 77-78)
	sb := NewTScrollBar(NewTRect(3, 14, 34, 15))
	d.Insert(sb)

	// 5. TFileList (C++ lines 79-80)
	d.fileList = NewTFileList(NewTRect(3, 6, 34, 14), sb)
	d.fileList.SetPattern(wildCard)
	d.fileList.growMode = GfGrowHiX | GfGrowHiY
	d.Insert(d.fileList)

	// 6. TLabel for files (C++ lines 81-82)
	filesLabel := NewTLabel(NewTRect(2, 5, 8, 6), "~F~iles", d.fileList)
	filesLabel.growMode = 0
	d.Insert(filesLabel)

	// 7. Buttons on right side (C++ lines 83-134)
	opt := BfDefault
	r := NewTRect(35, 3, 46, 5)

	// Open button (C++ lines 86-93)
	if options&FdOpenButton != 0 {
		openBtn := NewTButton(r, "~O~pen", CmFileOpen, opt)
		openBtn.growMode = GfGrowLoX | GfGrowHiX
		d.Insert(openBtn)
		opt = BfNormal
		r.A.Y += 3
		r.B.Y += 3
	}

	// OK button (C++ lines 95-102)
	if options&FdOkButton != 0 {
		okBtn := NewTButton(r, "O~K~", CmFileOpen, opt)
		okBtn.growMode = GfGrowLoX | GfGrowHiX
		d.Insert(okBtn)
		opt = BfNormal
		r.A.Y += 3
		r.B.Y += 3
	}

	// Replace button (C++ lines 104-111)
	if options&FdReplaceButton != 0 {
		replaceBtn := NewTButton(r, "~R~eplace", CmFileReplace, opt)
		replaceBtn.growMode = GfGrowLoX | GfGrowHiX
		d.Insert(replaceBtn)
		opt = BfNormal
		r.A.Y += 3
		r.B.Y += 3
	}

	// Clear button (C++ lines 113-120)
	if options&FdClearButton != 0 {
		clearBtn := NewTButton(r, "~C~lear", CmFileClear, opt)
		clearBtn.growMode = GfGrowLoX | GfGrowHiX
		d.Insert(clearBtn)
		opt = BfNormal
		r.A.Y += 3
		r.B.Y += 3
	}

	// Cancel button - ALWAYS present (C++ lines 122-125)
	cancelBtn := NewTButton(r, "Cancel", CmCancel, BfNormal)
	cancelBtn.growMode = GfGrowLoX | GfGrowHiX
	d.Insert(cancelBtn)
	r.A.Y += 3
	r.B.Y += 3

	// Help button (C++ lines 127-134)
	if options&FdHelpButton != 0 {
		helpBtn := NewTButton(r, "~H~elp", CmHelp, BfNormal)
		helpBtn.growMode = GfGrowLoX | GfGrowHiX
		d.Insert(helpBtn)
		r.A.Y += 3
		r.B.Y += 3
	}

	// 8. TFileInfoPane at bottom (C++ lines 136-137)
	d.fileInfo = NewTFileInfoPane(NewTRect(1, 16, 48, 18))
	d.fileInfo.growMode = GfGrowAll &^ GfGrowLoX
	d.Insert(d.fileInfo)

	// Select next control (C++ line 138)
	d.SelectNext()

	// 9. Dynamic sizing based on screen size (C++ lines 140-167)
	// Get program/application reference
	if prog := GetProgram(v); prog != nil {
		screenBounds := prog.GetBounds()
		screenSize := screenBounds.Size()
		dialogBounds := d.GetBounds()

		// Horizontal expansion
		if screenSize.X > 90 {
			dialogBounds = *dialogBounds.Grow(15, 0) // New size 79 (C++ line 149)
		} else if screenSize.X > 63 {
			screenBounds = *screenBounds.Grow(-7, 0)
			dialogBounds.A.X = screenBounds.A.X
			dialogBounds.B.X = screenBounds.B.X
		}

		// Vertical expansion
		if screenSize.Y > 34 {
			dialogBounds = *dialogBounds.Grow(0, 5) // New height 29 (C++ line 157)
		} else if screenSize.Y > 25 {
			screenBounds = *screenBounds.Grow(0, -3)
			dialogBounds.A.Y = screenBounds.A.Y
			dialogBounds.B.Y = screenBounds.B.Y
		}

		// Apply the new bounds (C++ line 166)
		d.Locate(dialogBounds)
	}

	// Load initial directory (C++ lines 169-170)
	if options&FdNoLoadDir == 0 {
		d.ReadDirectory()
	}

	return d
}

// SizeLimits returns the minimum and maximum size for the file dialog
func (d *TFileDialog) sizeLimitsHelper() (min, max TPoint) {
	// Get base limits from parent
	min, max = d.TDialog.sizeLimitsHelper()

	// File dialogs need more space for the file list and controls
	// Match C++ TFileDialog::sizeLimits which sets min to (49, 19)
	min.X = 49
	min.Y = 19

	LogDebug("TFileDialog.SizeLimits called: returning min=%v, max=%v", min, max)
	return min, max
}

// ReadDirectory loads the current directory
// C++ reference: tfildlg.cpp lines 256-264
func (d *TFileDialog) ReadDirectory() {
	// Get current directory (C++ line 259)
	curDir := getCurDir()

	// Update directory (C++ lines 260-262)
	d.directory = curDir

	// Read directory into file list (C++ line 263)
	if d.fileList != nil {
		d.fileList.ReadDirectory(d.directory)
	}
}

// HandleEvent handles dialog events
// C++ reference: tfildlg.cpp lines 230-254
func (d *TFileDialog) HandleEvent(event *TEvent) bool {
	// Let parent handle first (C++ line 232)
	if d.TDialog.HandleEvent(event) {
		return true
	}

	// Handle commands (C++ lines 233-245)
	if event.What == EvCommand {
		switch event.Message.Command {
		case CmFileOpen, CmFileReplace, CmFileClear:
			// End modal with the command (C++ lines 240-242)
			EndModal(event.Message.Command)
			ClearEvent(event)
			return true
		}
	} else if event.What == EvBroadcast && event.Message.Command == CmFileDoubleClicked {
		// Convert cmFileDoubleClicked to cmOK (C++ lines 246-252)
		event.What = EvCommand
		event.Message.Command = CmOK
		d.PutEvent(event)
		ClearEvent(event)
		return true
	}

	return false
}

// NextView implements TView interface with proper receiver
func (d *TFileDialog) NextView() TView {
	return d.nextViewHelper(d)
}

// PrevView implements TView interface with proper receiver
func (d *TFileDialog) PrevView() TView {
	return d.prevViewHelper(d)
}

// GetFileName returns the selected file name
// C++ reference: tfildlg.cpp lines 209-228
func (d *TFileDialog) GetFileName() string {
	// Get text from input line and trim (C++ line 219)
	buf := trim(d.fileName.GetText())

	// Expand to absolute path (C++ line 220)
	buf = fexpand(buf, d.directory)

	// Split into components (C++ line 221)
	dir, name, ext := fnsplit(buf)

	// If no filename given, use wildcard (C++ lines 222-226)
	if name == "" && ext == "" {
		_, wName, wExt := fnsplit(d.wildCard)
		buf = fnmerge(dir, wName, wExt)
	}

	return buf
}

// SetDirectory changes the current directory
func (d *TFileDialog) SetDirectory(dir string) {
	absDir, err := filepath.Abs(dir)
	if err == nil {
		d.directory = absDir
		d.ReadDirectory()
	}
}

// checkDirectory validates a directory path
// C++ reference: tfildlg.cpp lines 281-291
func (d *TFileDialog) checkDirectory(str string) bool {
	if pathValid(str) {
		return true
	} else {
		// Show error message (C++ line 287)
		MessageBox(d, fmt.Sprintf("Invalid drive or directory: '%s'", str), MfError|MfOkButton)
		d.fileName.Select(SelectEnable)
		return false
	}
}

// Valid validates the dialog
// C++ reference: tfildlg.cpp lines 293-351
func (d *TFileDialog) Valid(command uint16) bool {
	// Check if command is 0 (C++ line 301)
	if command == 0 {
		return true
	}

	// Call parent valid (C++ line 304)
	if !d.TDialog.Valid(command) {
		return false
	}

	// Skip validation for cancel and clear (C++ line 306)
	if command != CmCancel && command != CmFileClear {
		// Get filename (C++ line 308)
		fName := d.GetFileName()

		// If wildcard path (C++ lines 310-326)
		if isWild(fName) {
			dir, name, ext := fnsplit(fName)
			path := dir

			if d.checkDirectory(path) {
				d.directory = path
				d.wildCard = name + ext

				if command != CmFileInit {
					d.fileList.Select(SelectEnable)
				}
				d.fileList.ReadDirectory(d.directory)
			}
		} else if isDir(fName) {
			// If directory (C++ lines 327-338)
			if d.checkDirectory(fName) {
				d.directory = fName + string(filepath.Separator)

				if command != CmFileInit {
					d.fileList.Select(SelectEnable)
				}
				d.fileList.ReadDirectory(d.directory)
			}
		} else if validFileName(fName) {
			// If valid file (C++ line 339)
			return true
		} else {
			// Invalid file name (C++ lines 341-345)
			MessageBox(d, fmt.Sprintf("Invalid file name: '%s'", fName), MfError|MfOkButton)
			return false
		}
	} else {
		// Cancel or clear (C++ line 348)
		return true
	}

	// Return false to stay in dialog (C++ line 350)
	return false
}

// Helper functions for creating pre-configured file dialogs

// StdFileDialog creates a standard file dialog ready for execution
func StdFileDialog(v TView, title, wildCard string, options uint16) *TFileDialog {
	return NewTFileDialog(v, wildCard, title, "~N~ame",
		options|FdOkButton, 0)
}

// OpenFileDialog creates an open file dialog ready for execution
func OpenFileDialog(v TView, wildCard string) *TFileDialog {
	return StdFileDialog(v, "Open File", wildCard, FdOpenButton)
}

// SaveFileDialog creates a save file dialog ready for execution
func SaveFileDialog(v TView, wildCard string) *TFileDialog {
	return StdFileDialog(v, "Save File As", wildCard, FdReplaceButton)
}

// These command constants should be imported from constants.go
// The correct mapping per C++ source is:
// CmFileOpen    = 1001
// CmFileReplace = 1002
// CmFileClear   = 1003
// CmFileInit    = 1004
// CmChangeDir   = 1005