package reverse_comparison

import (
	"go/ast"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

var reversed = map[string]string{"<": ">=", ">": "<=", "<=": ">", ">=": "<"}

func parts(arg ast.Expr) (string, string, bool) {
	elements := checker.Elements(arg)
	if len(elements) != 3 {
		return "", "", false
	}
	value, _ := checker.Value(elements[0])
	operator, _ := checker.Value(elements[1])
	next, ok := reversed[operator]
	return value, next, ok && strings.HasSuffix(value, "!")
}

func find(call *ast.CallExpr, p types.Path, push func(types.Path)) {
	for _, arg := range checker.List(call).Elts {
		if _, _, ok := parts(arg); ok {
			push(checker.Child(p, arg))
		}
	}
}

func Report(types.Path) string { return "Reverse comparison" }

func Fix(p types.Path, _ map[string]any) {
	value, next, ok := parts(p.Node.(ast.Expr))
	if !ok {
		return
	}
	value = strings.TrimSpace(strings.TrimSuffix(value, "!"))
	value = strings.TrimSpace(strings.TrimSuffix(value, "->"))
	elements := checker.Elements(p.Node)
	checker.Set(elements[0], value)
	checker.Set(elements[1], next)
}

func Traverse() types.Traverser { return checker.Calls(find) }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
