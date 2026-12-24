//go:build ignore

package fixture

func f(g func() error) {
	if err := g(); err != nil {
		return
	} else {
		println(err)
	}
}
