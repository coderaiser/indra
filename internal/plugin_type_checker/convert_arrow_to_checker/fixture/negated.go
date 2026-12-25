//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"-", func(path Path) bool { return !isIdent((path.Node.Args[0])) }},
})
