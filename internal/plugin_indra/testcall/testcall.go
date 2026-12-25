package testcall

import (
	"go/ast"
	"slices"
	"strconv"

	. "coderaiser/indra/types"
)

var methods = []string{
	"Report",
	"Transform",
	"NoReport",
	"NoTransform",
	"NoReportAfterTransform",
	"ReportWithOptions",
	"TransformWithOptions",
	"NoTransformWithOptions",
	"NoReportWithOptions",
	"ComparePlaces",
}

type Test struct {
	Message *ast.BasicLit
	Body    *ast.BlockStmt
}

func Parse(node ast.Node) (Test, bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) < 2 || !isTest(call.Fun) {
		return Test{}, false
	}
	message, ok := call.Args[1].(*ast.BasicLit)
	if !ok {
		return Test{}, false
	}
	test := Test{Message: message}
	if len(call.Args) > 2 {
		if fn, ok := call.Args[2].(*ast.FuncLit); ok {
			test.Body = fn.Body
		}
	}
	return test, true
}

func isTest(fun ast.Expr) bool {
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		fun = selector.X
	}
	ident, ok := fun.(*ast.Ident)
	return ok && ident.Name == "Test"
}

func (test Test) Calls() []*ast.CallExpr {
	var calls []*ast.CallExpr
	if test.Body == nil {
		return nil
	}
	ast.Inspect(test.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if ok && Method(call) != "" {
			calls = append(calls, call)
		}
		return true
	})
	return calls
}

func Method(call *ast.CallExpr) string {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	ident, ok := selector.X.(*ast.Ident)
	if !ok || ident.Name != "t" || !slices.Contains(methods, selector.Sel.Name) {
		return ""
	}
	return selector.Sel.Name
}

func Text(lit *ast.BasicLit) string {
	text, _ := strconv.Unquote(lit.Value)
	return text
}

func SetText(lit *ast.BasicLit, text string) {
	if lit.Value[0] == '`' {
		lit.Value = "`" + text + "`"
		return
	}
	lit.Value = strconv.Quote(text)
}

func Push(p Path, push func(Path), test Test) {
	p.Stack = append(slices.Clone(p.Stack), p.Node)
	p.Node = test.Message
	push(p)
}
