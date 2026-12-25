//go:build ignore

package fixture

func f() {
	a, b := pair()
	t.DeepEqual(x, other(1))
	t.DeepEqual(x, list(1))
	t.DeepEqual(x, pkg.Get())
	t.DeepEqual(x, []int(nil))
	t.DeepEqual(x, b)
	t.DeepEqual(x, unknown)
}
