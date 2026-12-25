//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: Fun -> !", isIdent}, {"-: Args.0 -> +"}, {"+: Size", ">", 1}})
