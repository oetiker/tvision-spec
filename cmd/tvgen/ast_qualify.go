package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// Go builtin types that should never be qualified
var builtinTypes = map[string]bool{
	"bool":       true,
	"byte":       true,
	"rune":       true,
	"string":     true,
	"int":        true,
	"int8":       true,
	"int16":      true,
	"int32":      true,
	"int64":      true,
	"uint":       true,
	"uint8":      true,
	"uint16":     true,
	"uint32":     true,
	"uint64":     true,
	"uintptr":    true,
	"float32":    true,
	"float64":    true,
	"complex64":  true,
	"complex128": true,
	"error":      true,
}

// qualifySignature qualifies types in a function signature with package prefix
// Example: "(bounds *TRect, delta TPoint)" -> "(bounds *tvision.TRect, delta tvision.TPoint)"
func qualifySignature(signature string, pkgPrefix string) (string, error) {
	// Create a complete function declaration for parsing
	funcDecl := fmt.Sprintf("package p\nfunc dummy%s {}", signature)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", funcDecl, 0)
	if err != nil {
		return "", fmt.Errorf("parsing signature %q: %w", signature, err)
	}

	// Find identifiers that need qualification
	typesToQualify := make(map[string]bool)

	ast.Inspect(file, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			// Skip builtins and identifiers that are clearly not types
			if !builtinTypes[ident.Name] && isLikelyTypeName(ident.Name) {
				typesToQualify[ident.Name] = true
			}
		}
		return true
	})

	// Apply qualification to signature string
	result := signature
	for typeName := range typesToQualify {
		result = qualifyTypeName(result, typeName, pkgPrefix)
	}

	return result, nil
}

// qualifyBody qualifies types in function body
func qualifyBody(body string, pkgPrefix string) (string, error) {
	// Wrap body in a function for parsing
	funcDecl := fmt.Sprintf("package p\nfunc dummy() {\n%s\n}", body)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", funcDecl, 0)
	if err != nil {
		return "", fmt.Errorf("parsing body: %w", err)
	}

	// Find identifiers that need qualification
	typesToQualify := make(map[string]bool)

	ast.Inspect(file, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			if !builtinTypes[ident.Name] && isLikelyTypeName(ident.Name) {
				typesToQualify[ident.Name] = true
			}
		}
		return true
	})

	// Apply qualification to body string
	result := body
	for typeName := range typesToQualify {
		result = qualifyTypeName(result, typeName, pkgPrefix)
	}

	return result, nil
}

// isLikelyTypeName checks if an identifier is likely a type name
// Types typically start with uppercase or are known type names
func isLikelyTypeName(name string) bool {
	if len(name) == 0 {
		return false
	}

	// Starts with uppercase = likely a type
	if name[0] >= 'A' && name[0] <= 'Z' {
		return true
	}

	// Known lowercase types
	knownTypes := map[string]bool{
		"error": true, // Already in builtins but double-check
		"byte":  true,
		"rune":  true,
	}

	return knownTypes[name]
}

// qualifyTypeName qualifies a specific type name in text
// Uses word boundaries to avoid partial matches
func qualifyTypeName(text, typeName, pkgPrefix string) string {
	// Don't qualify if already qualified
	qualified := pkgPrefix + "." + typeName
	if strings.Contains(text, qualified) {
		return text
	}

	// Patterns to match: type name with word boundaries
	// Match: " TRect", "*TRect", "(TRect", ",TRect", "[TRect", etc.
	// Don't match: "MyTRect" (part of another word)

	delimiters := []string{" ", "*", "(", ")", ",", "[", "]", "\t", "\n"}

	result := text
	for _, before := range delimiters {
		for _, after := range delimiters {
			old := before + typeName + after
			new := before + qualified + after
			result = strings.ReplaceAll(result, old, new)
		}
		// Also handle end of string
		old := before + typeName
		if strings.HasSuffix(result, old) {
			result = strings.TrimSuffix(result, old) + before + qualified
		}
	}

	// Handle beginning of string
	if strings.HasPrefix(result, typeName+" ") {
		result = qualified + result[len(typeName):]
	}
	if strings.HasPrefix(result, typeName+"*") {
		result = qualified + result[len(typeName):]
	}
	if strings.HasPrefix(result, typeName+")") {
		result = qualified + result[len(typeName):]
	}

	return result
}

// Removed simpleQualify - no fallback, AST parsing must work
