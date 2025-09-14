package tvision

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

//go:embed snapshot-schema.json
var schemaJSON []byte

// UnifiedSnapshot represents a visual snapshot in YAML format
// This structure matches the JSON schema defined in docs/snapshot-schema.json
type UnifiedSnapshot struct {
	Version  string             `yaml:"version" json:"version"`
	Metadata SnapshotMetadata   `yaml:"metadata" json:"metadata"`
	Content  SnapshotContent    `yaml:"content" json:"content"`
}

// SnapshotMetadata contains metadata about the snapshot
type SnapshotMetadata struct {
	TestName       string            `yaml:"test_name" json:"test_name"`
	StepName       string            `yaml:"step_name" json:"step_name"`
	SnapshotType   string            `yaml:"snapshot_type" json:"snapshot_type"` // "text" or "rgb"
	CreatedAt      time.Time         `yaml:"created_at" json:"created_at"`
	Dimensions     SnapshotDimensions `yaml:"dimensions" json:"dimensions"`
	Cursor         SnapshotCursor    `yaml:"cursor" json:"cursor"`
	ExpectedVisual string            `yaml:"expected_visual" json:"expected_visual"`
	Description    string            `yaml:"description,omitempty" json:"description,omitempty"`
	Tags           []string          `yaml:"tags,omitempty" json:"tags,omitempty"`
}

// SnapshotDimensions represents terminal dimensions
type SnapshotDimensions struct {
	Width  int `yaml:"width" json:"width"`
	Height int `yaml:"height" json:"height"`
}

// SnapshotCursor represents cursor state
type SnapshotCursor struct {
	X       int  `yaml:"x" json:"x"`
	Y       int  `yaml:"y" json:"y"`
	Visible bool `yaml:"visible" json:"visible"`
}

// SnapshotContent is a union type for different content types
type SnapshotContent struct {
	Type        string          `yaml:"type" json:"type"` // "text", "rgb", or "rgb_layered"
	
	// Text content fields
	ScreenLines []string        `yaml:"screen_lines,omitempty" json:"screen_lines,omitempty"`
	Encoding    string          `yaml:"encoding,omitempty" json:"encoding,omitempty"`
	
	// RGB content fields (old format)
	ScreenCells  [][]RGBCellYAML `yaml:"screen_cells,omitempty" json:"screen_cells,omitempty"`
	ColorPalette *ColorPalette   `yaml:"color_palette,omitempty" json:"color_palette,omitempty"`
	
	// RGB layered content fields (new format)
	TextLayer   []string          `yaml:"text_layer,omitempty" json:"text_layer,omitempty"`
	StyleLayer  []string          `yaml:"style_layer,omitempty" json:"style_layer,omitempty"`
	StyleLegend map[string]StyleDef `yaml:"style_legend,omitempty" json:"style_legend,omitempty"`
}

// RGBCellYAML represents a single terminal cell with full color information
type RGBCellYAML struct {
	Char  string   `yaml:"char" json:"char"`
	FG    string   `yaml:"fg,omitempty" json:"fg,omitempty"`
	BG    string   `yaml:"bg,omitempty" json:"bg,omitempty"`
	Style []string `yaml:"style,omitempty" json:"style,omitempty"`
}

// ColorPalette contains color usage statistics and information
type ColorPalette struct {
	UniqueColors []string   `yaml:"unique_colors,omitempty" json:"unique_colors,omitempty"`
	ColorStats   ColorStats `yaml:"color_stats,omitempty" json:"color_stats,omitempty"`
}

// ColorStats contains statistics about color usage
type ColorStats struct {
	BiosCount    int `yaml:"bios_count" json:"bios_count"`
	RGBCount     int `yaml:"rgb_count" json:"rgb_count"`
	XTermCount   int `yaml:"xterm_count" json:"xterm_count"`
	DefaultCount int `yaml:"default_count" json:"default_count"`
}

// CreateTextSnapshot creates a unified text snapshot
func CreateTextSnapshot(testName, stepName string, lines []string, width, height int, cursorX, cursorY int, cursorVisible bool) *UnifiedSnapshot {
	return &UnifiedSnapshot{
		Version: "1.0",
		Metadata: SnapshotMetadata{
			TestName:     testName,
			StepName:     stepName,
			SnapshotType: "text",
			CreatedAt:    time.Now().UTC(),
			Dimensions:   SnapshotDimensions{Width: width, Height: height},
			Cursor:       SnapshotCursor{X: cursorX, Y: cursorY, Visible: cursorVisible},
		},
		Content: SnapshotContent{
			Type:        "text",
			ScreenLines: lines,
			Encoding:    "utf-8",
		},
	}
}

// CreateRGBSnapshot creates a unified RGB snapshot
func CreateRGBSnapshot(testName, stepName string, cells [][]RGBCellYAML, width, height int, cursorX, cursorY int, cursorVisible bool) *UnifiedSnapshot {
	// Calculate color statistics
	palette := calculateColorPalette(cells)
	
	return &UnifiedSnapshot{
		Version: "1.0",
		Metadata: SnapshotMetadata{
			TestName:     testName,
			StepName:     stepName,
			SnapshotType: "rgb",
			CreatedAt:    time.Now().UTC(),
			Dimensions:   SnapshotDimensions{Width: width, Height: height},
			Cursor:       SnapshotCursor{X: cursorX, Y: cursorY, Visible: cursorVisible},
		},
		Content: SnapshotContent{
			Type:         "rgb",
			ScreenCells:  cells,
			ColorPalette: palette,
		},
	}
}

// calculateColorPalette analyzes the cells and generates color statistics
func calculateColorPalette(cells [][]RGBCellYAML) *ColorPalette {
	uniqueColors := make(map[string]bool)
	stats := ColorStats{}
	
	for _, row := range cells {
		for _, cell := range row {
			// Count foreground colors
			if cell.FG != "" {
				uniqueColors[cell.FG] = true
				stats.countColor(cell.FG)
			} else {
				stats.DefaultCount++
			}
			
			// Count background colors  
			if cell.BG != "" {
				uniqueColors[cell.BG] = true
				stats.countColor(cell.BG)
			} else {
				stats.DefaultCount++
			}
		}
	}
	
	// Convert unique colors to sorted slice
	var colorList []string
	for color := range uniqueColors {
		colorList = append(colorList, color)
	}
	
	return &ColorPalette{
		UniqueColors: colorList,
		ColorStats:   stats,
	}
}

// countColor increments the appropriate counter based on color format
func (cs *ColorStats) countColor(color string) {
	switch {
	case color == "default":
		cs.DefaultCount++
	case len(color) > 0 && color[0] == 'b':
		cs.BiosCount++
	case len(color) > 0 && color[0] == '#':
		cs.RGBCount++
	case len(color) > 0 && color[0] == 'x':
		cs.XTermCount++
	}
}

// SaveYAML saves the snapshot to a YAML file
func (s *UnifiedSnapshot) SaveYAML(filePath string) error {
	// Ensure the directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()
	
	encoder := yaml.NewEncoder(file)
	encoder.SetIndent(2)
	defer encoder.Close()
	
	return encoder.Encode(s)
}

// LoadYAML loads a snapshot from a YAML file
func LoadYAML(filePath string) (*UnifiedSnapshot, error) {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // File doesn't exist
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()
	
	return ParseYAML(file)
}

// ParseYAML parses a snapshot from a YAML reader with JSON Schema validation
func ParseYAML(reader io.Reader) (*UnifiedSnapshot, error) {
	decoder := yaml.NewDecoder(reader)
	
	var snapshot UnifiedSnapshot
	if err := decoder.Decode(&snapshot); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	
	// Validate against JSON schema
	if err := ValidateWithJSONSchema(&snapshot); err != nil {
		return nil, fmt.Errorf("JSON schema validation failed: %w", err)
	}
	
	return &snapshot, nil
}

// GetFileName generates a standardized filename for the snapshot
func (s *UnifiedSnapshot) GetFileName() string {
	return fmt.Sprintf("%s_%s.yaml", s.Metadata.StepName, s.Metadata.SnapshotType)
}

// Compare compares two snapshots and returns differences
func (s *UnifiedSnapshot) Compare(other *UnifiedSnapshot) (bool, []string, error) {
	var diffs []string
	
	// Check metadata compatibility
	if s.Metadata.SnapshotType != other.Metadata.SnapshotType {
		return false, []string{fmt.Sprintf("Snapshot type mismatch: %s vs %s", 
			s.Metadata.SnapshotType, other.Metadata.SnapshotType)}, nil
	}
	
	if s.Metadata.Dimensions.Width != other.Metadata.Dimensions.Width ||
	   s.Metadata.Dimensions.Height != other.Metadata.Dimensions.Height {
		diffs = append(diffs, fmt.Sprintf("Dimension mismatch: %dx%d vs %dx%d",
			s.Metadata.Dimensions.Width, s.Metadata.Dimensions.Height,
			other.Metadata.Dimensions.Width, other.Metadata.Dimensions.Height))
	}
	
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

// compareTextContent compares text-only content
func (s *UnifiedSnapshot) compareTextContent(other *UnifiedSnapshot, diffs []string) (bool, []string, error) {
	if len(s.Content.ScreenLines) != len(other.Content.ScreenLines) {
		diffs = append(diffs, fmt.Sprintf("Line count mismatch: %d vs %d",
			len(s.Content.ScreenLines), len(other.Content.ScreenLines)))
		return false, diffs, nil
	}
	
	for i, line1 := range s.Content.ScreenLines {
		line2 := other.Content.ScreenLines[i]
		if line1 != line2 {
			diffs = append(diffs, fmt.Sprintf("Line %d differs:\n  Expected: %q\n  Actual:   %q", 
				i+1, line1, line2))
		}
	}
	
	return len(diffs) == 0, diffs, nil
}

// compareRGBLayeredContent compares RGB layered content
func (s *UnifiedSnapshot) compareRGBLayeredContent(other *UnifiedSnapshot, diffs []string) (bool, []string, error) {
	// Compare text layers
	if len(s.Content.TextLayer) != len(other.Content.TextLayer) {
		diffs = append(diffs, fmt.Sprintf("Text layer row count mismatch: %d vs %d",
			len(s.Content.TextLayer), len(other.Content.TextLayer)))
		return false, diffs, nil
	}
	
	for i, line1 := range s.Content.TextLayer {
		line2 := other.Content.TextLayer[i]
		if line1 != line2 {
			diffs = append(diffs, fmt.Sprintf("Text layer line %d differs:\n  Expected: %q\n  Actual:   %q", 
				i+1, line1, line2))
		}
	}
	
	// Compare style layers
	if len(s.Content.StyleLayer) != len(other.Content.StyleLayer) {
		diffs = append(diffs, fmt.Sprintf("Style layer row count mismatch: %d vs %d",
			len(s.Content.StyleLayer), len(other.Content.StyleLayer)))
		return false, diffs, nil
	}
	
	for i, line1 := range s.Content.StyleLayer {
		line2 := other.Content.StyleLayer[i]
		if line1 != line2 {
			diffs = append(diffs, fmt.Sprintf("Style layer line %d differs:\n  Expected: %q\n  Actual:   %q", 
				i+1, line1, line2))
			// Add visual comparison to make it clearer
			if i > 0 && i-1 < len(s.Content.TextLayer) {
				diffs = append(diffs, fmt.Sprintf("  Text context: %q", s.Content.TextLayer[i]))
			}
		}
	}
	
	return len(diffs) == 0, diffs, nil
}

// compareRGBContent compares RGB content
func (s *UnifiedSnapshot) compareRGBContent(other *UnifiedSnapshot, diffs []string) (bool, []string, error) {
	if len(s.Content.ScreenCells) != len(other.Content.ScreenCells) {
		diffs = append(diffs, fmt.Sprintf("Row count mismatch: %d vs %d",
			len(s.Content.ScreenCells), len(other.Content.ScreenCells)))
		return false, diffs, nil
	}
	
	for y, row1 := range s.Content.ScreenCells {
		row2 := other.Content.ScreenCells[y]
		if len(row1) != len(row2) {
			diffs = append(diffs, fmt.Sprintf("Column count mismatch at row %d: %d vs %d",
				y, len(row1), len(row2)))
			continue
		}
		
		for x, cell1 := range row1 {
			cell2 := row2[x]
			if !s.cellsEqual(cell1, cell2) {
				diffs = append(diffs, fmt.Sprintf("Cell differs at (%d,%d): %+v vs %+v",
					x, y, cell1, cell2))
			}
		}
	}
	
	return len(diffs) == 0, diffs, nil
}

// cellsEqual compares two RGB cells for equality
func (s *UnifiedSnapshot) cellsEqual(cell1, cell2 RGBCellYAML) bool {
	if cell1.Char != cell2.Char || cell1.FG != cell2.FG || cell1.BG != cell2.BG {
		return false
	}
	
	// Compare styles
	if len(cell1.Style) != len(cell2.Style) {
		return false
	}
	
	styleMap1 := make(map[string]bool)
	for _, style := range cell1.Style {
		styleMap1[style] = true
	}
	
	for _, style := range cell2.Style {
		if !styleMap1[style] {
			return false
		}
	}
	
	return true
}

var (
	schemaCompiler *jsonschema.Compiler
	compiledSchema *jsonschema.Schema
)

// initSchema initializes the JSON Schema validator
func initSchema() error {
	if compiledSchema != nil {
		return nil // Already initialized
	}
	
	// Parse the embedded schema JSON
	var schemaObj interface{}
	if err := json.Unmarshal(schemaJSON, &schemaObj); err != nil {
		return fmt.Errorf("failed to parse embedded schema JSON: %w", err)
	}
	
	// Create compiler 
	schemaCompiler = jsonschema.NewCompiler()
	schemaCompiler.DefaultDraft(jsonschema.Draft7) // Our schema uses Draft 7
	
	// Add the schema object directly
	if err := schemaCompiler.AddResource("snapshot-schema.json", schemaObj); err != nil {
		return fmt.Errorf("failed to add schema resource: %w", err)
	}
	
	var err error
	compiledSchema, err = schemaCompiler.Compile("snapshot-schema.json")
	if err != nil {
		return fmt.Errorf("failed to compile schema: %w", err)
	}
	
	return nil
}

// ValidateWithJSONSchema validates a snapshot using the JSON Schema
func ValidateWithJSONSchema(snapshot *UnifiedSnapshot) error {
	// Initialize schema if needed
	if err := initSchema(); err != nil {
		return fmt.Errorf("schema initialization failed: %w", err)
	}
	
	// Convert snapshot to JSON for validation
	jsonData, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("failed to marshal snapshot to JSON: %w", err)
	}
	
	// Parse JSON data for validation
	var data interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return fmt.Errorf("failed to unmarshal JSON data: %w", err)
	}
	
	// Validate against schema
	if err := compiledSchema.Validate(data); err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}
	
	return nil
}