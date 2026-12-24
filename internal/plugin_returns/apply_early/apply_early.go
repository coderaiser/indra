package apply_early

import (
	"go/ast"
	"go/token"
	"slices"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "return early instead of assigning in both branches" }

func assigned(block *ast.BlockStmt, name string) (ast.Expr, bool) {
	if len(block.List) != 1 {
		return nil, false
	}
	assign, ok := block.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil, false
	}
	ident, ok := assign.Lhs[0].(*ast.Ident)
	return assign.Rhs[0], ok && ident.Name == name
}

func declared(stmt ast.Stmt, name string) bool {
	decl, ok := stmt.(*ast.DeclStmt)
	if !ok {
		return false
	}
	gen := decl.Decl.(*ast.GenDecl)
	if gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return false
	}
	spec := gen.Specs[0].(*ast.ValueSpec)
	return len(spec.Names) == 1 && spec.Names[0].Name == name && len(spec.Values) == 0
}

func early(list []ast.Stmt) int {
	for i := 0; i+2 < len(list); i++ {
		branch, ok := list[i+1].(*ast.IfStmt)
		result, also := list[i+2].(*ast.ReturnStmt)
		if !ok || !also || branch.Init != nil || len(result.Results) != 1 {
			continue
		}
		other, ok := branch.Else.(*ast.BlockStmt)
		name, also := result.Results[0].(*ast.Ident)
		if !ok || !also || !declared(list[i], name.Name) || rules.Uses(branch.Cond, name.Name) {
			continue
		}
		first, ok := assigned(branch.Body, name.Name)
		second, also := assigned(other, name.Name)
		if ok && also && !rules.Uses(first, name.Name) && !rules.Uses(second, name.Name) {
			return i
		}
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if early(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	at := early(list)
	if at < 0 {
		return
	}
	branch := list[at+1].(*ast.IfStmt)
	result := list[at+2].(*ast.ReturnStmt)
	name := result.Results[0].(*ast.Ident).Name
	first, _ := assigned(branch.Body, name)
	second, _ := assigned(branch.Else.(*ast.BlockStmt), name)
	branch.Body.List = []ast.Stmt{&ast.ReturnStmt{Return: branch.Body.List[0].Pos(), Results: []ast.Expr{first}}}
	branch.Else = nil
	rules.Move(second, result.Results[0].Pos())
	result.Results[0] = second
	list[at] = branch
	list[at+1] = result
	rules.SetList(p.Node, slices.Delete(list, at+2, at+3))
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
