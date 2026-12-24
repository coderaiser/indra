package evaluate

import (
	"go/ast"
	"go/constant"
	"go/token"
	"strconv"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "evaluate constant condition" }

func literal(expr ast.Expr) (constant.Value, token.Token, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT && lit.Kind != token.STRING {
		return nil, token.ILLEGAL, false
	}
	return constant.MakeFromLiteral(lit.Value, lit.Kind, 0), lit.Kind, true
}

func evaluate(node *ast.BinaryExpr) (bool, bool) {
	left, leftKind, ok := literal(node.X)
	right, rightKind, also := literal(node.Y)
	if !ok || !also || leftKind != rightKind {
		return false, false
	}
	switch node.Op {
	case token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ:
		return constant.Compare(left, node.Op, right), true
	}
	return false, false
}

func find(p types.Path, push func(types.Path)) {
	if _, ok := evaluate(p.Node.(*ast.BinaryExpr)); ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	value, _ := evaluate(p.Node.(*ast.BinaryExpr))
	p.Replace(&ast.Ident{Name: strconv.FormatBool(value), NamePos: p.Node.Pos()})
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BinaryExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
