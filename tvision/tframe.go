package tvision

// TFrame draws a border frame around a TWindow
type TFrame struct {
	TViewCore  // Value embedding, no pointer
}


// NewTFrame creates a new frame
func NewTFrame(bounds TRect) *TFrame {
	f := &TFrame{
		TViewCore: NewTViewCore(bounds),
	}
	f.growMode = GfGrowHiX | GfGrowHiY
	// Frame needs to handle mouse events and broadcasts
	f.eventMask = EvMouseDown | EvMouseUp | EvMouseMove | EvMouseAuto | EvBroadcast
	// No Self pointer needed!
	
	return f
}

// Select implements TView interface
func (f *TFrame) Select(mode SelectMode) {
	f.selectBasic(f, mode)
}

// Focus implements TView interface
func (f *TFrame) Focus() bool {
	return f.focusHelper(f)
}

// Locate implements TView interface
func (f *TFrame) Locate(bounds TRect) {
	f.locateHelper(f, bounds)
}

// DragView implements TView interface
func (f *TFrame) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {
	f.dragViewHelper(f, event, mode, limits, minSize, maxSize)
}

// Show implements TView interface
func (f *TFrame) Show() {
	f.showHelper(f)
}

// Hide implements TView interface
func (f *TFrame) Hide() {
	f.hideHelper(f)
}

// BlockCursor implements TView interface
func (f *TFrame) BlockCursor() {
	f.blockCursorHelper(f)
}

// NormalCursor implements TView interface
func (f *TFrame) NormalCursor() {
	f.normalCursorHelper(f)
}

// ShutDown implements TView interface
func (f *TFrame) ShutDown() {
	f.shutDownHelper(f)
}

// Draw renders the frame
func (f *TFrame) Draw() {
	// Get frame dimensions
	size := f.bounds.Size()
	LogDebug("TFrame.Draw: Drawing frame at origin (%d,%d) size (%d,%d)", f.origin.X, f.origin.Y, size.X, size.Y)

	// Get colors from theme
	var cFrame, cTitle TColorAttr
	// Check if the owner window is active or dragging
	isActive := false
	isDragging := false
	if f.owner != nil {
		isActive = f.owner.GetState(SfActive)
		isDragging = f.owner.GetState(SfDragging)
	}
	
	if isDragging {
		// Special dragging colors (matching C++ 0x0505 and 0x0005)
		cFrame = GetThemeColor(ThemeWindowFrameDrag)
		cTitle = GetThemeColor(ThemeWindowTitleDrag)
	} else if isActive {
		cFrame = GetThemeColor(ThemeWindowFrameActive)
		cTitle = GetThemeColor(ThemeWindowTitleActive)
	} else {
		cFrame = GetThemeColor(ThemeWindowFrame)
		cTitle = GetThemeColor(ThemeWindowTitle)
	}
	
	
	// Draw the frame lines
	for y := 0; y < size.Y; y++ {
		if y == 0 {
			// Draw top line with title
			f.frameLineWithTitle(size.X, cFrame, cTitle)
		} else {
			f.frameLine(y, size.X, cFrame)
		}
	}
}

// frameLineWithTitle draws the top frame line with title and controls
func (f *TFrame) frameLineWithTitle(width int, frameColor, titleColor TColorAttr) {
	if width <= 0 {
		return
	}
	
	// Create a draw buffer for the line
	buf := NewTDrawBuffer(width)
	
	// Get frame characters from theme based on active state
	theme := GetCurrentTheme()
	var frameChars TFrameChars
	// Use double-line frame only if window is both active AND selected
	// This prevents inactive windows from showing active frames when desktop is active
	if f.owner != nil && f.owner.GetState(SfActive) && f.owner.GetState(SfSelected) {
		frameChars = theme.Chars.FrameDouble
	} else {
		frameChars = theme.Chars.FrameSingle
	}
	
	// Start with the basic frame line
	buf.MoveChar(0, frameChars.TopLeft, frameColor, 1)  // Left corner
	buf.MoveChar(1, frameChars.Horizontal, frameColor, width-2) // Horizontal
	buf.MoveChar(width-1, frameChars.TopRight, frameColor, 1) // Right corner
	
	// Add window controls and title if we have a TWindow owner
	if f.owner != nil {
		// Try to get window - check if it's a concrete type
		if window, ok := f.owner.(*TWindow); ok {
			// Only show buttons when window is active AND selected
			if window.GetState(SfActive) && window.GetState(SfSelected) {
				// Add close button if WfClose flag is set
				if (window.Flags & WfClose) != 0 {
					buf.MoveStr(2, theme.Chars.WindowClose, frameColor)
				}
				
				// Add zoom button if WfZoom flag is set
				if (window.Flags & WfZoom) != 0 && width > 6 {
					zoomPos := width - 5  // Position: size.x-5 to size.x-3
					// Check if window is currently zoomed
					_, maxSize := window.SizeLimits()
					currentSize := TPoint{X: window.size.X, Y: window.size.Y}
					isZoomed := currentSize.Equals(maxSize)
					
					if isZoomed {
						buf.MoveStr(zoomPos, theme.Chars.WindowUnzoom, frameColor)
					} else {
						buf.MoveStr(zoomPos, theme.Chars.WindowZoom, frameColor)
					}
				}
			}
			
			// Add title if present
			if window.Title != "" {
				// Calculate title position and available space
				titleStart := 6
				if (window.Flags & WfClose) == 0 {
					titleStart = 3  // No close button, start earlier
				}
				titleEnd := width - 7
				if (window.Flags & WfZoom) == 0 {
					titleEnd = width - 2  // No zoom button, use more space
				}
				titleMaxLen := titleEnd - titleStart
				
				// Truncate title if necessary
				title := window.Title
				if len(title) > titleMaxLen && titleMaxLen > 3 {
					title = title[:titleMaxLen-3] + "..."
				}
				
				// Center title in available space
				titleX := (width - len(title)) / 2
				if titleX < titleStart {
					titleX = titleStart
				}
				if titleX + len(title) > titleEnd {
					titleX = titleEnd - len(title)
				}
				
				// Ensure titleX is never negative
				if titleX < 0 {
					titleX = 0
				}
				
				// Only draw title if it fits
				if titleX >= 0 && titleX < width && len(title) > 0 {
					// Add spaces around title for readability
					if titleX > 0 && titleX < width {
						buf.MoveChar(titleX-1, ' ', titleColor, 1)
					}
					
					// Ensure we don't write beyond buffer bounds
					maxTitleLen := width - titleX
					if maxTitleLen > 0 {
						if len(title) > maxTitleLen {
							title = title[:maxTitleLen]
						}
						buf.MoveStr(titleX, title, titleColor)
						
						if titleX+len(title) < width {
							buf.MoveChar(titleX+len(title), ' ', titleColor, 1)
						}
					}
				}
			}
		}
	}
	
	// Write the entire buffer to the screen at once
	f.writeLine(0, 0, width, 1, buf)
}

// frameLine draws a single horizontal frame line using a draw buffer
func (f *TFrame) frameLine(y, width int, color TColorAttr) {
	if width <= 0 || y < 0 || y >= f.size.Y {
		return
	}
	
	// Create a draw buffer for the line
	buf := NewTDrawBuffer(width)
	
	// Get frame characters from theme based on active state
	theme := GetCurrentTheme()
	var frameChars TFrameChars
	// Use double-line frame only if window is both active AND selected
	// This prevents inactive windows from showing active frames when desktop is active
	if f.owner != nil && f.owner.GetState(SfActive) && f.owner.GetState(SfSelected) {
		frameChars = theme.Chars.FrameDouble
	} else {
		frameChars = theme.Chars.FrameSingle
	}
	
	// Fill the buffer based on line position
	if y == 0 {
		// Top line
		buf.MoveChar(0, frameChars.TopLeft, color, 1)  // Left corner
		buf.MoveChar(1, frameChars.Horizontal, color, width-2) // Horizontal
		buf.MoveChar(width-1, frameChars.TopRight, color, 1) // Right corner
	} else if y == f.size.Y-1 {
		// Bottom line
		buf.MoveChar(0, frameChars.BottomLeft, color, 1) // Left corner
		buf.MoveChar(1, frameChars.Horizontal, color, width-2) // Horizontal
		buf.MoveChar(width-1, frameChars.BottomRight, color, 1) // Right corner
		
		// Add resize corners if window is active and has WfGrow flag
		if f.owner != nil {
			if window, ok := f.owner.(*TWindow); ok {
				if window.GetState(SfActive) && (window.Flags & WfGrow) != 0 {
					// Draw resize corners over the frame
					buf.MoveStr(0, theme.Chars.WindowResizeLeft, color)  // Bottom-left corner
					buf.MoveStr(width-2, theme.Chars.WindowResizeRight, color)  // Bottom-right corner
				}
			}
		}
	} else {
		// Middle lines
		buf.MoveChar(0, frameChars.Vertical, color, 1) // Vertical left
		buf.MoveChar(1, ' ', color, width-2) // Interior space
		buf.MoveChar(width-1, frameChars.Vertical, color, 1) // Vertical right
	}
	
	// Write the entire buffer to the screen at once
	f.writeLine(0, y, width, 1, buf)
}

// writeLine writes a draw buffer to the view
func (f *TFrame) writeLine(x, y, width, height int, buf *TDrawBuffer) {
	data := buf.GetData()

	LogDebug("TFrame.writeLine: Writing line at (%d,%d) width=%d len(data)=%d, first 3 chars: '%c' '%c' '%c'",
		x, y, width, len(data), data[0].Ch, data[1].Ch, data[2].Ch)
	actualWidth := width
	if actualWidth > len(data) {
		actualWidth = len(data)
	}
	LogDebug("TFrame.writeLine: Loop will run %d times", actualWidth)
	for i := 0; i < actualWidth; i++ {
		if i < 3 {
			LogDebug("TFrame.writeLine: Calling WriteChar(%d, %d, '%c')", x+i, y, data[i].Ch)
		}
		f.WriteChar(x+i, y, data[i].Ch, data[i].Attr)
	}
}

// HandleEvent handles frame events
func (f *TFrame) HandleEvent(event *TEvent) bool {
	LogDebug("TFrame.HandleEvent: Received event.What=%d", event.What)
	// Frame doesn't handle any events directly
	// TViewCore doesn't need base handler call
	
	switch event.What {
	case EvMouseDown:
		LogDebug("TFrame.HandleEvent: Calling handleMouse")
		f.handleMouse(event)
	case EvBroadcast:
		if event.Message.Command == CmResize && f.owner != nil {
			// Update frame size when owner resizes
			extent := f.owner.GetExtent()
			f.GrowTo(extent.B.X-extent.A.X, extent.B.Y-extent.A.Y)
			DrawView(f)
		}
	}
	return false
}

// handleMouse handles mouse events on the frame
func (f *TFrame) handleMouse(event *TEvent) {
	size := f.bounds.Size()
	// The event coordinates are still global when they reach the frame
	// We need to convert them to be relative to the frame itself
	// Since the frame is at (0,0) within its owner, we use the frame's actual screen origin
	mouse := f.MakeLocal(event.Mouse.Where)

	// Check if click is on frame
	if mouse.X < 0 || mouse.X >= size.X || mouse.Y < 0 || mouse.Y >= size.Y {
		LogDebug("TFrame.handleMouse: mouse outside frame bounds")
		return
	}

	// Log which part of the frame was clicked
	if mouse.Y == 0 {
		LogDebug("TFrame.handleMouse: Click on title bar")
	} else if mouse.Y == size.Y-1 {
		LogDebug("TFrame.handleMouse: Click on bottom frame")
	} else if mouse.X == 0 {
		LogDebug("TFrame.handleMouse: Click on left frame")
	} else if mouse.X == size.X-1 {
		LogDebug("TFrame.handleMouse: Click on right frame")
	} else {
		LogDebug("TFrame.handleMouse: Click inside frame content area")
	}
	
	// Get window flags if we have a TWindow owner
	var windowFlags uint8
	if f.owner != nil {
		if window, ok := f.owner.(*TWindow); ok {
			windowFlags = window.Flags
		}
	}
	
	// Check for different drag scenarios based on C++ implementation
	if mouse.Y == 0 {
		// Title bar clicked
		LogDebug("TFrame.handleMouse: Title bar clicked, windowFlags: %d", windowFlags)
		if event.Mouse.Buttons&MbMiddleButton != 0 {
			// Middle click on title bar - always move if allowed
			if windowFlags&WfMove != 0 {
				f.dragWindow(event, DmDragMove)
			}
		} else if event.Mouse.Buttons&MbLeftButton != 0 {
			// Left click on title bar
			LogDebug("TFrame: Title bar clicked at X=%d, frame width=%d", mouse.X, f.size.X)
			LogDebug("TFrame: Close button range: %d-%d, Zoom button range: %d-%d", 
				2, 4, f.size.X-5, f.size.X-3)
			
			// Let's also print what character is at the clicked position for debugging
			LogDebug("TFrame: Window flags: Move=%v, Grow=%v, Close=%v, Zoom=%v",
				windowFlags&WfMove != 0, windowFlags&WfGrow != 0,
				windowFlags&WfClose != 0, windowFlags&WfZoom != 0)
			if mouse.X >= 2 && mouse.X <= 4 {
				// Close button area - handle close
				LogDebug("TFrame: Close button clicked (WfClose=%v)", windowFlags&WfClose != 0)
				if windowFlags&WfClose != 0 && f.owner != nil {
					// Send close command
					var closeEvent TEvent
					closeEvent.What = EvCommand
					closeEvent.Message.Command = CmClose
					f.owner.HandleEvent(&closeEvent)
					ClearEvent(event)
				}
			} else if mouse.X >= f.size.X-5 && mouse.X <= f.size.X-3 {
				// Zoom button area: X=size.x-5 to size.x-3
				LogDebug("TFrame: Zoom button clicked at X=%d (button range %d-%d), WfZoom=%v", 
					mouse.X, f.size.X-5, f.size.X-3, windowFlags&WfZoom != 0)
				if windowFlags&WfZoom != 0 && f.owner != nil {
					// Send zoom command
					LogDebug("TFrame: Sending CmZoom command to owner")
					var zoomEvent TEvent
					zoomEvent.What = EvCommand
					zoomEvent.Message.Command = CmZoom
					f.owner.HandleEvent(&zoomEvent)
					ClearEvent(event)
				}
			} else {
				// Add debug for missed clicks - log the exact position and expected zoom position
				LogDebug("TFrame: Title bar clicked at X=%d, frame width=%d, zoom range=%d-%d, close range=%d-%d", 
					mouse.X, f.size.X, f.size.X-5, f.size.X-3, 2, 4)
				// Regular title bar area - move window
				if windowFlags&WfMove != 0 {
					LogDebug("TFrame.handleMouse: Starting drag move from title bar, calling dragWindow")
					f.dragWindow(event, DmDragMove)
					LogDebug("TFrame.handleMouse: Returned from dragWindow")
				}
			}
		}
	} else if mouse.Y == f.size.Y-1 {
		if f.owner != nil && f.owner.GetState(SfActive) {
			// Bottom frame clicked - check for resize corners
			if windowFlags&WfGrow != 0 {
				LogDebug("TFrame: Bottom frame clicked at X=%d, Size.X=%d (need X>=%d for right corner, X<=%d for left corner)",
					mouse.X, f.size.X, f.size.X-2, 1)
				if mouse.X >= f.size.X-2 {
					// Bottom-right corner - resize from bottom-right
					LogDebug("TFrame: Starting resize from bottom-right corner")
					f.dragWindow(event, DmDragGrow)
				} else if mouse.X <= 1 {
					// Bottom-left corner - resize from bottom-left
					LogDebug("TFrame: Starting resize from bottom-left corner")
					f.dragWindow(event, DmDragGrowLeft)
				} else {
					LogDebug("TFrame: Bottom frame clicked but not in corner (X=%d)", mouse.X)
				}
			}
		}
	} else if event.Mouse.Buttons&MbMiddleButton != 0 {
		// Middle click anywhere else on frame - move window
		if windowFlags&WfMove != 0 {
			f.dragWindow(event, DmDragMove)
		}
	}
}

// dragWindow handles window dragging
func (f *TFrame) dragWindow(event *TEvent, mode uint8) {
	LogDebug("TFrame.dragWindow: Starting drag with mode %d", mode)
	
	if f.owner == nil {
		LogDebug("TFrame.dragWindow: No owner, canceling drag")
		ClearEvent(event)
		return
	}
	
	// Get limits from the owner's owner (grandparent, usually the desktop)
	var limits TRect
	if f.owner.GetOwner() != nil {
		limits = f.owner.GetOwner().GetExtent()
	} else {
		// Fallback to screen bounds if no grandparent
		limits = TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: 80, Y: 25}}
		if prog := GetProgram(f); prog != nil && prog.screen != nil {
			w, h := prog.screen.GetSize()
			limits = TRect{A: TPoint{X: 0, Y: 0}, B: TPoint{X: w, Y: h}}
		}
	}
	
	// Get min/max size constraints
	minSize, maxSize := f.owner.SizeLimits()
	
	// Get owner's drag mode and combine with requested mode (matching C++)
	var ownerDragMode byte
	if dragModeGetter, ok := f.owner.(interface{ GetDragMode() byte }); ok {
		ownerDragMode = dragModeGetter.GetDragMode()
	}
	
	// Start the drag operation (matching C++: owner->dragView(...))
	if ownerView, ok := f.owner.(interface{ DragView(*TEvent, byte, TRect, TPoint, TPoint) }); ok {
		ownerView.DragView(event, mode | ownerDragMode, limits, minSize, maxSize)
	}
	
	ClearEvent(event)
}

// SetState handles state changes
func (f *TFrame) SetState(aState uint16, enable bool) {
	// Update state in TViewCore
	if enable {
		f.state |= aState
	} else {
		f.state &^= aState
	}
	if aState == SfActive || aState == SfDragging {
		if aState == SfDragging {
			LogDebug("TFrame.SetState: SfDragging=%v, redrawing owner", enable)
		}
		// Redraw the entire owner (window) to ensure children are redrawn too
		// The frame is part of the window, so redrawing the window will redraw the frame
		if f.owner != nil {
			DrawView(f.owner)
		} else {
			DrawView(f)
		}
		// Screen will be flushed automatically in event loop
	}
}

// Drag modes for window operations
