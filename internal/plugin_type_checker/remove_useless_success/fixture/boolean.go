//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: Node.Args -> +"}, {"+: -> +"}})
