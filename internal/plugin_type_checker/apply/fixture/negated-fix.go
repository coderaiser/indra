//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: Size", ">=", 2}, {"+: Ok -> true"}})
