//go:build ignore

package fixture

func f(a int, err error) {
	if nil != err || 1 < a {
	}
}
