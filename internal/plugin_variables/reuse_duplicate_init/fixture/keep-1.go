//go:build ignore

package fixture

func f() {
	a := g()
	b := g()
	h(a, b)
}
