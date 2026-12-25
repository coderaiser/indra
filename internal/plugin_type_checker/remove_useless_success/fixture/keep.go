//go:build ignore

package fixture

var isA = CreateTypeChecker("+: -> +")

var isB = CreateTypeChecker("+: -> Ident", "+: -> +")
