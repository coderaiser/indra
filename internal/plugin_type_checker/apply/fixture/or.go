//go:build ignore

package fixture

func isA(path Path) bool {
	if (path.Node.Ok) {
		return false
	}
	_, ok := path.Node.(*ast.Ident)
	if ok {
		return true
	}
	return !isCall(path.Node.Fun) || path.Node.Fun != nil
}
