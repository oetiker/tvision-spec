// tvgen - TVision boilerplate generator
//
// Generates boilerplate methods for types that embed TVision core types.
// This tool can be used in any package that uses tvision-go, not just
// within the tvision package itself.
//
// Usage:
//   tvgen [package-path]
//
// If no package path is provided, uses current directory.
//
// Example:
//   tvgen .
//   tvgen ./mywidgets
//   //go:generate tvgen .

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const (
	tvisionPkgPath = "github.com/oetiker/tvision-go/tvision"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: tvgen [package-path]\n\n")
		fmt.Fprintf(os.Stderr, "Generates boilerplate methods for types embedding TVision core types.\n\n")
		fmt.Fprintf(os.Stderr, "Arguments:\n")
		fmt.Fprintf(os.Stderr, "  package-path  Path to package (default: current directory)\n\n")
		fmt.Fprintf(os.Stderr, "Example:\n")
		fmt.Fprintf(os.Stderr, "  tvgen .\n")
		fmt.Fprintf(os.Stderr, "  tvgen ./mywidgets\n")
		fmt.Fprintf(os.Stderr, "  //go:generate tvgen .\n")
	}
	flag.Parse()

	// Get target package path
	targetPath := "."
	if flag.NArg() > 0 {
		targetPath = flag.Arg(0)
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid path %q: %v\n", targetPath, err)
		os.Exit(1)
	}

	fmt.Printf("TVision Boilerplate Generator\n")
	fmt.Printf("Target package: %s\n\n", absPath)

	// Step 1: Load and extract templates from tvision package
	fmt.Printf("Step 1: Loading templates from %s...\n", tvisionPkgPath)
	templates, err := ExtractTemplates(tvisionPkgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting templates: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Found templates for: %v\n", getTemplateTypeNames(templates))

	// Step 2: Discover types in target package that need boilerplate
	fmt.Printf("\nStep 2: Scanning target package for types...\n")
	types, targetPkgName, err := DiscoverTypes(absPath, templates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error discovering types: %v\n", err)
		os.Exit(1)
	}

	if len(types) == 0 {
		fmt.Printf("  No types found that need boilerplate generation.\n")
		return
	}

	fmt.Printf("  Found %d types needing boilerplate:\n", len(types))
	for _, t := range types {
		fmt.Printf("    - %s (embeds %s)\n", t.Name, t.EmbeddedType)
	}

	// Step 3: Validate helper pattern (non-leaf types must override helpers)
	fmt.Printf("\nStep 3: Validating helper pattern...\n")
	violations, err := ValidateHelperPattern(types, templates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error validating helper pattern: %v\n", err)
		os.Exit(1)
	}

	if len(violations) > 0 {
		// Print error message
		fmt.Fprintf(os.Stderr, "Error: Found %d helper pattern violations:\n\n", len(violations))
		fmt.Fprintf(os.Stderr, "All non-core types must override helpers, not public methods.\n")
		fmt.Fprintf(os.Stderr, "This ensures consistency and future compatibility.\n\n")

		for _, v := range violations {
			if len(v.Children) > 0 {
				fmt.Fprintf(os.Stderr, "%s (%s) - embedded by: %v\n", v.TypeName, v.SourceFile, v.Children)
			} else {
				fmt.Fprintf(os.Stderr, "%s (%s) - leaf type\n", v.TypeName, v.SourceFile)
			}
			fmt.Fprintf(os.Stderr, "  - %s() should be %s()\n", v.MethodName, v.HelperName)
		}
		os.Exit(1)
	}
	fmt.Printf("  Validation passed.\n")

	// Step 4: Generate boilerplate files
	fmt.Printf("\nStep 4: Generating boilerplate...\n")
	needsImport := targetPkgName != "tvision"
	generated := 0
	for _, typeInfo := range types {
		if GenerateBoilerplate(absPath, typeInfo, templates, targetPkgName, needsImport) {
			generated++
		}
	}

	fmt.Printf("\n✓ Successfully generated boilerplate for %d types\n", generated)
}

// getTemplateTypeNames returns sorted list of core type names
func getTemplateTypeNames(templates map[string]*CoreTemplates) []string {
	names := make([]string, 0, len(templates))
	for name := range templates {
		names = append(names, name)
	}
	return names
}
