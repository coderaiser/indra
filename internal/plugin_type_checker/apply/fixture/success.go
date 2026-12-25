//go:build ignore

package fixture

func isA(path Path) bool {
	if path.Node == nil {
		return false
	}
	return true
}
