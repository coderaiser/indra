//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: -> !", isCall}, {"-: Args.length", "!=", 2}, {"+: Name", "=", "a"}, {"+: Ok -> true"}})
