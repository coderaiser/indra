package check_if_success_possible

import (
	"go/ast"
	"slices"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func fails(arg ast.Expr) bool {
	_, value, ok := checker.Head(arg)
	return ok && strings.HasPrefix(value, "-")
}

func succeeds(arg ast.Expr) bool { return !fails(arg) }

func find(p types.Path, push func(types.Path)) {
	if checker.IsCall(p.Node) && !slices.ContainsFunc(checker.List(p.Node.(*ast.CallExpr)).Elts, succeeds) {
		push(p)
	}
}

func Report(types.Path) string {
	return "Success path ('+') is absent in Type Checker, all branches routes to fail ('-')"
}

func Fix(types.Path, map[string]any) {}

func Traverse() types.Traverser { return types.Traverser{"*ast.CallExpr": find} }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
