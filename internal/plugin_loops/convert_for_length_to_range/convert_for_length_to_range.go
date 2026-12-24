package convert_for_length_to_range

import (
	"go/ast"
	"go/token"
	gotypes "go/types"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "use range over the collection" }

func counter(node *ast.ForStmt) (string, ast.Expr, bool) {
	init, ok := node.Init.(*ast.AssignStmt)
	cond, also := node.Cond.(*ast.BinaryExpr)
	post, third := node.Post.(*ast.IncDecStmt)
	if !ok || !also || !third || init.Tok != token.DEFINE || len(init.Lhs) != 1 || cond.Op != token.LSS || post.Tok != token.INC {
		return "", nil, false
	}
	name, ok := init.Lhs[0].(*ast.Ident)
	start, also := init.Rhs[0].(*ast.BasicLit)
	if !ok || !also || start.Value != "0" || !rules.Same(cond.X, name) || !rules.Same(post.X, name) {
		return "", nil, false
	}
	return name.Name, cond.Y, !rules.Writes(node.Body, name.Name)
}

func collection(limit ast.Expr) (*ast.Ident, bool) {
	call, ok := limit.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	fun, ok := call.Fun.(*ast.Ident)
	target, also := call.Args[0].(*ast.Ident)
	return target, ok && also && fun.Name == "len"
}

func find(p types.Path, push func(types.Path)) {
	node := p.Node.(*ast.ForStmt)
	_, limit, ok := counter(node)
	if !ok {
		return
	}
	target, ok := collection(limit)
	if !ok || rules.Writes(node.Body, target.Name) {
		return
	}
	found := operator.GetType(p, target)
	if found == nil {
		return
	}
	switch found.Underlying().(type) {
	case *gotypes.Slice, *gotypes.Array:
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	node := p.Node.(*ast.ForStmt)
	name, limit, _ := counter(node)
	target, _ := collection(limit)
	p.Replace(&ast.RangeStmt{
		For:  node.For,
		Key:  &ast.Ident{Name: name, NamePos: node.For},
		Tok:  token.DEFINE,
		X:    &ast.Ident{Name: target.Name, NamePos: node.For},
		Body: node.Body,
	})
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ForStmt": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
