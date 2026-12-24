//go:build ignore

package fixture

func f(a []int) {
	for i := 0; i < len(a); i++ {
		g(i, a[i])
	}
}
