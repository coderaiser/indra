package simplify_boolean

import (
	"go/ast"
	"slices"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "return the condition" }

func returned(stmt ast.Stmt) (bool, bool) {
	result, ok := stmt.(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return false, false
	}
	return rules.Bool(result.Results[0])
}

func boolean(list []ast.Stmt) int {
	for i := 0; i+1 < len(list); i++ {
		branch, ok := list[i].(*ast.IfStmt)
		if !ok || branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 {
			continue
		}
		inside, ok := returned(branch.Body.List[0])
		after, also := returned(list[i+1])
		if ok && also && inside != after {
			return i
		}
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if boolean(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	at := boolean(list)
	if at < 0 {
		return
	}
	branch := list[at].(*ast.IfStmt)
	cond := branch.Cond
	if value, _ := returned(branch.Body.List[0]); !value {
		cond = rules.Not(cond)
	}
	list[at] = &ast.ReturnStmt{Return: branch.Pos(), Results: []ast.Expr{cond}}
	rules.SetList(p.Node, slices.Delete(list, at+1, at+2))
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
