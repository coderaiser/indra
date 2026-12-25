package apply_insert_before_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_indra/apply_insert_before"
	"coderaiser/indra/types"
)

func TestDotImport(t *testing.T) {
	pushed := 0
	stacks := [][]ast.Node{nil, {&ast.BlockStmt{}}}
	for _, stack := range stacks {
		for _, method := range []string{"Delete", "Replace", "InsertAfter", "InsertBefore"} {
			call := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent("p"), Sel: ast.NewIdent(method)}}
			if method != "Delete" {
				call.Args = []ast.Expr{ast.NewIdent("a")}
			}
			path := types.Path{Node: call, Stack: stack}
			apply_insert_before.Plugin{}.Traverse()["*ast.CallExpr"](path, func(types.Path) { pushed++ })
		}
	}

	tape.Test(t, "indra: a call outside a file is skipped", func(t *tape.T) {
		t.Equal(pushed, 0)
		t.End()
	})
}
