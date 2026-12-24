//go:build ignore

package fixture

func f() {
	for {
		if x {
			continue
		}
		g()
	}
}
