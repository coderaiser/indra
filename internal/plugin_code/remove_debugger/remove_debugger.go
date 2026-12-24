package remove_debugger

import (
	"go/ast"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove debug output" }

func find(p types.Path, push func(types.Path)) {
	call, ok := p.Node.(*ast.ExprStmt).X.(*ast.CallExpr)
	parent, _ := p.ParentPath()
	if !ok || rules.List(parent.Node) == nil {
		return
	}
	name := rules.Print(call.Fun)
	if name == "println" || name == "print" || name == "spew.Dump" {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	p.Delete()
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ExprStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
