# Visual Testing YAML - Unified Snapshot Format System

## Overview
The `visual_testing_yaml.go` file implements a comprehensive YAML-based snapshot format system for visual testing, providing structured, human-readable, and version-controlled visual test data. This system represents the evolution of visual testing from simple text comparisons to sophisticated multi-format snapshots with JSON Schema validation.

## Core Architecture

### UnifiedSnapshot Structure
```go
type UnifiedSnapshot struct {
    Version  string             `yaml:"version" json:"version"`
    Metadata SnapshotMetadata   `yaml:"metadata" json:"metadata"`
    Content  SnapshotContent    `yaml:"content" json:"content"`
}
```

**Design Principles:**
- **Unified Format**: Single structure for all snapshot types
- **Schema Validation**: JSON Schema enforcement for data integrity
- **Version Management**: Format versioning for backward compatibility
- **Human Readable**: YAML format for easy inspection and diff

### Comprehensive Metadata System
```go
type SnapshotMetadata struct {
    TestName       string            `yaml:"test_name" json:"test_name"`
    StepName       string            `yaml:"step_name" json:"step_name"`
    SnapshotType   string            `yaml:"snapshot_type" json:"snapshot_type"`
    CreatedAt      time.Time         `yaml:"created_at" json:"created_at"`
    Dimensions     SnapshotDimensions `yaml:"dimensions" json:"dimensions"`
    Cursor         SnapshotCursor    `yaml:"cursor" json:"cursor"`
    ExpectedVisual string            `yaml:"expected_visual" json:"expected_visual"`
    Description    string            `yaml:"description,omitempty" json:"description,omitempty"`
    Tags           []string          `yaml:"tags,omitempty" json:"tags,omitempty"`
}
```

**Metadata Features:**
- **Test Identification**: Complete test and step tracking
- **Temporal Information**: Creation timestamps for audit trails
- **Descriptive Content**: Human-readable expected visual descriptions
- **Categorization**: Tag system for test organization
- **Extensibility**: Optional fields for future enhancements

## Multi-Format Content System

### Text Format Support
```go
// Text content for simple character-based testing
ScreenLines []string `yaml:"screen_lines,omitempty" json:"screen_lines,omitempty"`
Encoding    string   `yaml:"encoding,omitempty" json:"encoding,omitempty"`
```

### RGB Cell Format
```go
// RGB content with full color information per cell
ScreenCells  [][]RGBCellYAML `yaml:"screen_cells,omitempty" json:"screen_cells,omitempty"`
ColorPalette *ColorPalette   `yaml:"color_palette,omitempty" json:"color_palette,omitempty"`
```

### Advanced Layered RGB Format
```go
// Layered RGB format for optimal storage and readability
TextLayer   []string          `yaml:"text_layer,omitempty" json:"text_layer,omitempty"`
StyleLayer  []string          `yaml:"style_layer,omitempty" json:"style_layer,omitempty"`
StyleLegend map[string]StyleDef `yaml:"style_legend,omitempty" json:"style_legend,omitempty"`
```

**Format Evolution:**
1. **Text**: Basic character content only
2. **RGB**: Full per-cell color information
3. **RGB Layered**: Optimized dual-layer format with symbol legend

## Advanced Layered RGB System

### Innovative Dual-Layer Architecture
The layered RGB format separates content from styling using two aligned layers:

```go
func captureRGBLayered(screen *TScreen, testName, stepName string) *UnifiedSnapshot {
    // Build text and style layers
    textLayer := make([]string, height)
    styleLayer := make([]string, height)

    for y := 0; y < height; y++ {
        textLine := make([]rune, width)
        styleLine := make([]rune, width)

        for x := 0; x < width; x++ {
            ch, attr := screen.GetCell(x, y)

            // Text layer: actual characters
            textLine[x] = ch

            // Style layer: symbolic representation
            key := makeStyleKey(attr)
            styleLine[x] = styleMap[key]
        }

        textLayer[y] = string(textLine)
        styleLayer[y] = string(styleLine)
    }
}
```

### Intelligent Symbol Assignment
```go
var styleSymbolRanges = [][]rune{
    // ASCII symbols for common styles
    {'░', '▒', '▓', '█', '▀', '▄', '▌', '▐', '■', '□', '▪', '▫', '●', '○', '◆', '◇'},
    // Greek letters for additional styles
    {'α', 'β', 'γ', 'δ', 'ε', 'ζ', 'η', 'θ', 'ι', 'κ', 'λ', 'μ', 'ν', 'ξ', 'π', 'ρ'},
    // Mathematical symbols
    {'∅', '∆', '∇', '∂', '∑', '∏', '√', '∞', '∫', '≈', '≠', '≤', '≥', '±', '÷', '×'},
    // Box drawing and geometric shapes
    {'╔', '╗', '╚', '╝', '║', '═', '◈', '◉', '◊', '◐', '◑', '◒'},
}
```

**Symbol System Benefits:**
- **Visual Distinction**: Different symbol ranges for different style types
- **Human Readable**: Symbols are visually interpretable
- **Compact Storage**: Single character per cell style
- **Diff Friendly**: Visual style changes are immediately apparent
- **Extended Range**: 100+ unique symbols for complex UIs

### Style Legend System
```go
type StyleDef struct {
    FG    string   `yaml:"fg,omitempty" json:"fg,omitempty"`
    BG    string   `yaml:"bg,omitempty" json:"bg,omitempty"`
    Style []string `yaml:"style,omitempty" json:"style,omitempty"`
}

// Build legend mapping symbols to style definitions
legend := make(map[string]StyleDef)
for key, symbol := range styleMap {
    var styles []string
    if key.style != "" {
        styles = strings.Split(key.style, ",")
    }
    legend[string(symbol)] = StyleDef{
        FG:    key.fg,
        BG:    key.bg,
        Style: styles,
    }
}
```

**Legend Advantages:**
- **Deduplication**: Each style defined once
- **Readability**: Clear mapping between symbols and styles
- **Maintenance**: Easy to understand style usage
- **Compression**: Avoids repetitive color information

## Color Analysis and Statistics

### Comprehensive Color Tracking
```go
type ColorPalette struct {
    UniqueColors []string   `yaml:"unique_colors,omitempty" json:"unique_colors,omitempty"`
    ColorStats   ColorStats `yaml:"color_stats,omitempty" json:"color_stats,omitempty"`
}

type ColorStats struct {
    BiosCount    int `yaml:"bios_count" json:"bios_count"`
    RGBCount     int `yaml:"rgb_count" json:"rgb_count"`
    XTermCount   int `yaml:"xterm_count" json:"xterm_count"`
    DefaultCount int `yaml:"default_count" json:"default_count"`
}
```

### Intelligent Color Classification
```go
func (cs *ColorStats) countColor(color string) {
    switch {
    case color == "default":
        cs.DefaultCount++
    case len(color) > 0 && color[0] == 'b':
        cs.BiosCount++      // BIOS palette colors
    case len(color) > 0 && color[0] == '#':
        cs.RGBCount++       // RGB hex colors
    case len(color) > 0 && color[0] == 'x':
        cs.XTermCount++     // XTerm-256 colors
    }
}
```

## Advanced Comparison System

### Multi-Format Comparison
```go
func (s *UnifiedSnapshot) Compare(other *UnifiedSnapshot) (bool, []string, error) {
    // Compare content based on type
    switch s.Content.Type {
    case "text":
        return s.compareTextContent(other, diffs)
    case "rgb":
        return s.compareRGBContent(other, diffs)
    case "rgb_layered":
        return s.compareRGBLayeredContent(other, diffs)
    default:
        return false, []string{"Unknown snapshot type: " + s.Content.Type}, nil
    }
}
```

### Layered Content Comparison
```go
func (s *UnifiedSnapshot) compareRGBLayeredContent(other *UnifiedSnapshot, diffs []string) (bool, []string, error) {
    // Compare text layers
    for i, line1 := range s.Content.TextLayer {
        line2 := other.Content.TextLayer[i]
        if line1 != line2 {
            diffs = append(diffs, fmt.Sprintf("Text layer line %d differs:\n  Expected: %q\n  Actual:   %q",
                i+1, line1, line2))
        }
    }

    // Compare style layers with visual context
    for i, line1 := range s.Content.StyleLayer {
        line2 := other.Content.StyleLayer[i]
        if line1 != line2 {
            diffs = append(diffs, fmt.Sprintf("Style layer line %d differs:\n  Expected: %q\n  Actual:   %q",
                i+1, line1, line2))
            // Add text context for clarity
            if i < len(s.Content.TextLayer) {
                diffs = append(diffs, fmt.Sprintf("  Text context: %q", s.Content.TextLayer[i]))
            }
        }
    }

    return len(diffs) == 0, diffs, nil
}
```

## JSON Schema Validation System

### Embedded Schema Validation
```go
//go:embed snapshot-schema.json
var schemaJSON []byte

func ValidateWithJSONSchema(snapshot *UnifiedSnapshot) error {
    // Initialize schema compiler
    if err := initSchema(); err != nil {
        return fmt.Errorf("schema initialization failed: %w", err)
    }

    // Convert snapshot to JSON for validation
    jsonData, err := json.Marshal(snapshot)
    if err != nil {
        return fmt.Errorf("failed to marshal snapshot to JSON: %w", err)
    }

    // Parse and validate against schema
    var data interface{}
    json.Unmarshal(jsonData, &data)

    if err := compiledSchema.Validate(data); err != nil {
        return fmt.Errorf("schema validation failed: %w", err)
    }

    return nil
}
```

**Validation Benefits:**
- **Data Integrity**: Ensures snapshot format correctness
- **Version Compatibility**: Validates against specific schema versions
- **Error Detection**: Catches malformed snapshot data early
- **Documentation**: Schema serves as format specification

## File Management and Storage

### Intelligent File Organization
```go
func (s *UnifiedSnapshot) SaveYAML(filePath string) error {
    // Ensure directory structure
    dir := filepath.Dir(filePath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("failed to create directory: %w", err)
    }

    // Configure YAML encoder for readability
    encoder := yaml.NewEncoder(file)
    encoder.SetIndent(2)  // Human-readable indentation
    defer encoder.Close()

    return encoder.Encode(s)
}
```

### Standardized File Naming
```go
func (s *UnifiedSnapshot) GetFileName() string {
    return fmt.Sprintf("%s_%s.yaml", s.Metadata.StepName, s.Metadata.SnapshotType)
}
```

## Example Snapshot Format

### Layered RGB Snapshot
```yaml
version: "1.0"
metadata:
  test_name: "TestWindow/basic_window"
  step_name: "initial_state"
  snapshot_type: "rgb_layered"
  created_at: 2023-12-01T10:30:00Z
  dimensions:
    width: 80
    height: 25
  cursor:
    x: 10
    y: 5
    visible: true
  expected_visual: "Window with cyan frame and hello world text"

content:
  type: "rgb_layered"
  text_layer:
    - "┌─ Window Title ─┐                                                            "
    - "│                │                                                            "
    - "│   Hello World  │                                                            "
    - "│                │                                                            "
    - "└────────────────┘                                                            "
  style_layer:
    - "░░░░░░░░░░░░░░░░░░                                                            "
    - "░▒▒▒▒▒▒▒▒▒▒▒▒▒▒▒░                                                            "
    - "░▒▒▒α α α α α α▒░                                                            "
    - "░▒▒▒▒▒▒▒▒▒▒▒▒▒▒▒░                                                            "
    - "░░░░░░░░░░░░░░░░░░                                                            "
  style_legend:
    "░":
      fg: "b15"
      bg: "b3"
      style: []
    "▒":
      fg: "b0"
      bg: "b3"
      style: []
    "α":
      fg: "b0"
      bg: "b3"
      style: ["bold"]
```

## Integration Benefits

### Development Workflow Enhancement
- **Human Readable Diffs**: YAML format shows clear visual changes
- **Version Control**: Git diffs show meaningful snapshot changes
- **Documentation**: Self-documenting test expectations
- **Debugging**: Rich metadata aids troubleshooting

### Testing Framework Integration
- **Schema Validation**: Automatic format verification
- **Multi-Format Support**: Backward compatibility with older formats
- **Extensible Metadata**: Custom fields for specific test needs
- **Statistical Analysis**: Color usage and UI complexity metrics

## Modernization Impact

### Original TVision Testing Limitations
- **Text Only**: No color or style information
- **Binary Comparison**: No gradual difference analysis
- **Poor Debugging**: Limited information for failure diagnosis
- **Storage Inefficiency**: Redundant color information

### Modern YAML System Advantages
- **Complete Visual State**: Full color, style, and layout capture
- **Layered Architecture**: Optimal storage with readability
- **Schema Validation**: Data integrity and format compliance
- **Human-Friendly Format**: Easy to read, edit, and review
- **Version Control Integration**: Git-friendly diff and merge
- **Statistical Insights**: Color usage and complexity analysis
- **Extensible Design**: Easy to add new snapshot types and metadata

### Quality Assurance Benefits
- **Visual Regression Detection**: Catches any visual changes
- **Design Documentation**: Snapshots document visual specifications
- **Team Collaboration**: Shared visual expectations in readable format
- **Automated Testing**: Complete visual test automation
- **Cross-Platform Consistency**: Ensures uniform appearance

The YAML snapshot system represents the culmination of visual testing evolution, providing a comprehensive, maintainable, and human-friendly format for capturing and validating the complete visual state of terminal applications while maintaining the performance and precision required for professional development workflows.