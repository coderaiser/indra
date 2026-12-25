package merge_tuples

import (
	"go/ast"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func typeName(node ast.Expr) string {
	if selector, ok := node.(*ast.SelectorExpr); ok {
		node = selector.Sel
	}
	ident, ok := node.(*ast.Ident)
	if !ok || len(ident.Name) < 3 || !strings.EqualFold(ident.Name[:2], "is") {
		return ""
	}
	if name := ident.Name[2:]; checker.IsType(name) {
		return name
	}
	return ""
}

func merged(arg ast.Expr) (string, bool) {
	elements := checker.Elements(arg)
	if len(elements) != 2 {
		return "", false
	}
	value, ok := checker.Value(elements[0])
	name := typeName(elements[1])
	if !ok || name == "" {
		return "", false
	}
	switch {
	case value == "+" || value == "-":
		value += ": -> "
	case strings.HasSuffix(value, "!"):
	case !strings.HasSuffix(value, "->"):
		value += " -> "
	default:
		value += " "
	}
	return value + name, true
}

func find(call *ast.CallExpr, p types.Path, push func(types.Path)) {
	for _, arg := range checker.List(call).Elts {
		if _, ok := merged(arg); ok {
			push(checker.Child(p, arg))
		}
	}
}

func Report(types.Path) string { return "Merge tuple of type checker" }

func Fix(p types.Path, _ map[string]any) {
	lit := p.Node.(*ast.CompositeLit)
	value, ok := merged(lit)
	if ok {
		lit.Elts = []ast.Expr{checker.String(value, lit.Elts[0].Pos())}
	}
}

func Traverse() types.Traverser { return checker.Calls(find) }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
