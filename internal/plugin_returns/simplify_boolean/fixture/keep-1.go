//go:build ignore

package fixture

func f(a int) bool {
	if a > 1 {
		return true
	}
	return a == 0
}
