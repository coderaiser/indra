package remove_useless

import (
	"go/ast"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless return" }

func body(node ast.Node) (*ast.FuncType, *ast.BlockStmt) {
	if decl, ok := node.(*ast.FuncDecl); ok {
		return decl.Type, decl.Body
	}
	lit := node.(*ast.FuncLit)
	return lit.Type, lit.Body
}

func find(p types.Path, push func(types.Path)) {
	kind, block := body(p.Node)
	if kind.Results != nil || block == nil || len(block.List) == 0 {
		return
	}
	if _, ok := block.List[len(block.List)-1].(*ast.ReturnStmt); ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	_, block := body(p.Node)
	block.List = block.List[:len(block.List)-1]
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.FuncDecl": find, "*ast.FuncLit": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
