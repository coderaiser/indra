package apply_comparison_order

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "put the constant on the right of a comparison" }

var mirrored = map[token.Token]token.Token{token.EQL: token.EQL, token.NEQ: token.NEQ, token.LSS: token.GTR, token.GTR: token.LSS, token.LEQ: token.GEQ, token.GEQ: token.LEQ}

func constant(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		return e.Name == "nil" || e.Name == "true" || e.Name == "false"
	}
	return false
}

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.BinaryExpr)
	if _, ok := mirrored[node.Op]; ok && constant(node.X) && !constant(node.Y) {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.BinaryExpr)
	p.Replace(&ast.BinaryExpr{X: node.Y, Op: mirrored[node.Op], Y: node.X})
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BinaryExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
