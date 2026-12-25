//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: -> Ident"}, {"+: -> CallExpr"}})
