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
func NewTMessageBox(msg string, options uint16) *TMessageBox {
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
	if Screen != nil {
		screenWidth, screenHeight = Screen.GetSize()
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
		TDialog: NewTDialog(bounds, title),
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
		InsertView(mb, text)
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
		InsertView(mb, btn)
		buttonX += 12
	}
	
	// Select first button
	mb.SelectNext()
	
	return mb
}

// MessageBox displays a message box and returns the selected command
func MessageBox(msg string, options uint16) uint16 {
	if ProgramInstance == nil {
		return CmCancel
	}
	
	mb := NewTMessageBox(msg, options)
	resultChan := ProgramInstance.ExecuteDialog(mb, nil)
	result := <-resultChan
	
	return uint16(result)
}

// MessageBoxRect displays a message box with specified bounds
func MessageBoxRect(bounds TRect, msg string, options uint16) uint16 {
	if ProgramInstance == nil {
		return CmCancel
	}
	
	mb := NewTMessageBox(msg, options)
	mb.SetBounds(bounds)
	resultChan := ProgramInstance.ExecuteDialog(mb, nil)
	result := <-resultChan
	
	return uint16(result)
}

// Helper functions for common message boxes

// ErrorBox displays an error message
func ErrorBox(msg string) {
	MessageBox(msg, MfError|MfOkButton)
}

// WarningBox displays a warning message
func WarningBox(msg string) {
	MessageBox(msg, MfWarning|MfOkButton)
}

// InfoBox displays an information message
func InfoBox(msg string) {
	MessageBox(msg, MfInformation|MfOkButton)
}

// ConfirmBox displays a confirmation dialog
func ConfirmBox(msg string) bool {
	result := MessageBox(msg, MfConfirmation|MfYesButton|MfNoButton)
	return result == CmYes
}

// YesNoBox displays a yes/no dialog
func YesNoBox(msg string) bool {
	result := MessageBox(msg, MfWarning|MfYesButton|MfNoButton)
	return result == CmYes
}

// YesNoCancelBox displays a yes/no/cancel dialog
func YesNoCancelBox(msg string) uint16 {
	return MessageBox(msg, MfWarning|MfYesNoCancel)
}