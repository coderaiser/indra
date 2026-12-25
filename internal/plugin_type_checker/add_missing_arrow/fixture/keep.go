//go:build ignore

package fixture

var isA = CreateTypeChecker("+: -> Ident")

var other = create("+: Ident")

var isZ = CreateTypeChecker("+: lower", "+ Ident")
