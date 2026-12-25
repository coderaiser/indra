//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"+: -> Ident"}})

var other = create("+: Ident")

var isZ = CreateTypeChecker(Checks{{"+: lower"}, {"+ Ident"}})
