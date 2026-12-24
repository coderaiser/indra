package remove_useless_duplicates

import (
	"go/ast"
	"go/token"
	"slices"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove duplicate assignment" }

func duplicate(list []ast.Stmt) int {
	for i := 1; i < len(list); i++ {
		assign, ok := list[i].(*ast.AssignStmt)
		if !ok || assign.Tok != token.ASSIGN || !rules.Same(list[i-1], assign) {
			continue
		}
		pure := true
		for _, rhs := range assign.Rhs {
			pure = pure && rules.Pure(rhs)
			for _, lhs := range assign.Lhs {
				name, ok := lhs.(*ast.Ident)
				pure = pure && ok && !rules.Uses(rhs, name.Name)
			}
		}
		if pure {
			return i
		}
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if duplicate(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	if at := duplicate(list); at >= 0 {
		rules.SetList(p.Node, slices.Delete(list, at, at+1))
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
