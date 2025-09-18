# TColor Convert - Advanced Color Conversion System

## Overview
The `tcolor_convert.go` file implements sophisticated color conversion algorithms that enable seamless translation between different color formats. This modernization component has no equivalent in the original C++ TVision and represents a critical bridge between legacy BIOS colors and modern RGB color spaces.

## Core Conversion Functions

### BIOS ↔ XTerm Conversion
The system handles bit-order differences between BIOS and XTerm color encoding:

```go
func BIOStoXTerm16(bios uint8) uint8
func XTerm16toBIOS(xterm uint8) uint8
```

**Technical Details:**
- **BIOS format**: bit 0=blue, bit 1=green, bit 2=red, bit 3=bright
- **XTerm format**: bit 0=red, bit 1=green, bit 2=blue, bit 3=bright
- **Conversion**: Swaps red and blue bits while preserving green and intensity

**Example:**
- BIOS `0x0C` (bright red) → XTerm `0x09` (bright red)
- Maintains visual equivalence across terminal types

### RGB to Legacy Format Conversion

#### RGB to XTerm-16
```go
func RGBtoXTerm16(rgb TColorRGB) uint8
```

**Advanced Features:**
- **Gray Detection**: Special handling for grayscale colors
- **Brightness Analysis**: Determines bright vs normal color variants
- **Component Quantization**: Maps 256-level RGB to binary RGB components
- **Perceptual Mapping**: Uses thresholds tuned for visual equivalence

**Algorithm:**
1. Detect if color is grayscale (components within 32 units)
2. Map grayscale to appropriate gray shade (black, dark gray, light gray, white)
3. For color values, quantize each component to 0/1 based on threshold
4. Apply brightness flag for values with max component > 127

#### RGB to XTerm-256
```go
func RGBtoXTerm256(rgb TColorRGB) uint8
```

**Sophisticated Mapping:**
- **Grayscale Detection**: Identifies near-gray colors for grayscale palette
- **6×6×6 Color Cube**: Maps to 216-color RGB cube with optimized thresholds
- **Dark Color Preservation**: Special handling to prevent loss of detail in dark colors
- **Adaptive Quantization**: Adjusts mapping based on color intensity

**Technical Innovation:**
```go
mapComponent := func(c uint8) uint8 {
    if c < 75 {
        if c < 48 {
            return 0
        }
        if c >= 55 {
            return 1  // Better dark color representation
        }
        return 0
    }
    // Standard mapping for brighter colors
    adjusted := c + 20
    return (adjusted - 55) / 40
}
```

This adaptive mapping preserves visual fidelity across the entire color spectrum.

## Reverse Conversion Functions

### XTerm-256 to RGB
```go
func XTerm256toRGB(idx uint8) TColorRGB
```

**Complete Palette Support:**
- **[0-15]**: Standard ANSI colors with exact RGB values
- **[16-231]**: 6×6×6 color cube with mathematical precision
- **[232-255]**: 24 grayscale levels with linear progression

**Mathematical Precision:**
```go
// Color cube mapping
mapValue := func(i uint8) uint8 {
    if i == 0 {
        return 0
    }
    return 55 + i*40  // Exact xterm-256 cube values
}

// Grayscale mapping
gray := 8 + (idx-232)*10  // Linear grayscale progression
```

### XTerm-16 Color Definitions
```go
func xterm16ToRGB(idx uint8) TColorRGB
```

Provides exact RGB values for the standard 16-color ANSI palette:
- Standard colors: `{128, 0, 0}` (red), `{0, 128, 0}` (green), etc.
- Bright variants: `{255, 0, 0}` (bright red), `{0, 255, 0}` (bright green)
- Gray levels: Black, dark gray `{128, 128, 128}`, light gray `{192, 192, 192}`, white

## Intelligent Color Quantization

### Perceptual Color Matching
The conversion algorithms use perceptually-tuned thresholds rather than simple mathematical quantization:

```go
func almostEqual(a, b uint8, threshold uint8) bool
```

**Benefits:**
- Better visual color matching
- Preserves intended color appearance
- Reduces quantization artifacts
- Maintains readability across color spaces

### Grayscale Detection
Advanced algorithms detect when colors should be treated as grayscale:

```go
// Fine-grained grayscale detection (12-unit threshold)
isGray := almostEqual(rgb.R, rgb.G, 12) && almostEqual(rgb.G, rgb.B, 12)

// Coarse grayscale detection (32-unit threshold for 16-color)
if almostEqual(rgb.R, rgb.G, 32) && almostEqual(rgb.G, rgb.B, 32)
```

This dual-threshold approach ensures appropriate color space selection.

## Advanced Features

### Dark Color Preservation
The system includes special logic to preserve detail in dark colors:

```go
// Prevent pure black when there's color information
if r == 0 && g == 0 && b == 0 {
    maxComp := max(rgb.R, rgb.G, rgb.B)
    if maxComp > 12 {
        // Use grayscale to preserve luminance information
        return RGBtoXTerm256(TColorRGB{maxComp, maxComp, maxComp})
    }
}
```

This prevents information loss in low-light color scenarios.

### Cascade Conversion Support
The system enables multi-step conversions with minimal quality loss:

- RGB → XTerm-256 → XTerm-16 → BIOS
- Each step uses optimized algorithms
- Minimal cumulative quantization error

## Integration Benefits

### Backward Compatibility
```go
func RGBtoBIOS(rgb TColorRGB) TColorBIOS {
    xterm16 := RGBtoXTerm16(rgb)
    bios := XTerm16toBIOS(xterm16)
    return TColorBIOS{Value: bios}
}
```

Perfect integration with legacy TVision code while enabling modern color support.

### Terminal Adaptation
The conversion system automatically adapts to terminal capabilities:
- **RGB terminals**: Direct color support
- **256-color terminals**: Optimized palette mapping
- **16-color terminals**: Perceptual color matching
- **Monochrome terminals**: Intelligent luminance conversion

## Modernization Impact

### Original TVision Limitations
- Fixed 16-color BIOS palette
- No color space conversion
- Terminal-specific color handling
- Limited color precision

### Modern Enhancements
- **Universal Color Translation**: Seamless conversion between all color formats
- **Perceptual Accuracy**: Algorithms tuned for visual fidelity
- **Terminal Independence**: Automatic adaptation to capabilities
- **Precision Preservation**: Minimal quality loss in conversion chains

### Quality Improvements
- **Better Color Matching**: Perceptual thresholds vs simple quantization
- **Detail Preservation**: Special handling for dark colors and grayscale
- **Visual Consistency**: Maintains intended appearance across terminals
- **Reduced Artifacts**: Sophisticated algorithms minimize conversion errors

This conversion system demonstrates how modern algorithms can bridge the gap between legacy color systems and contemporary color science, enabling TVision to work seamlessly across the full spectrum of terminal capabilities while maintaining visual fidelity.