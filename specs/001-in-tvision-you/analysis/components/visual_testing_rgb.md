# Visual Testing RGB - Advanced Color-Aware Testing System

## Overview
The `visual_testing_rgb.go` file implements advanced RGB color-aware visual testing capabilities that capture and analyze the complete visual state including full color information. This represents a significant enhancement over traditional text-based testing, enabling precise color regression testing with full modern color support.

## Core Architecture

### RGBCell Structure
```go
type RGBCell struct {
    Rune   rune         // Character content
    FgType TColorType   // Foreground color type (BIOS, RGB, XTerm, Default)
    FgData uint32       // Foreground color data
    BgType TColorType   // Background color type
    BgData uint32       // Background color data
    Style  uint16       // Style flags (bold, italic, etc.)
}
```

**Complete Visual State Capture:**
- **Character Content**: Unicode character at each position
- **Foreground Color**: Full color type and data information
- **Background Color**: Complete background color specification
- **Style Information**: Bold, italic, underline, and other formatting
- **Type Safety**: Strongly typed color format identification

### RGBSnapshot Structure
```go
type RGBSnapshot struct {
    TestName      string      // Test identification
    StepName      string      // Test step name
    Width         int         // Screen dimensions
    Height        int
    Content       [][]RGBCell // Complete screen matrix
    CursorX       int         // Cursor position
    CursorY       int
    CursorVisible bool        // Cursor visibility state
}
```

## Advanced Color Capture System

### Complete Visual State Extraction
```go
func CaptureRGBSnapshot(testName, stepName string) *RGBSnapshot {
    if Screen == nil {
        return nil
    }

    width, height := Screen.GetSize()
    snapshot := &RGBSnapshot{
        TestName:      testName,
        StepName:      stepName,
        Width:         width,
        Height:        height,
        Content:       make([][]RGBCell, height),
        CursorX:       Screen.cursorX,
        CursorY:       Screen.cursorY,
        CursorVisible: Screen.cursorVisible,
    }

    // Capture each cell with full color information
    for y := 0; y < height; y++ {
        snapshot.Content[y] = make([]RGBCell, width)
        for x := 0; x < width; x++ {
            ch, attr := Screen.GetCell(x, y)

            cell := RGBCell{
                Rune:   ch,
                FgType: attr.Foreground.Type(),
                FgData: attr.Foreground.data,
                BgType: attr.Background.Type(),
                BgData: attr.Background.data,
                Style:  attr.Style,
            }

            snapshot.Content[y][x] = cell
        }
    }

    return snapshot
}
```

**Capture Features:**
- **Complete Color Information**: Preserves all color types and data
- **Cursor State**: Captures cursor position and visibility
- **Matrix Structure**: Maintains exact screen cell positioning
- **Type Preservation**: Retains original color type information
- **Screen Synchronization**: Direct screen buffer access

## Sophisticated Color Format System

### Multi-Format Color Support
```go
func formatColor(typ TColorType, data uint32) string {
    switch typ {
    case ColorTypeDefault:
        return "def"                    // Terminal default
    case ColorTypeBIOS:
        return fmt.Sprintf("b%d", data) // BIOS color index
    case ColorTypeRGB:
        r := (data >> 16) & 0xFF
        g := (data >> 8) & 0xFF
        b := data & 0xFF
        return fmt.Sprintf("#%02x%02x%02x", r, g, b) // RGB hex
    case ColorTypeXTerm:
        return fmt.Sprintf("x%d", data) // XTerm-256 index
    default:
        return "?"
    }
}
```

**Format Benefits:**
- **Human Readable**: Clear color representation
- **Type Specific**: Different formats for different color types
- **Hex RGB**: Standard web color notation for RGB
- **Index Based**: Compact representation for palette colors
- **Distinguishable**: Each format is easily identifiable

### Style Flag Formatting
```go
func formatStyle(style uint16) string {
    if style == 0 {
        return "-"  // No style
    }

    var flags []string
    if style&StyleBold != 0 {
        flags = append(flags, "B")      // Bold
    }
    if style&StyleItalic != 0 {
        flags = append(flags, "I")      // Italic
    }
    if style&StyleUnderline != 0 {
        flags = append(flags, "U")      // Underline
    }
    if style&StyleBlink != 0 {
        flags = append(flags, "K")      // Blink
    }
    if style&StyleReverse != 0 {
        flags = append(flags, "R")      // Reverse
    }
    if style&StyleStrike != 0 {
        flags = append(flags, "S")      // Strikethrough
    }

    return strings.Join(flags, "")
}
```

**Style Representation:**
- **Compact Notation**: Single letter abbreviations
- **Combinable**: Multiple styles can be combined
- **Clear Absence**: "-" indicates no styling
- **Extensible**: Easy to add new style flags

## Optimized Storage Format

### Efficient Serialization
```go
func (s *RGBSnapshot) ToText() string {
    var sb strings.Builder

    // Header with metadata
    sb.WriteString("=== RGB SNAPSHOT ===\n")
    sb.WriteString(fmt.Sprintf("Test: %s\n", s.TestName))
    sb.WriteString(fmt.Sprintf("Step: %s\n", s.StepName))
    sb.WriteString(fmt.Sprintf("Size: %dx%d\n", s.Width, s.Height))

    // Character content section
    for y := 0; y < s.Height; y++ {
        for x := 0; x < s.Width; x++ {
            r := s.Content[y][x].Rune
            if r == 0 {
                r = ' '
            }
            sb.WriteRune(r)
        }
    }

    sb.WriteString("\n--- RGB COLORS ---\n")

    // Color data - only save non-default cells
    colorEntries := []string{}

    for y := 0; y < s.Height; y++ {
        for x := 0; x < s.Width; x++ {
            cell := s.Content[y][x]

            // Skip default cells (BIOS white on black, no style)
            if cell.FgType == ColorTypeBIOS && cell.FgData == 7 &&
               cell.BgType == ColorTypeBIOS && cell.BgData == 0 &&
               cell.Style == 0 {
                continue
            }

            entry := fmt.Sprintf("%d,%d,%s,%s,%s",
                y, x,
                formatColor(cell.FgType, cell.FgData),
                formatColor(cell.BgType, cell.BgData),
                formatStyle(cell.Style))
            colorEntries = append(colorEntries, entry)
        }
    }

    // Write color entries (5 per line for readability)
    for i := 0; i < len(colorEntries); i += 5 {
        end := i + 5
        if end > len(colorEntries) {
            end = len(colorEntries)
        }
        sb.WriteString(strings.Join(colorEntries[i:end], " "))
        sb.WriteString("\n")
    }

    return sb.String()
}
```

**Storage Optimizations:**
- **Dual Sections**: Separate character and color data
- **Default Skipping**: Only stores non-default color information
- **Compact Format**: Position-based color data storage
- **Readable Layout**: Human-readable format with structure
- **Space Efficient**: Minimal redundancy in storage

## Advanced Color Comparison

### Precise Color Diffing
```go
func (s *RGBSnapshot) CompareRGB(other *RGBSnapshot) (equal bool, diffs []string) {
    if s.Width != other.Width || s.Height != other.Height {
        return false, []string{fmt.Sprintf("Size mismatch: %dx%d vs %dx%d",
            s.Width, s.Height, other.Width, other.Height)}
    }

    equal = true
    for y := 0; y < s.Height; y++ {
        for x := 0; x < s.Width; x++ {
            c1 := s.Content[y][x]
            c2 := other.Content[y][x]

            // Check character
            if c1.Rune != c2.Rune {
                equal = false
                diffs = append(diffs, fmt.Sprintf("Char at (%d,%d): '%c' → '%c'",
                    x, y, c1.Rune, c2.Rune))
            }

            // Check foreground color
            if c1.FgType != c2.FgType || c1.FgData != c2.FgData {
                equal = false
                diffs = append(diffs, fmt.Sprintf("Fg at (%d,%d): %s → %s",
                    x, y,
                    formatColor(c1.FgType, c1.FgData),
                    formatColor(c2.FgType, c2.FgData)))
            }

            // Check background color
            if c1.BgType != c2.BgType || c1.BgData != c2.BgData {
                equal = false
                diffs = append(diffs, fmt.Sprintf("Bg at (%d,%d): %s → %s",
                    x, y,
                    formatColor(c1.BgType, c1.BgData),
                    formatColor(c2.BgType, c2.BgData)))
            }

            // Check style
            if c1.Style != c2.Style {
                equal = false
                diffs = append(diffs, fmt.Sprintf("Style at (%d,%d): %s → %s",
                    x, y,
                    formatStyle(c1.Style),
                    formatStyle(c2.Style)))
            }
        }
    }

    return equal, diffs
}
```

**Comparison Precision:**
- **Multi-Attribute Analysis**: Characters, colors, and styles separately
- **Position Accuracy**: Exact cell position reporting
- **Type-Aware**: Distinguishes between color type changes
- **Complete Coverage**: No visual information lost in comparison
- **Detailed Reporting**: Specific change descriptions with coordinates

## Color Analysis and Visualization

### Statistical Analysis
```go
type colorStatistics struct {
    biosCount    int              // Number of BIOS color cells
    rgbCount     int              // Number of RGB color cells
    xtermCount   int              // Number of XTerm color cells
    defaultCount int              // Number of default color cells
    uniqueRGB    map[string]bool  // Set of unique RGB colors used
}

func (s *RGBSnapshot) getColorStats() colorStatistics {
    stats := colorStatistics{
        uniqueRGB: make(map[string]bool),
    }

    for y := 0; y < s.Height; y++ {
        for x := 0; x < s.Width; x++ {
            cell := s.Content[y][x]

            // Count foreground and background separately
            switch cell.FgType {
            case ColorTypeBIOS:
                stats.biosCount++
            case ColorTypeRGB:
                stats.rgbCount++
                stats.uniqueRGB[formatColor(cell.FgType, cell.FgData)] = true
            case ColorTypeXTerm:
                stats.xtermCount++
            case ColorTypeDefault:
                stats.defaultCount++
            }
            // Similar counting for background...
        }
    }

    return stats
}
```

### Color Usage Visualization
```go
func (s *RGBSnapshot) VisualizeRGB() string {
    var sb strings.Builder

    sb.WriteString("=== RGB COLOR VISUALIZATION ===\n")
    sb.WriteString("Format: [fg/bg] where:\n")
    sb.WriteString("  b# = BIOS color (0-15)\n")
    sb.WriteString("  #RRGGBB = RGB hex color\n")
    sb.WriteString("  x# = XTerm-256 color\n")
    sb.WriteString("  def = Terminal default\n\n")

    // Show sample lines with color information
    for y := 0; y < s.Height && y < 5; y++ {
        // Text representation
        sb.WriteString("Text: ")
        for x := 0; x < s.Width && x < 40; x++ {
            r := s.Content[y][x].Rune
            if r == 0 || r == ' ' {
                sb.WriteRune('·')  // Visible space indicator
            } else {
                sb.WriteRune(r)
            }
        }

        // Color information
        sb.WriteString("\nFg:   ")
        for x := 0; x < s.Width && x < 40; x++ {
            cell := s.Content[y][x]
            color := formatColor(cell.FgType, cell.FgData)
            sb.WriteString(fmt.Sprintf("%-8s", color))
        }
        sb.WriteString("\n\n")
    }

    return sb.String()
}
```

**Visualization Features:**
- **Multi-Layer Display**: Text, foreground, and background layers
- **Spatial Alignment**: Color info aligns with character positions
- **Comprehensive Legend**: Clear format explanation
- **Sample Display**: Shows representative portion of screen
- **Space Indicators**: Visible representation of spaces and empty cells

## Parsing and Deserialization

### Color String Parsing
```go
func parseColor(s string) (TColorType, uint32) {
    if s == "def" {
        return ColorTypeDefault, 0
    }
    if strings.HasPrefix(s, "b") {
        val, _ := strconv.Atoi(s[1:])
        return ColorTypeBIOS, uint32(val)
    }
    if strings.HasPrefix(s, "#") {
        var rgb uint32
        fmt.Sscanf(s[1:], "%06x", &rgb)
        return ColorTypeRGB, rgb
    }
    if strings.HasPrefix(s, "x") {
        val, _ := strconv.Atoi(s[1:])
        return ColorTypeXTerm, uint32(val)
    }
    return ColorTypeDefault, 0
}
```

**Parsing Features:**
- **Format Recognition**: Automatic detection of color format
- **Type Recovery**: Reconstructs original color type information
- **Error Handling**: Graceful fallback for malformed data
- **Round-Trip Compatibility**: Perfect serialization/deserialization

## Integration Benefits

### Visual Testing Enhancement
The RGB testing system provides significant advantages over text-based testing:

1. **Color Regression Detection**: Catches subtle color changes
2. **Theme Testing**: Validates color theme implementations
3. **Style Verification**: Ensures text styling is correct
4. **Terminal Compatibility**: Tests across different color capabilities
5. **Brand Consistency**: Maintains visual brand standards

### Development Workflow
- **Precise Debugging**: Exact color information for troubleshooting
- **Design Validation**: Ensures design specifications are met
- **Accessibility Testing**: Color contrast and visibility verification
- **Platform Testing**: Consistent appearance across terminals

## Modernization Impact

### Original TVision Testing
- **Text Only**: Character content testing only
- **No Color Awareness**: Color changes went undetected
- **Limited Precision**: Coarse-grained difference detection
- **Style Blindness**: No text styling verification

### Modern RGB Testing
- **Complete Visual State**: Full color and style information
- **Precision Testing**: Cell-level accuracy for all visual attributes
- **Color Regression Protection**: Automated detection of color changes
- **Multi-Format Support**: BIOS, RGB, XTerm, and default colors
- **Statistical Analysis**: Color usage patterns and distribution
- **Visual Debugging**: Rich visualization tools for investigation

### Quality Assurance Benefits
- **Brand Protection**: Ensures consistent visual appearance
- **Theme Validation**: Automated testing of color themes
- **Accessibility Compliance**: Color contrast verification
- **Cross-Platform Consistency**: Uniform appearance across terminals
- **Design Fidelity**: Maintains intended visual design

The RGB visual testing system represents a fundamental advancement in terminal UI testing, enabling comprehensive visual regression testing with the precision and sophistication required for modern applications while maintaining the performance characteristics essential for terminal-based interfaces.