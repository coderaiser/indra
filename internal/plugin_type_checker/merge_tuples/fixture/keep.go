//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"+: Fun", isSimple},
	{"+: Fun", isX},
	{"+: Fun", check.fn()},
	{"+: Fun", "Ident"},
	{1, isIdent},
	{"+: Args.length", "<", 3},
	{"+: -> Ident"},
})
