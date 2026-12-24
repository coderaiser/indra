package remove_useless_continue

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless continue" }

func body(node ast.Node) *ast.BlockStmt {
	if loop, ok := node.(*ast.ForStmt); ok {
		return loop.Body
	}
	return node.(*ast.RangeStmt).Body
}

func find(p types.Path, push func(types.Path)) {
	list := body(p.Node).List
	if len(list) == 0 {
		return
	}
	if branch, ok := list[len(list)-1].(*ast.BranchStmt); ok && branch.Tok == token.CONTINUE && branch.Label == nil {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	block := body(p.Node)
	block.List = block.List[:len(block.List)-1]
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ForStmt": find, "*ast.RangeStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
