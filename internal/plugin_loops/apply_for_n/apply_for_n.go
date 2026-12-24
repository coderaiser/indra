package apply_for_n

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "use range over an integer" }

func counter(node *ast.ForStmt) (string, ast.Expr, bool) {
	init, ok := node.Init.(*ast.AssignStmt)
	cond, also := node.Cond.(*ast.BinaryExpr)
	post, third := node.Post.(*ast.IncDecStmt)
	if !ok || !also || !third || init.Tok != token.DEFINE || len(init.Lhs) != 1 || cond.Op != token.LSS || post.Tok != token.INC {
		return "", nil, false
	}
	name, ok := init.Lhs[0].(*ast.Ident)
	start, also := init.Rhs[0].(*ast.BasicLit)
	limit, fourth := cond.Y.(*ast.BasicLit)
	if !ok || !also || !fourth || limit.Kind != token.INT || start.Value != "0" || !rules.Same(cond.X, name) || !rules.Same(post.X, name) {
		return "", nil, false
	}
	return name.Name, limit, !rules.Writes(node.Body, name.Name)
}

func find(p types.Path, push func(types.Path)) {
	if _, _, ok := counter(p.Node.(*ast.ForStmt)); ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.ForStmt)
	name, limit, _ := counter(node)
	loop := &ast.RangeStmt{For: node.For, X: limit, Body: node.Body}
	if rules.Uses(node.Body, name) {
		loop.Key = &ast.Ident{Name: name, NamePos: node.For}
		loop.Tok = token.DEFINE
	}
	p.Replace(loop)
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ForStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
