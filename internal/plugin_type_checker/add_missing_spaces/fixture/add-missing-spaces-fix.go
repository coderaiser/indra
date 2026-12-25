//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"+: Name -> Ident"}})
