package operator

import (
	"go/ast"
	"go/parser"
	"testing"

	"coderaiser/indra/types"

	. "github.com/coderaiser/go-tape"
)

func exprPath(src string) types.Path {
	expr, _ := parser.ParseExpr(src)
	return types.Path{Node: expr}
}

func panics(fn func()) (result bool) {
	defer func() {
		result = recover() != nil
	}()

	fn()

	return
}

func TestCreateTypeChecker(t *testing.T) {
	Test(t, "operator: createTypeChecker: type of node", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: -> CallExpr"}})

		t.Ok(check(exprPath("a()")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no match", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: -> CallExpr"}})

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: not", func(t *T) {
		check := CreateTypeChecker(Checks{
			{"-: -> !CallExpr"},
			{"+: node.Fun.Name -> a"},
		})

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: slice index", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Args.0 -> Ident"}})

		t.Ok(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: index out of range", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Args.1 -> Ident"}})

		t.NotOk(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: missing field", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Wrong -> Ident"}})

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: nil field", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Type -> !Ident"}})
		path := types.Path{Node: &ast.CompositeLit{}}

		t.Ok(check(path))
		t.End()
	})

	Test(t, "operator: createTypeChecker: nil node", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: -> Ident"}})

		t.NotOk(check(types.Path{}))
		t.End()
	})

	Test(t, "operator: createTypeChecker: token", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Op -> !="}})

		t.Ok(check(exprPath("a != b")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: not token", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Op -> !!="}})

		t.NotOk(check(exprPath("a != b")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: parentPath", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: parentPath -> CallExpr"}})
		path := exprPath("a")
		path.Stack = []ast.Node{&ast.CallExpr{}}

		t.Ok(check(path))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no parentPath", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: parentPath -> CallExpr"}})

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: wrong checker", func(t *T) {
		t.Ok(panics(func() {
			CreateTypeChecker(Checks{{"+ CallExpr"}})
		}))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no success checker", func(t *T) {
		t.Ok(panics(func() {
			CreateTypeChecker(Checks{{"-: -> CallExpr"}})
		}))
		t.End()
	})
}

func TestCreateTypeCheckerPresence(t *testing.T) {
	Test(t, "operator: createTypeChecker: exists", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Args.0 -> +"}})

		t.Ok(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: does not exist", func(t *T) {
		check := CreateTypeChecker(Checks{{"+: node.Args.0 -> -"}})

		t.Ok(check(exprPath("a()")))
		t.End()
	})
}

func TestCreateTypeCheckerTuples(t *testing.T) {
	call, _ := parser.ParseExpr(`run(a, "b")`)
	path := types.Path{Node: call}
	isIdent := func(node ast.Node) bool { _, ok := node.(*ast.Ident); return ok }
	isPath := func(p types.Path) bool { return p.Node != nil }
	isTwo := func(value any) bool { return value == 2 }
	check := func(checkers ...[]any) bool { return CreateTypeChecker(checkers)(path) }

	Test(t, "tuple: a function of a node", func(t *T) {
		result := check([]any{"+: Fun", isIdent})
		t.Ok(result)
		t.End()
	})

	Test(t, "tuple: a function of a path, negated", func(t *T) {
		result := check([]any{"+: Fun -> !", isPath})
		t.NotOk(result)
		t.End()
	})

	Test(t, "tuple: a function of a value", func(t *T) {
		result := check([]any{"+: Args.length", isTwo})
		t.Ok(result)
		t.End()
	})

	Test(t, "tuple: a bare function means success", func(t *T) {
		result := check([]any{isPath})
		t.Ok(result)
		t.End()
	})

	Test(t, "tuple: a type name, one element, []any", func(t *T) {
		result := check([]any{"+: Fun", "Ident"}) && check([]any{"+: -> CallExpr"})
		t.Ok(result)
		t.End()
	})

	Test(t, "tuple: a missing value only matches a negation", func(t *T) {
		result := []bool{check([]any{"+: Nope", isIdent}), check([]any{"+: Nope -> !", isIdent})}
		expected := []bool{false, true}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "tuple: comparisons", func(t *T) {
		result := []bool{
			check([]any{"+: Args.length", "=", 2}),
			check([]any{"+: Args.length", "!=", 2}),
			check([]any{"+: Args.length", "<", 3}),
			check([]any{"+: Args.length", ">", 1.5}),
			check([]any{"+: Args.length", "<=", 1}),
			check([]any{"+: Args.length", ">=", 2}),
			check([]any{"+: Fun.Name", "=", "run"}),
			check([]any{"+: Fun.Name", "!=", "run"}),
			check([]any{"+: Fun.Name", "<", "run"}),
			check([]any{"+: Nope", "=", 1}),
			check([]any{"+: Nope", "!=", 1}),
			check([]any{"+: parentPath", "=", 1}),
		}
		expected := []bool{true, false, true, true, false, true, true, false, false, false, true, false}
		t.DeepEqual(result, expected)
		t.End()
	})

	Test(t, "tuple: wrong tuples panic", func(t *T) {
		wrong := Checks{
			{1},
			{},
			{1, "a"},
			{"*", "a"},
			{"+: a -> b", "a"},
			{"+", 1},
			{"+", "~", 1},
		}
		result := 0
		for _, checker := range wrong {
			func() {
				defer func() {
					if recover() != nil {
						result++
					}
				}()
				CreateTypeChecker(Checks{checker})
			}()
		}
		t.Equal(result, len(wrong))
		t.End()
	})
}
