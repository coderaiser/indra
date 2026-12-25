package bound_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_tape/bound"
	"coderaiser/indra/types"
)

func value(src, name string) string {
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\n\nfunc f(param int) {\n"+src+"\n}\n", 0)
	body := file.Decls[0].(*ast.FuncDecl).Body
	path := types.Path{Node: body, Stack: []ast.Node{file, file.Decls[0], body}}
	result := bound.Value(path, ast.NewIdent(name))
	if lit, ok := result.(*ast.BasicLit); ok {
		return lit.Value
	}
	return result.(*ast.Ident).Name
}

func TestValue(t *testing.T) {
	Test(t, "bound: assignment", func(t *T) {
		result := value("a := 1", "a")
		t.Equal(result, "1")
		t.End()
	})

	Test(t, "bound: declaration", func(t *T) {
		result := value("var a = 2", "a")
		t.Equal(result, "2")
		t.End()
	})

	Test(t, "bound: skips closures", func(t *T) {
		result := value("var b, a = func() {}, 4", "a")
		t.Equal(result, "4")
		t.End()
	})

	Test(t, "bound: unknown name", func(t *T) {
		result := value("", "a")
		t.Equal(result, "a")
		t.End()
	})

	Test(t, "bound: parameter", func(t *T) {
		result := value("", "param")
		t.Equal(result, "param")
		t.End()
	})

	Test(t, "bound: other node", func(t *T) {
		lit := &ast.BasicLit{Value: "3"}
		result := bound.Value(types.Path{}, lit)
		t.Equal(result, ast.Node(lit))
		t.End()
	})
}
