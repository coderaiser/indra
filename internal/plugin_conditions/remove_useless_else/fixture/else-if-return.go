//go:build ignore

package fixture

func f(x, y bool) {
	if x {
		println(1)
	} else if y {
		return
	} else {
		println(2)
	}
}
