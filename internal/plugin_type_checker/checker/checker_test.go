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
	call := parse(`operator.CreateTypeChecker(operator.Checks{{"a"}})`).(*ast.CallExpr)
	list := checker.List(call)
	entry := list.Elts[0]
	argument := checker.Elements(entry)[0]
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

	Test(t, "checker: finds only the first element of a checker", func(t *T) {
		inside := count(types.Path{Node: argument, Stack: []ast.Node{call, list, entry}})
		outside := count(types.Path{Node: argument, Stack: []ast.Node{other, list, entry}})
		noList := count(types.Path{Node: argument, Stack: []ast.Node{call, other, entry}})
		noEntry := count(types.Path{Node: argument, Stack: []ast.Node{other}})
		root := count(types.Path{Node: argument})
		result := []int{inside, outside, noList, noEntry, root, count(types.Path{Node: argument, Stack: []ast.Node{entry}})}
		expected := []int{1, 0, 0, 0, 0, 0}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "checker: sets the value and knows node types", func(t *T) {
		checker.Set(argument, "b")
		value, _ := checker.Value(argument)
		t.Ok(value == "b" && checker.IsType("Ident") && !checker.IsType("Nope"))
		t.End()
	})
}

func TestEntries(t *testing.T) {
	call := parse(`CreateTypeChecker(Checks{{"a"}})`).(*ast.CallExpr)
	entry := checker.List(call).Elts[0]

	Test(t, "checker: the head of a checker", func(t *T) {
		_, result, _ := checker.Head(entry)
		t.Equal(result, "a")
		t.End()
	})

	Test(t, "checker: no head without elements", func(t *T) {
		_, _, result := checker.Head(call)
		t.NotOk(result)
		t.End()
	})

	Test(t, "checker: no list for strings", func(t *T) {
		other := parse(`CreateTypeChecker("a")`).(*ast.CallExpr)
		result := len(checker.List(other).Elts)
		t.Equal(result, 0)
		t.End()
	})

	Test(t, "checker: creates a string", func(t *T) {
		result := checker.String("a", 0).Value
		t.Equal(result, `"a"`)
		t.End()
	})

	Test(t, "checker: visits calls with a child", func(t *T) {
		var result []ast.Node
		visit := checker.Calls(func(found *ast.CallExpr, p types.Path, push func(types.Path)) {
			push(checker.Child(p, checker.List(found).Elts[0]))
		})["*ast.CallExpr"]
		push := func(p types.Path) { result = append(result, p.Node) }
		visit(types.Path{Node: call}, push)
		visit(types.Path{Node: parse("run()")}, push)
		expected := []ast.Node{entry}
		t.DeepEqual(result, expected)
		t.End()
	})
}
