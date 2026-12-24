package remove_useless

import (
	"go/ast"
	"go/token"
	"slices"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless variable" }

func useless(list []ast.Stmt) int {
	for i := 0; i+1 < len(list); i++ {
		assign, ok := list[i].(*ast.AssignStmt)
		result, also := list[i+1].(*ast.ReturnStmt)
		if !ok || !also || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || len(result.Results) != 1 {
			continue
		}
		name, ok := assign.Lhs[0].(*ast.Ident)
		returned, also := result.Results[0].(*ast.Ident)
		if ok && also && name.Name == returned.Name && !rules.Uses(assign.Rhs[0], name.Name) {
			return i
		}
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if useless(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	at := useless(list)
	if at < 0 {
		return
	}
	assign := list[at].(*ast.AssignStmt)
	result := list[at+1].(*ast.ReturnStmt)
	result.Results[0] = assign.Rhs[0]
	result.Return = assign.Pos()
	rules.SetList(p.Node, slices.Delete(list, at, at+1))
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
