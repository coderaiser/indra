//go:build ignore

package fixture

func f(x int) int {
loop:
	switch x {
	case 1:
		return 1
	}
	x++
	goto loop
}
