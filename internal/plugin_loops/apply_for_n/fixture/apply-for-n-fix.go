//go:build ignore

package fixture

func f() {
	for i := range 10 {
		g(i)
	}
}
