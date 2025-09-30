package tvision

// Dialog palette constants

// TDialog represents a dialog window
type TDialog struct {
	*TWindow
	contextView TView // View used for program context (for Execute method)
}

// NewTDialog creates a new dialog
func NewTDialog(v TView, bounds TRect, title string) *TDialog {
	d := &TDialog{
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


// handleEventGroupHelper handles dialog events
func (d *TDialog) handleEventGroupHelper(actual TView, event *TEvent) bool {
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
	return d.TWindow.handleEventGroupHelper(actual, event)
}

// Valid validates dialog state for a command
func (d *TDialog) Valid(command uint16) bool {
	if command == CmCancel {
		return true
	}
	
	// Check all child views are valid
	if command != 0 && command != CmOK {
		return d.TWindow.Valid(command)
	}
	
	// For OK command, validate all input controls using ForEach
	valid := true
	d.ForEach(func(view TView) {
		if !view.Valid(command) {
			valid = false
		}
	})

	return valid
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
// It extends TModalCaptureHandlerCore to reuse common modal lifecycle management.
type TDialogCaptureHandler struct {
	TModalCaptureHandlerCore

	// Dialog reference
	dialog *TDialog           // The dialog being handled
}

// NewTDialogCaptureHandler creates a new dialog capture handler
func NewTDialogCaptureHandler(group TGroup, dialog *TDialog) *TDialogCaptureHandler {
	handler := &TDialogCaptureHandler{
		TModalCaptureHandlerCore: NewTModalCaptureHandlerCore(group, dialog, nil),
		dialog:                   dialog,
	}

	// Set validator that calls dialog's Valid method
	// We do this after creation so the validator can access the handler's dialog field
	handler.validator = func(cmd CommandCode) bool {
		if handler.dialog != nil {
			return handler.dialog.Valid(uint16(cmd))
		}
		return true
	}

	return handler
}

// HandleEvent processes dialog events (adds dialog-specific behavior to base handler)
func (h *TDialogCaptureHandler) HandleEvent(event *TEvent) bool {
	// Handle ESC key explicitly before letting dialog see it
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbEsc {
		h.EndModal(CmCancel)
		return true
	}

	// Handle Enter key for default button
	if event.What == EvKeyDown && event.KeyDown.KeyCode == KbEnter {
		// Broadcast CmDefault to find default button
		ev := TEvent{
			What: EvBroadcast,
			Message: MessageEvent{Command: CmDefault},
		}
		if h.dialog != nil && h.dialog.HandleEvent(&ev) {
			return true
		}
	}

	// Let dialog handle other events normally
	if h.dialog != nil && h.dialog.HandleEvent(event) {
		return true
	}

	// Check for dialog ending commands
	if event.What == EvCommand {
		switch event.Message.Command {
		case CmOK, CmCancel, CmYes, CmNo:
			h.EndModal(event.Message.Command)
			return true
		}
	}

	// Handle quit broadcast
	if event.What == EvBroadcast && event.Message.Command == CmQuit {
		h.EndModal(CmCancel)
		return true
	}

	// Modal dialogs block all unhandled events
	return false
}

// OnPush extends base OnPush to add dialog-specific setup
func (h *TDialogCaptureHandler) OnPush(stack *TCaptureStack) {
	// Call base implementation (handles modal state)
	h.TModalCaptureHandlerCore.OnPush(stack)

	// Dialog-specific: select first focusable control
	if h.dialog != nil {
		h.dialog.SetState(SfSelected, true)
		h.dialog.SelectNext()
	}
}

// OnPop extends base OnPop to add dialog-specific cleanup
func (h *TDialogCaptureHandler) OnPop(stack *TCaptureStack) {
	// Dialog-specific: hide and clear selection
	if h.dialog != nil {
		h.dialog.SetState(SfSelected, false)
		h.dialog.Hide()
	}

	// Call base implementation (restores modal state)
	h.TModalCaptureHandlerCore.OnPop(stack)
}

// EndModal extends base EndModal to add dialog hiding
func (h *TDialogCaptureHandler) EndModal(command CommandCode) {
	// Hide dialog before popping
	if h.dialog != nil {
		h.dialog.Hide()
	}

	// Call base implementation (validates, sends result, pops)
	h.TModalCaptureHandlerCore.EndModal(command)
}

// GetDialog returns the associated dialog view
func (h *TDialogCaptureHandler) GetDialog() TView {
	return h.dialog
}

// Execute runs the dialog modally and returns a channel for the result.
// This provides a clean API: result := <-dialog.Execute()
// The dialog must have an owner (typically TDeskTop) before calling Execute.
func (d *TDialog) Execute() <-chan CommandCode {
	owner := d.GetOwner()
	if owner == nil {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// Use the unified ExecView from owner group
	group, ok := owner.(TGroup)
	if !ok {
		ch := make(chan CommandCode, 1)
		ch <- CmCancel
		close(ch)
		return ch
	}

	// ExecView returns <-chan CommandCode directly (CommandCode = uint16)
	return group.ExecView(d)
}