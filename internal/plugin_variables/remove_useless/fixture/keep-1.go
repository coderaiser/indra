//go:build ignore

package fixture

func f() int {
	x := g()
	h()
	return x
}
