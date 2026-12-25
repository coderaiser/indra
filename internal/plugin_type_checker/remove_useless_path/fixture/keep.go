//go:build ignore

package fixture

var isA = CreateTypeChecker("+: -> Ident")

var other = create("+: path.parentPath -> +")
