//go:build ignore

package fixture

func f(n int) {
	for i := 0; i < n; i++ {
		g(i)
	}
}
