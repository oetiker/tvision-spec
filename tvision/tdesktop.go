package tvision

// TBackground represents a desktop background pattern view
type TBackground struct {
	TViewCore  // Value embedding, no pointer
	Pattern rune
}

// NewTBackground creates a new background view
func NewTBackground(bounds TRect, pattern rune) *TBackground {
	b := &TBackground{
		TViewCore: NewTViewCore(bounds),
		Pattern:   pattern,
	}
	b.growMode = GfGrowHiX | GfGrowHiY
	// No Self pointer needed!
	
	return b
}

// Select implements TView interface
func (b *TBackground) Select(mode SelectMode) {
	b.selectBasic(b, mode)
}

// SetState implements TView interface
func (b *TBackground) SetState(flags StateFlags, enable bool) {
	LogDebug("TBackground.SetState: flags=%d, enable=%v, current state before=%d", flags, enable, b.state)
	b.setStateViewHelper(b, flags, enable)
	LogDebug("TBackground.SetState: state after=%d, exposed=%v", b.state, b.GetState(SfExposed))
}

// PrevView implements TView interface - traverses circular list to find predecessor
func (b *TBackground) PrevView() TView {
	if b.next == nil {
		return nil
	}

	// Special case: if we're alone in the list (next points to self)
	if b.next == b {
		return nil
	}

	res := TView(b)
	next := res.NextView()
	for next != b && next != nil {
		res = next
		next = res.NextView()
	}
	return res
}

// Draw renders the background pattern
func (b *TBackground) Draw() {
	// Get background color from theme
	color := GetThemeColor(ThemeDesktopBackground)
	
	// Get size from bounds
	size := b.bounds.Size()
	
	LogDebug("TBackground.Draw: Drawing background at (%d,%d) size (%d,%d) with pattern '%c'", 
		b.origin.X, b.origin.Y, size.X, size.Y, b.Pattern)
	
	// Draw each row
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			b.WriteChar(x, y, b.Pattern, color)
		}
	}
}

// TDeskTop represents the desktop container for application windows
type TDeskTop struct {
	TGroupCore  // Value embedding, no pointer
	Background       *TBackground
	TileColumnsFirst bool
}

// Default background pattern character (░)
const DefaultBackground rune = '░' // U+2591 Light shade

// NewTDeskTop creates a new desktop
func NewTDeskTop(bounds TRect) *TDeskTop {
	d := &TDeskTop{
		TGroupCore:       NewTGroupCore(bounds),
		TileColumnsFirst: false,
	}
	d.growMode = GfGrowHiX | GfGrowHiY
	// C++ TGroup sets ofSelectable | ofBuffered by default
	// TDeskTop inherits these flags
	d.options |= OfSelectable | OfBuffered
	// No Self pointer needed!

	// Create and insert background
	d.Background = NewTBackground(d.GetExtent(), DefaultBackground)
	if d.Background != nil {
		d.Insert(d.Background)
	}
	
	return d
}

// Select implements TView interface for desktop
func (d *TDeskTop) Select(mode SelectMode) {
	d.selectWithHierarchy(d, mode)
}

// HandleEvent processes desktop events
// Matches C++ TDeskTop::handleEvent: base class first, then handle specific commands
func (d *TDeskTop) handleEventGroupHelper(actual TView, event *TEvent) bool {
	// Let TGroupCore handle it first - routes commands to focused window
	// Matches C++: TGroup::handleEvent(event);
	if d.TGroupCore.handleEventGroupHelper(actual.(TGroup), event) {
		return true
	}

	// Only handle desktop-specific commands if event wasn't already handled/cleared
	// Matches C++: if (event.what == evCommand) { switch(command) { ... } }
	if event.What == EvCommand {
		switch event.Message.Command {
		case CmNext:
			if d.Valid(CmReleasedFocus) {
				d.SelectNext()
			}
			event.Clear()
			return true
		case CmPrev:
			if d.Valid(CmReleasedFocus) && d.current != nil {
				d.current.PutInFrontOf(d.Background)
			}
			event.Clear()
			return true
		// No default case - unhandled commands were already routed by TGroupCore
		// Matches C++: default: return;
		}
	}

	return false
}

// Cascade arranges all tileable windows in a cascading pattern
func (d *TDeskTop) Cascade(r TRect) {
	tileable := d.getTileableViews()
	count := len(tileable)
	
	if count == 0 {
		return
	}
	
	// Check if there's enough space
	lastView := tileable[count-1]
	min, _ := lastView.SizeLimits()
	if min.X > r.B.X-r.A.X-count+1 || min.Y > r.B.Y-r.A.Y-count+1 {
		d.TileError()
		return
	}
	
	// Cascade the windows
	d.Lock()
	defer d.Unlock()
	
	for i, view := range tileable {
		offset := count - i - 1
		newBounds := TRect{
			A: TPoint{X: r.A.X + offset, Y: r.A.Y + offset},
			B: r.B,
		}
		view.Locate(newBounds)
	}
}

// Tile arranges all tileable windows in a tiled pattern
func (d *TDeskTop) Tile(r TRect) {
	tileable := d.getTileableViews()
	count := len(tileable)
	
	if count == 0 {
		return
	}
	
	// Calculate optimal grid dimensions
	cols, rows := d.mostEqualDivisors(count, d.TileColumnsFirst)
	
	// Check if tiles would be too small
	if (r.B.X-r.A.X)/cols == 0 || (r.B.Y-r.A.Y)/rows == 0 {
		d.TileError()
		return
	}
	
	// Tile the windows
	d.Lock()
	defer d.Unlock()
	
	leftOver := count % cols
	regularCols := cols - leftOver
	
	for i, view := range tileable {
		tileRect := d.calcTileRect(i, r, cols, rows, regularCols, leftOver)
		view.Locate(tileRect)
	}
}

// TileError is called when tiling fails due to insufficient space
func (d *TDeskTop) TileError() {
	// Override in derived classes to provide user feedback
}

// ShutDown performs cleanup when the desktop is destroyed
func (d *TDeskTop) ShutDown() {
	d.Background = nil
	d.shutDownHelper(d)
}


// Draw implements TView interface
func (d *TDeskTop) Draw() {
	LogDebug("TDeskTop.Draw: Called, exposed=%v, visible=%v", d.GetState(SfExposed), d.GetState(SfVisible))
	d.drawHelper(d)
}

// getTileableViews returns a slice of all tileable views in the desktop
func (d *TDeskTop) getTileableViews() []TView {
	var tileable []TView
	
	d.ForEach(func(view TView) {
		if view != d.Background && 
		   (view.GetOptions()&OfTileable) != 0 && 
		   view.GetState(SfVisible) {
			tileable = append(tileable, view)
		}
	})
	
	return tileable
}

// mostEqualDivisors finds the most equal divisors for tiling
func (d *TDeskTop) mostEqualDivisors(n int, favorY bool) (x, y int) {
	// Find the square root (or closest divisor)
	i := d.iSqr(n)
	
	// Adjust to find exact divisor
	if n%i != 0 {
		if n%(i+1) == 0 {
			i++
		}
	}
	
	// Ensure i is the larger divisor
	if i < n/i {
		i = n / i
	}
	
	if favorY {
		x = n / i
		y = i
	} else {
		y = n / i
		x = i
	}
	
	return x, y
}

// iSqr approximates the integer square root
func (d *TDeskTop) iSqr(n int) int {
	if n <= 0 {
		return 0
	}
	
	res1 := 2
	res2 := n / res1
	
	for abs(res1-res2) > 1 {
		res1 = (res1 + res2) / 2
		res2 = n / res1
	}
	
	if res1 < res2 {
		return res1
	}
	return res2
}

// calcTileRect calculates the rectangle for a tile at the given position
func (d *TDeskTop) calcTileRect(pos int, r TRect, cols, rows, regularCols, leftOver int) TRect {
	var x, y int
	regularTiles := regularCols * rows
	
	if pos < regularTiles {
		// Regular tiles
		x = pos / rows
		y = pos % rows
	} else {
		// Tiles in columns with extra row
		adjustedPos := pos - regularTiles
		x = adjustedPos/(rows+1) + regularCols
		y = adjustedPos % (rows + 1)
	}
	
	// Calculate the actual rectangle
	rect := TRect{}
	rect.A.X = d.dividerLoc(r.A.X, r.B.X, cols, x)
	rect.B.X = d.dividerLoc(r.A.X, r.B.X, cols, x+1)
	
	if pos >= regularTiles {
		// Extra row in this column
		rect.A.Y = d.dividerLoc(r.A.Y, r.B.Y, rows+1, y)
		rect.B.Y = d.dividerLoc(r.A.Y, r.B.Y, rows+1, y+1)
	} else {
		// Regular row
		rect.A.Y = d.dividerLoc(r.A.Y, r.B.Y, rows, y)
		rect.B.Y = d.dividerLoc(r.A.Y, r.B.Y, rows, y+1)
	}
	
	return rect
}

// dividerLoc calculates divider location for tiling
func (d *TDeskTop) dividerLoc(lo, hi, num, pos int) int {
	return lo + (hi-lo)*pos/num
}

// abs returns the absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}