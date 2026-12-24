//go:build ignore

package fixture

func f(o T) {
	a := o.x.y
	b := o.x.y
	g(a, b)
}
