package testcall_test

import (
	"go/ast"
	"go/parser"
	"testing"

	. "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_indra/testcall"
	"coderaiser/indra/types"
)

func parse(src string) (testcall.Test, bool) {
	node, _ := parser.ParseExpr(src)
	return testcall.Parse(node)
}

func TestParse(t *testing.T) {
	Test(t, "testcall: not a call", func(t *T) {
		_, result := parse("a")
		t.NotOk(result)
		t.End()
	})

	Test(t, "testcall: message is not a literal", func(t *T) {
		_, result := parse("Test(t, message)")
		t.NotOk(result)
		t.End()
	})

	Test(t, "testcall: no callback has no calls", func(t *T) {
		test, _ := parse(`Test.Only(t, "a", callback)`)
		result := len(test.Calls())
		t.NotOk(result)
		t.End()
	})

	Test(t, "testcall: finds calls of t", func(t *T) {
		test, _ := parse(`Test(t, "a", func(t *T) { t.Report(); a.Report(); t.End(); run(); x.t.Report() })`)
		result := len(test.Calls())
		t.Equal(result, 1)
		t.End()
	})
}

func TestText(t *testing.T) {
	Test(t, "testcall: keeps back quotes", func(t *T) {
		lit := &ast.BasicLit{Value: "`a`"}
		testcall.SetText(lit, "b")
		t.Equal(lit.Value, "`b`")
		t.End()
	})

	Test(t, "testcall: quotes text", func(t *T) {
		lit := &ast.BasicLit{Value: `"a"`}
		testcall.SetText(lit, "b")
		result := testcall.Text(lit)
		t.Equal(result, "b")
		t.End()
	})

	Test(t, "testcall: push sends the message", func(t *T) {
		lit := &ast.BasicLit{Value: `"a"`}
		var result ast.Node
		testcall.Push(types.Path{}, func(p types.Path) { result = p.Node }, testcall.Test{Message: lit})
		t.Equal(result, ast.Node(lit))
		t.End()
	})
}
