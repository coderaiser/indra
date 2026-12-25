//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"+", isIdent},
	{"+: Fun", isIdent},
	{"+:"},
})
