//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"-: Fun", "Ident"},
	{"+: -> +"},
})

var isB = CreateTypeChecker(Checks{
	{"-: -> Ident"},
	{isA},
	{"+: -> +"},
})

var isC = CreateTypeChecker(Checks{
	{"-: Fun", "~", 1},
	{"+: -> +"},
})

var isD = CreateTypeChecker(Checks{
	{"-"},
	{"+: -> +"},
})

var isE = create("a", "b")
