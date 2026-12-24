package apply_compound_assignment

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "use compound assignment" }

var compound = map[token.Token]token.Token{
	token.ADD: token.ADD_ASSIGN, token.SUB: token.SUB_ASSIGN, token.MUL: token.MUL_ASSIGN,
	token.QUO: token.QUO_ASSIGN, token.REM: token.REM_ASSIGN, token.AND: token.AND_ASSIGN,
	token.OR: token.OR_ASSIGN, token.XOR: token.XOR_ASSIGN, token.SHL: token.SHL_ASSIGN, token.SHR: token.SHR_ASSIGN,
}

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.AssignStmt)
	if node.Tok != token.ASSIGN || len(node.Lhs) != 1 || len(node.Rhs) != 1 || !rules.Pure(node.Lhs[0]) {
		return
	}
	value, ok := node.Rhs[0].(*ast.BinaryExpr)
	if !ok || !rules.Same(node.Lhs[0], value.X) {
		return
	}
	if _, ok := compound[value.Op]; ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.AssignStmt)
	value := node.Rhs[0].(*ast.BinaryExpr)
	lit, ok := value.Y.(*ast.BasicLit)
	if ok && lit.Value == "1" && (value.Op == token.ADD || value.Op == token.SUB) {
		tok := token.INC
		if value.Op == token.SUB {
			tok = token.DEC
		}
		p.Replace(&ast.IncDecStmt{X: node.Lhs[0], TokPos: node.Lhs[0].End(), Tok: tok})
		return
	}
	node.Tok = compound[value.Op]
	node.Rhs[0] = value.Y
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.AssignStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
