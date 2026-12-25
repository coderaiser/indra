package bound

import (
	"go/ast"

	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Value(path Path, node ast.Node) ast.Node {
	ident, ok := node.(*ast.Ident)
	if !ok {
		return node
	}
	binding := GetBinding(path, ident.Name)
	if binding == nil {
		return node
	}
	value := node
	ast.Inspect(binding.Node, func(child ast.Node) bool {
		switch n := child.(type) {
		case *ast.AssignStmt:
			for i, left := range n.Lhs {
				name, ok := left.(*ast.Ident)
				if ok && name.Name == ident.Name && len(n.Lhs) == len(n.Rhs) {
					value = n.Rhs[i]
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if name.Name == ident.Name && i < len(n.Values) {
					value = n.Values[i]
				}
			}
		case *ast.FuncLit:
			return false
		}
		return true
	})
	return value
}
