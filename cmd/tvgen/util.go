package main

import (
	"sort"
	"strings"
)

// BoilerplateTemplate represents a method template found in comments
type BoilerplateTemplate struct {
	MethodName string
	Signature  string // The full signature line (parameters and return type)
	Body       string // The body lines
	Receiver   string // The receiver variable name in template
}

// InheritanceLink represents one step in inheritance chain
type InheritanceLink struct {
	TypeName   string          // Name of the type (TWindow, TDialog, etc.)
	FieldName  string          // Name of embedded field for navigation
	IsPointer  bool            // true if pointer embedding
	HasHelpers map[string]bool // Which helpers this type overrides
}

// TypeInfo holds information about a type that needs boilerplate
type TypeInfo struct {
	Name              string
	SourceFile        string
	EmbeddedType      string            // Direct parent type name (from first embedded field)
	EmbeddedFieldName string            // Name of embedded field for navigation
	EmbeddedIsPointer bool              // Track if first embedded field is pointer
	InheritanceChain  []InheritanceLink // Full chain to core
	ExistingMethods   map[string]bool
	ExistingHelpers   map[string]bool // Which helpers are defined
	Receiver          string          // The receiver name to use
}

// CoreTemplates holds templates for a core type
type CoreTemplates struct {
	CoreType  string
	Templates map[string]BoilerplateTemplate
}

// MethodForGeneration represents a processed method ready for generation
type MethodForGeneration struct {
	Name      string
	Signature string
	Body      string
}

// generateReceiver generates receiver name algorithmically
func generateReceiver(typeName string) string {
	// Remove T prefix if present
	name := strings.TrimPrefix(typeName, "T")
	if name == "" {
		return "x" // Fallback for edge cases
	}

	// Split camelCase words and take initials
	words := splitCamelCase(name)
	if len(words) == 1 {
		// Single word: use first 1-2 characters
		if len(words[0]) >= 2 {
			return strings.ToLower(words[0][:2])
		}
		return strings.ToLower(words[0])
	}

	// Multiple words: use first letter of each word
	var abbrev strings.Builder
	for _, word := range words {
		if len(word) > 0 {
			abbrev.WriteByte(byte(strings.ToLower(word)[0]))
		}
	}

	result := abbrev.String()
	if len(result) == 0 {
		return strings.ToLower(name[:1])
	}
	return result
}

// splitCamelCase splits a camelCase string into words
func splitCamelCase(s string) []string {
	if s == "" {
		return nil
	}

	var words []string
	var currentWord strings.Builder

	for i, r := range s {
		// Start new word on uppercase letter (except first character)
		if i > 0 && r >= 'A' && r <= 'Z' {
			// Finish current word
			if currentWord.Len() > 0 {
				words = append(words, currentWord.String())
				currentWord.Reset()
			}
		}
		currentWord.WriteRune(r)
	}

	// Add final word
	if currentWord.Len() > 0 {
		words = append(words, currentWord.String())
	}

	return words
}

// findUltimateCoreType traverses inheritance chain to find the final core type
func findUltimateCoreType(typeInfo TypeInfo) string {
	if len(typeInfo.InheritanceChain) == 0 {
		// Direct embedding - check if it's a core type
		if typeInfo.EmbeddedType == "TViewCore" || typeInfo.EmbeddedType == "TGroupCore" || typeInfo.EmbeddedType == "TProgramCore" {
			return typeInfo.EmbeddedType
		}
		return ""
	}

	// Check the last link in the chain
	lastLink := typeInfo.InheritanceChain[len(typeInfo.InheritanceChain)-1]
	if lastLink.TypeName == "TViewCore" || lastLink.TypeName == "TGroupCore" || lastLink.TypeName == "TProgramCore" {
		return lastLink.TypeName
	}

	return ""
}

// getKeys returns sorted keys from template map
func getKeys(m map[string]*CoreTemplates) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// buildEmbeddingMap builds a map of which types are embedded by others
// Returns map[embeddedType][]embeddingTypes
func buildEmbeddingMap(types []TypeInfo) map[string][]string {
	embeddingMap := make(map[string][]string)

	for _, typeInfo := range types {
		if typeInfo.EmbeddedType != "" {
			embeddingMap[typeInfo.EmbeddedType] = append(embeddingMap[typeInfo.EmbeddedType], typeInfo.Name)
		}
	}

	return embeddingMap
}

// isCoreType checks if a type name is a TVision core type
func isCoreType(typeName string) bool {
	return typeName == "TViewCore" || typeName == "TGroupCore" || typeName == "TProgramCore"
}

// stripPackagePrefix removes package prefix from qualified type name
// e.g., "tvision.TViewCore" -> "TViewCore"
func stripPackagePrefix(typeName string) string {
	if idx := strings.LastIndex(typeName, "."); idx >= 0 {
		return typeName[idx+1:]
	}
	return typeName
}
