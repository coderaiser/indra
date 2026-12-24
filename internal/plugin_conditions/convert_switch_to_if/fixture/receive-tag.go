//go:build ignore

package fixture

func f(c chan int) int {
	switch <-c {
	case 1:
		return 1
	}
	return 0
}
