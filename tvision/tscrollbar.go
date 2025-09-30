package tvision

// Scroll bar parts

// TScrollBar represents a scroll bar control
type TScrollBar struct {
	TViewCore  // Value embedding, no pointer
	Value    int     // Current scroll position
	Min      int     // Minimum value
	Max      int     // Maximum value
	PgStep   int     // Page step size
	ArStep   int     // Arrow step size
	pressed  int     // Part being pressed (-1 if none)
}

// NewTScrollBar creates a new scroll bar
func NewTScrollBar(bounds TRect) *TScrollBar {
	sb := &TScrollBar{
		TViewCore: NewTViewCore(bounds),
		Value:     0,
		Min:       0,
		Max:       0,
		PgStep:    1,
		ArStep:    1,
		pressed:   -1,
	}
	
	// Set orientation-specific grow mode
	if bounds.B.X - bounds.A.X == 1 {
		// Vertical scrollbar
		sb.growMode = GfGrowLoX | GfGrowHiX | GfGrowHiY
	} else {
		// Horizontal scrollbar
		sb.growMode = GfGrowLoY | GfGrowHiX | GfGrowHiY
	}
	
	// Set options
	sb.eventMask = EvMouseDown | EvMouseAuto | EvMouseUp | EvMouseMove | EvKeyDown | EvMouseWheel
	sb.options = OfSelectable | OfFirstClick
	
	// No Self pointer needed!
	
	return sb
}

// Select implements TView interface
func (sb *TScrollBar) Select(mode SelectMode) {
	sb.selectBasic(sb, mode)
}

// SetState implements TView interface
func (sb *TScrollBar) SetState(flags StateFlags, enable bool) {
	sb.setStateViewHelper(sb, flags, enable)
}

// Focus implements TView interface
func (sb *TScrollBar) Focus() bool {
	return sb.focusHelper(sb)
}

// Locate implements TView interface
func (sb *TScrollBar) Locate(bounds TRect) {
	sb.locateHelper(sb, bounds)
}

// DragView implements TView interface
func (sb *TScrollBar) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	sb.dragViewHelper(sb, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (sb *TScrollBar) Show() {
	sb.showHelper(sb)
}

// Hide implements TView interface
func (sb *TScrollBar) Hide() {
	sb.hideHelper(sb)
}

// BlockCursor implements TView interface
func (sb *TScrollBar) BlockCursor() {
	sb.blockCursorHelper(sb)
}

// NormalCursor implements TView interface
func (sb *TScrollBar) NormalCursor() {
	sb.normalCursorHelper(sb)
}

// ShutDown implements TView interface
func (sb *TScrollBar) ShutDown() {
	sb.shutDownHelper(sb)
}


// MakeFirst implements TView interface
func (sb *TScrollBar) MakeFirst() {
	sb.makeFirstHelper(sb)
}

// PutInFrontOf implements TView interface
func (sb *TScrollBar) PutInFrontOf(target TView) {
	sb.putInFrontOfHelper(sb, target)
}

// SetParams sets all scroll bar parameters
func (sb *TScrollBar) SetParams(value, min, max, pgStep, arStep int) {
	// Ensure max is at least min
	if max < min {
		max = min
	}
	
	// Clamp value to valid range
	if value < min {
		value = min
	}
	if value > max {
		value = max
	}
	
	// Store old value to check if changed
	oldValue := sb.Value
	
	// Only update and redraw if something changed
	if oldValue != value || sb.Min != min || sb.Max != max {
		sb.Value = value
		sb.Min = min
		sb.Max = max
		sb.DrawView()
		
		// Notify owner if value changed
		if oldValue != value && sb.GetOwner() != nil {
			// Send scroll message to owner
			message := MessageEvent{
				Command: CmScrollBarChanged,
				InfoPtr: sb,
			}
			ev := TEvent{
				What:    EvBroadcast,
				Message: message,
			}
			sb.GetOwner().HandleEvent(&ev)
		}
	}
	
	sb.PgStep = pgStep
	sb.ArStep = arStep
}

// SetRange sets the scroll bar range
func (sb *TScrollBar) SetRange(min, max int) {
	sb.SetParams(sb.Value, min, max, sb.PgStep, sb.ArStep)
}

// SetStep sets the scroll bar step sizes
func (sb *TScrollBar) SetStep(pgStep, arStep int) {
	sb.SetParams(sb.Value, sb.Min, sb.Max, pgStep, arStep)
}

// SetValue sets the scroll bar value
func (sb *TScrollBar) SetValue(value int) {
	LogDebug("ScrollBar SetValue: value=%d (min=%d, max=%d)", value, sb.Min, sb.Max)
	sb.SetParams(value, sb.Min, sb.Max, sb.PgStep, sb.ArStep)
}

// Draw renders the scroll bar
func (sb *TScrollBar) Draw() {
	sb.DrawScrollBar()
}

// DrawScrollBar draws the scroll bar with its current state
func (sb *TScrollBar) DrawScrollBar() {
	size := sb.bounds.Size()
	if size.X == 1 {
		// Vertical scroll bar
		sb.drawVertical()
	} else if size.Y == 1 {
		// Horizontal scroll bar
		sb.drawHorizontal()
	}
}

// drawVertical draws a vertical scroll bar
func (sb *TScrollBar) drawVertical() {
	size := sb.bounds.Size()
	
	// Get colors from theme
	pageColor := GetThemeColor(ThemeScrollbarPage)
	controlsColor := GetThemeColor(ThemeScrollbarControls)
	indicatorColor := GetThemeColor(ThemeScrollbarIndicator)
	
	// Get characters from theme
	chars := GetCurrentTheme().Chars.ScrollbarVertical
	
	// Draw top arrow
	topBuf := NewTDrawBuffer(1)
	topBuf.MoveChar(0, chars[0], controlsColor, 1)
	sb.WriteBuf(0, 0, 1, 1, topBuf)
	
	// Draw bottom arrow
	if size.Y > 1 {
		bottomBuf := NewTDrawBuffer(1)
		bottomBuf.MoveChar(0, chars[1], controlsColor, 1)
		sb.WriteBuf(0, size.Y-1, 1, 1, bottomBuf)
	}
	
	// Page areas and indicator
	if size.Y > 2 {
		// Calculate indicator position
		pos := sb.getPos()
		
		// Check if scrollbar is inactive (nothing to scroll)
		isInactive := sb.Max <= sb.Min
		
		// Draw page areas and indicator
		for i := 1; i < size.Y-1; i++ {
			lineBuf := NewTDrawBuffer(1)
			if isInactive {
				// Use inactive character
				lineBuf.MoveChar(0, chars[4], pageColor, 1)
			} else if i == pos {
				// Indicator
				lineBuf.MoveChar(0, chars[3], indicatorColor, 1)
			} else {
				// Active page area
				lineBuf.MoveChar(0, chars[2], pageColor, 1)
			}
			sb.WriteBuf(0, i, 1, 1, lineBuf)
		}
	}
}

// drawHorizontal draws a horizontal scroll bar
func (sb *TScrollBar) drawHorizontal() {
	// Get colors from theme
	pageColor := GetThemeColor(ThemeScrollbarPage)
	controlsColor := GetThemeColor(ThemeScrollbarControls)
	indicatorColor := GetThemeColor(ThemeScrollbarIndicator)
	
	// Get characters from theme
	chars := GetCurrentTheme().Chars.ScrollbarHorizontal
	
	size := sb.bounds.Size()
	buf := NewTDrawBuffer(size.X)
	
	// Left arrow
	buf.MoveChar(0, chars[0], controlsColor, 1)
	
	// Right arrow
	if size.X > 1 {
		buf.MoveChar(size.X-1, chars[1], controlsColor, 1)
	}
	
	// Page areas and indicator
	if size.X > 2 {
		// Calculate indicator position
		pos := sb.getPos()
		
		// Check if scrollbar is inactive (nothing to scroll)
		isInactive := sb.Max <= sb.Min
		
		// Fill page areas
		for i := 1; i < size.X-1; i++ {
			if isInactive {
				// Use inactive character
				buf.MoveChar(i, chars[4], pageColor, 1)
			} else if i == pos {
				// Indicator
				buf.MoveChar(i, chars[3], indicatorColor, 1)
			} else {
				// Active page area
				buf.MoveChar(i, chars[2], pageColor, 1)
			}
		}
	}
	
	// Write the buffer
	sb.WriteBuf(0, 0, size.X, 1, buf)
}

// getPos calculates the indicator position
func (sb *TScrollBar) getPos() int {
	size := sb.getSize()
	r := sb.Max - sb.Min
	if r == 0 {
		return 1
	}
	
	// Match C++ rounding: add r/2 before division
	pos := ((sb.Value - sb.Min) * (size - 3) + r/2) / r + 1
	
	if pos < 1 {
		pos = 1
	}
	if pos > size-2 {
		pos = size - 2
	}
	
	LogDebug("ScrollBar getPos: value=%d, min=%d, max=%d, size=%d, pos=%d", sb.Value, sb.Min, sb.Max, size, pos)
	return pos
}

// getSize returns the scroll bar size (width or height)
func (sb *TScrollBar) getSize() int {
	size := sb.bounds.Size()
	if size.X == 1 {
		return size.Y
	}
	return size.X
}

// HandleEvent processes scroll bar events
func (sb *TScrollBar) HandleEvent(event *TEvent) bool {
	// Base handler not needed for view core
	
	switch event.What {
	case EvMouseWheel:
		return sb.handleMouseWheel(event)
		
	case EvMouseDown:
		return sb.handleMouseDown(event)
		
	case EvMouseAuto:
		return sb.handleMouseAuto(event)
		
	case EvMouseMove:
		return sb.handleMouseMove(event)
		
	case EvMouseUp:
		sb.pressed = -1
		sb.DrawView()
		ClearEvent(event)
		return true
		
	case EvKeyDown:
		return sb.handleKeyDown(event)
	}
	
	return false
}

// handleMouseWheel processes mouse wheel events
func (sb *TScrollBar) handleMouseWheel(event *TEvent) bool {
	if !sb.GetState(SfVisible) {
		return false
	}
	
	step := 0
	size := sb.bounds.Size()
	if size.X == 1 {
		// Vertical scrollbar
		if event.Mouse.Wheel == MwUp {
			step = -sb.ArStep
		} else if event.Mouse.Wheel == MwDown {
			step = sb.ArStep
		}
	} else {
		// Horizontal scrollbar
		if event.Mouse.Wheel == MwLeft {
			step = -sb.ArStep
		} else if event.Mouse.Wheel == MwRight {
			step = sb.ArStep
		}
	}
	
	if step != 0 {
		// Send clicked message to owner (like C++)
		if sb.GetOwner() != nil {
			msg := MessageEvent{
				Command: CmScrollBarClicked,
				InfoPtr: sb,
			}
			event := TEvent{
				What:    EvBroadcast,
				Message: msg,
			}
			sb.GetOwner().HandleEvent(&event)
		}
		// C++ multiplies by 3 for wheel events
		sb.SetValue(sb.Value + 3*step)
		ClearEvent(event)
		return true
	}
	return false
}

// handleMouseDown processes mouse down events
func (sb *TScrollBar) handleMouseDown(event *TEvent) bool {
	// Send clicked message to owner
	if sb.GetOwner() != nil {
		msg := MessageEvent{
			Command: CmScrollBarClicked,
			InfoPtr: sb,
		}
		ev := TEvent{
			What:    EvBroadcast,
			Message: msg,
		}
		sb.GetOwner().HandleEvent(&ev)
	}
	
	mouse := MakeLocal(event.Mouse.Where, sb.origin)
	extent := sb.getSize()
	
	size := sb.bounds.Size()
	LogDebug("ScrollBar MouseDown: mouse=%v, extent=%d, vertical=%v", mouse, extent, size.X == 1)
	
	// Determine which part was clicked
	part := sb.getPartCode(mouse, extent)
	LogDebug("ScrollBar Part clicked: %d (0=LeftArr,1=RightArr,4=UpArr,5=DownArr)", part)
	
	if part != -1 {
		// Handle the click based on part
		switch part {
		case SbUpArrow, SbDownArrow, SbLeftArrow, SbRightArrow:
			// Arrows use auto-repeat - store pressed state
			sb.pressed = part
			step := sb.scrollStep(part)
			oldValue := sb.Value
			LogDebug("ScrollBar Arrow: oldValue=%d, step=%d, min=%d, max=%d", oldValue, step, sb.Min, sb.Max)
			sb.SetValue(sb.Value + step)
			LogDebug("ScrollBar Arrow: newValue=%d", sb.Value)
			
		case SbPageUp, SbPageDown, SbPageLeft, SbPageRight:
			// Page areas - jump indicator to mouse position
			sb.jumpToMouse(mouse)
			
		case SbIndicator:
			// Start dragging - store pressed state
			sb.pressed = part
		}
		
		ClearEvent(event)
		return true
	}
	return false
}

// handleMouseAuto processes auto-repeat events for held mouse button
func (sb *TScrollBar) handleMouseAuto(event *TEvent) bool {
	LogDebug("ScrollBar MouseAuto: pressed=%d", sb.pressed)
	if sb.pressed < 0 {
		return false
	}
	
	mouse := MakeLocal(event.Mouse.Where, sb.origin)
	currentPart := sb.getPartCode(mouse, sb.getSize())
	
	// Only auto-repeat if mouse is still over the same arrow
	if currentPart == sb.pressed {
		switch sb.pressed {
		case SbUpArrow, SbDownArrow, SbLeftArrow, SbRightArrow:
			oldValue := sb.Value
			sb.SetValue(sb.Value + sb.scrollStep(sb.pressed))
			LogDebug("ScrollBar AutoRepeat: oldValue=%d, newValue=%d", oldValue, sb.Value)
		}
	}
	
	ClearEvent(event)
	return true
}

// handleMouseMove processes mouse move events (for dragging)
func (sb *TScrollBar) handleMouseMove(event *TEvent) bool {
	// Only handle drag if we started with the indicator
	if sb.pressed != SbIndicator {
		return false
	}
	
	// Only drag if button is still pressed
	if (event.Mouse.Buttons & (MbLeftButton | MbRightButton)) == 0 {
		sb.pressed = -1
		return false
	}
	
	// Handle indicator dragging
	mouse := MakeLocal(event.Mouse.Where, sb.origin)
	sb.handleIndicatorDrag(mouse)
	ClearEvent(event)
	return true
}

// handleKeyDown processes keyboard events
func (sb *TScrollBar) handleKeyDown(event *TEvent) bool {
	// Only handle keys if visible (matching C++ behavior)
	if !sb.GetState(SfVisible) {
		return false
	}
	
	// Send clicked message to owner (matching C++ behavior)
	if sb.GetOwner() != nil {
		msg := MessageEvent{
			Command: CmScrollBarClicked,
			InfoPtr: sb,
		}
		ev := TEvent{
			What:    EvBroadcast,
			Message: msg,
		}
		sb.GetOwner().HandleEvent(&ev)
	}

	size := sb.bounds.Size()
	handled := false
	if size.X == 1 {
		// Vertical scroll bar
		switch event.KeyDown.KeyCode {
		case KbUp:
			sb.SetValue(sb.Value - sb.ArStep)
			handled = true
			
		case KbDown:
			sb.SetValue(sb.Value + sb.ArStep)
			handled = true
			
		case KbPgUp:
			sb.SetValue(sb.Value - sb.PgStep)
			handled = true
			
		case KbPgDn:
			sb.SetValue(sb.Value + sb.PgStep)
			handled = true
			
		case KbHome:
			sb.SetValue(sb.Min)
			handled = true
			
		case KbEnd:
			sb.SetValue(sb.Max)
			handled = true
		}
	} else {
		// Horizontal scroll bar
		switch event.KeyDown.KeyCode {
		case KbLeft:
			sb.SetValue(sb.Value - sb.ArStep)
			handled = true
			
		case KbRight:
			sb.SetValue(sb.Value + sb.ArStep)
			handled = true
			
		case KbHome:
			sb.SetValue(sb.Min)
			handled = true
			
		case KbEnd:
			sb.SetValue(sb.Max)
			handled = true
		}
	}
	
	if handled {
		ClearEvent(event)
	}
	return handled
}

// getPartCode determines which part of the scroll bar was clicked
func (sb *TScrollBar) getPartCode(mouse TPoint, extent int) int {
	size := sb.bounds.Size()
	if size.X == 1 {
		// Vertical scroll bar
		if mouse.Y == 0 {
			return SbUpArrow
		}
		if mouse.Y == extent-1 {
			return SbDownArrow
		}
		
		pos := sb.getPos()
		if mouse.Y == pos {
			return SbIndicator
		}
		if mouse.Y < pos {
			return SbPageUp
		}
		return SbPageDown
	} else {
		// Horizontal scroll bar
		if mouse.X == 0 {
			return SbLeftArrow
		}
		if mouse.X == extent-1 {
			return SbRightArrow
		}
		
		pos := sb.getPos()
		if mouse.X == pos {
			return SbIndicator
		}
		if mouse.X < pos {
			return SbPageLeft
		}
		return SbPageRight
	}
}

// jumpToMouse moves the indicator to the mouse position
func (sb *TScrollBar) jumpToMouse(mouse TPoint) {
	size := sb.getSize()
	if size <= 3 || sb.Max <= sb.Min {
		return
	}
	
	boundsSize := sb.bounds.Size()
	var mousePos int
	if boundsSize.X == 1 {
		mousePos = mouse.Y
	} else {
		mousePos = mouse.X
	}
	
	// Calculate new value based on mouse position
	// The indicator should center on the mouse position
	if mousePos <= 1 {
		sb.SetValue(sb.Min)
	} else if mousePos >= size-2 {
		sb.SetValue(sb.Max)
	} else {
		range_ := sb.Max - sb.Min
		newValue := ((mousePos - 1) * range_) / (size - 3) + sb.Min
		sb.SetValue(newValue)
	}
}

// handleIndicatorDrag handles dragging the indicator
func (sb *TScrollBar) handleIndicatorDrag(mouse TPoint) {
	// Just use the same logic as jumpToMouse
	sb.jumpToMouse(mouse)
}

// scrollDraw notifies the owner about scroll changes
func (sb *TScrollBar) scrollDraw() {
	if sb.GetOwner() != nil {
		LogDebug("ScrollBar scrollDraw: Sending CmScrollBarChanged, value=%d, owner=%T", sb.Value, sb.GetOwner())
		msg := MessageEvent{
			Command: CmScrollBarChanged,
			InfoPtr: sb,
		}
		event := TEvent{
			What:    EvBroadcast,
			Message: msg,
		}
		LogDebug("ScrollBar: About to call owner.HandleEvent with event.What=%d (EvBroadcast=%d)", event.What, EvBroadcast)
		sb.GetOwner().HandleEvent(&event)
		LogDebug("ScrollBar: After owner.HandleEvent, event.What=%d", event.What)
	}
}


// scrollStep calculates the step size for a given part
func (sb *TScrollBar) scrollStep(part int) int {
	var step int
	
	// Determine step size based on part
	// Pages: 2, 3, 6, 7 (bit 1 is set, except for 6 which is special)
	// Arrows: 0, 1, 4, 5 (bit 1 is clear for 0,1,4,5 when looking at bit pattern)
	// Actually, let's check if it's a page part explicitly
	switch part {
	case SbPageLeft, SbPageRight, SbPageUp, SbPageDown:
		step = sb.PgStep
	default:
		step = sb.ArStep
	}
	
	// Determine direction based on part
	// Left/Up are negative: 0, 2, 4, 6 (even)
	// Right/Down are positive: 1, 3, 5, 7 (odd)
	if (part & 1) == 0 {
		// Even parts go negative (up/left)
		return -step
	} else {
		// Odd parts go positive (down/right)
		return step
	}
}