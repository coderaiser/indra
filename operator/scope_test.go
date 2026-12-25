package operator_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func filePath(src string) types.Path {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", src, parser.ParseComments)
	return types.Path{Node: file, Fset: fset}
}

func TestScopeOperators(t *testing.T) {
	path := filePath("package p\n\nfunc f() {\n\ta(1)\n}\n")
	file := path.Node.(*ast.File)
	body := file.Decls[0].(*ast.FuncDecl).Body
	visited := 0
	operator.TraversePath(path, map[string]func(types.Path){"*ast.CallExpr": func(types.Path) { visited++ }})
	nodes := []ast.Node{body.List[0]}
	values := operator.TemplateValues(body.List[0], "a(__a)")
	all := operator.CompareAll(nodes, "a(__a)") && !operator.CompareAll(nodes, "b()") && !operator.CompareAll(nil, "b()")
	inside := operator.Contains(file, "a(1)") && !operator.Contains(file, "a(2)")
	added := operator.Declare(path, `import "os"`) && operator.Declare(path, "func g() {}")
	bad := operator.Declare(path, "import os") || operator.Declare(path, "func (") || operator.InsertImport(types.Path{}, "os")
	ident := file.Name
	empty := types.Path{}
	nothing := operator.References(empty, ident) == nil && operator.GetType(empty, ident) == nil && !operator.IsUsed(empty, ident)

	Test(t, "operator: traverse and compare", func(t *T) {
		t.Ok(visited == 1 && values != nil && all && inside)
		t.End()
	})

	Test(t, "operator: declare", func(t *T) {
		t.Ok(added && !bad && nothing)
		t.End()
	})
}

func TestFindFileUp(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "marker"), nil, 0644)
	nested := filepath.Join(dir, "a", "b")
	os.MkdirAll(nested, 0755)
	found, ok := operator.FindFileUp(nested, "marker")
	_, missing := operator.FindFileUp(nested, "no-such-marker-file")

	Test(t, "operator: find file up", func(t *T) {
		t.Ok(ok && !missing && found == filepath.Join(dir, "marker"))
		t.End()
	})
}

func TestClearPositions(t *testing.T) {
	Test(t, "scope: clear positions", func(t *T) {
		ident := &ast.Ident{Name: "a", NamePos: 3}
		operator.ClearPositions(ident)
		result := int(ident.Pos())
		t.NotOk(result)
		t.End()
	})
}
