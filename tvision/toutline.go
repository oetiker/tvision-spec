package tvision

// TNode represents a node in an outline/tree structure
type TNode struct {
	Next      *TNode // Next sibling
	Text      string // Node text
	ChildList *TNode // First child
	Expanded  bool   // Whether node is expanded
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

// drawHelper renders the outline
func (ov *TOutlineViewer) drawHelper(actual TView) {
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
	root := ov.GetRootNode()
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
			if ov.HasChildNodes(node) {
				if ov.IsNodeExpanded(node) {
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
		text := ov.GetNodeText(node)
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
	if ov.IsNodeExpanded(node) && ov.HasChildNodes(node) {
		child := ov.GetChildNode(node, 0)
		newLines := lines
		if node.Next != nil {
			newLines |= (1 << uint(level))
		}

		for i := 0; child != nil; i++ {
			ov.drawNode(child, level+1, position, newLines, normal, selected, focused)
			child = ov.GetNextNode(child)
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
		InfoInt: i,
	}
	ev := TEvent{
		What:    EvBroadcast,
		Message: message,
	}
	if ov.owner != nil {
		ov.owner.HandleEvent(&ev)
	}
}

// handleEventHelper processes outline events
func (ov *TOutlineViewer) handleEventViewHelper(actual TView, event *TEvent) bool {
	if ov.TScroller.HandleEvent(event) {
		return true
	}

	switch event.What {
	case EvKeyDown:
		switch event.KeyDown.KeyCode {
		case KbUp:
			if ov.Foc > 0 {
				ov.Focused(ov.Foc - 1)
				ov.DrawView()
				ClearEvent(event)
				return true
			}

		case KbDown:
			ov.Focused(ov.Foc + 1)
			ov.DrawView()
			ClearEvent(event)
			return true

		case KbLeft:
			// Collapse node or move to parent
			node := ov.GetNodeAt(ov.Foc)
			if node != nil && ov.IsNodeExpanded(node) && ov.HasChildNodes(node) {
				ov.AdjustNode(node, false)
				ov.DrawView()
				ClearEvent(event)
				return true
			}

		case KbRight:
			// Expand node
			node := ov.GetNodeAt(ov.Foc)
			if node != nil && !ov.IsNodeExpanded(node) && ov.HasChildNodes(node) {
				ov.AdjustNode(node, true)
				ov.DrawView()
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
			node := ov.GetNodeAt(ov.Foc)
			if node != nil && !ov.IsNodeExpanded(node) && ov.HasChildNodes(node) {
				ov.AdjustNode(node, true)
				ov.DrawView()
				ClearEvent(event)
				return true
			}

		case '-':
			// Collapse current node
			node := ov.GetNodeAt(ov.Foc)
			if node != nil && ov.IsNodeExpanded(node) && ov.HasChildNodes(node) {
				ov.AdjustNode(node, false)
				ov.DrawView()
				ClearEvent(event)
				return true
			}

		case '*':
			// Expand all
			ov.ExpandAll(ov.GetRootNode())
			ov.DrawView()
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
			ov.DrawView()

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

	if ov.HasChildNodes(node) {
		ov.AdjustNode(node, true)
		child := ov.GetChildNode(node, 0)
		for i := 0; child != nil; i++ {
			ov.ExpandAll(child)
			child = ov.GetNextNode(child)
		}
	}

	if node.Next != nil {
		ov.ExpandAll(node.Next)
	}
}

// Update updates the outline display
func (ov *TOutlineViewer) Update() {
	ov.DrawView()
}

func (ov *TOutlineViewer) GetRootNode() *TNode                    { return nil }
func (ov *TOutlineViewer) GetNextNode(node *TNode) *TNode         { return nil }
func (ov *TOutlineViewer) GetChildNode(node *TNode, i int) *TNode { return nil }
func (ov *TOutlineViewer) GetNumChildNodes(node *TNode) int       { return 0 }
func (ov *TOutlineViewer) GetNodeAt(i int) *TNode                 { return nil }
func (ov *TOutlineViewer) GetNodeText(node *TNode) string         { return "" }
func (ov *TOutlineViewer) HasChildNodes(node *TNode) bool         { return false }
func (ov *TOutlineViewer) IsNodeExpanded(node *TNode) bool        { return false }
func (ov *TOutlineViewer) AdjustNode(node *TNode, expand bool)    {}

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

// AdjustNode expands or collapses a node
func (o *TOutline) AdjustNode(node *TNode, expand bool) {
	if node != nil {
		node.Expanded = expand
	}
}

// GetRootNode returns the root node
func (o *TOutline) GetRootNode() *TNode {
	return o.Root
}

// GetNextNode returns the next sibling
func (o *TOutline) GetNextNode(node *TNode) *TNode {
	if node != nil {
		return node.Next
	}
	return nil
}

// GetChildNode returns the i-th child
func (o *TOutline) GetChildNode(node *TNode, i int) *TNode {
	if node == nil {
		return nil
	}

	child := node.ChildList
	for j := 0; child != nil && j < i; j++ {
		child = child.Next
	}
	return child
}

// GetNumChildNodes returns the number of children
func (o *TOutline) GetNumChildNodes(node *TNode) int {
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

// GetNodeAt returns the node at the given position
func (o *TOutline) GetNodeAt(i int) *TNode {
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
	if o.IsNodeExpanded(node) && o.HasChildNodes(node) {
		child := o.GetChildNode(node, 0)
		for child != nil {
			result := o.findNode(child, position, target)
			if result != nil {
				return result
			}
			child = o.GetNextNode(child)
		}
	}

	return nil
}

// GetNodeText returns the node text
func (o *TOutline) GetNodeText(node *TNode) string {
	if node != nil {
		return node.Text
	}
	return ""
}

// HasChildNodes returns whether a node has children
func (o *TOutline) HasChildNodes(node *TNode) bool {
	return node != nil && node.ChildList != nil
}

// IsNodeExpanded returns whether a node is expanded
func (o *TOutline) IsNodeExpanded(node *TNode) bool {
	return node != nil && node.Expanded
}
