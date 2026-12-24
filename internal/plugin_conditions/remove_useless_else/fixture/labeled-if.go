//go:build ignore

package fixture

func f(x bool) {
loop:
	if x {
		return
	} else {
		goto loop
	}
}
