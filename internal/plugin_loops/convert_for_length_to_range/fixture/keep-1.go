//go:build ignore

package fixture

func f(a string) {
	for i := 0; i < len(a); i++ {
		g(a[i])
	}
}
