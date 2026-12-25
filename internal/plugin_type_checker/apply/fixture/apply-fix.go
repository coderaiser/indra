//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: -> !CallExpr"}, {"-: Fun -> -"}, {"+: Fun", isIdent}})
