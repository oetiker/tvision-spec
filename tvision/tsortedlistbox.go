package tvision

import "sort"

// TSortedListBox is a list box that keeps its items sorted
type TSortedListBox struct {
	*TListBox
	searchStr   string
	searchPos   int
	compareFunc func(a, b string) int // Comparison function for sorting
}

// NewTSortedListBox creates a new sorted list box
func NewTSortedListBox(bounds TRect, numCols int, scrollBar *TScrollBar) *TSortedListBox {
	s := &TSortedListBox{
		TListBox: NewTListBox(bounds, numCols, scrollBar),
	}
	// No Self pointer needed!
	
	// Default comparison function (case-insensitive alphabetical)
	s.compareFunc = func(a, b string) int {
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	}
	
	return s
}

// SetCompareFunc sets a custom comparison function for sorting
func (s *TSortedListBox) SetCompareFunc(f func(a, b string) int) {
	s.compareFunc = f
	s.sortItems()
}

// Insert adds a new item to the list in sorted order
func (s *TSortedListBox) Insert(item string) int {
	// Find the correct position to insert
	pos := s.findInsertPosition(item)
	
	// Insert at the correct position in the collection
	s.Items.AtInsert(pos, item)
	
	// Update the range
	s.SetRange(s.Items.GetCount())
	
	// Return the position where it was inserted
	return pos
}

// findInsertPosition finds where to insert an item to maintain sort order
func (s *TSortedListBox) findInsertPosition(item string) int {
	count := s.Items.GetCount()
	
	// Binary search for the correct position
	pos := sort.Search(count, func(i int) bool {
		existing := s.Items.At(i)
		if str, ok := existing.(string); ok {
			return s.compareFunc(str, item) >= 0
		}
		return false
	})
	return pos
}

// sortItems sorts all items in the list
func (s *TSortedListBox) sortItems() {
	if s.compareFunc == nil || s.Items == nil {
		return
	}
	
	// Extract all items
	count := s.Items.GetCount()
	items := make([]string, 0, count)
	for i := 0; i < count; i++ {
		if str, ok := s.Items.At(i).(string); ok {
			items = append(items, str)
		}
	}
	
	// Sort the items
	sort.Slice(items, func(i, j int) bool {
		return s.compareFunc(items[i], items[j]) < 0
	})
	
	// Clear and re-insert in sorted order
	s.Items.RemoveAll()
	for _, item := range items {
		s.Items.Insert(item)
	}
	
	// Update range and redraw
	s.SetRange(s.Items.GetCount())
	s.DrawView()
}

// SetList sets the entire list and sorts it
func (s *TSortedListBox) SetList(items []string) {
	// Clear the collection
	s.Items.RemoveAll()
	
	// Add all items
	for _, item := range items {
		s.Items.Insert(item)
	}
	
	// Sort all items
	s.sortItems()
}

// HandleEvent handles events for the sorted list box
func (s *TSortedListBox) handleEventViewHelper(actual TView, event *TEvent) bool {
	// Handle incremental search
	if event.What == EvKeyDown {
		key := event.KeyDown
		
		// Check if it's a printable character
		if key.CharCode >= 32 && key.CharCode < 127 {
			// Add to search string
			s.searchStr += string(rune(key.CharCode))
			
			// Find matching item in collection
			count := s.Items.GetCount()
			for i := 0; i < count; i++ {
				if str, ok := s.Items.At(i).(string); ok {
					if len(str) >= len(s.searchStr) {
						// Case-insensitive prefix match
						match := true
						for j := 0; j < len(s.searchStr); j++ {
							if str[j] != s.searchStr[j] {
								match = false
								break
							}
						}
						if match {
							// Found a match, select it
							s.FocusItem(i)
							ClearEvent(event)
							return true
						}
					}
				}
			}
			
			// No match found, reset search
			s.searchStr = ""
		} else {
			// Non-printable character, reset search
			s.searchStr = ""
		}
	}
	
	// Let the base class handle the event
	return s.TListBox.handleEventViewHelper(actual, event)
}

// Remove removes an item from the sorted list
func (s *TSortedListBox) Remove(index int) {
	count := s.Items.GetCount()
	if index < 0 || index >= count {
		return
	}
	
	s.Items.AtRemove(index)
	s.SetRange(s.Items.GetCount())
	
	// Adjust focus if needed
	newCount := s.Items.GetCount()
	if s.Focused >= newCount && newCount > 0 {
		s.FocusItem(newCount - 1)
	}
}