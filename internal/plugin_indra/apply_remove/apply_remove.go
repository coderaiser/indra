package apply_remove

import (
	"go/ast"

	"coderaiser/indra/internal/plugin_indra/receiver"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "use Remove from operator" }

func find(p types.Path, push func(types.Path)) {
	call := p.Node.(*ast.CallExpr)
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Delete" || len(call.Args) != 0 {
		return
	}
	if receiver.IsPath(p, selector.X) {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	call := p.Node.(*ast.CallExpr)
	selector := call.Fun.(*ast.SelectorExpr)
	call.Args = append([]ast.Expr{selector.X}, call.Args...)
	call.Fun = &ast.Ident{Name: "Remove", NamePos: selector.Pos()}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.CallExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
