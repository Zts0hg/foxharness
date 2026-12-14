package architecturetest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

/* publicAPISource retains the file-local import bindings for API analysis. */
type publicAPISource struct {
	name    string
	file    *ast.File
	imports map[string]string
}

/* publicAPIReference identifies a declared or inferred reachable public type. */
type publicAPIReference struct {
	name       string
	source     *publicAPISource
	expression ast.Expr
	inferred   bool
}

/*
publicAPIInternalTypeUses follows the package-local type graph reachable from
exported declarations, including aliases and methods on returned local types.
Function bodies are not public types. Inferred exported values are checked from
their declarations; an explicit public type separates initialization machinery
from that public contract without loading or type-checking external libraries.
*/
func publicAPIInternalTypeUses(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var sources []*publicAPISource
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		source := &publicAPISource{name: entry.Name(), file: file, imports: make(map[string]string)}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return nil, err
			}
			name := filepath.Base(path)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			source.imports[name] = path
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		return nil, fmt.Errorf("no production Go files in %s", dir)
	}

	types := make(map[string]*ast.TypeSpec)
	functions := make(map[string]*ast.FuncDecl)
	methods := make(map[string][]*ast.FuncDecl)
	owners := make(map[ast.Node]*publicAPISource)
	values := make(map[string][]publicAPIReference)
	var roots []publicAPIReference
	for _, source := range sources {
		for _, declaration := range source.file.Decls {
			switch declaration := declaration.(type) {
			case *ast.FuncDecl:
				owners[declaration] = source
				if declaration.Recv == nil {
					functions[declaration.Name.Name] = declaration
					if ast.IsExported(declaration.Name.Name) {
						roots = append(roots, publicAPIReference{name: declaration.Name.Name, source: source, expression: declaration.Type})
					}
				} else if ast.IsExported(declaration.Name.Name) {
					name := publicAPIReceiverName(declaration.Recv.List[0].Type)
					methods[name] = append(methods[name], declaration)
				}
			case *ast.GenDecl:
				for _, spec := range declaration.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						types[spec.Name.Name] = spec
						owners[spec] = source
						if ast.IsExported(spec.Name.Name) {
							roots = append(roots, publicAPIReference{name: spec.Name.Name, source: source, expression: spec.Name})
						}
					case *ast.ValueSpec:
						for index, name := range spec.Names {
							refs := []publicAPIReference{{name: name.Name, source: source, expression: spec.Type}}
							if spec.Type == nil {
								refs = nil
								for valueIndex, expression := range spec.Values {
									if len(spec.Values) != len(spec.Names) || valueIndex == index {
										refs = append(refs, publicAPIReference{name: name.Name, source: source, expression: expression, inferred: true})
									}
								}
							}
							values[name.Name] = refs
							if ast.IsExported(name.Name) {
								roots = append(roots, refs...)
							}
						}
					}
				}
			}
		}
	}

	violations := make(map[string]bool)
	for _, root := range roots {
		seen := make(map[string]bool)
		var visitType func(ast.Expr, *publicAPISource, map[string]bool)
		var visitValue func(ast.Expr, *publicAPISource)
		var visitFields func(*ast.FieldList, *publicAPISource, map[string]bool)
		record := func(selector *ast.SelectorExpr, source *publicAPISource) {
			name, ok := selector.X.(*ast.Ident)
			if ok && strings.HasPrefix(source.imports[name.Name], modulePath+"/internal/") {
				violations[root.source.name+": "+root.name+" exposes "+source.imports[name.Name]+"."+selector.Sel.Name] = true
			}
		}
		visitFields = func(fields *ast.FieldList, source *publicAPISource, bound map[string]bool) {
			if fields != nil {
				for _, field := range fields.List {
					visitType(field.Type, source, bound)
				}
			}
		}
		visitType = func(expression ast.Expr, source *publicAPISource, bound map[string]bool) {
			switch value := expression.(type) {
			case *ast.Ident:
				spec := types[value.Name]
				if spec == nil || bound[value.Name] || seen["type:"+value.Name] {
					return
				}
				seen["type:"+value.Name] = true
				typeBound := publicAPITypeParameters(spec.TypeParams, nil)
				visitFields(spec.TypeParams, owners[spec], typeBound)
				visitType(spec.Type, owners[spec], typeBound)
				for _, method := range methods[value.Name] {
					visitType(method.Type, owners[method], nil)
				}
			case *ast.SelectorExpr:
				record(value, source)
			case *ast.FuncType:
				functionBound := publicAPITypeParameters(value.TypeParams, bound)
				visitFields(value.TypeParams, source, functionBound)
				visitFields(value.Params, source, functionBound)
				visitFields(value.Results, source, functionBound)
			case *ast.StructType:
				visitFields(value.Fields, source, bound)
			case *ast.InterfaceType:
				visitFields(value.Methods, source, bound)
			case *ast.StarExpr:
				visitType(value.X, source, bound)
			case *ast.ParenExpr:
				visitType(value.X, source, bound)
			case *ast.ArrayType:
				visitType(value.Elt, source, bound)
			case *ast.MapType:
				visitType(value.Key, source, bound)
				visitType(value.Value, source, bound)
			case *ast.ChanType:
				visitType(value.Value, source, bound)
			case *ast.Ellipsis:
				visitType(value.Elt, source, bound)
			case *ast.IndexExpr:
				visitType(value.X, source, bound)
				visitType(value.Index, source, bound)
			case *ast.IndexListExpr:
				visitType(value.X, source, bound)
				for _, index := range value.Indices {
					visitType(index, source, bound)
				}
			case *ast.UnaryExpr:
				visitType(value.X, source, bound)
			case *ast.BinaryExpr:
				visitType(value.X, source, bound)
				visitType(value.Y, source, bound)
			}
		}
		visitValue = func(expression ast.Expr, source *publicAPISource) {
			switch value := expression.(type) {
			case *ast.CompositeLit:
				visitType(value.Type, source, nil)
			case *ast.FuncLit:
				visitType(value.Type, source, nil)
			case *ast.SelectorExpr:
				record(value, source)
			case *ast.Ident:
				if seen["value:"+value.Name] {
					return
				}
				seen["value:"+value.Name] = true
				if function := functions[value.Name]; function != nil {
					visitType(function.Type, owners[function], nil)
				}
				for _, ref := range values[value.Name] {
					if ref.inferred {
						visitValue(ref.expression, ref.source)
					} else {
						visitType(ref.expression, ref.source, nil)
					}
				}
			case *ast.CallExpr:
				visitType(value.Fun, source, nil)
				visitValue(value.Fun, source)
				if name, ok := value.Fun.(*ast.Ident); ok && oneOf(name.Name, "new", "make") && len(value.Args) > 0 {
					visitType(value.Args[0], source, nil)
				}
			case *ast.UnaryExpr:
				visitValue(value.X, source)
			case *ast.ParenExpr:
				visitValue(value.X, source)
			}
		}
		if root.inferred {
			visitValue(root.expression, root.source)
		} else {
			visitType(root.expression, root.source, nil)
		}
	}
	result := make([]string, 0, len(violations))
	for violation := range violations {
		result = append(result, violation)
	}
	sort.Strings(result)
	return result, nil
}

/*
publicAPITypeParameters copies lexical type-parameter bindings before following
types, avoiding false references to a shadowed package-local alias.
*/
func publicAPITypeParameters(parameters *ast.FieldList, parent map[string]bool) map[string]bool {
	bound := make(map[string]bool, len(parent))
	for name := range parent {
		bound[name] = true
	}
	if parameters != nil {
		for _, field := range parameters.List {
			for _, name := range field.Names {
				bound[name.Name] = true
			}
		}
	}
	return bound
}

/*
publicAPIReceiverName identifies the local type that owns a method without
mistaking pointer or generic receiver syntax for a different public contract.
*/
func publicAPIReceiverName(expression ast.Expr) string {
	switch value := expression.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.StarExpr:
		return publicAPIReceiverName(value.X)
	case *ast.IndexExpr:
		return publicAPIReceiverName(value.X)
	case *ast.IndexListExpr:
		return publicAPIReceiverName(value.X)
	}
	return ""
}
