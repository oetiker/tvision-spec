package tvision

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RGBCell represents a cell with full color information
type RGBCell struct {
	Rune  rune
	FgType TColorType    // BIOS, RGB, XTerm, or Default
	FgData uint32        // Color data (RGB value or index)
	BgType TColorType    
	BgData uint32
	Style  uint16        // Style flags (bold, italic, etc.)
}

// RGBSnapshot captures full RGB color information
type RGBSnapshot struct {
	TestName      string
	StepName      string
	Width         int
	Height        int
	Content       [][]RGBCell
	CursorX       int
	CursorY       int
	CursorVisible bool
}

// CaptureRGBSnapshot captures the current screen with full RGB colors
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

// ToText converts RGB snapshot to text format with full color data
func (s *RGBSnapshot) ToText() string {
	var sb strings.Builder
	
	// Header
	sb.WriteString("=== RGB SNAPSHOT ===\n")
	sb.WriteString(fmt.Sprintf("Test: %s\n", s.TestName))
	sb.WriteString(fmt.Sprintf("Step: %s\n", s.StepName))
	sb.WriteString(fmt.Sprintf("Size: %dx%d\n", s.Width, s.Height))
	if s.CursorVisible {
		sb.WriteString(fmt.Sprintf("Cursor: %d,%d\n", s.CursorX, s.CursorY))
	} else {
		sb.WriteString("Cursor: hidden\n")
	}
	sb.WriteString("---\n")
	
	// Content section - just the characters
	for y := 0; y < s.Height; y++ {
		for x := 0; x < s.Width; x++ {
			r := s.Content[y][x].Rune
			if r == 0 {
				r = ' '
			}
			sb.WriteRune(r)
		}
		if y < s.Height-1 {
			sb.WriteRune('\n')
		}
	}
	
	sb.WriteString("\n--- RGB COLORS ---\n")
	
	// Color data - only save non-default cells
	// Format: y,x,fgType,fgData,bgType,bgData,style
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
	
	sb.WriteString("---\n")
	return sb.String()
}

// formatColor formats a color based on its type
func formatColor(typ TColorType, data uint32) string {
	switch typ {
	case ColorTypeDefault:
		return "def"
	case ColorTypeBIOS:
		return fmt.Sprintf("b%d", data)
	case ColorTypeRGB:
		r := (data >> 16) & 0xFF
		g := (data >> 8) & 0xFF
		b := data & 0xFF
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	case ColorTypeXTerm:
		return fmt.Sprintf("x%d", data)
	default:
		return "?"
	}
}

// formatStyle formats style flags
func formatStyle(style uint16) string {
	if style == 0 {
		return "-"
	}
	
	var flags []string
	if style&StyleBold != 0 {
		flags = append(flags, "B")
	}
	if style&StyleItalic != 0 {
		flags = append(flags, "I")
	}
	if style&StyleUnderline != 0 {
		flags = append(flags, "U")
	}
	if style&StyleBlink != 0 {
		flags = append(flags, "K")
	}
	if style&StyleReverse != 0 {
		flags = append(flags, "R")
	}
	if style&StyleStrike != 0 {
		flags = append(flags, "S")
	}
	
	return strings.Join(flags, "")
}

// parseColor parses a color string back to type and data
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

// ParseRGBSnapshot parses an RGB snapshot from text
func ParseRGBSnapshot(r io.Reader) (*RGBSnapshot, error) {
	_ = bufio.NewScanner(r) // TODO: Implement full parsing
	snapshot := &RGBSnapshot{}
	
	// Parse header and content similar to before...
	// (implementation details omitted for brevity)
	
	return snapshot, nil
}

// CompareRGB compares two RGB snapshots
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
				diffs = append(diffs, fmt.Sprintf("Char at (%d,%d): '%c' → '%c'", x, y, c1.Rune, c2.Rune))
			}
			
			// Check colors
			if c1.FgType != c2.FgType || c1.FgData != c2.FgData {
				equal = false
				diffs = append(diffs, fmt.Sprintf("Fg at (%d,%d): %s → %s",
					x, y,
					formatColor(c1.FgType, c1.FgData),
					formatColor(c2.FgType, c2.FgData)))
			}
			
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

// VisualizeRGB creates a visual representation of colors
func (s *RGBSnapshot) VisualizeRGB() string {
	var sb strings.Builder
	
	sb.WriteString("=== RGB COLOR VISUALIZATION ===\n")
	sb.WriteString("Format: [fg/bg] where:\n")
	sb.WriteString("  b# = BIOS color (0-15)\n")
	sb.WriteString("  #RRGGBB = RGB hex color\n")
	sb.WriteString("  x# = XTerm-256 color\n")
	sb.WriteString("  def = Terminal default\n\n")
	
	// Show first 5 lines as example
	for y := 0; y < s.Height && y < 5; y++ {
		// Text line
		sb.WriteString("Text: ")
		for x := 0; x < s.Width && x < 40; x++ {
			r := s.Content[y][x].Rune
			if r == 0 || r == ' ' {
				sb.WriteRune('·')
			} else {
				sb.WriteRune(r)
			}
		}
		sb.WriteString("\n")
		
		// Foreground colors
		sb.WriteString("Fg:   ")
		for x := 0; x < s.Width && x < 40; x++ {
			cell := s.Content[y][x]
			color := formatColor(cell.FgType, cell.FgData)
			sb.WriteString(fmt.Sprintf("%-8s", color))
		}
		sb.WriteString("\n")
		
		// Background colors
		sb.WriteString("Bg:   ")
		for x := 0; x < s.Width && x < 40; x++ {
			cell := s.Content[y][x]
			color := formatColor(cell.BgType, cell.BgData)
			sb.WriteString(fmt.Sprintf("%-8s", color))
		}
		sb.WriteString("\n\n")
	}
	
	// Color statistics
	colorStats := s.getColorStats()
	sb.WriteString("=== COLOR USAGE ===\n")
	sb.WriteString(fmt.Sprintf("BIOS colors: %d cells\n", colorStats.biosCount))
	sb.WriteString(fmt.Sprintf("RGB colors: %d cells\n", colorStats.rgbCount))
	sb.WriteString(fmt.Sprintf("XTerm colors: %d cells\n", colorStats.xtermCount))
	sb.WriteString(fmt.Sprintf("Default colors: %d cells\n", colorStats.defaultCount))
	
	if len(colorStats.uniqueRGB) > 0 {
		sb.WriteString("\nUnique RGB colors used:\n")
		for rgb := range colorStats.uniqueRGB {
			sb.WriteString(fmt.Sprintf("  %s\n", rgb))
		}
	}
	
	return sb.String()
}

type colorStatistics struct {
	biosCount    int
	rgbCount     int
	xtermCount   int
	defaultCount int
	uniqueRGB    map[string]bool
}

func (s *RGBSnapshot) getColorStats() colorStatistics {
	stats := colorStatistics{
		uniqueRGB: make(map[string]bool),
	}
	
	for y := 0; y < s.Height; y++ {
		for x := 0; x < s.Width; x++ {
			cell := s.Content[y][x]
			
			// Count foreground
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
			
			// Count background
			switch cell.BgType {
			case ColorTypeBIOS:
				stats.biosCount++
			case ColorTypeRGB:
				stats.rgbCount++
				stats.uniqueRGB[formatColor(cell.BgType, cell.BgData)] = true
			case ColorTypeXTerm:
				stats.xtermCount++
			case ColorTypeDefault:
				stats.defaultCount++
			}
		}
	}
	
	return stats
}