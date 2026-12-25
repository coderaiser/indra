//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"+: Args.length", "<", 3},
	{"+: Args.length -> !", "=", 3},
	{"+: Fun", isIdent},
})
