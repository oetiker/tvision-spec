package tvision

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// RGBLayeredContent represents the new layered RGB format
type RGBLayeredContent struct {
	Type        string            `yaml:"type" json:"type"` // "rgb_layered"
	TextLayer   []string          `yaml:"text_layer" json:"text_layer"`
	StyleLayer  []string          `yaml:"style_layer" json:"style_layer"`
	StyleLegend map[rune]StyleDef `yaml:"style_legend" json:"style_legend"`
}

// StyleDef represents a style definition in the legend
type StyleDef struct {
	FG    string   `yaml:"fg,omitempty" json:"fg,omitempty"`
	BG    string   `yaml:"bg,omitempty" json:"bg,omitempty"`
	Style []string `yaml:"style,omitempty" json:"style,omitempty"`
}

// StyleKey is used to uniquely identify a style combination
type styleKey struct {
	fg    string
	bg    string
	style string // joined style attributes
}

// Unicode ranges for style symbols
var styleSymbolRanges = [][]rune{
	// First use ASCII symbols for most common styles
	{'░', '▒', '▓', '█', '▀', '▄', '▌', '▐', '■', '□', '▪', '▫', '●', '○', '◆', '◇'},
	// Then Greek letters
	{'α', 'β', 'γ', 'δ', 'ε', 'ζ', 'η', 'θ', 'ι', 'κ', 'λ', 'μ', 'ν', 'ξ', 'π', 'ρ', 'σ', 'τ', 'φ', 'χ', 'ψ', 'ω'},
	// Mathematical symbols
	{'∅', '∆', '∇', '∂', '∑', '∏', '√', '∞', '∫', '≈', '≠', '≤', '≥', '±', '÷', '×'},
	// Box drawing double lines (for special cases)
	{'╔', '╗', '╚', '╝', '║', '═', '╠', '╣', '╦', '╩', '╬'},
	// Geometric shapes
	{'◈', '◉', '◊', '◐', '◑', '◒', '◓', '◔', '◕', '◖', '◗'},
	// Arrows (for navigation indicators)
	{'↑', '↓', '←', '→', '↔', '↕', '⇐', '⇒', '⇔', '⇕'},
}

// captureRGBLayered captures the screen in the new layered format
func captureRGBLayered(screen *TScreen, testName, stepName string) *UnifiedSnapshot {
	width, height := screen.GetSize()
	cursorX, cursorY := screen.cursorX, screen.cursorY
	cursorVisible := screen.cursorVisible
	
	// Build style map
	styleMap := make(map[styleKey]rune)
	var styleSymbols []rune
	symbolIndex := 0
	
	// Flatten symbol ranges
	for _, rangeSymbols := range styleSymbolRanges {
		styleSymbols = append(styleSymbols, rangeSymbols...)
	}
	
	// Read entire screen buffer once to avoid race conditions
	// Store both character and attributes for each cell
	type cell struct {
		ch   rune
		attr TColorAttr
	}
	screenBuffer := make([][]cell, height)
	for y := 0; y < height; y++ {
		screenBuffer[y] = make([]cell, width)
		for x := 0; x < width; x++ {
			ch, attr := screen.GetCell(x, y)
			screenBuffer[y][x] = cell{ch: ch, attr: attr}
		}
	}

	// First pass: collect all unique styles from the captured buffer
	uniqueStyles := make(map[styleKey]bool)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			key := makeStyleKey(screenBuffer[y][x].attr)
			uniqueStyles[key] = true
		}
	}
	
	// Sort styles for consistent symbol assignment
	var sortedStyles []styleKey
	for key := range uniqueStyles {
		sortedStyles = append(sortedStyles, key)
	}
	sort.Slice(sortedStyles, func(i, j int) bool {
		// Sort by frequency of use (bg color primarily)
		if sortedStyles[i].bg != sortedStyles[j].bg {
			return sortedStyles[i].bg < sortedStyles[j].bg
		}
		if sortedStyles[i].fg != sortedStyles[j].fg {
			return sortedStyles[i].fg < sortedStyles[j].fg
		}
		return sortedStyles[i].style < sortedStyles[j].style
	})
	
	// Assign symbols to styles
	for _, key := range sortedStyles {
		if symbolIndex < len(styleSymbols) {
			styleMap[key] = styleSymbols[symbolIndex]
			symbolIndex++
		} else {
			// Fallback if we run out of symbols (unlikely with 100+ symbols)
			styleMap[key] = '?'
		}
	}
	
	// Build text and style layers
	textLayer := make([]string, height)
	styleLayer := make([]string, height)
	
	for y := 0; y < height; y++ {
		textLine := make([]rune, width)
		styleLine := make([]rune, width)

		for x := 0; x < width; x++ {
			cell := screenBuffer[y][x]

			// Text layer
			if cell.ch == 0 || cell.ch == ' ' {
				textLine[x] = ' '
			} else {
				textLine[x] = cell.ch
			}

			// Style layer
			key := makeStyleKey(cell.attr)
			symbol, ok := styleMap[key]
			if !ok {
				// This should never happen now that we read atomically
				// Log it if it does for debugging
				symbol = '!'
				styleMap[key] = symbol
			}
			styleLine[x] = symbol
		}
		
		textLayer[y] = string(textLine)
		styleLayer[y] = string(styleLine)
	}
	
	// Build legend with string keys for proper YAML representation
	legend := make(map[string]StyleDef)
	for key, symbol := range styleMap {
		var styles []string
		if key.style != "" {
			styles = strings.Split(key.style, ",")
		}
		// Use string representation of the rune
		legend[string(symbol)] = StyleDef{
			FG:    key.fg,
			BG:    key.bg,
			Style: styles,
		}
	}
	
	// Create the snapshot
	return &UnifiedSnapshot{
		Version: "1.0",
		Metadata: SnapshotMetadata{
			TestName:     testName,
			StepName:     stepName,
			SnapshotType: "rgb_layered",
			CreatedAt:    time.Now().UTC(),
			Dimensions:   SnapshotDimensions{Width: width, Height: height},
			Cursor:       SnapshotCursor{X: cursorX, Y: cursorY, Visible: cursorVisible},
		},
		Content: SnapshotContent{
			Type: "rgb_layered",
			// We'll need to add these fields to SnapshotContent
			TextLayer:   textLayer,
			StyleLayer:  styleLayer,
			StyleLegend: legend,
		},
	}
}

// makeStyleKey creates a unique key for a style combination
func makeStyleKey(attr TColorAttr) styleKey {
	fg := colorToString(attr.Foreground)
	bg := colorToString(attr.Background)
	
	var styleAttrs []string
	if attr.Style&StyleBold != 0 {
		styleAttrs = append(styleAttrs, "bold")
	}
	if attr.Style&StyleUnderline != 0 {
		styleAttrs = append(styleAttrs, "underline")
	}
	if attr.Style&StyleReverse != 0 {
		styleAttrs = append(styleAttrs, "reverse")
	}
	if attr.Style&StyleBlink != 0 {
		styleAttrs = append(styleAttrs, "blink")
	}
	if attr.Style&StyleItalic != 0 {
		styleAttrs = append(styleAttrs, "italic")
	}
	if attr.Style&StyleStrike != 0 {
		styleAttrs = append(styleAttrs, "strike")
	}
	
	return styleKey{
		fg:    fg,
		bg:    bg,
		style: strings.Join(styleAttrs, ","),
	}
}

// colorToString converts a color to string representation
func colorToString(color TColorDesired) string {
	switch {
	case color.IsBIOS():
		return fmt.Sprintf("b%d", color.AsBIOS().Value)
	case color.IsRGB():
		rgb := color.AsRGB()
		return fmt.Sprintf("#%02x%02x%02x", rgb.R, rgb.G, rgb.B)
	case color.IsXTerm():
		return fmt.Sprintf("x%d", color.AsXTerm().Index)
	default:
		return "default"
	}
}