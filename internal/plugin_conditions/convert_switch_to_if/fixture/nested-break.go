//go:build ignore

package fixture

func f(x int, y bool) int {
	switch x {
	case 1:
		if y {
			break
		}
		return 1
	}
	return 0
}
