package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// DiscoverTypes finds all types in target package that need boilerplate
// Returns types, package name, and error
func DiscoverTypes(targetPath string, coreTemplates map[string]*CoreTemplates) ([]TypeInfo, string, error) {
	// Load target package
	cfg := &packages.Config{
		Mode: packages.NeedFiles | packages.NeedSyntax | packages.NeedName,
		// No NeedTypes - we only need AST to find embedded fields and methods
		Dir: targetPath,
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, "", fmt.Errorf("loading target package: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, "", fmt.Errorf("no packages found in %s", targetPath)
	}

	if len(pkgs[0].Errors) > 0 {
		return nil, "", fmt.Errorf("errors loading target package: %v", pkgs[0].Errors)
	}

	pkg := pkgs[0]
	pkgName := pkg.Name

	var allTypes []TypeInfo
	typeMap := make(map[string]*TypeInfo)

	// First pass: Find all types with embedded fields
	for _, file := range pkg.Syntax {
		// Get filename from AST
		filename := pkg.Fset.Position(file.Pos()).Filename

		// Skip generated files and test files
		if strings.HasSuffix(filename, "_gen.go") || strings.HasSuffix(filename, "_test.go") {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
			if typeSpec, ok := n.(*ast.TypeSpec); ok {
				embeddedType, fieldName, isPointer := detectEmbeddedType(typeSpec)
				if embeddedType != "" {
					// Skip types that define boilerplate templates
					if _, isTemplateDefiner := coreTemplates[typeSpec.Name.Name]; isTemplateDefiner {
						return true
					}

					// Strip package qualifier if present
					embeddedType = stripPackagePrefix(embeddedType)

					typeInfo := &TypeInfo{
						Name:              typeSpec.Name.Name,
						SourceFile:        filepath.Base(filename),
						EmbeddedType:      embeddedType,
						EmbeddedFieldName: fieldName,
						EmbeddedIsPointer: isPointer,
						ExistingMethods:   make(map[string]bool),
						ExistingHelpers:   make(map[string]bool),
						Receiver:          "",
					}

					typeMap[typeSpec.Name.Name] = typeInfo
				}
			}
			return true
		})
	}

	// Second pass: Find existing methods and extract receiver names
	for _, file := range pkg.Syntax {
		// Get filename and skip generated files
		filename := pkg.Fset.Position(file.Pos()).Filename
		if strings.HasSuffix(filename, "_gen.go") || strings.HasSuffix(filename, "_test.go") {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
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

						// Detect helpers (methods ending in Helper)
						if strings.HasSuffix(methodName, "Helper") {
							typeInfo.ExistingHelpers[methodName] = true
						}
					}
				}
			}
			return true
		})
	}

	// Third pass: Determine receivers for types without existing methods
	for _, typeInfo := range typeMap {
		if typeInfo.Receiver == "" {
			typeInfo.Receiver = generateReceiver(typeInfo.Name)
		}
	}

	// Collect type aliases
	typeAliases := make(map[string]string)
	for _, file := range pkg.Syntax {
		aliases := detectTypeAliases(file)
		for alias, target := range aliases {
			typeAliases[alias] = target
		}
	}

	// Build inheritance chains for all types
	for _, typeInfo := range typeMap {
		typeInfo.InheritanceChain = buildInheritanceChain(typeInfo.Name, typeMap, typeAliases)
	}

	// Convert map to slice
	for _, typeInfo := range typeMap {
		allTypes = append(allTypes, *typeInfo)
	}

	// Sort for consistent output
	sort.Slice(allTypes, func(i, j int) bool {
		return allTypes[i].Name < allTypes[j].Name
	})

	return allTypes, pkgName, nil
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
		case *ast.SelectorExpr:
			// Qualified embedding: tvision.TViewCore
			if ident, ok := fieldType.X.(*ast.Ident); ok {
				fullName := ident.Name + "." + fieldType.Sel.Name
				return fullName, fieldType.Sel.Name, false
			}
		}
	}

	return "", "", false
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
				// Not in our type map - might be from tvision package
				// Check if it's a known core type and stop
				if isCoreType(current) {
					// Don't add core type itself to chain, we've reached the end
					break
				}
				break
			}
		}

		// Add link for embedded parent
		if typeInfo.EmbeddedType != "" {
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

// detectTypeAliases detects type aliases in the AST
func detectTypeAliases(file *ast.File) map[string]string {
	aliases := make(map[string]string)
	for _, decl := range file.Decls {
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

// ValidateHelperPattern checks that derived types override helpers, not public methods
func ValidateHelperPattern(types []TypeInfo, coreTemplates map[string]*CoreTemplates) error {
	// Core types that are allowed to define public methods
	coreTypes := map[string]bool{
		"TViewCore":    true,
		"TGroupCore":   true,
		"TProgramCore": true,
	}

	// Build embedding map
	embeddingMap := buildEmbeddingMap(types)

	// Collect violations
	type Violation struct {
		TypeName   string
		MethodName string
		HelperName string
		SourceFile string
		Children   []string
	}
	var violations []Violation

	// Check each non-core type
	for _, typeInfo := range types {
		// Skip core types
		if coreTypes[typeInfo.Name] {
			continue
		}

		// Get children for error reporting
		children := embeddingMap[typeInfo.Name]

		// Find applicable templates
		coreType := findUltimateCoreType(typeInfo)
		if coreType == "" {
			continue
		}

		applicableTemplates := getApplicableTemplates(coreType, coreTemplates)

		// Check if type overrides any template methods
		// Enforce helper pattern for ALL types, not just non-leaf
		for methodName := range applicableTemplates {
			if typeInfo.ExistingMethods[methodName] {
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

	if len(violations) > 0 {
		var msg strings.Builder
		msg.WriteString(fmt.Sprintf("Found %d helper pattern violations:\n\n", len(violations)))
		msg.WriteString("All non-core types must override helpers, not public methods.\n")
		msg.WriteString("This ensures consistency and future compatibility.\n\n")

		for _, v := range violations {
			if len(v.Children) > 0 {
				msg.WriteString(fmt.Sprintf("%s (%s) - embedded by: %v\n", v.TypeName, v.SourceFile, v.Children))
			} else {
				msg.WriteString(fmt.Sprintf("%s (%s) - leaf type\n", v.TypeName, v.SourceFile))
			}
			msg.WriteString(fmt.Sprintf("  - %s() should be %s()\n", v.MethodName, v.HelperName))
		}

		return fmt.Errorf("%s", msg.String())
	}

	return nil
}

// getApplicableTemplates returns templates for a core type
func getApplicableTemplates(coreType string, coreTemplates map[string]*CoreTemplates) map[string]BoilerplateTemplate {
	applicableTemplates := make(map[string]BoilerplateTemplate)

	if coreType == "TGroupCore" {
		// TGroupCore types get both TViewCore and TGroupCore templates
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
	}

	return applicableTemplates
}
