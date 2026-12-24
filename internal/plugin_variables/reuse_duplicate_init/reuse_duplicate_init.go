package reuse_duplicate_init

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "reuse the variable with the same value" }

func chain(expr ast.Expr) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if _, ident := selector.X.(*ast.Ident); ident {
		return true
	}
	return chain(selector.X)
}

func defined(stmt ast.Stmt) (*ast.Ident, ast.Expr, bool) {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil, nil, false
	}
	name, ok := assign.Lhs[0].(*ast.Ident)
	return name, assign.Rhs[0], ok
}

func duplicate(list []ast.Stmt) int {
	for i := 1; i < len(list); i++ {
		first, a, ok := defined(list[i-1])
		_, b, also := defined(list[i])
		if ok && also && chain(a) && rules.Same(a, b) && !rules.Uses(a, first.Name) {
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
		first, _, _ := defined(list[at-1])
		assign := list[at].(*ast.AssignStmt)
		assign.Rhs[0] = &ast.Ident{Name: first.Name, NamePos: assign.Rhs[0].Pos()}
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
