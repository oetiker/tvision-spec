package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"os"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

// ExtractTemplates loads tvision package and extracts boilerplate templates
func ExtractTemplates(tvisionPkgPath string) (map[string]*CoreTemplates, error) {
	// Load tvision package
	cfg := &packages.Config{
		Mode: packages.NeedFiles | packages.NeedSyntax,
		// No NeedTypes - we only need to parse source and read comments
	}

	pkgs, err := packages.Load(cfg, tvisionPkgPath)
	if err != nil {
		return nil, fmt.Errorf("loading tvision package: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages found for %s", tvisionPkgPath)
	}

	if len(pkgs[0].Errors) > 0 {
		return nil, fmt.Errorf("errors loading tvision package: %v", pkgs[0].Errors)
	}

	pkg := pkgs[0]
	templates := make(map[string]*CoreTemplates)

	// Process each source file in the package
	for _, file := range pkg.Syntax {
		// Get filename from AST
		filename := pkg.Fset.Position(file.Pos()).Filename

		// Find types with helper methods (template definers)
		typesWithHelpers := make(map[string]bool)
		ast.Inspect(file, func(n ast.Node) bool {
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

		// Extract templates from file for types with helpers
		// BUT only include them as template providers if they have boilerplate annotations
		// AND the corresponding helper methods
		for typeName := range typesWithHelpers {
			// Get list of helper methods for this type
			typeHelpers := getHelpersForType(file, typeName)

			fileTemplates, err := extractTemplatesFromFile(filename, typeName, typeHelpers)
			if err != nil {
				return nil, fmt.Errorf("extracting templates from %s: %w", filename, err)
			}

			// Only treat as template provider if it has actual boilerplate annotations
			if len(fileTemplates.Templates) > 0 {
				templates[typeName] = fileTemplates
			}
		}
	}

	return templates, nil
}

// getHelpersForType returns the set of helper methods for a specific type
func getHelpersForType(file *ast.File, typeName string) map[string]bool {
	helpers := make(map[string]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Recv != nil {
			if len(fn.Recv.List) > 0 {
				recvType := getReceiverTypeName(fn.Recv.List[0])
				if recvType == typeName && strings.HasSuffix(fn.Name.Name, "Helper") {
					helpers[fn.Name.Name] = true
				}
			}
		}
		return true
	})
	return helpers
}

// extractTemplatesFromFile extracts boilerplate templates for a specific type
// Only includes templates where the type has the corresponding helper method
func extractTemplatesFromFile(filename string, typeName string, typeHelpers map[string]bool) (*CoreTemplates, error) {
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

	if err := scanner.Err(); err != nil {
		return nil, err
	}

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

			// Check if this type has the corresponding helper method
			helperName := strings.ToLower(methodName[:1]) + methodName[1:] + "Helper"
			if !typeHelpers[helperName] {
				continue // Skip this template - type doesn't implement the helper
			}

			// Extract the template
			tmpl := extractTemplateAt(lines, i+1)
			if tmpl != nil {
				tmpl.MethodName = methodName
				templates.Templates[methodName] = *tmpl
			}
		}
	}

	return templates, nil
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

		// Skip blank lines (e.g., "//")
		if content == "" {
			continue
		}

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

// getReceiverTypeName extracts the type name from a receiver field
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
