//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"+", func(node ast.Node) bool { return isIdent(node.(*ast.CallExpr).Fun) }},
})
