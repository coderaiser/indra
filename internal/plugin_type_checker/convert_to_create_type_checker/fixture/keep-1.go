//go:build ignore

package fixture

func isReturn(p Path) bool {
	_, ok := p.Node.(*ast.ReturnStmt)
	return !ok
}
