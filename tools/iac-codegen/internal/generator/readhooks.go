package generator

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// readHookNames are the hooks of a generated resource that change what a read returns. BeforeWrite
// and ValidateConfig do not.
var readHookNames = []string{"BeforeFlatten", "AfterFlatten", "AfterGet", "AfterRead"}

// readHooksOf returns the read hooks that handwritten provider code gives to the generated package
// pkg. It reads the Go files of internal/provider, outside the generated packages and the tests: a
// composite literal of the Hooks type of the package, and an assignment to a hook field in a file
// that imports the package. A literal that is the argument of NewDataSource only gives a hook to the
// data source, so it does not count. It is a scan of the source, because the generator cannot run the
// provider.
func readHooksOf(providerRoot, pkg string) ([]string, error) {
	dir := filepath.Join(providerRoot, "internal", "provider")
	if _, err := os.Stat(dir); err != nil {
		return nil, nil // a synthetic provider has no handwritten code
	}
	suffix := "/internal/provider/generated/" + pkg
	found := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "generated" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		return scanHooks(path, suffix, found)
	})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, name := range readHookNames {
		if found[name] {
			out = append(out, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if !slices.Contains(readHookNames, name) {
			out = append(out, name)
		}
	}
	return out, nil
}

func scanHooks(path, importSuffix string, found map[string]bool) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return err
	}
	alias := importAlias(f, importSuffix)
	if alias == "" {
		return nil
	}
	scanWrappers(f, alias, found)
	dataSourceArgs := map[ast.Node]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			markDataSourceArgs(n, dataSourceArgs)
		case *ast.CompositeLit:
			if isHooksType(n.Type, alias) && !dataSourceArgs[n] {
				scanHooksLiteral(n, found)
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if sel, ok := lhs.(*ast.SelectorExpr); ok && slices.Contains(readHookNames, sel.Sel.Name) {
					found[sel.Sel.Name] = true
				}
			}
		}
		return true
	})
	return nil
}

// importAlias returns the name under which the file imports the package whose path ends with the
// suffix, or "".
func importAlias(f *ast.File, importSuffix string) string {
	alias := ""
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !strings.HasSuffix(p, importSuffix) {
			continue
		}
		alias = filepath.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
	}
	return alias
}

// isHooksType reports whether the expression is the type alias.Hooks.
func isHooksType(e ast.Expr, alias string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Hooks" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == alias
}

// markDataSourceArgs records the arguments of a NewDataSource call: a Hooks literal there gives a hook
// to the data source only.
func markDataSourceArgs(call *ast.CallExpr, args map[ast.Node]bool) {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "NewDataSource" {
		for _, arg := range call.Args {
			args[arg] = true
		}
	}
}

// scanHooksLiteral records the read hooks that a Hooks literal sets. A positional literal sets every
// field in order.
func scanHooksLiteral(lit *ast.CompositeLit, found map[string]bool) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			for _, name := range readHookNames {
				found[name] = true
			}
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && slices.Contains(readHookNames, id.Name) {
			found[id.Name] = true
		}
	}
}

// wrapperMethods are the methods of a resource that a wrapper type can replace, so that the wrapper
// changes what the resource reads or writes.
var wrapperMethods = []string{"Read", "Create", "Update", "ImportState"}

// scanWrappers finds a type that embeds the Resource of the generated package and replaces one of
// its methods. The generated code then is not the whole read.
func scanWrappers(f *ast.File, alias string, found map[string]bool) {
	wrappers := wrapperTypes(f, alias)
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || !slices.Contains(wrapperMethods, fn.Name.Name) {
			continue
		}
		typ := fn.Recv.List[0].Type
		if star, ok := typ.(*ast.StarExpr); ok {
			typ = star.X
		}
		if id, ok := typ.(*ast.Ident); ok && wrappers[id.Name] {
			found["wrapper "+fn.Name.Name+" method"] = true
		}
	}
}

// wrapperTypes returns the names of the struct types of the file that embed alias.Resource.
func wrapperTypes(f *ast.File, alias string) map[string]bool {
	wrappers := map[string]bool{}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok && embedsResource(ts.Type, alias) {
				wrappers[ts.Name.Name] = true
			}
		}
	}
	return wrappers
}

// embedsResource reports whether the type is a struct with an embedded alias.Resource or *alias.Resource.
func embedsResource(t ast.Expr, alias string) bool {
	st, ok := t.(*ast.StructType)
	if !ok {
		return false
	}
	for _, field := range st.Fields.List {
		if len(field.Names) != 0 {
			continue // an embedded field has no name
		}
		typ := field.Type
		if star, ok := typ.(*ast.StarExpr); ok {
			typ = star.X
		}
		if sel, ok := typ.(*ast.SelectorExpr); ok && sel.Sel.Name == "Resource" {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == alias {
				return true
			}
		}
	}
	return false
}
