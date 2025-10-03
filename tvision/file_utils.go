package tvision

import (
	"os"
	"path/filepath"
	"strings"
)

// File utility functions for TFileDialog and related components
// Based on C++ implementations from tfillist.cpp and tdircoll.cpp

// isWild checks if a path contains wildcard characters (* or ?)
// C++ reference: tdircoll.cpp lines 144-147
func isWild(path string) bool {
	return strings.ContainsAny(path, "?*")
}

// validFileName checks if a filename is valid
// C++ reference: tdircoll.cpp lines 108-131
func validFileName(fileName string) bool {
	if fileName == "" {
		return false
	}

	// Illegal characters in filenames (modern Unix/Windows subset)
	// C++ uses different sets for DOS vs modern, we use modern subset
	illegalChars := "<>|\"\\"

	// Split the path into components
	dir, name := filepath.Split(fileName)
	ext := filepath.Ext(name)
	nameWithoutExt := strings.TrimSuffix(name, ext)

	// Check if directory part is valid (if present)
	if dir != "" && dir != "." && dir != ".." {
		if !pathValid(dir) {
			return false
		}
	}

	// Check for illegal characters in name and extension
	if strings.ContainsAny(nameWithoutExt, illegalChars) {
		return false
	}
	if ext != "" && strings.ContainsAny(ext[1:], illegalChars) {
		return false
	}

	// Check for multiple dots in extension
	if ext != "" && strings.Contains(ext[1:], ".") {
		return false
	}

	return true
}

// pathValid checks if a path exists and is accessible
// C++ reference: tdircoll.cpp lines 89-106
func pathValid(path string) bool {
	if path == "" {
		return false
	}

	// Expand to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	// Check if it's a directory
	return isDir(absPath)
}

// isDir checks if a path is a directory
// C++ reference: tdircoll.cpp lines 80-85
func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// trim trims whitespace from a filename
// In modern Go/Unix, we only trim trailing whitespace, not leading
// C++ reference: tfildlg.cpp lines 194-207
func trim(s string) string {
	// C++ version removes leading whitespace on DOS, not on modern platforms
	// and removes trailing whitespace only on DOS
	// For simplicity in modern context, we just trim both ends
	return strings.TrimSpace(s)
}

// fexpand expands a relative path to absolute
// C++ reference: tfillist.cpp lines 354-434
func fexpand(path, dir string) string {
	// If path is already absolute, return it cleaned
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	// Handle home directory expansion (~/)
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~\\") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Clean(filepath.Join(home, path[2:]))
		}
	}

	// If relative path and dir is provided, join them
	var base string
	if dir != "" {
		base = dir
	} else {
		// Use current directory
		cwd, err := os.Getwd()
		if err != nil {
			return filepath.Clean(path)
		}
		base = cwd
	}

	// Join and clean the path
	result := filepath.Join(base, path)
	return filepath.Clean(result)
}

// fnsplit splits a path into directory, name, and extension components
// Returns: dir, name, ext
// C++ reference: Uses fnsplit from dir.h
func fnsplit(path string) (dir, name, ext string) {
	dir, file := filepath.Split(path)
	ext = filepath.Ext(file)
	name = strings.TrimSuffix(file, ext)
	return dir, name, ext
}

// fnmerge merges path components into a complete path
// C++ reference: Uses fnmerge from dir.h
func fnmerge(dir, name, ext string) string {
	// Ensure extension starts with dot if not empty
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return filepath.Join(dir, name+ext)
}

// getCurDir gets the current directory
// C++ reference: tdircoll.cpp lines 133-142
func getCurDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}
