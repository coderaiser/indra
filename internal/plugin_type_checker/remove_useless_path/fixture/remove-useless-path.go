//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"+: path.parentPath -> +"}})
