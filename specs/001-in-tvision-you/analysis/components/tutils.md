# TUtils Component Analysis

## Overview

The `tutils.go` file provides essential utility functions for the TVision Go port, including coordinate transformations, hotkey processing, character case operations, and mathematical helpers. These utilities support core TVision functionality across all components.

## Component Structure

### Coordinate Transformation Functions

#### MakeLocal and MakeGlobal
```go
func MakeLocal(global, origin TPoint) TPoint {
    return TPoint{
        X: global.X - origin.X,
        Y: global.Y - origin.Y,
    }
}

func MakeGlobal(local, origin TPoint) TPoint {
    return TPoint{
        X: local.X + origin.X,
        Y: local.Y + origin.Y,
    }
}
```

**Purpose**: Convert between global screen coordinates and local view coordinates
- **MakeLocal**: Transforms global screen position to view-relative position
- **MakeGlobal**: Transforms view-relative position to global screen position
- Essential for event handling and drawing operations

### Hotkey Processing Functions

#### HotKey Function
```go
func HotKey(s string) uint16 {
    idx := strings.Index(s, "~")
    if idx >= 0 && idx < len(s)-1 {
        nextIdx := idx + 1
        if nextIdx < len(s) && s[nextIdx] != '~' {
            ch := unicode.ToUpper(rune(s[nextIdx]))
            return uint16(ch)
        }
    }
    return 0
}
```

**Purpose**: Extracts hotkey character from menu/button text
- Processes tilde (~) markers in strings (e.g., "~F~ile" → 'F')
- Returns uppercase Unicode character
- Handles escape sequences (~~)

#### GetAltCode Function
```go
func GetAltCode(c uint16) uint32 {
    // Convert to uppercase
    if c >= 'a' && c <= 'z' {
        c = c - 'a' + 'A'
    }

    // Map characters to their Alt key codes
    switch c {
    case 'A': return KbAltA
    case 'B': return KbAltB
    // ... complete mapping
    case '0': return KbAlt0
    case '-': return KbAltMinus
    case '=': return KbAltEqual
    case ' ': return KbAltSpace
    }
    return 0
}
```

**Purpose**: Maps characters to Alt+key combinations
- Converts character to corresponding Alt+key keycode
- Supports letters, numbers, and common symbols
- Returns 0 for unmapped characters

### Character Case Functions

#### UpCase and LowCase
```go
func UpCase(ch byte) byte {
    if ch >= 'a' && ch <= 'z' {
        return ch - 'a' + 'A'
    }
    return ch
}

func LowCase(ch byte) byte {
    if ch >= 'A' && ch <= 'Z' {
        return ch - 'A' + 'a'
    }
    return ch
}
```

**Purpose**: ASCII-only case conversion
- Simple arithmetic-based case conversion
- Handles only ASCII letters
- Maintains compatibility with C++ behavior

### Mathematical Utility Functions

#### Min, Max, and Range
```go
func Min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

func Max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

func Range(val, min, max int) int {
    if val < min {
        return min
    }
    if val > max {
        return max
    }
    return val
}
```

**Purpose**: Basic mathematical operations
- **Min/Max**: Return minimum/maximum of two values
- **Range**: Clamps value between min and max bounds
- Used for bounds checking and constraint enforcement

## C++ Correspondence Analysis

### Utility Functions (util.h)

#### Coordinate Functions
C++ TVision doesn't have direct equivalents, but uses:
- View hierarchy for coordinate transformations
- Manual coordinate calculations in view operations
- Go implementation provides cleaner abstraction

#### Hotkey Processing
```cpp
char hotKey(const char *s) noexcept;
ushort getAltCode(char ch) noexcept;
```

**C++ Implementation**: Similar functionality but different approach
- Uses `char*` instead of Go strings
- Returns different types (`char` vs `uint16`)
- Relies on lookup tables for Alt code mapping

#### Mathematical Functions
```cpp
inline constexpr int min(int a, int b) {
    return a < b ? a : b;
}
inline constexpr int max(int a, int b) {
    return a > b ? a : b;
}
```

**C++ Features**:
- Template-based for type genericity
- `constexpr` for compile-time evaluation
- More sophisticated type system support

### Implementation Differences

#### String Processing
- **C++**: Null-terminated `char*` strings
- **Go**: Native string type with Unicode support
- Go approach is safer and more capable

#### Character Handling
- **C++**: Single-byte character processing
- **Go**: Unicode-aware with proper rune handling
- Go implementation more internationalization-friendly

#### Memory Safety
- **C++**: Manual bounds checking required
- **Go**: Built-in bounds checking and memory safety
- Go eliminates buffer overflow risks

## Design Philosophy

### Go-Idiomatic Adaptations

#### String Handling
```go
func HotKey(s string) uint16 {
    idx := strings.Index(s, "~")
    // Uses Go's strings package for safe operations
}
```

**Benefits**:
- UTF-8 string support
- Built-in safety checks
- No memory management concerns

#### Unicode Support
```go
ch := unicode.ToUpper(rune(s[nextIdx]))
return uint16(ch)
```

**Features**:
- Full Unicode case conversion
- Proper character classification
- International character support

#### Type Safety
- Functions use appropriate Go types (`int`, `uint16`, `uint32`)
- No unsafe pointer operations
- Compile-time type checking

### Functional Patterns

#### Pure Functions
All utility functions are pure (no side effects):
- Deterministic results for same inputs
- Thread-safe by design
- Easy to test and reason about

#### Error Handling
```go
func HotKey(s string) uint16 {
    if idx >= 0 && idx < len(s)-1 {
        // Safe bounds checking
        return uint16(ch)
    }
    return 0  // Safe default
}
```

**Strategy**:
- Returns zero values for invalid inputs
- No exceptions or error returns needed
- Defensive programming approach

## Key Features

### Coordinate System Support
- Seamless conversion between coordinate spaces
- Supports nested view hierarchies
- Essential for event handling and drawing

### Menu System Integration
- Hotkey extraction from menu text
- Alt+key code generation
- Keyboard shortcut processing

### Internationalization Ready
- Unicode-aware string processing
- Proper character classification
- Extensible for different locales

### Mathematical Operations
- Safe bounds checking
- Integer overflow protection
- Consistent behavior across platforms

## Inconsistencies and Concerns

### 1. Limited Character Set Support
```go
func UpCase(ch byte) byte {
    if ch >= 'a' && ch <= 'z' {
        return ch - 'a' + 'A'
    }
    return ch
}
```

**Issues**:
- Only handles ASCII characters
- Ignores Unicode case conversion rules
- Inconsistent with Go's unicode package

### 2. Mixed Unicode/ASCII Handling
- `HotKey()` uses Unicode-aware conversion
- `UpCase()/LowCase()` use ASCII-only conversion
- Inconsistent character handling strategy

### 3. Hardcoded Alt Key Mapping
```go
switch c {
case 'A': return KbAltA
case 'B': return KbAltB
// ... 78 more lines
}
```

**Problems**:
- Large switch statement (could use lookup table)
- Difficult to maintain
- No runtime configurability

### 4. No Error Information
Functions return zero values on error but don't indicate why:
- `HotKey()` returns 0 for invalid strings
- `GetAltCode()` returns 0 for unmapped characters
- No way to distinguish between "no hotkey" and "error"

### 5. Type Inconsistencies
- `HotKey()` returns `uint16`
- `GetAltCode()` takes `uint16` but key codes are `uint32`
- Type conversions needed at call sites

## Recommendations

### 1. Modernize Character Handling
```go
func UpCase(ch rune) rune {
    return unicode.ToUpper(ch)
}

func LowCase(ch rune) rune {
    return unicode.ToLower(ch)
}
```

**Benefits**:
- Full Unicode support
- Consistent with Go standard library
- Better internationalization

### 2. Optimize Alt Code Mapping
```go
var altCodeMap = map[rune]uint32{
    'A': KbAltA, 'B': KbAltB, // ...
}

func GetAltCode(c uint16) uint32 {
    return altCodeMap[unicode.ToUpper(rune(c))]
}
```

**Improvements**:
- More maintainable
- Better performance for sparse lookups
- Runtime configurability possible

### 3. Improve Error Handling
```go
func HotKey(s string) (uint16, bool) {
    // Return character and success flag
}
```

**Benefits**:
- Distinguishes between "no hotkey" and "error"
- More idiomatic Go error handling
- Better debugging capabilities

### 4. Standardize Types
- Use `rune` for character operations
- Use `uint32` consistently for key codes
- Minimize type conversions

### 5. Add Documentation
- Document Unicode vs ASCII behavior
- Explain coordinate system conventions
- Provide usage examples

## Integration Points

### With Menu System
- Hotkey extraction for menu items
- Alt+key shortcut generation
- Menu navigation support

### With Event System
- Coordinate transformations for mouse events
- Key code processing for keyboard events
- Event routing calculations

### With Drawing System
- Global to local coordinate mapping
- Clipping rectangle calculations
- View hierarchy navigation

### With Input Components
- Character case conversion for text input
- Bounds checking for cursor positioning
- Input validation and normalization

## Performance Considerations

### String Processing
- `strings.Index()` is efficient for short strings
- Unicode operations may have overhead
- Consider caching for frequently processed strings

### Switch Statements vs Maps
- Switch statements compile to jump tables
- Maps have runtime overhead but are more flexible
- Current approach is probably optimal for fixed mappings

### Coordinate Calculations
- Simple arithmetic operations
- No performance concerns
- Could be inlined by compiler

## Testing Considerations

### Unit Testing
- Test all edge cases for coordinate conversion
- Verify hotkey extraction with various string formats
- Check case conversion with international characters

### Integration Testing
- Test coordinate transformations with nested views
- Verify hotkey processing in actual menus
- Check Alt+key generation with keyboard system

### Performance Testing
- Measure hotkey extraction performance
- Profile Alt code mapping overhead
- Test coordinate calculation efficiency

## Future Enhancements

### Internationalization
- Support for non-ASCII hotkeys
- Locale-specific case conversion
- Right-to-left text processing

### Configuration
- Runtime-configurable Alt key mappings
- Customizable hotkey markers
- Platform-specific adaptations

### Error Handling
- Better error reporting
- Validation functions
- Debug mode support

This utility component provides essential foundation functionality for TVision while maintaining compatibility with C++ behavior. The Go implementation offers improved safety and Unicode support, though some areas could benefit from modernization to fully embrace Go idioms.