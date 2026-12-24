//go:build ignore

package fixture

func f(a []int) {
	for range a {
		g()
		continue
	}
}
