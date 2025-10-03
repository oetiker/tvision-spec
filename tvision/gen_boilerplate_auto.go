// +build ignore

package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

// BoilerplateTemplate represents a method template found in comments
type BoilerplateTemplate struct {
	MethodName string
	Signature  string // The full signature line
	Body       string // The body lines
	Receiver   string // The receiver variable name in template
}

// InheritanceLink represents one step in inheritance chain
type InheritanceLink struct {
	TypeName      string            // Name of the type (TWindow, TDialog, etc.)
	FieldName     string            // Name of embedded field for navigation
	IsPointer     bool              // true if pointer embedding
	HasHelpers    map[string]bool   // Which helpers this type overrides
}

// TypeInfo holds information about a type that needs boilerplate
type TypeInfo struct {
	Name              string
	SourceFile        string
	EmbeddedType      string                 // Direct parent type name (from first embedded field)
	EmbeddedFieldName string                 // Name of embedded field for navigation
	EmbeddedIsPointer bool                   // Track if first embedded field is pointer
	InheritanceChain  []InheritanceLink      // Full chain to core
	ExistingMethods   map[string]bool
	ExistingHelpers   map[string]bool        // NEW: Which helpers are defined
	Receiver          string                 // The receiver name to use
}

// CoreTemplates holds templates for a core type
type CoreTemplates struct {
	CoreType  string
	Templates map[string]BoilerplateTemplate
}

func main() {
	fmt.Println("Auto Boilerplate Generator - Extracting templates from source...")

	// 1. Extract templates from all types with // boilerplate: markers
	coreTemplates, err := extractAllTemplates()
	if err != nil {
		fmt.Printf("Error extracting templates: %v\n", err)
		return
	}

	fmt.Printf("Found templates for: %v\n", getKeys(coreTemplates))

	// 2. Find all types that need boilerplate
	types, err := discoverTypes(coreTemplates)
	if err != nil {
		fmt.Printf("Error discovering types: %v\n", err)
		return
	}

	// 3. Build embedding map (who embeds whom)
	embeddingMap := buildEmbeddingMap(types)

	// 4. Validate that types override helpers, not public methods
	// Only check types that are embedded by others (non-leaf types)
	if err := validateHelperPattern(types, coreTemplates, embeddingMap); err != nil {
		fmt.Printf("ERROR: %v\n", err)
		return
	}

	// 5. Generate boilerplate for each type
	generatedCount := 0
	for _, typeInfo := range types {
		if generated := generateBoilerplate(typeInfo, coreTemplates); generated {
			generatedCount++
		}
	}

	fmt.Printf("\nGenerated boilerplate for %d types\n", generatedCount)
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

// validateHelperPattern checks that derived types override helpers, not public methods
// Only validates types that are embedded by others (non-leaf types)
func validateHelperPattern(types []TypeInfo, coreTemplates map[string]*CoreTemplates, embeddingMap map[string][]string) error {
	// Core types that are allowed to define public methods
	coreTypes := map[string]bool{
		"TViewCore":    true,
		"TGroupCore":   true,
		"TProgramCore": true,
	}

	// Collect all violations
	type Violation struct {
		TypeName   string
		MethodName string
		HelperName string
		SourceFile string
		Children   []string // Types that embed this type
	}
	var violations []Violation

	// Check each non-core type
	for _, typeInfo := range types {
		// Skip core types (they define the templates)
		if coreTypes[typeInfo.Name] {
			continue
		}

		// Only validate if this type is embedded by others (has children)
		// Leaf types can override public methods directly without breaking the pattern
		children := embeddingMap[typeInfo.Name]
		if len(children) == 0 {
			continue // This is a leaf type, no validation needed
		}

		// Find which templates are applicable to this type based on its core type
		coreType := findUltimateCoreType(typeInfo)
		if coreType == "" {
			continue // No core type found
		}

		// Build template map for this type's core
		var applicableTemplates map[string]BoilerplateTemplate

		if coreType == "TGroupCore" {
			// TGroupCore types get both TViewCore and TGroupCore templates
			applicableTemplates = make(map[string]BoilerplateTemplate)
			if viewTemplates, ok := coreTemplates["TViewCore"]; ok {
				for name, tmpl := range viewTemplates.Templates {
					applicableTemplates[name] = tmpl
				}
			}
			if groupTemplates, ok := coreTemplates["TGroupCore"]; ok {
				for name, tmpl := range groupTemplates.Templates {
					applicableTemplates[name] = tmpl
				}
			}
		} else if coreType == "TProgramCore" {
			// TProgramCore types get all three
			applicableTemplates = make(map[string]BoilerplateTemplate)
			if viewTemplates, ok := coreTemplates["TViewCore"]; ok {
				for name, tmpl := range viewTemplates.Templates {
					applicableTemplates[name] = tmpl
				}
			}
			if groupTemplates, ok := coreTemplates["TGroupCore"]; ok {
				for name, tmpl := range groupTemplates.Templates {
					applicableTemplates[name] = tmpl
				}
			}
			if programTemplates, ok := coreTemplates["TProgramCore"]; ok {
				for name, tmpl := range programTemplates.Templates {
					applicableTemplates[name] = tmpl
				}
			}
		} else if coreTmpl, ok := coreTemplates[coreType]; ok {
			applicableTemplates = coreTmpl.Templates
		} else {
			continue // No templates for this core type
		}

		// Check if type overrides any applicable template methods
		for methodName := range applicableTemplates {
			// Does this type have the public method?
			if typeInfo.ExistingMethods[methodName] {
				// Check if it also has the corresponding helper
				helperName := strings.ToLower(methodName[:1]) + methodName[1:] + "Helper"
				if !typeInfo.ExistingHelpers[helperName] {
					violations = append(violations, Violation{
						TypeName:   typeInfo.Name,
						MethodName: methodName,
						HelperName: helperName,
						SourceFile: typeInfo.SourceFile,
						Children:   children,
					})
				}
			}
		}
	}

	// Report all violations
	if len(violations) > 0 {
		var msg strings.Builder
		msg.WriteString(fmt.Sprintf("Found %d helper pattern violations in non-leaf types:\n\n", len(violations)))
		msg.WriteString("In the helper pattern, types that are embedded by others must override helpers, not public methods.\n")
		msg.WriteString("This ensures overrides propagate through the inheritance chain.\n")
		msg.WriteString("(Leaf types that nobody embeds can override public methods directly)\n\n")

		// Group by type for better readability
		typeViolations := make(map[string][]Violation)
		for _, v := range violations {
			typeViolations[v.TypeName] = append(typeViolations[v.TypeName], v)
		}

		// Sort type names
		var typeNames []string
		for typeName := range typeViolations {
			typeNames = append(typeNames, typeName)
		}
		sort.Strings(typeNames)

		for _, typeName := range typeNames {
			vList := typeViolations[typeName]
			msg.WriteString(fmt.Sprintf("%s (%s) - embedded by: %v\n",
				typeName, vList[0].SourceFile, vList[0].Children))
			for _, v := range vList {
				msg.WriteString(fmt.Sprintf("  - %s() should be %s()\n", v.MethodName, v.HelperName))
			}
			msg.WriteString("\n")
		}

		return fmt.Errorf("%s", msg.String())
	}

	return nil
}

// extractAllTemplates extracts boilerplate templates from all source files
// Any type with // boilerplate:MethodName markers is a template definer
func extractAllTemplates() (map[string]*CoreTemplates, error) {
	templates := make(map[string]*CoreTemplates)

	// Scan all Go source files
	files, err := filepath.Glob("*.go")
	if err != nil {
		return nil, err
	}

	// Extract templates from each source file
	for _, filename := range files {
		// Skip generated files, test files, and generators
		if strings.HasSuffix(filename, "_gen.go") ||
			strings.HasSuffix(filename, "_test.go") ||
			strings.HasPrefix(filename, "gen_boilerplate") {
			continue
		}

		// Try to extract templates from this file
		// We don't know the type name yet, so we'll discover it while parsing
		fileTemplates, err := extractTemplatesFromFile(filename)
		if err != nil {
			fmt.Printf("Warning: Could not extract templates from %s: %v\n", filename, err)
			continue
		}

		// Merge templates from this file
		for typeName, tmpl := range fileTemplates {
			if len(tmpl.Templates) > 0 {
				templates[typeName] = tmpl
				fmt.Printf("Extracted %d templates from %s (%s)\n", len(tmpl.Templates), filename, typeName)
			}
		}

	}

	return templates, nil
}

// extractTemplatesFromFile extracts boilerplate templates from a specific file
// Returns a map of typeName -> templates for all template-defining types in the file
func extractTemplatesFromFile(filename string) (map[string]*CoreTemplates, error) {
	result := make(map[string]*CoreTemplates)

	// First, scan file for boilerplate markers
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Check if file has any boilerplate markers
	hasTemplates := false
	for _, line := range lines {
		if strings.Contains(line, "// boilerplate:") {
			hasTemplates = true
			break
		}
	}

	if !hasTemplates {
		return result, nil // No templates in this file
	}

	// Parse AST to find types that define helpers (template definers)
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// Find types with helper methods (xxxHelper)
	typesWithHelpers := make(map[string]bool)
	ast.Inspect(node, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Recv != nil {
			if len(fn.Recv.List) > 0 {
				typeName := getReceiverTypeName(fn.Recv.List[0])
				if strings.HasSuffix(fn.Name.Name, "Helper") {
					typesWithHelpers[typeName] = true
				}
			}
		}
		return true
	})

	// Extract templates for each type with helpers
	for typeName := range typesWithHelpers {
		templates := &CoreTemplates{
			CoreType:  typeName,
			Templates: make(map[string]BoilerplateTemplate),
		}

		// Find boilerplate sections
		for i := 0; i < len(lines); i++ {
			line := strings.TrimSpace(lines[i])

			// Look for "// boilerplate:MethodName"
			if strings.HasPrefix(line, "// boilerplate:") {
				methodName := strings.TrimSpace(strings.TrimPrefix(line, "// boilerplate:"))

				// Extract the template
				tmpl := extractTemplateAt(lines, i+1)
				if tmpl != nil {
					tmpl.MethodName = methodName
					templates.Templates[methodName] = *tmpl
				} else {
					// Template is missing or incomplete - print error
					fmt.Printf("ERROR: Boilerplate '%s' in %s (line %d) is missing template comment\n", methodName, filename, i+1)
					fmt.Printf("       Expected format:\n")
					fmt.Printf("       // boilerplate:%s\n", methodName)
					fmt.Printf("       // func (receiver *Type) %s(...) {\n", methodName)
					fmt.Printf("       //     receiver.%sHelper(...)\n", strings.ToLower(methodName[:1])+methodName[1:])
					fmt.Printf("       // }\n")
					os.Exit(1)
				}
			}
		}

		if len(templates.Templates) > 0 {
			result[typeName] = templates
		}
	}

	return result, nil
}

// extractTemplateAt extracts a boilerplate template starting at the given line
func extractTemplateAt(lines []string, start int) *BoilerplateTemplate {
	if start >= len(lines) {
		return nil
	}

	// Collect all comment lines until we hit "// }"
	var templateLines []string
	endMarker := regexp.MustCompile(`^//\s*}\s*$`)

	for i := start; i < len(lines) && i < start+10; i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Must be a comment line
		if !strings.HasPrefix(trimmed, "//") {
			break
		}

		// Check if this is the closing brace
		if endMarker.MatchString(trimmed) {
			templateLines = append(templateLines, "}")
			break
		}

		// Remove comment prefix and keep the content
		content := strings.TrimPrefix(trimmed, "//")
		content = strings.TrimSpace(content)
		templateLines = append(templateLines, content)
	}

	if len(templateLines) < 2 {
		return nil
	}

	// First line should be the function signature
	funcLine := templateLines[0]

	// Extract receiver: func (receiver *Type) MethodName
	receiverRegex := regexp.MustCompile(`^func\s+\((\w+)\s+\*\w+\)\s+(\w+)(.*)$`)
	matches := receiverRegex.FindStringSubmatch(funcLine)
	if len(matches) < 4 {
		return nil
	}

	receiver := matches[1]
	methodName := matches[2]
	afterMethod := matches[3] // This includes parameters, return type, and opening brace

	// Find the last { which is the function body opening brace (not interface{})
	lastBraceIdx := strings.LastIndex(afterMethod, "{")
	if lastBraceIdx < 0 {
		return nil
	}
	signature := strings.TrimSpace(afterMethod[:lastBraceIdx])

	// Collect body lines (everything between first line and closing brace)
	var bodyLines []string
	for i := 1; i < len(templateLines)-1; i++ {
		bodyLines = append(bodyLines, "    "+templateLines[i])
	}
	body := strings.Join(bodyLines, "\n")

	tmpl := &BoilerplateTemplate{
		MethodName: methodName,
		Receiver:   receiver,
		Signature:  signature,
		Body:       body,
	}

	return tmpl
}

// discoverTypes finds all types that embed core types
func discoverTypes(coreTemplates map[string]*CoreTemplates) ([]TypeInfo, error) {
	var types []TypeInfo

	files, err := filepath.Glob("*.go")
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		// Skip generated files, test files, and generators
		if strings.HasSuffix(file, "_gen.go") ||
		   strings.HasSuffix(file, "_test.go") ||
		   strings.HasPrefix(file, "gen_boilerplate") {
			continue
		}

		discovered, err := parseFileForTypes(file, coreTemplates)
		if err != nil {
			fmt.Printf("Warning: Could not parse %s: %v\n", file, err)
			continue
		}

		types = append(types, discovered...)
	}

	// Build global type map and alias map for inheritance chain building
	globalTypeMap := make(map[string]*TypeInfo)
	for i := range types {
		globalTypeMap[types[i].Name] = &types[i]
	}

	// Collect all type aliases from all files
	globalAliasMap := make(map[string]string)
	for _, file := range files {
		if strings.HasSuffix(file, "_gen.go") ||
			strings.HasSuffix(file, "_test.go") ||
			strings.HasPrefix(file, "gen_boilerplate") {
			continue
		}

		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err == nil {
			aliases := detectTypeAliases(node)
			for alias, target := range aliases {
				globalAliasMap[alias] = target
			}
		}
	}

	// Build inheritance chains for all types
	for i := range types {
		types[i].InheritanceChain = buildInheritanceChain(types[i].Name, globalTypeMap, globalAliasMap)
	}

	// Sort for consistent output
	sort.Slice(types, func(i, j int) bool {
		return types[i].Name < types[j].Name
	})

	return types, nil
}

// parseFileForTypes parses a file to find types that embed core types
func parseFileForTypes(filename string, coreTemplates map[string]*CoreTemplates) ([]TypeInfo, error) {
	var types []TypeInfo

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// Map to store types we find
	typeMap := make(map[string]*TypeInfo)

	// First pass: Find all types with embedded fields
	ast.Inspect(node, func(n ast.Node) bool {
		if typeSpec, ok := n.(*ast.TypeSpec); ok {
			embeddedType, fieldName, isPointer := detectEmbeddedType(typeSpec)
			if embeddedType != "" {
				// Skip types that define boilerplate templates
				// (they have // boilerplate: markers and are incomplete by design)
				if _, isTemplateDefiner := coreTemplates[typeSpec.Name.Name]; isTemplateDefiner {
					return true
				}

				typeInfo := &TypeInfo{
					Name:              typeSpec.Name.Name,
					SourceFile:        filename,
					EmbeddedType:      embeddedType,
					EmbeddedFieldName: fieldName,
					EmbeddedIsPointer: isPointer,
					ExistingMethods:   make(map[string]bool),
					ExistingHelpers:   make(map[string]bool),
					Receiver:          "", // Will be determined in second pass
				}

				typeMap[typeSpec.Name.Name] = typeInfo
			}
		}
		return true
	})

	// Second pass: Find existing methods and extract receiver names
	ast.Inspect(node, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Recv != nil {
			if len(fn.Recv.List) > 0 {
				typeName := getReceiverTypeName(fn.Recv.List[0])
				if typeInfo, exists := typeMap[typeName]; exists {
					methodName := fn.Name.Name
					typeInfo.ExistingMethods[methodName] = true

					// Extract receiver name from existing methods
					if typeInfo.Receiver == "" && len(fn.Recv.List[0].Names) > 0 {
						typeInfo.Receiver = fn.Recv.List[0].Names[0].Name
					}

					// NEW: Detect helpers (methods ending in Helper)
					if strings.HasSuffix(methodName, "Helper") {
						typeInfo.ExistingHelpers[methodName] = true
					}
				}
			}
		}
		return true
	})


	// Third pass: Determine receivers for types without existing methods
	for _, typeInfo := range typeMap {
		if typeInfo.Receiver == "" {
			typeInfo.Receiver = generateReceiver(typeInfo.Name)
		}
	}

	// Convert map to slice
	for _, typeInfo := range typeMap {
		types = append(types, *typeInfo)
	}

	return types, nil
}

// detectEmbeddedType analyzes first field to determine inheritance
func detectEmbeddedType(typeSpec *ast.TypeSpec) (embeddedType string, fieldName string, isPointer bool) {
	structType, ok := typeSpec.Type.(*ast.StructType)
	if !ok || len(structType.Fields.List) == 0 {
		return "", "", false
	}

	firstField := structType.Fields.List[0]

	// Check if it's an embedded field (no name)
	if len(firstField.Names) == 0 {
		// Embedded field - extract type
		switch fieldType := firstField.Type.(type) {
		case *ast.Ident:
			// Value embedding: TGroupCore
			return fieldType.Name, fieldType.Name, false
		case *ast.StarExpr:
			// Pointer embedding: *TWindow
			if ident, ok := fieldType.X.(*ast.Ident); ok {
				return ident.Name, ident.Name, true
			}
		}
	}

	return "", "", false
}

// findEmbeddedCoreType checks if a struct embeds a core type
func findEmbeddedCoreType(structType *ast.StructType) string {
	for _, field := range structType.Fields.List {
		if field.Names == nil { // Anonymous field (embedding)
			typeName := ""
			switch t := field.Type.(type) {
			case *ast.Ident:
				typeName = t.Name
			case *ast.StarExpr:
				if ident, ok := t.X.(*ast.Ident); ok {
					typeName = ident.Name
				}
			}

			// Check if it's a core type
			if typeName == "TViewCore" || typeName == "TGroupCore" || typeName == "TProgramCore" {
				return typeName
			}
		}
	}
	return ""
}

// buildInheritanceChain traces from type back to core type
func buildInheritanceChain(typeName string, typeMap map[string]*TypeInfo, typeAliases map[string]string) []InheritanceLink {
	var chain []InheritanceLink

	current := typeName
	visited := make(map[string]bool)

	for current != "" && !visited[current] {
		visited[current] = true

		typeInfo, exists := typeMap[current]
		if !exists {
			// Check for type alias
			if aliasTarget, isAlias := typeAliases[current]; isAlias {
				current = aliasTarget
				if typeInfo, exists = typeMap[current]; !exists {
					break
				}
			} else {
				break
			}
		}

		// Add link for embedded parent
		if typeInfo.EmbeddedType != "" {
			// Use the pointer info we detected during AST parsing
			isPointer := typeInfo.EmbeddedIsPointer

			link := InheritanceLink{
				TypeName:   typeInfo.EmbeddedType,
				FieldName:  typeInfo.EmbeddedFieldName,
				IsPointer:  isPointer,
				HasHelpers: make(map[string]bool),
			}

			// Copy existing helpers for this type
			for helper := range typeInfo.ExistingHelpers {
				link.HasHelpers[helper] = true
			}

			chain = append(chain, link)
			current = typeInfo.EmbeddedType
		} else {
			break
		}
	}

	return chain
}

// DEPRECATED: findHelperPath is no longer used after the helper pattern fix
// The generator now uses simple method calls and lets Go's method resolution
// find the right helper implementation through the embedding chain.
// This function was removed because it was building explicit navigation paths
// that bypassed intermediate type overrides.
/*
func findHelperPath(methodName string, typeInfo TypeInfo) (path string, helperName string) {
	helperName = strings.ToLower(methodName[:1]) + methodName[1:] + "Helper"

	// Check each level in inheritance chain
	for i, link := range typeInfo.InheritanceChain {
		if link.HasHelpers[helperName] {
			// Found override at this level
			return buildNavigationPath(typeInfo.InheritanceChain[:i+1]), helperName
		}
	}

	// No override found, use core helper at end of chain
	return buildNavigationPath(typeInfo.InheritanceChain), helperName
}
*/

// DEPRECATED: buildNavigationPath is no longer used after the helper pattern fix
// The generator now uses simple method calls and lets Go's method resolution
// work naturally instead of building explicit navigation paths.
/*
func buildNavigationPath(chain []InheritanceLink) string {
	if len(chain) == 0 {
		return ""
	}

	parts := make([]string, len(chain))
	for i, link := range chain {
		parts[i] = link.FieldName
	}

	return strings.Join(parts, ".")
}
*/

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

// detectTypeAliases detects type aliases in the AST
func detectTypeAliases(node *ast.File) map[string]string {
	aliases := make(map[string]string)
	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok && typeSpec.Assign != 0 {
					// This is a type alias (has = token)
					if ident, ok := typeSpec.Type.(*ast.Ident); ok {
						aliases[typeSpec.Name.Name] = ident.Name
					}
				}
			}
		}
	}
	return aliases
}

// getReceiverTypeName extracts the type name from a receiver
func getReceiverTypeName(field *ast.Field) string {
	switch t := field.Type.(type) {
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.Ident:
		return t.Name
	}
	return ""
}

// generateBoilerplate creates _gen.go file based on templates
func generateBoilerplate(typeInfo TypeInfo, coreTemplates map[string]*CoreTemplates) bool {
	// Find the ultimate core type through inheritance chain
	coreType := findUltimateCoreType(typeInfo)
	if coreType == "" {
		return false // No core type found in chain
	}

	// Find templates for this type's ultimate core type
	var templates map[string]BoilerplateTemplate

	// TGroupCore types get both TViewCore and TGroupCore templates
	if coreType == "TGroupCore" {
		templates = make(map[string]BoilerplateTemplate)

		// First add TViewCore templates
		if viewTemplates, ok := coreTemplates["TViewCore"]; ok {
			for name, tmpl := range viewTemplates.Templates {
				templates[name] = tmpl
			}
		}

		// Then add/override with TGroupCore templates
		if groupTemplates, ok := coreTemplates["TGroupCore"]; ok {
			for name, tmpl := range groupTemplates.Templates {
				templates[name] = tmpl
			}
		}
	} else if coreType == "TProgramCore" {
		// TProgramCore types get TViewCore, TGroupCore, and TProgramCore templates
		templates = make(map[string]BoilerplateTemplate)

		// First add TViewCore templates (base layer)
		if viewTemplates, ok := coreTemplates["TViewCore"]; ok {
			for name, tmpl := range viewTemplates.Templates {
				templates[name] = tmpl
			}
		}

		// Then add TGroupCore templates (middle layer)
		if groupTemplates, ok := coreTemplates["TGroupCore"]; ok {
			for name, tmpl := range groupTemplates.Templates {
				templates[name] = tmpl
			}
		}

		// Finally add TProgramCore templates (top layer)
		if programTemplates, ok := coreTemplates["TProgramCore"]; ok {
			for name, tmpl := range programTemplates.Templates {
				templates[name] = tmpl
			}
		}
	} else if coreTmpl, ok := coreTemplates[coreType]; ok {
		templates = coreTmpl.Templates
	}

	if len(templates) == 0 {
		return false // No templates found
	}

	// Process templates and prepare for generation
	var methodsToGenerate []MethodForGeneration
	for methodName, template := range templates {
		if !typeInfo.ExistingMethods[methodName] {
			processed := processTemplateForType(template, typeInfo)
			methodsToGenerate = append(methodsToGenerate, processed)
		}
	}

	if len(methodsToGenerate) == 0 {
		return false
	}

	// Debug output showing inheritance chains
	if len(typeInfo.InheritanceChain) > 0 {
		fmt.Printf("  %s inheritance chain: ", typeInfo.Name)
		for i, link := range typeInfo.InheritanceChain {
			if i > 0 {
				fmt.Printf(" → ")
			}
			fmt.Printf("%s", link.TypeName)
			if len(link.HasHelpers) > 0 {
				fmt.Printf("[%d helpers]", len(link.HasHelpers))
			}
		}
		fmt.Println()
	}

	// Sort methods for consistent output
	sort.Slice(methodsToGenerate, func(i, j int) bool {
		return methodsToGenerate[i].Name < methodsToGenerate[j].Name
	})

	// Generate the file
	filename := strings.ToLower(typeInfo.Name) + "_gen.go"
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Error creating %s: %v\n", filename, err)
		return false
	}
	defer file.Close()

	// Write the generated code
	tmpl := template.Must(template.New("").Parse(fileTemplate))
	data := struct {
		TypeName string
		Receiver string
		Methods  []MethodForGeneration
	}{
		TypeName: typeInfo.Name,
		Receiver: typeInfo.Receiver,
		Methods:  methodsToGenerate,
	}

	if err := tmpl.Execute(file, data); err != nil {
		fmt.Printf("Error executing template for %s: %v\n", filename, err)
		return false
	}

	fmt.Printf("Generated %s with %d methods\n", filename, len(methodsToGenerate))
	return true
}

// MethodForGeneration represents a processed method ready for generation
type MethodForGeneration struct {
	Name      string
	Signature string
	Body      string
}

// processTemplateForType processes a template for a specific type
func processTemplateForType(template BoilerplateTemplate, typeInfo TypeInfo) MethodForGeneration {
	signature := template.Signature

	// Build helper name (e.g., "Draw" -> "drawHelper")
	helperName := strings.ToLower(template.MethodName[:1]) + template.MethodName[1:] + "Helper"

	// Build simple helper call - let Go's method resolution find the right implementation
	// This allows intermediate type overrides to work correctly
	helperCall := typeInfo.Receiver + "." + helperName

	// Replace template body
	body := template.Body

	// Replace pattern: receiver.someHelper(receiver, ...)
	// With: fd.drawHelper(fd, ...)
	oldPattern := template.Receiver + "." + helperName + "(" + template.Receiver
	newPattern := helperCall + "(" + typeInfo.Receiver
	body = strings.ReplaceAll(body, oldPattern, newPattern)

	// Also handle any other receiver references
	if template.Receiver != "" {
		body = strings.ReplaceAll(body, template.Receiver, typeInfo.Receiver)
	}

	return MethodForGeneration{
		Name:      template.MethodName,
		Signature: signature,
		Body:      body,
	}
}

// getKeys returns the keys of a map
func getKeys(m map[string]*CoreTemplates) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// getMethodList returns a sorted list of method names
func getMethodList(methods map[string]bool) []string {
	list := make([]string, 0, len(methods))
	for method := range methods {
		list = append(list, method)
	}
	sort.Strings(list)
	return list
}

const fileTemplate = `// Code generated by gen_boilerplate_auto.go; DO NOT EDIT.

package tvision

{{range .Methods}}
// {{.Name}} implements TView interface
func ({{$.Receiver}} *{{$.TypeName}}) {{.Name}}{{.Signature}} {
{{.Body}}
}
{{end}}
`

// Template functions
func init() {
	// This won't work in the actual template since we're in a separate build
	// Instead, we'll embed the receiver directly in the data
}