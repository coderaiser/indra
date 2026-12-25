//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"+: -> +"}})

var isB = CreateTypeChecker(Checks{{"+: -> Ident"}, {"+: -> +"}})
