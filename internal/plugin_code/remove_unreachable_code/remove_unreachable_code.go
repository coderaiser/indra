package remove_unreachable_code

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove unreachable code" }

func stops(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok != token.FALLTHROUGH
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		name, ok := call.Fun.(*ast.Ident)
		return ok && name.Name == "panic"
	}
	return false
}

func dead(list []ast.Stmt) int {
	for i := 0; i+1 < len(list); i++ {
		if !stops(list[i]) {
			continue
		}
		for _, after := range list[i+1:] {
			if _, ok := after.(*ast.LabeledStmt); ok {
				return -1
			}
		}
		return i + 1
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if dead(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	if at := dead(list); at >= 0 {
		rules.SetList(p.Node, list[:at])
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
