//go:build ignore

package fixture

func f(n int) {
	i := 0
	for i < n {
		g(i)
		i++
	}
}
