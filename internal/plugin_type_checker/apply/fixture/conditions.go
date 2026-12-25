//go:build ignore

package fixture

func isA(path Path) bool {
	if !isCall(path.Node) || len(path.Node.Args) != 2 {
		return false
	}
	if path.Node.Name == "a" {
		return true
	}
	return path.Node.Ok
}
