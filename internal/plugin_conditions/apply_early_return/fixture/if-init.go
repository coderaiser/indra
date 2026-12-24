//go:build ignore

package fixture

func f(g func() error) {
	if err := g(); err != nil {
		println()
	} else {
		println(err)
	}
}
