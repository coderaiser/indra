//go:build ignore

package fixture

func isA(path Path) bool {
	if !(path.Node.Size < 2) {
		return false
	}
	return (path).Node.Ok
}
