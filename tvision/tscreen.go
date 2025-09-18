package tvision

import (
	"sync"
	"github.com/oetiker/tvision-go/internal/platform"
)

// TScreenCell represents a single character cell on the screen
type TScreenCell struct {
	Ch   rune       // Character to display
	Attr TColorAttr // Extended color attributes
}


// Color constants matching DOS/BIOS CGA colors
const (
	// Note: raw color values are defined in constants.go as byte type
















	
	// Background colors (bits 4-7, shifted left by 4)








	
	// Special attributes




)

// TScreen manages the screen buffer and terminal I/O
type TScreen struct {
	mu       sync.Mutex
	buffer   [][]TScreenCell  // Screen buffer
	width    int
	height   int
	terminal platform.TerminalInterface
	dirty    map[TPoint]bool  // Track changed cells for efficient updates
	
	// Cursor state
	cursorX  int
	cursorY  int
	cursorVisible bool
	
	// Double-click detection
	lastClickTime  int64
	lastClickPos   TPoint
	doubleClickMs  int64
}

// Note: Screen global variable removed - use GetProgram(view).screen instead
// or access screen through the TApplication/TProgramCore instance

// NewTScreen creates a new TScreen instance
func NewTScreen() *TScreen {
	return &TScreen{
		dirty:         make(map[TPoint]bool),
		doubleClickMs: 500,
	}
}

// Note: InitScreen function removed - use NewTScreen() + screen.Init() instead

// Note: ShutdownScreen function removed - use screen.Shutdown() instead

// SetCell sets a character and attributes at a screen position
func (s *TScreen) SetCell(x, y int, ch rune, attr TColorAttr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Bounds check
	if x < 0 || x >= s.width || y < 0 || y >= s.height {
		return
	}
	
	// Only mark dirty if actually changed
	cell := &s.buffer[y][x]
	if cell.Ch != ch || cell.Attr != attr {
		cell.Ch = ch
		cell.Attr = attr
		s.dirty[TPoint{X: x, Y: y}] = true
	}
}

// GetCell gets the character and attributes at a screen position
func (s *TScreen) GetCell(x, y int) (rune, TColorAttr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if x < 0 || x >= s.width || y < 0 || y >= s.height {
		var defaultAttr TColorAttr
		return ' ', defaultAttr
	}
	
	cell := s.buffer[y][x]
	return cell.Ch, cell.Attr
}

// Clear clears the entire screen
func (s *TScreen) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for y := 0; y < s.height; y++ {
		for x := 0; x < s.width; x++ {
			s.buffer[y][x] = TScreenCell{
				Ch:   ' ',
				Attr: GetThemeColor(ThemeDesktopBackground),
			}
			s.dirty[TPoint{X: x, Y: y}] = true
		}
	}
}

// Flush updates the physical screen with changes from the buffer
func (s *TScreen) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if len(s.dirty) == 0 {
		// LogDebug("TScreen.Flush: No dirty cells to update") // Too verbose
		return // Nothing to update
	}
	
	// LogDebug("TScreen.Flush: Updating %d dirty cells", len(s.dirty))
	
	// Update only dirty cells
	for point := range s.dirty {
		cell := s.buffer[point.Y][point.X]
		fg, bg := s.attrToColors(cell.Attr)
		s.terminal.DrawCell(point.X, point.Y, cell.Ch, fg, bg)
	}
	
	// Update cursor position if visible
	if s.cursorVisible {
		s.terminal.SetCursorPos(s.cursorX, s.cursorY)
		s.terminal.SetCursorStyle(platform.CursorBlock)
	} else {
		s.terminal.SetCursorStyle(platform.CursorNone)
	}
	
	// Refresh the terminal
	s.terminal.Refresh()
	
	// Clear dirty map
	s.dirty = make(map[TPoint]bool)
}

// GetDirtyCount returns the number of dirty cells (for debugging)
func (s *TScreen) GetDirtyCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.dirty)
}

// SetCursor sets the cursor position
func (s *TScreen) SetCursor(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.cursorX = x
	s.cursorY = y
}

// SetCursorVisible shows or hides the cursor
func (s *TScreen) SetCursorVisible(visible bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.cursorVisible = visible
}

// GetSize returns the screen dimensions
func (s *TScreen) GetSize() (width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	return s.width, s.height
}

// SetVideoMode handles video mode changes
// In DOS Turbo Vision, this would actually change video modes (CGA/EGA/VGA modes)
// In modern terminals, we only handle SmUpdate which means "terminal was resized"
// This function reallocates the screen buffer to match the new terminal size
func (s *TScreen) SetVideoMode(mode uint16) {
	LogDebug("TScreen.SetVideoMode: Called with mode=0x%X (SmUpdate=0x%X)", mode, SmUpdate)
	if mode != SmUpdate {
		// In modern terminals, we ignore all mode changes except resize
		// Modes like SmCO80, SmMono, SmFont8x8 were for DOS video hardware
		LogDebug("TScreen.SetVideoMode: Mode is not SmUpdate, ignoring")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Get the new terminal size
	if s.terminal == nil {
		LogDebug("TScreen.SetVideoMode: Terminal is nil, returning")
		return
	}

	// First sync the terminal to ensure we get the updated size
	if syncer, ok := s.terminal.(interface{ Sync() }); ok {
		syncer.Sync()
		LogDebug("TScreen.SetVideoMode: Called Sync() on terminal")
	}

	newWidth, newHeight := s.terminal.GetScreenSize()
	LogDebug("TScreen.SetVideoMode: Got new terminal size: %dx%d (old: %dx%d)", newWidth, newHeight, s.width, s.height)
	
	// Enforce minimum terminal size to prevent crashes
	// Turbo Vision traditionally requires at least 80x25, but we'll be more flexible
	const minWidth = 20
	const minHeight = 5
	
	if newWidth < minWidth {
		newWidth = minWidth
	}
	if newHeight < minHeight {
		newHeight = minHeight
	}
	
	// Only reallocate if size actually changed
	if newWidth == s.width && newHeight == s.height {
		return
	}
	
	// Save old dimensions for copying existing content
	oldWidth, oldHeight := s.width, s.height
	oldBuffer := s.buffer
	
	// Update dimensions
	s.width = newWidth
	s.height = newHeight
	
	// Allocate new buffer
	s.buffer = make([][]TScreenCell, newHeight)
	for y := 0; y < newHeight; y++ {
		s.buffer[y] = make([]TScreenCell, newWidth)
		// Initialize with spaces and default color
		for x := 0; x < newWidth; x++ {
			s.buffer[y][x] = TScreenCell{
				Ch:   ' ',
				Attr: GetThemeColor(ThemeDesktopBackground),
			}
		}
	}
	
	// Copy old content that fits in new buffer
	copyHeight := oldHeight
	if newHeight < copyHeight {
		copyHeight = newHeight
	}
	copyWidth := oldWidth
	if newWidth < copyWidth {
		copyWidth = newWidth
	}
	
	for y := 0; y < copyHeight; y++ {
		for x := 0; x < copyWidth; x++ {
			s.buffer[y][x] = oldBuffer[y][x]
		}
	}
	
	// Mark everything as dirty to force complete redraw
	s.dirty = make(map[TPoint]bool)
	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			s.dirty[TPoint{X: x, Y: y}] = true
		}
	}
	
	// Update mouse range if mouse support is present
	// TODO: Update mouse range when mouse support is implemented
}

// attrToColors converts TColorAttr to platform colors
func (s *TScreen) attrToColors(attr TColorAttr) (fg, bg platform.Color) {
	// Convert the extended color attributes to BIOS format for now
	// This will be improved when we fully implement extended colors
	biosAttr := attr.ToBIOS()
	
	// Extract foreground (bits 0-3)
	fgIndex := biosAttr & 0x0F
	fg = s.indexToColor(byte(fgIndex))
	
	// Extract background (bits 4-7)
	bgIndex := (biosAttr >> 4) & 0x07
	bg = s.indexToColor(byte(bgIndex))
	
	return fg, bg
}

// indexToColor converts color index to platform color
func (s *TScreen) indexToColor(index byte) platform.Color {
	switch index {
	case 0x00: return platform.ColorBlack
	case 0x01: return platform.ColorBlue
	case 0x02: return platform.ColorGreen
	case 0x03: return platform.ColorCyan
	case 0x04: return platform.ColorRed
	case 0x05: return platform.ColorMagenta
	case 0x06: return platform.ColorYellow // Brown -> Yellow
	case 0x07: return platform.ColorWhite  // Light Gray -> White
	// High intensity colors (not fully supported by platform layer yet)
	case 0x08: return platform.ColorBlack  // Dark Gray -> Black
	case 0x09: return platform.ColorBlue   // Light Blue -> Blue
	case 0x0A: return platform.ColorGreen  // Light Green -> Green
	case 0x0B: return platform.ColorCyan   // Light Cyan -> Cyan
	case 0x0C: return platform.ColorRed    // Light Red -> Red
	case 0x0D: return platform.ColorMagenta // Light Magenta -> Magenta
	case 0x0E: return platform.ColorYellow // Yellow
	case 0x0F: return platform.ColorWhite  // White
	default:   return platform.ColorDefault
	}
}

// MakeAttribute creates an attribute from foreground and background colors
func MakeAttribute(fg, bg byte) TColorAttr {
	// Create TColorAttr from BIOS-style color codes
	return NewColorAttr(
		NewColorBIOS(fg & 0x0F),
		NewColorBIOS(bg & 0x07),
		0,
	)
}

// SaveBuffer saves the current screen buffer (for modal dialogs)
func (s *TScreen) SaveBuffer() [][]TScreenCell {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	saved := make([][]TScreenCell, s.height)
	for y := 0; y < s.height; y++ {
		saved[y] = make([]TScreenCell, s.width)
		copy(saved[y], s.buffer[y])
	}
	return saved
}

// RestoreBuffer restores a saved screen buffer
func (s *TScreen) RestoreBuffer(saved [][]TScreenCell) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for y := 0; y < s.height && y < len(saved); y++ {
		for x := 0; x < s.width && x < len(saved[y]); x++ {
			if s.buffer[y][x] != saved[y][x] {
				s.buffer[y][x] = saved[y][x]
				s.dirty[TPoint{X: x, Y: y}] = true
			}
		}
	}
}

// Screen methods

// Init initializes the screen
func (s *TScreen) Init() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.terminal == nil {
		term := platform.NewTerminal()
		if err := term.Init(); err != nil {
			return err
		}
		s.terminal = term
	}

	width, height := s.terminal.GetScreenSize()
	s.width = width
	s.height = height
	s.dirty = make(map[TPoint]bool)
	s.doubleClickMs = 500

	// Allocate screen buffer
	s.buffer = make([][]TScreenCell, height)
	for y := 0; y < height; y++ {
		s.buffer[y] = make([]TScreenCell, width)
		for x := 0; x < width; x++ {
			s.buffer[y][x] = TScreenCell{
				Ch:   ' ',
				Attr: GetThemeColor(ThemeDesktopBackground),
			}
		}
	}

	s.terminal.Clear()
	s.cursorVisible = false // Set directly since we already hold the mutex
	s.terminal.Refresh()

	return nil
}

// Shutdown cleans up the screen
func (s *TScreen) Shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.terminal != nil {
		s.terminal.Shutdown()
		s.terminal = nil
	}
}

// PutChar puts a character at the specified position
func (s *TScreen) PutChar(x, y int, ch rune, attr TColorAttr) {
	s.SetCell(x, y, ch, attr)
}

// PutStr puts a string at the specified position
func (s *TScreen) PutStr(x, y int, str string, attr TColorAttr) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, ch := range str {
		if x+i >= s.width {
			break
		}
		if x+i >= 0 && y >= 0 && y < s.height {
			cell := &s.buffer[y][x+i]
			if cell.Ch != ch || cell.Attr != attr {
				cell.Ch = ch
				cell.Attr = attr
				s.dirty[TPoint{X: x+i, Y: y}] = true
			}
		}
	}
}

// WriteCharacters writes a buffer of characters at the specified position
func (s *TScreen) WriteCharacters(x, y int, buffer []TScreenCell, count int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := 0; i < count && i < len(buffer); i++ {
		if x+i >= s.width {
			break
		}
		if x+i >= 0 && y >= 0 && y < s.height {
			cell := &s.buffer[y][x+i]
			if cell.Ch != buffer[i].Ch || cell.Attr != buffer[i].Attr {
				*cell = buffer[i]
				s.dirty[TPoint{X: x+i, Y: y}] = true
			}
		}
	}
}

// SetCursorPos sets the cursor position
func (s *TScreen) SetCursorPos(x, y int) {
	s.SetCursor(x, y)
}

// SetCursorType sets the cursor type
func (s *TScreen) SetCursorType(cursorType int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.terminal != nil {
		// Map cursor types to platform cursor styles
		switch cursorType {
		case 0:
			s.terminal.SetCursorStyle(platform.CursorNone)
		case 1:
			s.terminal.SetCursorStyle(platform.CursorBlock)
		case 2:
			s.terminal.SetCursorStyle(platform.CursorUnderline)
		default:
			s.terminal.SetCursorStyle(platform.CursorBlock)
		}
	}
}

// ShowCursor shows the cursor
func (s *TScreen) ShowCursor() {
	s.SetCursorVisible(true)
}

// HideCursor hides the cursor
func (s *TScreen) HideCursor() {
	s.SetCursorVisible(false)
}

// PollEvent polls for events
func (s *TScreen) PollEvent() interface{} {
	if s.terminal != nil {
		return s.terminal.PollEvent()
	}
	return nil
}

// HasPendingEvent checks if there are pending events
func (s *TScreen) HasPendingEvent() bool {
	if s.terminal != nil {
		return s.terminal.HasPendingEvent()
	}
	return false
}

// GetBuffer returns a linearized view of the screen buffer
func (s *TScreen) GetBuffer() []TScreenCell {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create a linear buffer
	linear := make([]TScreenCell, s.width*s.height)
	for y := 0; y < s.height; y++ {
		for x := 0; x < s.width; x++ {
			linear[y*s.width+x] = s.buffer[y][x]
		}
	}
	return linear
}

// GetBufferPtr returns a pointer to the linearized buffer
func (s *TScreen) GetBufferPtr() *[]TScreenCell {
	buffer := s.GetBuffer()
	return &buffer
}