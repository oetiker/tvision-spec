package tvision

// TNode represents a node in an outline/tree structure
type TNode struct {
	Next      *TNode  // Next sibling
	Text      string  // Node text
	ChildList *TNode  // First child
	Expanded  bool    // Whether node is expanded
}

// NewTNode creates a new node
func NewTNode(text string) *TNode {
	return &TNode{
		Text:     text,
		Expanded: true,
	}
}

// NewTNodeWithChildren creates a new node with children and siblings
func NewTNodeWithChildren(text string, children *TNode, next *TNode, expanded bool) *TNode {
	return &TNode{
		Text:      text,
		ChildList: children,
		Next:      next,
		Expanded:  expanded,
	}
}

// Outline viewer flags
const (
	OvExpanded = 0x01 // Node is expanded
	OvChildren = 0x02 // Node has children
	OvLast     = 0x04 // Node is last in its level
)

// Outline commands
const (
	CmOutlineItemSelected = 301
)

// TOutlineViewer is the base class for outline/tree viewers
type TOutlineViewer struct {
	*TScroller
	Foc int // Focused item index
}

// NewTOutlineViewer creates a new outline viewer
func NewTOutlineViewer(bounds TRect, hScrollBar, vScrollBar *TScrollBar) *TOutlineViewer {
	ov := &TOutlineViewer{
		TScroller: NewTScroller(bounds, hScrollBar, vScrollBar),
		Foc:       0,
	}
	
	// Set grow mode for outline viewer
	ov.growMode = GfGrowHiX | GfGrowHiY
	
	// No Self pointer needed!
	
	return ov
}

// TOutlineVisitor is a callback function for traversing nodes
type TOutlineVisitor func(ov *TOutlineViewer, node *TNode, level, position int, lines uint32, flags uint16, arg interface{}) bool

// Draw renders the outline
func (ov *TOutlineViewer) Draw() {
	// Get colors from theme
	normalColor := GetThemeColor(ThemeOutlineNormal)
	selectedColor := GetThemeColor(ThemeOutlineSelected)
	focusedColor := GetThemeColor(ThemeOutlineFocused)
	
	// Clear the view
	for y := 0; y < ov.size.Y; y++ {
		buf := NewTDrawBuffer(ov.size.X)
		buf.MoveChar(0, ' ', normalColor, ov.size.X)
		ov.WriteBuf(0, y, ov.size.X, 1, buf)
	}
	
	// Draw the outline nodes
	root := ov.GetRoot()
	if root == nil {
		return
	}
	
	// Traverse and draw visible nodes
	position := 0
	ov.drawNode(root, 0, &position, 0, normalColor, selectedColor, focusedColor)
}

// drawNode recursively draws nodes
func (ov *TOutlineViewer) drawNode(node *TNode, level int, position *int, lines uint32, normal, selected, focused TColorAttr) {
	if node == nil || *position-ov.Delta.Y >= ov.size.Y {
		return
	}
	
	// Calculate screen position
	screenY := *position - ov.Delta.Y
	
	// Draw this node if visible
	if screenY >= 0 && screenY < ov.size.Y {
		// Prepare the line buffer
		buf := NewTDrawBuffer(ov.size.X)
		
		// Determine color first
		var attr TColorAttr
		if *position == ov.Foc {
			if ov.GetState(SfFocused) {
				attr = focused
			} else {
				attr = selected
			}
		} else {
			attr = normal
		}
		
		// Fill with spaces
		buf.MoveChar(0, ' ', attr, ov.size.X)
		
		// Draw tree lines and expansion indicator
		x := 0
		for i := 0; i < level && x < ov.size.X; i++ {
			if i == level-1 {
				if node.Next != nil {
					buf.MoveChar(x, '|', attr, 1) // Tree branch
				} else {
					buf.MoveChar(x, '\\', attr, 1) // Last item
				}
			} else if (lines & (1 << uint(i))) != 0 {
				buf.MoveChar(x, '|', attr, 1) // Vertical line
			}
			x++
			if x < ov.size.X {
				x++ // Space between lines
			}
		}
		
		// Draw expansion indicator
		if x < ov.size.X {
			if ov.HasChildren(node) {
				if ov.IsExpanded(node) {
					buf.MoveChar(x, '-', attr, 1) // Expanded
				} else {
					buf.MoveChar(x, '+', attr, 1) // Collapsed
				}
			} else {
				buf.MoveChar(x, '-', attr, 1) // No children
			}
			x++
		}
		
		// Add space
		if x < ov.size.X {
			x++
		}
		
		// Draw node text
		text := ov.GetText(node)
		if x < ov.size.X {
			// Truncate text if needed
			maxLen := ov.size.X - x
			runes := []rune(text)
			if len(runes) > maxLen {
				text = string(runes[:maxLen])
			}
			buf.MoveStr(x, text, attr)
		}
		
		// Write the line
		ov.WriteLine(0, screenY, ov.size.X, 1, buf, attr)
	}
	
	*position++
	
	// Draw children if expanded
	if ov.IsExpanded(node) && ov.HasChildren(node) {
		child := ov.GetChild(node, 0)
		newLines := lines
		if node.Next != nil {
			newLines |= (1 << uint(level))
		}
		
		for i := 0; child != nil; i++ {
			ov.drawNode(child, level+1, position, newLines, normal, selected, focused)
			child = ov.GetNext(child)
		}
	}
}

// WriteLine writes a line with a specific color
func (ov *TOutlineViewer) WriteLine(x, y, w, h int, buf *TDrawBuffer, color TColorAttr) {
	// Simple implementation - override in actual implementation
	ov.WriteBuf(x, y, w, h, buf)
}

// Focused is called when an item is focused
func (ov *TOutlineViewer) Focused(i int) {
	ov.Foc = i
}

// IsSelected returns whether an item is selected
func (ov *TOutlineViewer) IsSelected(i int) bool {
	return i == ov.Foc
}

// Selected is called when an item is selected
func (ov *TOutlineViewer) Selected(i int) {
	// Send selection message
	message := MessageEvent{
		Command: CmOutlineItemSelected,
		InfoInt: int16(i),
	}
	ev := TEvent{
		What:    EvBroadcast,
		Message: message,
	}
	if ov.owner != nil {
		ov.owner.HandleEvent(&ev)
	}
}

// HandleEvent processes outline events
func (ov *TOutlineViewer) HandleEvent(event *TEvent) bool {
	if ov.TScroller.HandleEvent(event) {
		return true
	}
	
	switch event.What {
	case EvKeyDown:
		switch event.KeyDown.KeyCode {
		case KbUp:
			if ov.Foc > 0 {
				ov.Focused(ov.Foc - 1)
				DrawView(ov)
				ClearEvent(event)
				return true
			}
			
		case KbDown:
			ov.Focused(ov.Foc + 1)
			DrawView(ov)
			ClearEvent(event)
			return true
			
		case KbLeft:
			// Collapse node or move to parent
			node := ov.GetNode(ov.Foc)
			if node != nil && ov.IsExpanded(node) && ov.HasChildren(node) {
				ov.Adjust(node, false)
				DrawView(ov)
				ClearEvent(event)
				return true
			}
			
		case KbRight:
			// Expand node
			node := ov.GetNode(ov.Foc)
			if node != nil && !ov.IsExpanded(node) && ov.HasChildren(node) {
				ov.Adjust(node, true)
				DrawView(ov)
				ClearEvent(event)
				return true
			}
			
		case KbEnter:
			// Select current item
			ov.Selected(ov.Foc)
			ClearEvent(event)
			return true
			
		case '+', '=':
			// Expand current node
			node := ov.GetNode(ov.Foc)
			if node != nil && !ov.IsExpanded(node) && ov.HasChildren(node) {
				ov.Adjust(node, true)
				DrawView(ov)
				ClearEvent(event)
				return true
			}
			
		case '-':
			// Collapse current node
			node := ov.GetNode(ov.Foc)
			if node != nil && ov.IsExpanded(node) && ov.HasChildren(node) {
				ov.Adjust(node, false)
				DrawView(ov)
				ClearEvent(event)
				return true
			}
			
		case '*':
			// Expand all
			ov.ExpandAll(ov.GetRoot())
			DrawView(ov)
			ClearEvent(event)
			return true
		}
		
	case EvMouseDown:
		// Handle mouse click on items
		local := ov.MakeLocal(event.Mouse.Where)
		if local.X >= 0 && local.X < ov.size.X &&
			local.Y >= 0 && local.Y < ov.size.Y {
			item := local.Y + ov.Delta.Y
			ov.Focused(item)
			DrawView(ov)
			
			// Check for double-click
			// Note: DoubleClick detection would be implemented in full version
			// if event.Mouse.DoubleClick {
			// 	ov.Selected(item)
			// }
			ClearEvent(event)
			return true
		}
	}
	return false
}

// ExpandAll expands all nodes recursively
func (ov *TOutlineViewer) ExpandAll(node *TNode) {
	if node == nil {
		return
	}
	
	if ov.HasChildren(node) {
		ov.Adjust(node, true)
		child := ov.GetChild(node, 0)
		for i := 0; child != nil; i++ {
			ov.ExpandAll(child)
			child = ov.GetNext(child)
		}
	}
	
	if node.Next != nil {
		ov.ExpandAll(node.Next)
	}
}

// Update updates the outline display
func (ov *TOutlineViewer) Update() {
	DrawView(ov)
}

func (ov *TOutlineViewer) GetRoot() *TNode                     { return nil }
func (ov *TOutlineViewer) GetNext(node *TNode) *TNode          { return nil }
func (ov *TOutlineViewer) GetChild(node *TNode, i int) *TNode  { return nil }
func (ov *TOutlineViewer) GetNumChildren(node *TNode) int      { return 0 }
func (ov *TOutlineViewer) GetNode(i int) *TNode                { return nil }
func (ov *TOutlineViewer) GetText(node *TNode) string          { return "" }
func (ov *TOutlineViewer) HasChildren(node *TNode) bool        { return false }
func (ov *TOutlineViewer) IsExpanded(node *TNode) bool         { return false }
func (ov *TOutlineViewer) Adjust(node *TNode, expand bool)     {}

// TOutline is a concrete outline implementation
type TOutline struct {
	*TOutlineViewer
	Root *TNode // Root node
}

// NewTOutline creates a new outline
func NewTOutline(bounds TRect, hScrollBar, vScrollBar *TScrollBar, root *TNode) *TOutline {
	o := &TOutline{
		TOutlineViewer: NewTOutlineViewer(bounds, hScrollBar, vScrollBar),
		Root:           root,
	}
	
	// No Self pointer needed!
	
	return o
}

// Adjust expands or collapses a node
func (o *TOutline) Adjust(node *TNode, expand bool) {
	if node != nil {
		node.Expanded = expand
	}
}

// GetRoot returns the root node
func (o *TOutline) GetRoot() *TNode {
	return o.Root
}

// GetNext returns the next sibling
func (o *TOutline) GetNext(node *TNode) *TNode {
	if node != nil {
		return node.Next
	}
	return nil
}

// GetChild returns the i-th child
func (o *TOutline) GetChild(node *TNode, i int) *TNode {
	if node == nil {
		return nil
	}
	
	child := node.ChildList
	for j := 0; child != nil && j < i; j++ {
		child = child.Next
	}
	return child
}

// GetNumChildren returns the number of children
func (o *TOutline) GetNumChildren(node *TNode) int {
	if node == nil {
		return 0
	}
	
	count := 0
	child := node.ChildList
	for child != nil {
		count++
		child = child.Next
	}
	return count
}

// GetNode returns the node at the given position
func (o *TOutline) GetNode(i int) *TNode {
	// Simple linear search - could be optimized
	position := 0
	return o.findNode(o.Root, &position, i)
}

// findNode recursively finds a node at position
func (o *TOutline) findNode(node *TNode, position *int, target int) *TNode {
	if node == nil {
		return nil
	}
	
	if *position == target {
		return node
	}
	
	*position++
	
	// Search children if expanded
	if o.IsExpanded(node) && o.HasChildren(node) {
		child := o.GetChild(node, 0)
		for child != nil {
			result := o.findNode(child, position, target)
			if result != nil {
				return result
			}
			child = o.GetNext(child)
		}
	}
	
	return nil
}

// GetText returns the node text
func (o *TOutline) GetText(node *TNode) string {
	if node != nil {
		return node.Text
	}
	return ""
}

// HasChildren returns whether a node has children
func (o *TOutline) HasChildren(node *TNode) bool {
	return node != nil && node.ChildList != nil
}

// IsExpanded returns whether a node is expanded
func (o *TOutline) IsExpanded(node *TNode) bool {
	return node != nil && node.Expanded
}