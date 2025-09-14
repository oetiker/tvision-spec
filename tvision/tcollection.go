package tvision

// TCollection represents a collection of items
type TCollection struct {
	items    []interface{}
	count    int
	limit    int
	delta    int
}

// NewTCollection creates a new collection
func NewTCollection(limit, delta int) *TCollection {
	if limit <= 0 {
		limit = 0
	}
	if delta <= 0 {
		delta = 5
	}
	
	return &TCollection{
		items: make([]interface{}, 0, limit),
		count: 0,
		limit: limit,
		delta: delta,
	}
}

// NewTCollectionWithItems creates a collection with initial items
func NewTCollectionWithItems(items []interface{}) *TCollection {
	c := &TCollection{
		items: make([]interface{}, len(items)),
		count: len(items),
		limit: len(items),
		delta: 5,
	}
	copy(c.items, items)
	return c
}

// GetCount returns the number of items in the collection
func (c *TCollection) GetCount() int {
	return c.count
}

// GetLimit returns the current capacity limit
func (c *TCollection) GetLimit() int {
	return c.limit
}

// GetDelta returns the growth delta
func (c *TCollection) GetDelta() int {
	return c.delta
}

// At returns the item at the specified index
func (c *TCollection) At(index int) interface{} {
	if index >= 0 && index < c.count {
		return c.items[index]
	}
	return nil
}

// AtPut replaces the item at the specified index
func (c *TCollection) AtPut(index int, item interface{}) {
	if index >= 0 && index < c.count {
		c.items[index] = item
	}
}

// IndexOf returns the index of the first occurrence of item
func (c *TCollection) IndexOf(item interface{}) int {
	for i := 0; i < c.count; i++ {
		if c.items[i] == item {
			return i
		}
	}
	return -1
}

// Insert inserts an item at the specified index
func (c *TCollection) Insert(item interface{}) int {
	index := c.count
	c.AtInsert(index, item)
	return index
}

// AtInsert inserts an item at the specified index
func (c *TCollection) AtInsert(index int, item interface{}) {
	if index < 0 {
		index = 0
	}
	if index > c.count {
		index = c.count
	}
	
	// Grow if needed
	if c.count >= c.limit {
		c.setLimit(c.limit + c.delta)
	}
	
	// Create new slice with space for the new item
	newItems := make([]interface{}, c.limit)
	
	// Copy items before index
	copy(newItems[:index], c.items[:index])
	
	// Insert new item
	newItems[index] = item
	
	// Copy items after index
	if index < c.count {
		copy(newItems[index+1:], c.items[index:c.count])
	}
	
	c.items = newItems
	c.count++
}

// Remove removes the item at the specified index
func (c *TCollection) Remove(item interface{}) {
	index := c.IndexOf(item)
	if index >= 0 {
		c.AtRemove(index)
	}
}

// AtRemove removes the item at the specified index
func (c *TCollection) AtRemove(index int) {
	if index >= 0 && index < c.count {
		// Shift items after index
		copy(c.items[index:], c.items[index+1:c.count])
		c.count--
		c.items[c.count] = nil // Clear reference
	}
}

// RemoveAll removes all items from the collection
func (c *TCollection) RemoveAll() {
	for i := 0; i < c.count; i++ {
		c.items[i] = nil
	}
	c.count = 0
}

// FreeAll removes and frees all items (in Go, just removes)
func (c *TCollection) FreeAll() {
	c.RemoveAll()
}

// Free removes and frees an item (in Go, just removes)
func (c *TCollection) Free(item interface{}) {
	c.Remove(item)
}

// AtFree removes and frees the item at index (in Go, just removes)
func (c *TCollection) AtFree(index int) {
	c.AtRemove(index)
}

// setLimit sets the capacity limit
func (c *TCollection) setLimit(newLimit int) {
	if newLimit < c.count {
		newLimit = c.count
	}
	
	if newLimit != c.limit {
		newItems := make([]interface{}, newLimit)
		copy(newItems, c.items[:c.count])
		c.items = newItems
		c.limit = newLimit
	}
}

// Pack removes unused capacity
func (c *TCollection) Pack() {
	c.setLimit(c.count)
}

// SetLimit sets a new capacity limit
func (c *TCollection) SetLimit(newLimit int) {
	c.setLimit(newLimit)
}

// FirstThat returns the first item that satisfies the test function
func (c *TCollection) FirstThat(test func(item interface{}) bool) interface{} {
	for i := 0; i < c.count; i++ {
		if test(c.items[i]) {
			return c.items[i]
		}
	}
	return nil
}

// LastThat returns the last item that satisfies the test function
func (c *TCollection) LastThat(test func(item interface{}) bool) interface{} {
	for i := c.count - 1; i >= 0; i-- {
		if test(c.items[i]) {
			return c.items[i]
		}
	}
	return nil
}

// ForEach executes action for each item
func (c *TCollection) ForEach(action func(item interface{})) {
	for i := 0; i < c.count; i++ {
		action(c.items[i])
	}
}

// ToSlice returns a slice containing all items
func (c *TCollection) ToSlice() []interface{} {
	result := make([]interface{}, c.count)
	copy(result, c.items[:c.count])
	return result
}

// TStringCollection represents a collection of strings
type TStringCollection struct {
	*TCollection
}

// NewTStringCollection creates a new string collection
func NewTStringCollection(limit, delta int) *TStringCollection {
	return &TStringCollection{
		TCollection: NewTCollection(limit, delta),
	}
}

// NewTStringCollectionWithItems creates a string collection with initial items
func NewTStringCollectionWithItems(items []string) *TStringCollection {
	// Convert strings to interface{}
	interfaceItems := make([]interface{}, len(items))
	for i, item := range items {
		interfaceItems[i] = item
	}
	
	return &TStringCollection{
		TCollection: NewTCollectionWithItems(interfaceItems),
	}
}

// AtString returns the string at the specified index
func (sc *TStringCollection) AtString(index int) string {
	item := sc.At(index)
	if s, ok := item.(string); ok {
		return s
	}
	return ""
}

// InsertString inserts a string
func (sc *TStringCollection) InsertString(s string) int {
	return sc.Insert(s)
}

// AtInsertString inserts a string at the specified index
func (sc *TStringCollection) AtInsertString(index int, s string) {
	sc.AtInsert(index, s)
}

// ToStringSlice returns a slice containing all strings
func (sc *TStringCollection) ToStringSlice() []string {
	result := make([]string, sc.count)
	for i := 0; i < sc.count; i++ {
		if s, ok := sc.items[i].(string); ok {
			result[i] = s
		}
	}
	return result
}