package remove_unused_variables

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestFindingRanges(t *testing.T) {
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\n\nimport \"os\"\n\nfunc f() {}\n", 0)
	imported := &importFinding{file: file, spec: file.Imports[0]}
	declared := &funcDeclFinding{file: file, decl: file.Decls[1].(*ast.FuncDecl)}
	result := imported.End() > imported.Pos() && declared.End() > declared.Pos()

	Test(t, "remove-unused-variables: findings have ranges", func(t *T) {
		t.Ok(result)
		t.End()
	})
}
