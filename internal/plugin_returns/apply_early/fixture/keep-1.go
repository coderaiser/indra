//go:build ignore

package fixture

func f(c bool) int {
	var x int
	if c {
		x = 1
	}
	return x
}
