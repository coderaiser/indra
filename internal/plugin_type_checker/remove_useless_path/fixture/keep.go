//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"+: -> Ident"}})

var other = create("+: path.parentPath -> +")
