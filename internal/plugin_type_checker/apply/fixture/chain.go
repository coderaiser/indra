//go:build ignore

package fixture

func isA(path Path) bool {
	fun := path.Node.Fun
	return isIdent(fun) && !(path.Node.Args[0] != nil) && path.Node.Size > 1
}
