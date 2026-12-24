package rules

import (
	"go/ast"
	"go/parser"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func expr(src string) ast.Expr {
	out, _ := parser.ParseExpr(src)
	return out
}

func TestHelpers(t *testing.T) {
	block := &ast.BlockStmt{}
	clause := &ast.CaseClause{}
	comm := &ast.CommClause{}
	lists := 0
	for _, node := range []ast.Node{block, clause, comm, expr("a")} {
		SetList(node, []ast.Stmt{&ast.EmptyStmt{}})
		lists += len(List(node))
	}
	nots := Print(Not(expr("!a"))) + Print(Not(expr("a"))) + Print(Not(expr("a || b")))
	pure := Pure(expr("a.b[1] + 2")) && !Pure(expr("f()")) && !Pure(expr("<-c"))

	Test(t, "rules: statement lists", func(t *T) {
		t.Equal(lists, 3)
		t.End()
	})

	Test(t, "rules: negation", func(t *T) {
		t.Equal(nots, "a!a!(a || b)")
		t.End()
	})

	Test(t, "rules: purity", func(t *T) {
		t.Ok(pure)
		t.End()
	})
}
