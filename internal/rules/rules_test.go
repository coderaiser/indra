package rules

import (
	"go/ast"
	"go/parser"
	"go/token"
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

func body(src string) *ast.BlockStmt {
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc f() {\n"+src+"\n}", 0)
	return file.Decls[0].(*ast.FuncDecl).Body
}

func TestStatements(t *testing.T) {
	written := []bool{
		Writes(body("a = 1"), "a"),
		Writes(body("a++"), "a"),
		Writes(body("p(&a)"), "a"),
		Writes(body("for a = range b {}"), "a"),
		Writes(body("p(a)"), "a"),
	}
	declared := []bool{
		Declares(body("var a int").List),
		Declares(body("a := 1").List),
		Declares(body("a = 1").List),
	}
	used := Uses(body("p(a)"), "a")
	continued := HasContinue(body("for { continue }"))
	value, ok := Bool(expr("true"))
	_, other := Bool(expr("a"))

	moved := expr("a(b)")
	Move(moved, 7)

	Test(t, "rules: writes", func(t *T) {
		expected := []bool{true, true, true, true, false}
		t.DeepEqual(written, expected)
		t.End()
	})

	Test(t, "rules: declares", func(t *T) {
		expected := []bool{true, true, false}
		t.DeepEqual(declared, expected)
		t.End()
	})

	Test(t, "rules: uses and continue", func(t *T) {
		t.Ok(used && continued)
		t.End()
	})

	Test(t, "rules: bool", func(t *T) {
		t.Ok(value && ok && !other)
		t.End()
	})

	Test(t, "rules: move", func(t *T) {
		result := int(moved.Pos())
		t.Equal(result, 7)
		t.End()
	})
}

func TestSame(t *testing.T) {
	same := Same(expr("a + b"), expr("a+b"))

	Test(t, "rules: same", func(t *T) {
		t.Ok(same)
		t.End()
	})
}
