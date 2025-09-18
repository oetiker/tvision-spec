# TSortedListBox Analysis

## Component Overview

TSortedListBox extends TListBox to provide automatic sorting functionality with incremental search capabilities. It maintains items in sorted order and supports sophisticated keyboard-driven item location.

## Go Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/tvision/tsortedlistbox.go`

### Structure and Design
- **Type**: `TSortedListBox` struct with pointer embedding of `TListBox`
- **Key Fields**:
  - `*TListBox`: Embedded pointer for inheritance
  - `searchStr string`: Current incremental search string
  - `searchPos int`: Search position tracking
  - `compareFunc func(a, b string) int`: Custom comparison function

### Sorting Implementation
- **Sort Algorithm**: Uses Go's `sort.Slice()` with custom comparison
- **Insertion Strategy**: Binary search with `sort.Search()` for optimal insertion
- **Comparison Function**: Pluggable comparison via `SetCompareFunc()`
- **Default Sorting**: Case-sensitive alphabetical ordering

### Collection Operations
- **Sorted Insert**: `Insert()` maintains order during insertion
- **Bulk Operations**: `SetList()` sorts entire collection
- **Item Removal**: `Remove()` with focus adjustment
- **Re-sorting**: `sortItems()` for complete re-ordering

### Search Functionality
- **Incremental Search**: Character-by-character prefix matching
- **Search State**: Maintains current search string and position
- **Case Sensitivity**: Current implementation uses exact character matching
- **Auto-reset**: Search resets on non-printable characters

### Event Handling
- **Character Input**: Captures printable characters (ASCII 32-126)
- **Search Logic**: Prefix matching with immediate focus change
- **Event Delegation**: Falls back to TListBox for other events
- **Search Reset**: Automatic reset on navigation/non-search keys

### Binary Search Integration
- **Insertion Point**: Uses `sort.Search()` for O(log n) insertion
- **Order Maintenance**: Ensures sort order is preserved
- **Performance**: Efficient even for large collections
- **Type Safety**: String type assertions with fallback

## C++ Implementation Analysis

### File: `/scratch/oetiker/tvision-spec/cpp-source/source/tvision/stddlg.cpp` (lines 94-213)
### Header: `/scratch/oetiker/tvision-spec/cpp-source/include/tvision/stddlg.h` (lines 194-219)

### Structure and Design
- **Type**: `TSortedListBox` class inheriting from `TListBox`
- **Key Fields**:
  - `shiftState uchar`: Keyboard shift state tracking
  - `searchPos short`: Current search position in item text
- **Collection Type**: Works with `TSortedCollection*` instead of `TCollection*`

### Sorting Implementation
- **Collection-based**: Relies on `TSortedCollection` for automatic sorting
- **No Manual Sorting**: Collection maintains order internally
- **Key-based**: Uses `getKey()` method for item comparison keys
- **Search Integration**: Uses collection's `search()` method

### Advanced Search Features
- **Character-level Search**: Searches within item text, not just prefixes
- **Backspace Support**: Can delete characters from search string
- **Position Tracking**: Maintains cursor position within search text
- **Dot Navigation**: Special handling for '.' character (file extensions)
- **Partial Matching**: Supports partial string matches

### Sophisticated Event Handling
- **Key State Tracking**: Records shift/control states during search
- **Search Persistence**: Maintains search across focus changes
- **String Comparison**: Uses case-insensitive `strnicmp()`
- **Cursor Management**: Updates cursor position during search
- **Character Echo**: Shows current search position visually

### Collection Integration
- **TSortedCollection**: Specialized collection type for sorted data
- **Key Extraction**: Virtual `getKey()` method for comparison keys
- **Search Method**: Collection provides optimized search functionality
- **Automatic Ordering**: Collection maintains sort order transparently

### Memory and State Management
- **Search Buffers**: Fixed-size character buffers (256 bytes)
- **State Persistence**: Maintains search state across events
- **Focus Integration**: Resets search on focus/selection changes
- **Streaming Support**: Proper serialization with state reset

## Key Differences

### 1. **Sorting Architecture**
- **Go**: Manual sorting with pluggable comparison functions
- **C++**: Collection-based automatic sorting with TSortedCollection

### 2. **Search Sophistication**
- **Go**: Simple prefix-only incremental search
- **C++**: Advanced character-level search with backspace/editing

### 3. **Collection Integration**
- **Go**: Uses regular TCollection with manual sorting
- **C++**: Requires specialized TSortedCollection

### 4. **Search State Management**
- **Go**: Simple string accumulation
- **C++**: Complex state with position tracking and editing

### 5. **Performance Strategy**
- **Go**: Binary search for insertion, manual sorting
- **C++**: Collection-optimized search with native ordering

### 6. **Customization**
- **Go**: Fully customizable comparison functions
- **C++**: Collection-defined sorting with key extraction

## Consistency Issues

### 1. **Search Feature Gap**
- Go has basic prefix search only
- C++ has sophisticated editable search
- **Impact**: User experience significantly different

### 2. **Collection Architecture**
- Go uses manual sorting approach
- C++ requires specialized collection type
- **Impact**: Different data structure requirements

### 3. **Customization Level**
- Go allows custom comparison functions
- C++ sorting is collection-determined
- **Impact**: Different flexibility levels

### 4. **Performance Characteristics**
- Go uses efficient binary search for insertion
- C++ relies on collection's internal optimization
- **Impact**: Different performance profiles

### 5. **Event Handling Complexity**
- Go has simple character capture
- C++ has complex state machine for search
- **Impact**: Different behavior and capabilities

## Advanced Features Analysis

### C++ Advanced Search Features Missing in Go:
1. **Backspace Editing**: Can remove characters from search
2. **Character Position**: Shows exact cursor position in search
3. **Dot Navigation**: Special file extension handling
4. **State Persistence**: Maintains search across events
5. **Visual Feedback**: Cursor positioning shows search progress

### Go Features Missing in C++:
1. **Custom Comparison**: Pluggable sort algorithms
2. **Type Safety**: Runtime type checking with assertions
3. **Modern API**: Clean insert/remove operations
4. **Bulk Operations**: Efficient set/clear operations

## Performance Considerations

### 1. **Insertion Performance**
- **Go**: O(log n) binary search + O(n) insertion
- **C++**: Collection-optimized (typically O(log n))

### 2. **Search Performance**
- **Go**: O(n) linear scan for prefix matching
- **C++**: O(log n) collection search

### 3. **Memory Management**
- **Go**: Dynamic string handling with GC
- **C++**: Fixed buffers with manual management

## Recommendations

### 1. **Enhance Go Search**
- Add backspace support for search editing
- Implement character-level position tracking
- Add visual cursor feedback during search
- Support search state persistence

### 2. **Improve C++ Flexibility**
- Add support for custom comparison functions
- Provide modern item manipulation API
- Consider template-based approach for type safety

### 3. **Standardize Search Behavior**
- Define consistent search semantics
- Ensure both implementations support same features
- Document search behavior clearly

### 4. **Performance Optimization**
- Optimize Go's linear search with indexing
- Consider search result caching
- Balance memory vs. speed trade-offs

## Impact Assessment

**Critical**: Search functionality differences significantly impact user experience
**High**: Collection architecture differences affect data structure design
**Medium**: Performance characteristics may impact large dataset handling
**Medium**: Customization differences affect application flexibility

The TSortedListBox represents a sophisticated component where the C++ implementation has significantly more advanced search capabilities, while the Go implementation offers better architectural flexibility and type safety.