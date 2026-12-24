//go:build ignore

package fixture

func f() {
	for i := 0; i < 10; i++ {
		g(i)
	}
}
