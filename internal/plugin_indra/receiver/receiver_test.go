package receiver_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_indra/receiver"
	"coderaiser/indra/types"
)

const source = `package p

import . "coderaiser/indra/operator"

func f(node Path, other types.Path, cursor *Cursor, p int) {
	local := 1
	node.Delete()
	other.Delete()
	p.Delete()
	helloPath.Delete()
	cursor.Delete()
	local.Delete()
	a.b.Delete()
}
`

func found(src string, stack func(*ast.File) []ast.Node) []bool {
	file, _ := parser.ParseFile(token.NewFileSet(), "", src, 0)
	result := []bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok && selector.Sel.Name == "Delete" {
			result = append(result, receiver.IsPath(types.Path{Stack: stack(file)}, selector.X))
		}
		return true
	})
	return result
}

func TestIsPath(t *testing.T) {
	inFile := found(source, func(file *ast.File) []ast.Node { return []ast.Node{file} })
	withoutImport := found("package p\n\nfunc f() {\n\tp.Delete()\n}\n", func(file *ast.File) []ast.Node { return []ast.Node{file} })
	outside := found(source, func(*ast.File) []ast.Node { return nil })
	block := found(source, func(*ast.File) []ast.Node { return []ast.Node{&ast.BlockStmt{}} })

	Test(t, "indra: receiver: a path or an unknown name", func(t *T) {
		expected := []bool{true, true, true, true, false, false, false}
		t.DeepEqual(inFile, expected)
		t.End()
	})

	Test(t, "indra: receiver: needs the dot import", func(t *T) {
		expected := []bool{false}
		t.DeepEqual(withoutImport, expected)
		t.End()
	})

	Test(t, "indra: receiver: needs a file", func(t *T) {
		t.Ok(!outside[0] && !block[0])
		t.End()
	})
}
