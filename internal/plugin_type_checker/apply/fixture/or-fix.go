//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: Ok -> true"}, {"+: -> Ident"}, {"+: Fun -> !", isCall}, {"+: Fun -> +"}})
