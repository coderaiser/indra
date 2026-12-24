//go:build ignore

package fixture

func f(c bool) int {
	var x int
	if c {
		x = 1
	} else {
		x = 2
	}
	return x
}
