//go:build ignore

package fixture

func f(o T) {
	a := o.x.y
	b := a
	g(a, b)
}
