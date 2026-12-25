//go:build ignore

package fixture

var isReturn = CreateTypeChecker(Checks{{"+: -> ReturnStmt"}})
