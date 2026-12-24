package remove_useless_loop_condition

import (
	"go/ast"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless loop condition" }

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.ForStmt)
	if value, ok := rules.Bool(node.Cond); ok && value {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	p.Node.(*ast.ForStmt).Cond = nil
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ForStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
