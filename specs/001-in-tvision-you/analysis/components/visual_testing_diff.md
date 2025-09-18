# Visual Testing Diff - Advanced Difference Detection System

## Overview
The `visual_testing_diff.go` file implements a sophisticated visual difference detection system that provides detailed analysis of changes between visual snapshots. This component enables precise identification of visual regressions with character-level accuracy and colorized output for easy debugging.

## Core Architecture

### VisualDiff Structure
```go
type VisualDiff struct {
    Expected  *platform.Snapshot  // Reference snapshot
    Actual    *platform.Snapshot  // Current snapshot
    LineDiffs []LineDiff          // Line-by-line differences
    Summary   DiffSummary         // Statistical summary
}
```

### Hierarchical Diff Types
```go
type DiffType int
const (
    DiffEqual DiffType = iota  // No difference
    DiffAdded                  // Content added
    DiffRemoved                // Content removed
    DiffChanged                // Content modified
)
```

**Multi-Level Analysis:**
- **Snapshot Level**: Overall comparison results
- **Line Level**: Individual line differences
- **Character Level**: Precise position-based changes

## Advanced Difference Detection

### Line-by-Line Analysis
```go
type LineDiff struct {
    LineNum  int           // 1-based line number
    Type     DiffType      // Type of line difference
    Expected string        // Expected line content
    Actual   string        // Actual line content
    Changes  []CharChange  // Character-level changes
}
```

### Character-Level Precision
```go
type CharChange struct {
    Position int      // Character position in line
    Type     DiffType // Type of character change
    Expected rune     // Expected character
    Actual   rune     // Actual character
}
```

**Precision Benefits:**
- **Exact Positioning**: Identifies specific character positions
- **Unicode Support**: Proper handling of international characters
- **Change Classification**: Distinguishes addition, removal, modification
- **Context Preservation**: Maintains surrounding content for clarity

## Sophisticated Comparison Engine

### Multi-Pass Analysis
```go
func (vd *VisualDiff) compute() {
    // 1. Check for size mismatch
    if vd.Expected.Width != vd.Actual.Width || vd.Expected.Height != vd.Actual.Height {
        vd.handleSizeMismatch()
        return
    }

    // 2. Line-by-line comparison
    for y := 0; y < vd.Expected.Height; y++ {
        expectedLine := vd.getLine(vd.Expected, y)
        actualLine := vd.getLine(vd.Actual, y)

        if expectedLine != actualLine {
            // 3. Character-level analysis
            diff := LineDiff{
                LineNum:  y + 1,
                Type:     DiffChanged,
                Expected: expectedLine,
                Actual:   actualLine,
                Changes:  vd.findCharChanges(expectedLine, actualLine),
            }
            vd.LineDiffs = append(vd.LineDiffs, diff)
        }
    }
}
```

**Analysis Strategy:**
1. **Size Validation**: Detects dimension changes
2. **Line Extraction**: Converts screen cells to text
3. **Content Comparison**: Identifies changed lines
4. **Character Analysis**: Pinpoints exact differences

### Content Extraction
```go
func (vd *VisualDiff) getLine(snapshot *platform.Snapshot, y int) string {
    var sb strings.Builder
    for x := 0; x < snapshot.Width; x++ {
        r := snapshot.Content[y][x].Rune
        if r == 0 {
            r = ' '  // Handle empty cells
        }
        sb.WriteRune(r)
    }
    return strings.TrimRight(sb.String(), " ")  // Remove trailing spaces
}
```

**Content Processing:**
- **Unicode Handling**: Proper rune extraction
- **Empty Cell Normalization**: Consistent space handling
- **Trailing Space Removal**: Prevents false positives from whitespace
- **Boundary Safety**: Handles screen buffer edges correctly

### Character Difference Algorithm
```go
func (vd *VisualDiff) findCharChanges(expected, actual string) []CharChange {
    var changes []CharChange

    // Normalize to same length
    maxLen := max(len(expected), len(actual))
    expRunes := []rune(expected)
    actRunes := []rune(actual)

    for i := 0; i < maxLen; i++ {
        var expRune, actRune rune

        // Handle different string lengths
        if i < len(expRunes) {
            expRune = expRunes[i]
        } else {
            expRune = ' '  // Padding character
        }

        if i < len(actRunes) {
            actRune = actRunes[i]
        } else {
            actRune = ' '  // Padding character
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
```

**Algorithm Features:**
- **Length Normalization**: Handles strings of different lengths
- **Position Accuracy**: Tracks exact character positions
- **Unicode Comparison**: Proper rune-based comparison
- **Space Padding**: Consistent handling of short lines

## Advanced Visualization System

### ANSI Color Support
```go
const (
    ansiReset     = "\033[0m"   // Reset all formatting
    ansiRed       = "\033[31m"  // Red text
    ansiGreen     = "\033[32m"  // Green text
    ansiYellow    = "\033[33m"  // Yellow text
    ansiBgRed     = "\033[41m"  // Red background
    ansiBgGreen   = "\033[42m"  // Green background
    ansiBold      = "\033[1m"   // Bold text
    ansiDim       = "\033[2m"   // Dimmed text
)
```

### Intelligent Highlighting
```go
func (vd *VisualDiff) printLineWithHighlights(line string, changes []CharChange, isExpected bool) {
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
                    fmt.Print(ansiBgRed)    // Red background for expected
                } else {
                    fmt.Print(ansiBgGreen)  // Green background for actual
                }
                inHighlight = true
            }
        } else {
            if inHighlight {
                fmt.Print(ansiReset)  // Reset formatting
                inHighlight = false
            }
        }
        fmt.Printf("%c", r)
    }
}
```

**Visualization Features:**
- **Character-Level Highlighting**: Highlights specific changed characters
- **Context Preservation**: Shows surrounding unchanged content
- **Color Coding**: Red for expected, green for actual
- **State Management**: Properly manages ANSI formatting state

### Change Indicators
```go
func (vd *VisualDiff) printChangeIndicators(changes []CharChange) {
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
            fmt.Print("^")  // Mark changed positions
        } else {
            fmt.Print(" ")
        }
    }
    fmt.Printf("%s\n", ansiReset)
}
```

**Indicator System:**
- **Position Markers**: Shows exact change positions with carets
- **Visual Alignment**: Aligns with content lines for clarity
- **Length Limiting**: Prevents overly long indicator lines
- **Dimmed Display**: Uses subtle formatting to avoid distraction

## Statistical Analysis

### Comprehensive Summary
```go
type DiffSummary struct {
    TotalLines     int  // Total lines compared
    ChangedLines   int  // Lines with differences
    AddedLines     int  // Lines only in actual
    RemovedLines   int  // Lines only in expected
    IdenticalLines int  // Lines that match exactly
}
```

### Percentage Calculations
```go
func (vd *VisualDiff) printSummary() {
    if vd.Summary.ChangedLines == 0 {
        fmt.Printf("✓ All %d lines match\n", vd.Summary.TotalLines)
    } else {
        percentage := float64(vd.Summary.ChangedLines) * 100.0 / float64(vd.Summary.TotalLines)

        // Color-code based on severity
        color := ansiYellow
        if percentage > 50 {
            color = ansiRed     // Major differences
        } else if percentage < 10 {
            color = ansiGreen   // Minor differences
        }

        fmt.Printf("%sDifference: %.1f%%%s\n", color, percentage, ansiReset)
    }
}
```

**Summary Features:**
- **Change Quantification**: Precise percentage calculations
- **Severity Assessment**: Color-coded based on change magnitude
- **Statistical Breakdown**: Detailed line-by-line statistics
- **Visual Indicators**: Clear success/failure indication

## Output Format Options

### Colorized Terminal Output
```go
func (vd *VisualDiff) Print() {
    fmt.Printf("%s=== VISUAL DIFF ===%s\n", ansiBold, ansiReset)
    fmt.Printf("Test: %s\n", vd.Expected.TestName)
    fmt.Printf("Step: %s\n", vd.Expected.StepName)

    for _, diff := range vd.LineDiffs {
        vd.printLineDiff(diff)
    }

    vd.printSummary()
}
```

### Plain Text Output
```go
func (vd *VisualDiff) GetSimpleText() string {
    var sb strings.Builder

    for _, diff := range vd.LineDiffs {
        sb.WriteString(fmt.Sprintf("Line %d:\n", diff.LineNum))
        sb.WriteString(fmt.Sprintf("  Expected: %s\n", diff.Expected))
        sb.WriteString(fmt.Sprintf("  Actual:   %s\n", diff.Actual))
    }

    return sb.String()
}
```

**Dual Format Support:**
- **Terminal Output**: Rich ANSI-colored display for interactive use
- **Plain Text**: Clean format for logging and automation
- **Context Preservation**: Both formats maintain complete context
- **Machine Readable**: Plain text suitable for parsing

## Size Mismatch Handling

### Dimension Change Detection
```go
func (vd *VisualDiff) printSizeMismatch() {
    fmt.Printf("%s=== SIZE MISMATCH ===%s\n", ansiBold+ansiRed, ansiReset)
    fmt.Printf("Expected: %d×%d\n", vd.Expected.Width, vd.Expected.Height)
    fmt.Printf("Actual:   %d×%d\n", vd.Actual.Width, vd.Actual.Height)
}
```

**Size Change Support:**
- **Immediate Detection**: Size mismatches caught early
- **Clear Reporting**: Explicit dimension comparison
- **Special Handling**: Different workflow for size changes
- **Prevents Crashes**: Avoids array bounds issues

## Integration Benefits

### Testing Framework Integration
The diff system integrates seamlessly with the visual testing framework:
- **Automatic Comparison**: Integrated into snapshot assertions
- **Detailed Reporting**: Rich output for test failures
- **Debug Support**: Visual diff available for investigation
- **CI/CD Friendly**: Both human and machine-readable output

### Development Workflow
- **Interactive Debugging**: Colorized terminal output for developers
- **Automated Testing**: Plain text format for automated analysis
- **Version Control**: Diff-friendly text format for code reviews
- **Continuous Integration**: Machine-parseable error messages

## Modernization Impact

### Original TVision Testing
- **Manual Inspection**: Visual changes detected manually
- **No Precision**: Entire screen comparison only
- **Limited Analysis**: No statistical or positional information
- **Poor Debugging**: No tooling for difference investigation

### Modern Difference Detection
- **Automated Analysis**: Precise difference detection
- **Character Precision**: Exact position identification
- **Statistical Insights**: Quantified change analysis
- **Rich Visualization**: Color-coded, highlighted differences
- **Multiple Output Formats**: Interactive and automated use cases
- **Debug Integration**: Seamless integration with development tools

### Quality Assurance Benefits
- **Regression Detection**: Catches subtle visual changes
- **Change Quantification**: Measures impact of modifications
- **Debug Acceleration**: Rapid identification of problem areas
- **Team Communication**: Clear visualization of changes for reviews

The visual diff system provides the analytical foundation for reliable visual testing, enabling developers to quickly identify, understand, and address visual changes with unprecedented precision and clarity.