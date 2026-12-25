//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"+: Fun", isIdent},
	{"+", func(a, b Path) bool { return isA(a) }},
	{"+", func(a Path) bool { a.Stop(); return true }},
	{"+", func(a Path) bool { return true }},
	{"+", func(a Path) bool { return isA(a, 1) }},
	{"+", func(a Path) bool { return a(a) }},
	{"+", func(a Path) bool { return isA(b) }},
	{"+", func(a Path) bool { return isA(a.Args[i]) }},
	{"+", func(a Path) bool { return isA(run()) }},
	{"+", func(a Path) bool { panic(a) }},
	{"+: Args.length", "<", 3},
})
