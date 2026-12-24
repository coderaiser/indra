package convert_comparison_to_boolean

import (
	"go/ast"
	"go/token"
	gotypes "go/types"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "convert comparison to boolean" }

func sides(node *ast.BinaryExpr) (ast.Expr, bool, bool) {
	if value, ok := rules.Bool(node.Y); ok {
		return node.X, value, true
	}
	value, ok := rules.Bool(node.X)
	return node.Y, value, ok
}

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.BinaryExpr)
	if node.Op != token.EQL && node.Op != token.NEQ {
		return
	}
	other, _, ok := sides(node)
	if !ok {
		return
	}
	found := operator.GetType(p, other)
	if found == nil {
		return
	}
	if basic, ok := found.(*gotypes.Basic); ok && basic.Info()&gotypes.IsBoolean != 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.BinaryExpr)
	other, value, _ := sides(node)
	if value != (node.Op == token.EQL) {
		other = rules.Not(other)
	}
	p.Replace(other)
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BinaryExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
