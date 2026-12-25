package checker_test

import (
	"go/ast"
	"go/parser"
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

func parse(code string) ast.Expr {
	expr, _ := parser.ParseExpr(code)
	return expr
}

func count(path types.Path) int {
	found := 0
	checker.Find(func(string) bool { return true })["*ast.BasicLit"](path, func(types.Path) { found++ })
	return found
}

func TestChecker(t *testing.T) {
	call := parse(`operator.CreateTypeChecker("a")`).(*ast.CallExpr)
	argument := call.Args[0]
	other := parse(`create("a")`).(*ast.CallExpr)
	number, numeric := checker.Value(parse("1"))

	Test(t, "checker: only a call of CreateTypeChecker", func(t *T) {
		t.Ok(checker.IsCall(call) && !checker.IsCall(other) && !checker.IsCall(argument))
		t.End()
	})

	Test(t, "checker: a number is not a value", func(t *T) {
		t.Ok(number == "" && !numeric)
		t.End()
	})

	Test(t, "checker: finds only direct arguments", func(t *T) {
		inside := count(types.Path{Node: argument, Stack: []ast.Node{call}})
		outside := count(types.Path{Node: other.Args[0], Stack: []ast.Node{other}})
		root := count(types.Path{Node: argument})
		expected := []int{1, 0, 0}
		t.DeepEqual([]int{inside, outside, root}, expected)
		t.End()
	})

	Test(t, "checker: sets the value and knows node types", func(t *T) {
		checker.Set(argument, "b")
		value, _ := checker.Value(argument)
		t.Ok(value == "b" && checker.IsType("Ident") && !checker.IsType("Nope"))
		t.End()
	})
}
