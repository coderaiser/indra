package add_missing_import

import (
	"go/ast"
	"path"
	"slices"
	"strconv"

	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "add missing import" }

var packages = map[string]string{
	"bufio": "bufio", "bytes": "bytes", "context": "context", "errors": "errors",
	"filepath": "path/filepath", "fmt": "fmt", "io": "io", "json": "encoding/json",
	"maps": "maps", "math": "math", "os": "os", "regexp": "regexp", "slices": "slices",
	"sort": "sort", "strconv": "strconv", "strings": "strings", "sync": "sync", "time": "time",
}

func missing(p types.Path, file *ast.File) []string {
	imported := map[string]bool{}
	for _, spec := range file.Imports {
		value, _ := strconv.Unquote(spec.Path.Value)
		name := path.Base(value)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imported[name] = true
	}
	var out []string
	for _, ident := range file.Unresolved {
		value, known := packages[ident.Name]
		if !known || imported[ident.Name] || slices.Contains(out, value) || !selected(file, ident) {
			continue
		}
		if p.Info != nil && p.Info().Uses[ident] != nil {
			continue
		}
		out = append(out, value)
	}
	return out
}

func selected(file *ast.File, ident *ast.Ident) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		found = found || ok && selector.X == ident
		return !found
	})
	return found
}

func find(p types.Path, push func(types.Path)) {
	if len(missing(p, p.Node.(*ast.File))) > 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	for _, value := range missing(p, p.Node.(*ast.File)) {
		operator.InsertImport(p, value)
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.File": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
