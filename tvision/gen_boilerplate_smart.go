// +build ignore

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// TypeInfo holds information about a type that needs boilerplate
type TypeInfo struct {
	Name       string
	Receiver   string
	EmbedType  string // "TViewCore" or "TGroupCore"
	SourceFile string
}

// MethodTemplate holds information about a boilerplate method
type MethodTemplate struct {
	Name    string
	Params  string
	Returns string
	Body    string
}

// DiscoveredType represents a type found by scanning
type DiscoveredType struct {
	Name            string
	EmbeddedType    string // TViewCore or TGroupCore
	SourceFile      string
	ExistingMethods map[string]bool
}

func main() {
	fmt.Println("Smart Boilerplate Generator - Analyzing codebase...")

	// 1. Discover all types that embed TViewCore or TGroupCore
	types, err := discoverTypes()
	if err != nil {
		fmt.Printf("Error discovering types: %v\n", err)
		return
	}

	// 2. Get method templates from core types
	viewCoreMethods := getMethodTemplates("TViewCore")
	groupCoreMethods := getMethodTemplates("TGroupCore")

	// 3. Generate boilerplate for each discovered type
	generatedCount := 0
	for _, typeInfo := range types {
		methods := viewCoreMethods
		if typeInfo.EmbeddedType == "TGroupCore" {
			// TGroupCore types get both view and group methods
			methods = append(viewCoreMethods, groupCoreMethods...)
		}

		// Filter out existing methods
		var methodsToGenerate []MethodTemplate
		for _, method := range methods {
			if !typeInfo.ExistingMethods[method.Name] {
				methodsToGenerate = append(methodsToGenerate, method)
			}
		}

		if len(methodsToGenerate) > 0 {
			if generateBoilerplate(typeInfo, methodsToGenerate) {
				generatedCount++
				fmt.Printf("Generated %s_gen.go with %d methods\n",
					strings.ToLower(typeInfo.Name), len(methodsToGenerate))
			}
		}
	}

	fmt.Printf("\nGenerated boilerplate for %d types\n", generatedCount)
}

// discoverTypes finds all types that embed TViewCore or TGroupCore
func discoverTypes() ([]DiscoveredType, error) {
	var types []DiscoveredType

	// Parse all .go files in the current directory
	files, err := filepath.Glob("*.go")
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		// Skip generated files and the generator itself
		if strings.HasSuffix(file, "_gen.go") ||
		   strings.HasPrefix(file, "gen_boilerplate") ||
		   strings.HasSuffix(file, "_test.go") {
			continue
		}

		discovered, err := parseFile(file)
		if err != nil {
			fmt.Printf("Warning: Could not parse %s: %v\n", file, err)
			continue
		}

		types = append(types, discovered...)
	}

	// Sort for consistent output
	sort.Slice(types, func(i, j int) bool {
		return types[i].Name < types[j].Name
	})

	return types, nil
}

// parseFile parses a single Go file and extracts type information
func parseFile(filename string) ([]DiscoveredType, error) {
	var types []DiscoveredType

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// First pass: Find all types that embed TViewCore or TGroupCore
	typeMap := make(map[string]*DiscoveredType)

	ast.Inspect(file, func(n ast.Node) bool {
		if typeSpec, ok := n.(*ast.TypeSpec); ok {
			if structType, ok := typeSpec.Type.(*ast.StructType); ok {
				// Check fields for embedded types
				for _, field := range structType.Fields.List {
					if field.Names == nil { // Anonymous field (embedding)
						var embeddedType string
						if ident, ok := field.Type.(*ast.Ident); ok {
							embeddedType = ident.Name
						} else if starExpr, ok := field.Type.(*ast.StarExpr); ok {
							if ident, ok := starExpr.X.(*ast.Ident); ok {
								embeddedType = ident.Name
							}
						}

						if embeddedType == "TViewCore" || embeddedType == "TGroupCore" {
							// Skip the core types themselves and TProgramCore
							if typeSpec.Name.Name != "TViewCore" &&
							   typeSpec.Name.Name != "TGroupCore" &&
							   typeSpec.Name.Name != "TProgramCore" {
								typeMap[typeSpec.Name.Name] = &DiscoveredType{
									Name:            typeSpec.Name.Name,
									EmbeddedType:    embeddedType,
									SourceFile:      filename,
									ExistingMethods: make(map[string]bool),
								}
							}
						}
					}
				}
			}
		}
		return true
	})

	// Second pass: Find existing methods for discovered types
	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Recv != nil {
			// Get receiver type name
			if len(fn.Recv.List) > 0 {
				var typeName string
				if starExpr, ok := fn.Recv.List[0].Type.(*ast.StarExpr); ok {
					if ident, ok := starExpr.X.(*ast.Ident); ok {
						typeName = ident.Name
					}
				} else if ident, ok := fn.Recv.List[0].Type.(*ast.Ident); ok {
					typeName = ident.Name
				}

				// If this type is one we're tracking, record the method
				if dt, exists := typeMap[typeName]; exists {
					dt.ExistingMethods[fn.Name.Name] = true
				}
			}
		}
		return true
	})

	// Convert map to slice
	for _, dt := range typeMap {
		types = append(types, *dt)
	}

	return types, nil
}

// getMethodTemplates extracts boilerplate templates for a core type
func getMethodTemplates(coreType string) []MethodTemplate {
	// These are the standard boilerplate methods
	// In a more sophisticated version, we could extract these from comments
	// in the actual core type files

	if coreType == "TViewCore" {
		return []MethodTemplate{
			{
				Name:    "DrawView",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.drawViewHelper({{.Receiver}})",
			},
			{
				Name:    "PrevView",
				Params:  "",
				Returns: "TView",
				Body:    "return {{.Receiver}}.prevViewHelper({{.Receiver}})",
			},
			{
				Name:    "Focus",
				Params:  "",
				Returns: "bool",
				Body:    "return {{.Receiver}}.focusHelper({{.Receiver}})",
			},
			{
				Name:    "SetState",
				Params:  "flags StateFlags, enable bool",
				Returns: "",
				Body:    "{{.Receiver}}.setStateViewHelper({{.Receiver}}, flags, enable)",
			},
			{
				Name:    "Locate",
				Params:  "bounds TRect",
				Returns: "",
				Body:    "{{.Receiver}}.locateHelper({{.Receiver}}, bounds)",
			},
			{
				Name:    "DragView",
				Params:  "event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint",
				Returns: "",
				Body:    "{{.Receiver}}.dragViewHelper({{.Receiver}}, event, mode, limits, minSize, maxSize)",
			},
			{
				Name:    "Show",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.showHelper({{.Receiver}})",
			},
			{
				Name:    "Hide",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.hideHelper({{.Receiver}})",
			},
			{
				Name:    "BlockCursor",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.blockCursorHelper({{.Receiver}})",
			},
			{
				Name:    "NormalCursor",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.normalCursorHelper({{.Receiver}})",
			},
			{
				Name:    "ShutDown",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.shutDownHelper({{.Receiver}})",
			},
			{
				Name:    "MakeFirst",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.makeFirstHelper({{.Receiver}})",
			},
			{
				Name:    "PutInFrontOf",
				Params:  "target TView",
				Returns: "",
				Body:    "{{.Receiver}}.putInFrontOfHelper({{.Receiver}}, target)",
			},
		}
	}

	if coreType == "TGroupCore" {
		// TGroupCore additional methods (on top of TViewCore methods)
		return []MethodTemplate{
			{
				Name:    "SetState",
				Params:  "flags StateFlags, enable bool",
				Returns: "",
				Body:    "{{.Receiver}}.setStateGroupHelper({{.Receiver}}, flags, enable)",
			},
			{
				Name:    "Remove",
				Params:  "view TView",
				Returns: "",
				Body:    "{{.Receiver}}.removeHelper({{.Receiver}}, view)",
			},
			{
				Name:    "Insert",
				Params:  "view TView",
				Returns: "",
				Body:    "{{.Receiver}}.insertHelper({{.Receiver}}, view)",
			},
			{
				Name:    "InsertBefore",
				Params:  "view, before TView",
				Returns: "",
				Body:    "{{.Receiver}}.insertBeforeHelper({{.Receiver}}, view, before)",
			},
			{
				Name:    "Unlock",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.unlockHelper({{.Receiver}})",
			},
			{
				Name:    "ExecView",
				Params:  "view TView",
				Returns: "uint16",
				Body:    "return {{.Receiver}}.execViewHelper({{.Receiver}}, view)",
			},
			{
				Name:    "DrawSubViews",
				Params:  "start, end TView",
				Returns: "",
				Body:    "{{.Receiver}}.drawSubViewsHelper({{.Receiver}}, start, end)",
			},
			{
				Name:    "Redraw",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.redrawHelper({{.Receiver}})",
			},
			{
				Name:    "ResetCurrent",
				Params:  "",
				Returns: "",
				Body:    "{{.Receiver}}.resetCurrentHelper({{.Receiver}})",
			},
		}
	}

	return nil
}

// generateBoilerplate creates a _gen.go file for a type
func generateBoilerplate(typeInfo DiscoveredType, methods []MethodTemplate) bool {
	// Determine receiver name (first letter of type name, lowercase)
	receiver := strings.ToLower(typeInfo.Name[:1])

	// Special cases for readability
	switch typeInfo.Name {
	case "TCheckBox":
		receiver = "cb"
	case "TRadioButton":
		receiver = "rb"
	case "TRadioButtons":
		receiver = "rg"
	case "TApplication":
		receiver = "app"
	case "TScrollBar":
		receiver = "sb"
	case "TStatusLine":
		receiver = "sl"
	case "TListViewer":
		receiver = "lv"
	case "THistoryViewer":
		receiver = "hv"
	case "THistoryWindow":
		receiver = "hw"
	case "TListBox":
		receiver = "lb"
	case "TParamText":
		receiver = "pt"
	case "TSortedListBox":
		receiver = "slb"
	case "TFileDialog":
		receiver = "fd"
	case "TFileInputLine":
		receiver = "fil"
	case "TMultiCheckBoxes":
		receiver = "mcb"
	case "TInputLine":
		receiver = "il"
	case "TStaticText":
		receiver = "st"
	case "ModalDialogHandler":
		receiver = "m"
	}

	// Prepare methods with receiver substitution
	var processedMethods []MethodTemplate
	for _, method := range methods {
		// Skip SetState override for TGroupCore if it already exists
		if method.Name == "SetState" && typeInfo.EmbeddedType == "TGroupCore" {
			// Check if we already have SetState in the list
			hasSetState := false
			for _, pm := range processedMethods {
				if pm.Name == "SetState" {
					hasSetState = true
					break
				}
			}
			if hasSetState {
				continue // Skip duplicate
			}
		}

		processedMethod := method
		processedMethod.Body = strings.ReplaceAll(method.Body, "{{.Receiver}}", receiver)
		processedMethods = append(processedMethods, processedMethod)
	}

	// Generate the file
	filename := strings.ToLower(typeInfo.Name) + "_gen.go"
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Error creating %s: %v\n", filename, err)
		return false
	}
	defer file.Close()

	// Execute template
	tmpl := template.Must(template.New("").Parse(fileTemplate))
	data := struct {
		TypeName string
		Receiver string
		Methods  []MethodTemplate
	}{
		TypeName: typeInfo.Name,
		Receiver: receiver,
		Methods:  processedMethods,
	}

	if err := tmpl.Execute(file, data); err != nil {
		fmt.Printf("Error executing template for %s: %v\n", filename, err)
		return false
	}

	return true
}

const fileTemplate = `// Code generated by gen_boilerplate_smart.go; DO NOT EDIT.

package tvision

{{range .Methods}}
// {{.Name}} implements TView interface
func ({{$.Receiver}} *{{$.TypeName}}) {{.Name}}({{.Params}}){{if .Returns}} {{.Returns}}{{end}} {
	{{.Body}}
}
{{end}}
`