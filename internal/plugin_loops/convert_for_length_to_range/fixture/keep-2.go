//go:build ignore

package fixture

func f(a []int) {
	for i := 0; i < len(a); i++ {
		a = append(a, i)
	}
}
