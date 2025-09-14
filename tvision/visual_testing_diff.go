package tvision

import (
	"fmt"
	"strings"
	
	"github.com/oetiker/tvision-go/internal/platform"
)

// ANSI color codes for terminal output
const (
	ansiReset     = "\033[0m"
	ansiRed       = "\033[31m"
	ansiGreen     = "\033[32m"
	ansiYellow    = "\033[33m"
	ansiBlue      = "\033[34m"
	ansiMagenta   = "\033[35m"
	ansiCyan      = "\033[36m"
	ansiBgRed     = "\033[41m"
	ansiBgGreen   = "\033[42m"
	ansiBgYellow  = "\033[43m"
	ansiBold      = "\033[1m"
	ansiDim       = "\033[2m"
)

// DiffType represents the type of difference
type DiffType int

const (
	DiffEqual DiffType = iota
	DiffAdded
	DiffRemoved
	DiffChanged
)

// LineDiff represents a difference in a single line
type LineDiff struct {
	LineNum  int
	Type     DiffType
	Expected string
	Actual   string
	Changes  []CharChange // Character-level changes within the line
}

// CharChange represents a character-level change
type CharChange struct {
	Position int
	Type     DiffType
	Expected rune
	Actual   rune
}

// VisualDiff compares two snapshots and produces a colored diff
type VisualDiff struct {
	Expected  *platform.Snapshot
	Actual    *platform.Snapshot
	LineDiffs []LineDiff
	Summary   DiffSummary
}

// DiffSummary provides statistics about the differences
type DiffSummary struct {
	TotalLines    int
	ChangedLines  int
	AddedLines    int
	RemovedLines  int
	IdenticalLines int
}

// NewVisualDiff creates a new visual diff between two snapshots
func NewVisualDiff(expected, actual *platform.Snapshot) *VisualDiff {
	vd := &VisualDiff{
		Expected: expected,
		Actual:   actual,
	}
	vd.compute()
	return vd
}

// compute calculates the differences between snapshots
func (vd *VisualDiff) compute() {
	// Check for size mismatch
	if vd.Expected.Width != vd.Actual.Width || vd.Expected.Height != vd.Actual.Height {
		// Handle size mismatch as a special case
		vd.Summary.TotalLines = max(vd.Expected.Height, vd.Actual.Height)
		vd.Summary.ChangedLines = vd.Summary.TotalLines
		return
	}
	
	vd.Summary.TotalLines = vd.Expected.Height
	
	// Compare line by line
	for y := 0; y < vd.Expected.Height; y++ {
		expectedLine := vd.getLine(vd.Expected, y)
		actualLine := vd.getLine(vd.Actual, y)
		
		if expectedLine != actualLine {
			// Lines differ - compute character-level diff
			diff := LineDiff{
				LineNum:  y + 1,
				Type:     DiffChanged,
				Expected: expectedLine,
				Actual:   actualLine,
			}
			
			// Find character-level differences
			diff.Changes = vd.findCharChanges(expectedLine, actualLine)
			
			vd.LineDiffs = append(vd.LineDiffs, diff)
			vd.Summary.ChangedLines++
		} else {
			vd.Summary.IdenticalLines++
		}
	}
}

// getLine extracts a line as a string from a snapshot
func (vd *VisualDiff) getLine(snapshot *platform.Snapshot, y int) string {
	if y >= snapshot.Height {
		return ""
	}
	
	var sb strings.Builder
	for x := 0; x < snapshot.Width; x++ {
		r := snapshot.Content[y][x].Rune
		if r == 0 {
			r = ' '
		}
		sb.WriteRune(r)
	}
	return strings.TrimRight(sb.String(), " ")
}

// findCharChanges finds character-level differences in two strings
func (vd *VisualDiff) findCharChanges(expected, actual string) []CharChange {
	var changes []CharChange
	
	// Pad strings to same length for comparison
	maxLen := max(len(expected), len(actual))
	expRunes := []rune(expected)
	actRunes := []rune(actual)
	
	for i := 0; i < maxLen; i++ {
		var expRune, actRune rune
		
		if i < len(expRunes) {
			expRune = expRunes[i]
		} else {
			expRune = ' '
		}
		
		if i < len(actRunes) {
			actRune = actRunes[i]
		} else {
			actRune = ' '
		}
		
		if expRune != actRune {
			changes = append(changes, CharChange{
				Position: i,
				Type:     DiffChanged,
				Expected: expRune,
				Actual:   actRune,
			})
		}
	}
	
	return changes
}

// Print outputs the diff to the console with ANSI colors
func (vd *VisualDiff) Print() {
	if vd.Expected.Width != vd.Actual.Width || vd.Expected.Height != vd.Actual.Height {
		vd.printSizeMismatch()
		return
	}
	
	if len(vd.LineDiffs) == 0 {
		fmt.Printf("%s✓ Snapshots are identical%s\n", ansiGreen, ansiReset)
		return
	}
	
	// Print header
	fmt.Printf("%s=== VISUAL DIFF ===%s\n", ansiBold, ansiReset)
	fmt.Printf("Test: %s\n", vd.Expected.TestName)
	fmt.Printf("Step: %s\n", vd.Expected.StepName)
	fmt.Println()
	
	// Print differences
	for _, diff := range vd.LineDiffs {
		vd.printLineDiff(diff)
	}
	
	// Print summary
	vd.printSummary()
}

// printSizeMismatch handles size differences
func (vd *VisualDiff) printSizeMismatch() {
	fmt.Printf("%s=== SIZE MISMATCH ===%s\n", ansiBold+ansiRed, ansiReset)
	fmt.Printf("Expected: %d×%d\n", vd.Expected.Width, vd.Expected.Height)
	fmt.Printf("Actual:   %d×%d\n", vd.Actual.Width, vd.Actual.Height)
}

// printLineDiff prints a single line difference
func (vd *VisualDiff) printLineDiff(diff LineDiff) {
	fmt.Printf("%sLine %d:%s\n", ansiYellow, diff.LineNum, ansiReset)
	
	// Print expected line with highlighting
	fmt.Printf("  %s- Expected: %s", ansiRed, ansiReset)
	vd.printLineWithHighlights(diff.Expected, diff.Changes, true)
	
	// Print actual line with highlighting
	fmt.Printf("  %s+ Actual:   %s", ansiGreen, ansiReset)
	vd.printLineWithHighlights(diff.Actual, diff.Changes, false)
	
	// Print change indicators if helpful
	if len(diff.Changes) > 0 && len(diff.Changes) < 10 {
		vd.printChangeIndicators(diff.Changes)
	}
	
	fmt.Println()
}

// printLineWithHighlights prints a line with character differences highlighted
func (vd *VisualDiff) printLineWithHighlights(line string, changes []CharChange, isExpected bool) {
	if len(changes) == 0 {
		fmt.Println(line)
		return
	}
	
	runes := []rune(line)
	changeMap := make(map[int]bool)
	for _, ch := range changes {
		changeMap[ch.Position] = true
	}
	
	inHighlight := false
	for i, r := range runes {
		if changeMap[i] {
			if !inHighlight {
				if isExpected {
					fmt.Print(ansiBgRed)
				} else {
					fmt.Print(ansiBgGreen)
				}
				inHighlight = true
			}
			fmt.Printf("%c", r)
		} else {
			if inHighlight {
				fmt.Print(ansiReset)
				inHighlight = false
			}
			fmt.Printf("%c", r)
		}
	}
	
	if inHighlight {
		fmt.Print(ansiReset)
	}
	fmt.Println()
}

// printChangeIndicators shows where changes occurred
func (vd *VisualDiff) printChangeIndicators(changes []CharChange) {
	if len(changes) == 0 {
		return
	}
	
	// Build indicator line
	maxPos := 0
	for _, ch := range changes {
		if ch.Position > maxPos {
			maxPos = ch.Position
		}
	}
	
	fmt.Printf("  %s           ", ansiDim)
	for i := 0; i <= maxPos && i < 80; i++ {
		found := false
		for _, ch := range changes {
			if ch.Position == i {
				found = true
				break
			}
		}
		
		if found {
			fmt.Print("^")
		} else {
			fmt.Print(" ")
		}
	}
	fmt.Printf("%s\n", ansiReset)
}

// printSummary prints the diff summary
func (vd *VisualDiff) printSummary() {
	fmt.Printf("\n%s=== SUMMARY ===%s\n", ansiBold, ansiReset)
	
	if vd.Summary.ChangedLines == 0 {
		fmt.Printf("%s✓ All %d lines match%s\n", ansiGreen, vd.Summary.TotalLines, ansiReset)
	} else {
		fmt.Printf("Total lines: %d\n", vd.Summary.TotalLines)
		fmt.Printf("%sChanged:     %d%s\n", ansiYellow, vd.Summary.ChangedLines, ansiReset)
		fmt.Printf("%sIdentical:   %d%s\n", ansiGreen, vd.Summary.IdenticalLines, ansiReset)
		
		percentage := float64(vd.Summary.ChangedLines) * 100.0 / float64(vd.Summary.TotalLines)
		
		color := ansiYellow
		if percentage > 50 {
			color = ansiRed
		} else if percentage < 10 {
			color = ansiGreen
		}
		
		fmt.Printf("%sDifference:  %.1f%%%s\n", color, percentage, ansiReset)
	}
}

// GetSimpleText returns a simple text representation without ANSI codes
func (vd *VisualDiff) GetSimpleText() string {
	var sb strings.Builder
	
	if vd.Expected.Width != vd.Actual.Width || vd.Expected.Height != vd.Actual.Height {
		sb.WriteString(fmt.Sprintf("Size mismatch: %d×%d vs %d×%d\n",
			vd.Expected.Width, vd.Expected.Height,
			vd.Actual.Width, vd.Actual.Height))
		return sb.String()
	}
	
	for _, diff := range vd.LineDiffs {
		sb.WriteString(fmt.Sprintf("Line %d:\n", diff.LineNum))
		sb.WriteString(fmt.Sprintf("  Expected: %s\n", diff.Expected))
		sb.WriteString(fmt.Sprintf("  Actual:   %s\n", diff.Actual))
	}
	
	return sb.String()
}

// HasDifferences returns true if there are any differences
func (vd *VisualDiff) HasDifferences() bool {
	return len(vd.LineDiffs) > 0 ||
		vd.Expected.Width != vd.Actual.Width ||
		vd.Expected.Height != vd.Actual.Height
}

