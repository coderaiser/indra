//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"-: Args.length", "<", 3},
	{"+: -> +"},
})
