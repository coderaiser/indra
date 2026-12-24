package remove_zero

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless zero" }

func zero(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.INT && lit.Value == "0"
}

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.BinaryExpr)
	switch {
	case node.Op == token.ADD && (zero(node.X) || zero(node.Y)), node.Op == token.SUB && zero(node.Y):
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.BinaryExpr)
	keep := node.X
	if zero(node.X) {
		keep = node.Y
	}
	p.Replace(keep)
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BinaryExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
