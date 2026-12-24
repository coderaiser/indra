package remove_constant

import (
	"go/ast"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove constant condition" }

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.IfStmt)
	value, ok := rules.Bool(node.Cond)
	parent, _ := p.ParentPath()
	if !ok || node.Init != nil || rules.List(parent.Node) == nil {
		return
	}
	if value && rules.Declares(node.Body.List) {
		return
	}
	if block, ok := node.Else.(*ast.BlockStmt); !value && ok && rules.Declares(block.List) {
		return
	}
	push(p)
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.IfStmt)
	value, _ := rules.Bool(node.Cond)
	var keep []ast.Stmt
	switch other := node.Else.(type) {
	case *ast.BlockStmt:
		keep = other.List
	case ast.Stmt:
		keep = []ast.Stmt{other}
	}
	if value {
		keep = node.Body.List
	}
	for i := len(keep) - 1; i >= 0; i-- {
		p.InsertAfter(keep[i])
	}
	p.Delete()
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.IfStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
