//go:build ignore

package fixture

func f(next func() int) int {
	switch next() {
	case 1:
		return 1
	}
	return 0
}
