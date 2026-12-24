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
		check := CreateTypeChecker("+: -> CallExpr")

		t.Ok(check(exprPath("a()")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no match", func(t *T) {
		check := CreateTypeChecker("+: -> CallExpr")

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: not", func(t *T) {
		check := CreateTypeChecker(
			"-: -> !CallExpr",
			"+: node.Fun.Name -> a",
		)

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: slice index", func(t *T) {
		check := CreateTypeChecker("+: node.Args.0 -> Ident")

		t.Ok(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: index out of range", func(t *T) {
		check := CreateTypeChecker("+: node.Args.1 -> Ident")

		t.NotOk(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: missing field", func(t *T) {
		check := CreateTypeChecker("+: node.Wrong -> Ident")

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: nil field", func(t *T) {
		check := CreateTypeChecker("+: node.Type -> !Ident")
		path := types.Path{Node: &ast.CompositeLit{}}

		t.Ok(check(path))
		t.End()
	})

	Test(t, "operator: createTypeChecker: nil node", func(t *T) {
		check := CreateTypeChecker("+: -> Ident")

		t.NotOk(check(types.Path{}))
		t.End()
	})

	Test(t, "operator: createTypeChecker: token", func(t *T) {
		check := CreateTypeChecker("+: node.Op -> !=")

		t.Ok(check(exprPath("a != b")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: not token", func(t *T) {
		check := CreateTypeChecker("+: node.Op -> !!=")

		t.NotOk(check(exprPath("a != b")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: parentPath", func(t *T) {
		check := CreateTypeChecker("+: parentPath -> CallExpr")
		path := exprPath("a")
		path.Stack = []ast.Node{&ast.CallExpr{}}

		t.Ok(check(path))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no parentPath", func(t *T) {
		check := CreateTypeChecker("+: parentPath -> CallExpr")

		t.NotOk(check(exprPath("a")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: wrong checker", func(t *T) {
		t.Ok(panics(func() {
			CreateTypeChecker("+ CallExpr")
		}))
		t.End()
	})

	Test(t, "operator: createTypeChecker: no success checker", func(t *T) {
		t.Ok(panics(func() {
			CreateTypeChecker("-: -> CallExpr")
		}))
		t.End()
	})
}

func TestCreateTypeCheckerPresence(t *testing.T) {
	Test(t, "operator: createTypeChecker: exists", func(t *T) {
		check := CreateTypeChecker("+: node.Args.0 -> +")

		t.Ok(check(exprPath("a(b)")))
		t.End()
	})

	Test(t, "operator: createTypeChecker: does not exist", func(t *T) {
		check := CreateTypeChecker("+: node.Args.0 -> -")

		t.Ok(check(exprPath("a()")))
		t.End()
	})
}
