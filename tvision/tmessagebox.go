package tvision

import (
	"strings"
)

// Message box options
const (
	
	MfOkButton     uint16 = 0x0400 // Put an OK button in the dialog
	
	MfOkCancel     uint16 = MfOkButton | MfCancelButton
)

// Command constants are already defined in tevent.go
// Using CmOK, CmCancel, CmYes, CmNo from there

// TMessageBox is a simple message dialog
type TMessageBox struct {
	*TDialog
}

// NewTMessageBox creates a new message box
func NewTMessageBox(v TView, msg string, options uint16) *TMessageBox {
	// Split message into lines
	lines := strings.Split(msg, "\n")
	
	// Calculate dialog width based on longest line
	maxWidth := 0
	for _, line := range lines {
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
	}
	
	// Add padding and minimum width
	dialogWidth := maxWidth + 6
	if dialogWidth < 30 {
		dialogWidth = 30
	}
	if dialogWidth > 60 {
		dialogWidth = 60
	}
	
	// Calculate dialog height
	dialogHeight := len(lines) + 6 // Lines + title + borders + buttons
	
	// Center the dialog
	screenWidth := 80
	screenHeight := 25
	if prog := GetProgram(v); prog != nil {
		if screen := prog.GetScreen(); screen != nil {
			screenWidth, screenHeight = screen.GetSize()
		}
	}
	
	x := (screenWidth - dialogWidth) / 2
	y := (screenHeight - dialogHeight) / 2
	
	bounds := NewTRect(x, y, x+dialogWidth, y+dialogHeight)
	
	// Determine title based on message type
	title := "Message"
	msgType := options & 0x03
	switch msgType {
	case MfWarning:
		title = "Warning"
	case MfError:
		title = "Error"
	case MfInformation:
		title = "Information"
	case MfConfirmation:
		title = "Confirm"
	}
	
	mb := &TMessageBox{
		TDialog: NewTDialog(v, bounds, title),
	}
	// No Self pointer needed!
	
	// Add message text
	textY := 2
	for _, line := range lines {
		if len(line) > maxWidth {
			line = line[:maxWidth]
		}
		textBounds := NewTRect(3, textY, dialogWidth-3, textY+1)
		text := NewTStaticText(textBounds, line)
		mb.Insert(text)
		textY++
	}
	
	// Add buttons
	buttonY := dialogHeight - 3
	buttonCount := 0
	buttons := make([]*TButton, 0, 4)
	
	if options&MfYesButton != 0 {
		buttonCount++
		btn := NewTButton(NewTRect(0, buttonY, 10, buttonY+2), "~Y~es", CmYes, BfDefault)
		buttons = append(buttons, btn)
	}
	
	if options&MfNoButton != 0 {
		buttonCount++
		btn := NewTButton(NewTRect(0, buttonY, 10, buttonY+2), "~N~o", CmNo, BfNormal)
		buttons = append(buttons, btn)
	}
	
	if options&MfOkButton != 0 {
		buttonCount++
		btn := NewTButton(NewTRect(0, buttonY, 10, buttonY+2), "~O~K", CmOK, BfDefault)
		buttons = append(buttons, btn)
	}
	
	if options&MfCancelButton != 0 {
		buttonCount++
		btn := NewTButton(NewTRect(0, buttonY, 10, buttonY+2), "~C~ancel", CmCancel, BfNormal)
		buttons = append(buttons, btn)
	}
	
	// If no buttons specified, add OK button
	if buttonCount == 0 {
		buttonCount = 1
		btn := NewTButton(NewTRect(0, buttonY, 10, buttonY+2), "~O~K", CmOK, BfDefault)
		buttons = append(buttons, btn)
	}
	
	// Position buttons centered
	totalButtonWidth := buttonCount*10 + (buttonCount-1)*2
	buttonX := (dialogWidth - totalButtonWidth) / 2
	
	for _, btn := range buttons {
		btn.MoveTo(buttonX, buttonY)
		mb.Insert(btn)
		buttonX += 12
	}
	
	// Select first button
	mb.SelectNext()
	
	return mb
}

// MessageBox creates a message box ready for execution
// Usage:
//   dialog := MessageBox(someView, "Error", MfError|MfOkButton)
//   resultChan := dialog.Execute()
//   result := <-resultChan
func MessageBox(v TView, msg string, options uint16) *TMessageBox {
	return NewTMessageBox(v, msg, options)
}

// MessageBoxRect creates a message box with specified bounds ready for execution
func MessageBoxRect(v TView, bounds TRect, msg string, options uint16) *TMessageBox {
	mb := NewTMessageBox(v, msg, options)
	mb.SetBounds(bounds)
	return mb
}

// Note: Helper functions like ErrorBox, WarningBox, InfoBox, ConfirmBox, etc.
// have been removed as they cannot execute dialogs without a program context.
// Use the MessageBox function to create configured dialogs and execute them
// through the program instance as shown in the examples above.