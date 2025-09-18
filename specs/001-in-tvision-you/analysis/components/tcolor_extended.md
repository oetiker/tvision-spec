# TColor Extended - Modern Color Support System

## Overview
The `tcolor_extended.go` file implements a comprehensive modern color system that vastly expands TVision's color capabilities beyond the original 4-bit BIOS palette. This represents a fundamental modernization with no equivalent in the original C++ TVision.

## Key Innovations

### 1. Multiple Color Format Support
The system supports four distinct color types through a tagged union approach:

```go
type TColorType uint8
const (
    ColorTypeDefault // Terminal default color
    ColorTypeBIOS    // 4-bit BIOS color (original TVision)
    ColorTypeRGB     // 24-bit RGB color (16.7 million colors)
    ColorTypeXTerm   // xterm-256 palette index
)
```

### 2. Unified Color Interface
```go
type TColorDesired struct {
    typ  TColorType
    data uint32 // Polymorphic color data storage
}
```

This design allows seamless handling of different color formats through a single interface, providing both type safety and memory efficiency.

## Technical Enhancements

### RGB Color Support
```go
type TColorRGB struct {
    R uint8 // Red component (0-255)
    G uint8 // Green component (0-255)
    B uint8 // Blue component (0-255)
}

// Creation from hex values
func NewTColorRGB(rgb uint32) TColorRGB
func NewColorRGBHex(rgb uint32) TColorDesired
```

**Benefits:**
- True color support (16.7 million colors)
- Hex color specification: `0xFF5733`
- Component-based color manipulation
- Modern UI aesthetics support

### XTerm-256 Palette Support
```go
type TColorXTerm struct {
    Index uint8
}
```

**Color Ranges:**
- Indices 0-15: BIOS-compatible colors
- Indices 16-231: 6×6×6 RGB cube (216 colors)
- Indices 232-255: 24 grayscale levels

**Benefits:**
- Extended palette without RGB overhead
- Terminal compatibility
- Efficient color representation

### Enhanced Style System
```go
const (
    StyleBold      uint16 = 1 << iota
    StyleItalic
    StyleUnderline
    StyleBlink
    StyleReverse
    StyleStrike
    StyleNoShadow  uint16 = 1 << 9    // TVision-specific
)
```

**Improvements over original:**
- More style options (italic, strikethrough)
- Bitfield approach for combination styles
- TVision-specific extensions (`StyleNoShadow`)

## Advanced Features

### Automatic Color Conversion
The system provides intelligent conversion between color formats:

```go
// Convert any color type to BIOS through quantization
func (c TColorDesired) ToBIOS(isForeground bool) TColorBIOS

// Convert to tcell terminal library colors
func (c TColorDesired) AsTcell() tcell.Color
```

**Conversion Chain:**
- RGB → XTerm-256 → XTerm-16 → BIOS (with quantization)
- Fallback to sensible defaults for terminal compatibility
- Maintains visual fidelity across terminal capabilities

### Enhanced Color Attributes
```go
type TColorAttr struct {
    Style      uint16        // Extended style flags
    Foreground TColorDesired // Any color format
    Background TColorDesired // Any color format
}
```

**Improvements:**
- 64-bit attribute structure vs original 8-bit
- Supports any color combination
- Extended style information
- Type-safe color handling

## Backward Compatibility

### BIOS Color Preservation
```go
func NewColorAttrBIOS(bios uint8) TColorAttr {
    return TColorAttr{
        Style:      0,
        Foreground: NewColorBIOS(bios & 0x0F),
        Background: NewColorBIOS((bios >> 4) & 0x07),
    }
}
```

**Compatibility Features:**
- Perfect reproduction of original BIOS color behavior
- Seamless migration from 8-bit to 64-bit attributes
- Original color constants still work
- Legacy code runs unchanged

### Terminal Adaptation
```go
func TColorDesiredFromTcell(c tcell.Color) TColorDesired
```

The system automatically adapts to terminal capabilities:
- RGB terminals: Full color support
- 256-color terminals: XTerm palette
- 16-color terminals: BIOS colors
- Monochrome terminals: Default colors

## Modern Architecture Benefits

### Type Safety
- Compile-time color type checking
- Impossible to mix incompatible color formats
- Clear API contracts for color handling

### Memory Efficiency
- Tagged union approach minimizes memory usage
- 32-bit storage for all color formats
- Efficient packing in TColorAttr structure

### Extensibility
- Easy to add new color formats
- Plugin architecture for color conversion
- Future-proof design for new terminal capabilities

## Integration with Terminal Libraries

### tcell Integration
```go
func (c TColorDesired) AsTcell() tcell.Color {
    switch c.typ {
    case ColorTypeRGB:
        r, g, b := extractRGB(c.data)
        return tcell.NewRGBColor(r, g, b)
    // ... other formats
    }
}
```

**Benefits:**
- Seamless terminal library integration
- Automatic capability detection
- Performance-optimized color translation

### Default Color Handling
```go
func NewColorDefault() TColorDesired {
    return TColorDesired{typ: ColorTypeDefault, data: 0}
}
```

Respects terminal default colors, allowing:
- Theme integration with terminal themes
- Better accessibility support
- User preference compliance

## Modernization Impact

This extended color system represents a quantum leap in capabilities:

### Original TVision Limitations
- 16 colors maximum (4-bit BIOS palette)
- No style combinations
- Fixed color mapping
- DOS-era aesthetics only

### Modern Enhancements
- 16.7 million colors (24-bit RGB)
- 256-color terminal support
- Rich text styling (bold, italic, underline, etc.)
- Modern terminal integration
- Backward compatibility maintained

The system demonstrates how Go's type system and modern language features enable sophisticated color management while preserving the simplicity and performance characteristics that made the original TVision successful.