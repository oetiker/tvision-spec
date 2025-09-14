package tvision

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	
	"github.com/oetiker/tvision-go/internal/platform"
)

// SnapshotManager handles loading and saving snapshots
type SnapshotManager struct {
	baseDir string
	update  bool // Whether to update snapshots instead of comparing
}

// NewSnapshotManager creates a new snapshot manager
func NewSnapshotManager(baseDir string, update bool) *SnapshotManager {
	return &SnapshotManager{
		baseDir: baseDir,
		update:  update,
	}
}

// LoadSnapshot loads a snapshot from disk
func (sm *SnapshotManager) LoadSnapshot(name string) (*platform.Snapshot, error) {
	path := sm.getSnapshotPath(name)
	
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) && sm.update {
			// In update mode, missing snapshot is OK
			return nil, nil
		}
		return nil, fmt.Errorf("failed to open snapshot: %w", err)
	}
	defer file.Close()
	
	return parseSnapshot(file)
}

// SaveSnapshot saves a snapshot to disk
func (sm *SnapshotManager) SaveSnapshot(name string, snapshot *platform.Snapshot) error {
	path := sm.getSnapshotPath(name)
	
	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create snapshot directory: %w", err)
	}
	
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create snapshot file: %w", err)
	}
	defer file.Close()
	
	if _, err := file.WriteString(snapshot.ToText()); err != nil {
		return fmt.Errorf("failed to write snapshot: %w", err)
	}
	
	return nil
}

// CompareOrUpdate compares a snapshot with expected, or updates if in update mode
func (sm *SnapshotManager) CompareOrUpdate(name string, actual *platform.Snapshot) (bool, []string, error) {
	if sm.update {
		// Update mode: save the snapshot
		if err := sm.SaveSnapshot(name, actual); err != nil {
			return false, nil, err
		}
		return true, nil, nil
	}
	
	// Compare mode: load and compare
	expected, err := sm.LoadSnapshot(name)
	if err != nil {
		return false, nil, err
	}
	
	if expected == nil {
		return false, []string{"Snapshot not found"}, nil
	}
	
	equal, diffs := expected.CompareContent(actual)
	return equal, diffs, nil
}

// getSnapshotPath returns the full path for a snapshot file
func (sm *SnapshotManager) getSnapshotPath(name string) string {
	// Ensure .snapshot extension
	if !strings.HasSuffix(name, ".snapshot") {
		name = name + ".snapshot"
	}
	return filepath.Join(sm.baseDir, name)
}

// parseSnapshot parses a snapshot from a reader
func parseSnapshot(r io.Reader) (*platform.Snapshot, error) {
	scanner := bufio.NewScanner(r)
	snapshot := &platform.Snapshot{
		Timestamp: time.Now(),
	}
	
	// States for parsing
	const (
		stateHeader = iota
		stateContent
		stateFooter
	)
	state := stateHeader
	
	var contentLines []string
	lineNum := 0
	
	for scanner.Scan() {
		line := scanner.Text()
		
		switch state {
		case stateHeader:
			if strings.HasPrefix(line, "===") {
				continue
			}
			if strings.HasPrefix(line, "Test: ") {
				snapshot.TestName = strings.TrimPrefix(line, "Test: ")
			} else if strings.HasPrefix(line, "Step: ") {
				snapshot.StepName = strings.TrimPrefix(line, "Step: ")
			} else if strings.HasPrefix(line, "Size: ") {
				var w, h int
				if _, err := fmt.Sscanf(line, "Size: %dx%d", &w, &h); err == nil {
					snapshot.Width = w
					snapshot.Height = h
				}
			} else if strings.HasPrefix(line, "Cursor: ") {
				cursor := strings.TrimPrefix(line, "Cursor: ")
				if cursor == "hidden" {
					snapshot.CursorVisible = false
				} else {
					snapshot.CursorVisible = true
					fmt.Sscanf(cursor, "%d,%d", &snapshot.CursorX, &snapshot.CursorY)
				}
			} else if line == "---" {
				state = stateContent
				// Initialize content buffer
				snapshot.Content = make([][]platform.Cell, snapshot.Height)
				for i := range snapshot.Content {
					snapshot.Content[i] = make([]platform.Cell, snapshot.Width)
				}
			}
			
		case stateContent:
			if line == "---" {
				state = stateFooter
				break
			}
			
			// Add content line
			if lineNum < snapshot.Height {
				contentLines = append(contentLines, line)
				// Convert line to cells
				runes := []rune(line)
				for x := 0; x < snapshot.Width && x < len(runes); x++ {
					snapshot.Content[lineNum][x] = platform.Cell{
						Rune: runes[x],
					}
				}
				// Fill remaining cells with spaces
				for x := len(runes); x < snapshot.Width; x++ {
					snapshot.Content[lineNum][x] = platform.Cell{
						Rune: ' ',
					}
				}
				lineNum++
			}
			
		case stateFooter:
			// Footer content, ignore for now
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to parse snapshot: %w", err)
	}
	
	// Fill any remaining lines with spaces
	for y := lineNum; y < snapshot.Height; y++ {
		for x := 0; x < snapshot.Width; x++ {
			snapshot.Content[y][x] = platform.Cell{
				Rune: ' ',
			}
		}
	}
	
	return snapshot, nil
}