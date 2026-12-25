//go:build ignore

package fixture

func isA(path Path) bool {
	call, ok := path.Node.(*ast.CallExpr)
	if !ok {
		return false
	}
	if call.Fun == nil {
		return false
	}
	return isIdent(call.Fun)
}
