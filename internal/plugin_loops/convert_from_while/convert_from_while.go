package convert_from_while

import (
	"go/ast"
	"go/token"
	"slices"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "move the counter into the for statement" }

func loop(list []ast.Stmt) int {
	for i := 0; i+1 < len(list); i++ {
		init, ok := list[i].(*ast.AssignStmt)
		node, also := list[i+1].(*ast.ForStmt)
		if !ok || !also || init.Tok != token.DEFINE || len(init.Lhs) != 1 || node.Init != nil || node.Post != nil || node.Cond == nil {
			continue
		}
		name, ok := init.Lhs[0].(*ast.Ident)
		if !ok || !rules.Uses(node.Cond, name.Name) || len(node.Body.List) == 0 || rules.HasContinue(node.Body) {
			continue
		}
		post, ok := node.Body.List[len(node.Body.List)-1].(*ast.IncDecStmt)
		if !ok || !rules.Same(post.X, name) {
			continue
		}
		usedAfter := false
		for _, after := range list[i+2:] {
			usedAfter = usedAfter || rules.Uses(after, name.Name)
		}
		rest := &ast.BlockStmt{List: node.Body.List[:len(node.Body.List)-1]}
		if !usedAfter && !rules.Writes(rest, name.Name) {
			return i
		}
	}
	return -1
}

func find(p types.Path, push func(types.Path)) {
	if loop(rules.List(p.Node)) >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	list := rules.List(p.Node)
	at := loop(list)
	if at < 0 {
		return
	}
	node := list[at+1].(*ast.ForStmt)
	last := len(node.Body.List) - 1
	node.Init = list[at].(*ast.AssignStmt)
	node.Post = node.Body.List[last]
	node.For = node.Init.Pos()
	rules.Move(node.Post, node.Body.Lbrace)
	node.Body.List = node.Body.List[:last]
	rules.SetList(p.Node, slices.Delete(list, at, at+1))
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.BlockStmt": find, "*ast.CaseClause": find, "*ast.CommClause": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
