package tvision

// Dialog palette constants

// TDialog represents a dialog window
type TDialog = TBaseDialog

// TBaseDialog provides base dialog implementation
type TBaseDialog struct {
	*TWindow
	contextView TView // View used for program context (for Execute method)
}

// NewTDialog creates a new dialog
func NewTDialog(v TView, bounds TRect, title string) *TBaseDialog {
	d := &TBaseDialog{
		TWindow:     NewTWindow(bounds, title, 0),
		contextView: v,
	}
	
	// Dialog specific setup
	d.Flags = WfMove | WfClose
	d.growMode = 0
	d.Palette = DpGrayDialog
	d.eventMask |= EvBroadcast
	// No Self pointer needed!
	
	return d
}


// Select implements TView interface for dialogs
func (d *TBaseDialog) Select(mode SelectMode) {
	d.selectWithHierarchy(d, mode)
}

// HandleEvent handles dialog events
func (d *TBaseDialog) HandleEvent(event *TEvent) bool {
	switch event.What {
	case EvKeyDown:
		switch event.KeyDown.KeyCode {
		case KbEsc:
			// ESC cancels the dialog
			event.What = EvCommand
			event.Message.Command = CmCancel
			event.Message.InfoPtr = nil
			d.PutEvent(event)
			ClearEvent(event)
			return true
			
		case KbEnter:
			// Enter triggers default button
			ev := TEvent{
				What: EvBroadcast,
				Message: MessageEvent{
					Command: CmDefault,
				},
			}
			// Send to all subviews
			found := false
			d.ForEach(func(child TView) {
				if !found && child.HandleEvent(&ev) {
					ClearEvent(event)
					found = true
				}
			})
			if found {
				return true
			}
		}
		
	case EvCommand:
		switch event.Message.Command {
		case CmOK, CmCancel, CmYes, CmNo:
			// Standard dialog closing commands
			if d.GetState(SfModal) {
				// EndModal would be implemented in TProgram's modal execution
				// For now, just send the command up
				return d.TWindow.HandleEvent(event)
			}
		}
	}
	
	// Call base handler
	return d.TWindow.HandleEvent(event)
}

// Valid validates dialog state for a command
func (d *TBaseDialog) Valid(command uint16) bool {
	if command == CmCancel {
		return true
	}
	
	// Check all child views are valid
	if command != 0 && command != CmOK {
		return d.TWindow.Valid(command)
	}
	
	// For OK command, validate all input controls
	last := d.Last()
	if last != nil {
		current := last
		for {
			current = current.NextView()
			if !current.Valid(command) {
				return false
			}
			if current == last {
				break
			}
		}
	}
	
	return true
}

// EndModal ends the modal state of a dialog with the specified command
// Note: This is a package-level function that would typically be called from
// within a dialog context. The caller should have access to the dialog view
// to properly end modal state.
func EndModal(command uint16) {
	// This function needs to be refactored to work with instance-based approach.
	// In practice, dialogs should call EndModal on their capture handler directly.
	// For now, this is kept for compatibility but won't work without ProgramInstance.
}

// TDialogCaptureHandler handles modal dialog behavior through capture stack
// This replaces the local event loop in C++ TDialog::execView()
type TDialogCaptureHandler struct {
	*TBaseCaptureHandler
	
	// View reference
	dialog *TDialog           // The dialog being handled
	
	// Result handling
	resultChan chan CommandCode   // Channel to return dialog result
	result     CommandCode        // Dialog result (CmOK, CmCancel, etc.)
	
	// State
	valid bool                 // Dialog state is valid for closing
}

// NewTDialogCaptureHandler creates a new dialog capture handler
func NewTDialogCaptureHandler(dialog *TDialog) *TDialogCaptureHandler {
	return &TDialogCaptureHandler{
		TBaseCaptureHandler: NewTBaseCaptureHandler(dialog),
		dialog:             dialog,
		resultChan:         make(chan CommandCode, 1),
		valid:              true,
	}
}

// HandleEvent processes dialog events
func (h *TDialogCaptureHandler) HandleEvent(event *TEvent) bool {
	// Don't let dialog consume ESC - we need to handle it
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbEsc {
		h.EndModal(CmCancel)
		return true
	}
	
	// Let dialog handle other events normally
	if h.dialog != nil && h.dialog.HandleEvent(event) {
		return true
	}
	
	switch event.What {
	case EvKeyDown:
		// ESC already handled above
		
	case EvCommand:
		// Check for dialog ending commands
		switch event.Message.Command {
		case CmOK, CmCancel, CmYes, CmNo:
			// Validate before closing
			if h.CanClose() {
				h.EndModal(event.Message.Command)
				return true
			}
		}
		
	case EvBroadcast:
		// Handle broadcast commands (like CmQuit)
		if event.Message.Command == CmQuit {
			h.EndModal(CmCancel)
			return true
		}
	}
	
	// Modal dialogs block all events even if not handled
	// This prevents events from reaching views below
	return false
}

// EndModal ends the modal dialog with a result
func (h *TDialogCaptureHandler) EndModal(command CommandCode) {
	h.result = command
	
	// Send result to waiting channel
	select {
	case h.resultChan <- command:
	default:
		// Channel already has result
	}
	
	// Pop from capture stack
	if h.stack != nil {
		h.stack.Pop()
	}
	
	// Hide dialog
	if h.dialog != nil {
		h.dialog.Hide()
	}
}

// CanClose validates if dialog can be closed
func (h *TDialogCaptureHandler) CanClose() bool {
	// Check dialog's Valid method if it exists
	if h.dialog != nil {
		// In real implementation, would call dialog.Valid(command)
		// For now, use the handler's valid flag
		return h.valid
	}
	return true
}

// GetValid returns if dialog is valid for closing
func (h *TDialogCaptureHandler) GetValid() bool {
	return h.valid
}

// SetValid sets if dialog is valid for closing
func (h *TDialogCaptureHandler) SetValid(valid bool) {
	h.valid = valid
}

// OnPush is called when handler is pushed to stack
func (h *TDialogCaptureHandler) OnPush(stack *TCaptureStack) {
	h.stack = stack
	
	// Make dialog visible and focused
	if h.dialog != nil {
		h.dialog.Show()
		h.dialog.SetState(SfModal, true)
		h.dialog.SetState(SfSelected, true)
		// Select first focusable control
		h.dialog.SelectNext()
	}
}

// OnPop is called when handler is popped from stack
func (h *TDialogCaptureHandler) OnPop(stack *TCaptureStack) {
	// Clear modal state
	if h.dialog != nil {
		h.dialog.SetState(SfModal, false)
		h.dialog.SetState(SfSelected, false)
	}
	
	h.stack = nil
}

// GetResult returns the channel that will receive the dialog result
func (h *TDialogCaptureHandler) GetResult() <-chan CommandCode {
	return h.resultChan
}

// SetResult sends a result and closes the dialog
func (h *TDialogCaptureHandler) SetResult(command CommandCode) {
	h.EndModal(command)
}

// GetDialog returns the associated dialog view
func (h *TDialogCaptureHandler) GetDialog() TView {
	return h.dialog
}

// Execute runs the dialog and returns a channel for the result
// This provides a clean API: result := <-dialog.Execute()
func (d *TBaseDialog) Execute() <-chan uint16 {
	if d.contextView == nil {
		panic("dialog Execute() called with nil contextView - dialog was not properly initialized")
	}

	prog := GetProgram(d.contextView)
	if prog == nil {
		panic("dialog Execute() called but contextView has no program context")
	}

	return prog.ExecuteDialog(d, nil)
}