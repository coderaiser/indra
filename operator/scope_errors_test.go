package operator_test

import (
	"go/ast"
	"go/importer"
	gotypes "go/types"
	"os"
	"path/filepath"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func TestScopeEdges(t *testing.T) {
	path := filePath("package p\n\nvar a = 1\n\nvar b = a + a\n")
	file := path.Node.(*ast.File)
	info := &gotypes.Info{
		Types: map[ast.Expr]gotypes.TypeAndValue{},
		Defs:  map[*ast.Ident]gotypes.Object{},
		Uses:  map[*ast.Ident]gotypes.Object{},
	}
	checker := gotypes.Config{Importer: importer.ForCompiler(path.Fset, "source", nil)}
	_, _ = checker.Check("p", path.Fset, []*ast.File{file}, info)
	path.Info = func() *gotypes.Info { return info }

	a := file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[0]
	used := len(operator.References(path, a))
	unknown := operator.References(path, ast.NewIdent("z"))
	typed := operator.GetType(path, file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0])
	untyped := operator.GetType(types.Path{}, a)
	inserted := operator.InsertImport(types.Path{Node: file, Fset: path.Fset}, "os")

	dir := filepath.Join(t.TempDir(), "gone")
	_ = os.Mkdir(dir, 0o755)
	t.Chdir(dir)
	_ = os.Remove(dir)
	_, found := operator.FindFileUp(".", "x")

	Test(t, "operator: references are sorted", func(t *T) {
		t.Equal(used, 2)
		t.End()
	})

	Test(t, "operator: unknown identifier has no references", func(t *T) {
		t.NotOk(unknown)
		t.End()
	})

	Test(t, "operator: types", func(t *T) {
		t.Ok(typed != nil && untyped == nil && inserted)
		t.End()
	})

	Test(t, "operator: a removed directory has no files", func(t *T) {
		t.NotOk(found)
		t.End()
	})
}
