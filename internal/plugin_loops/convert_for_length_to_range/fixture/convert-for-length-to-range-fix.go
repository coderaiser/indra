//go:build ignore

package fixture

func f(a []int) {
	for i := range a {
		g(i, a[i])
	}
}
