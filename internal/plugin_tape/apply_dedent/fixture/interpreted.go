//go:build ignore

package fixture

func f() {
	got := dedent.Dedent("\n    hello\n")
	println(got)
}
