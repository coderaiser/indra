package remove_same_values_condition

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove condition that checks the assigned value" }

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.IfStmt)
	cond, ok := node.Cond.(*ast.BinaryExpr)
	parent, _ := p.ParentPath()
	if !ok || cond.Op != token.NEQ || node.Init != nil || node.Else != nil || len(node.Body.List) != 1 || rules.List(parent.Node) == nil {
		return
	}
	assign, ok := node.Body.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || !rules.Pure(cond) {
		return
	}
	if _, indexed := assign.Lhs[0].(*ast.IndexExpr); indexed {
		return
	}
	same := rules.Same(cond.X, assign.Lhs[0]) && rules.Same(cond.Y, assign.Rhs[0])
	swapped := rules.Same(cond.Y, assign.Lhs[0]) && rules.Same(cond.X, assign.Rhs[0])
	if same || swapped {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	p.Replace(p.Node.(*ast.IfStmt).Body.List[0])
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.IfStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
