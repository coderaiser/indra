package apply_assertions_order

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"slices"

	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Report(path Path) string {
	prev, assertion, _ := find(path)
	return fmt.Sprintf("Use '%s' before '%s'", print(prev), print(assertion))
}

func Fix(path Path, _ map[string]any) {
	prev, assertion, _ := find(path)
	parent, _ := path.ParentPath()
	block := parent.Node.(*ast.BlockStmt)
	from := slices.Index(block.List, prev)
	to := slices.Index(block.List, assertion)
	ClearPositions(prev)
	block.List = slices.Insert(slices.Delete(block.List, from, from+1), to, prev)
}

func Traverse() Traverser {
	return Traverser{
		`__a.End()`: func(path Path, push func(Path)) {
			if _, _, ok := find(path); ok {
				push(path)
			}
		},
	}
}

func find(path Path) (ast.Stmt, ast.Stmt, bool) {
	recv := assertionRecv(path.Node)
	parent, _ := path.ParentPath()
	block, ok := parent.Node.(*ast.BlockStmt)
	if recv == nil || !ok {
		return nil, nil, false
	}
	end := slices.IndexFunc(block.List, func(stmt ast.Stmt) bool { return stmt == path.Node })
	if end < 2 || isAssertion(block.List[end-1], recv) {
		return nil, nil, false
	}
	for i := end - 2; i >= 0; i-- {
		if isAssertion(block.List[i], recv) {
			return block.List[end-1], block.List[i], true
		}
	}
	return nil, nil, false
}

func print(node ast.Node) string {
	var buf bytes.Buffer
	_ = format.Node(&buf, token.NewFileSet(), node)
	return buf.String()
}

// assertionRecv returns the receiver identifier of a <recv>.<method>(...)
// expression statement, or nil.
func assertionRecv(node ast.Node) *ast.Ident {
	stmt, ok := node.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok {
		return nil
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, _ := sel.X.(*ast.Ident)
	return id
}

// isAssertion reports whether node is a method call on the given receiver.
func isAssertion(node ast.Node, recv *ast.Ident) bool {
	r := assertionRecv(node)
	return r != nil && r.Name == recv.Name
}

// Plugin wraps the rule for the registry: an AST-walking plugin.
type Plugin struct{}

func (Plugin) Report(p Path) string            { return Report(p) }
func (Plugin) Fix(p Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() Traverser             { return Traverse() }
