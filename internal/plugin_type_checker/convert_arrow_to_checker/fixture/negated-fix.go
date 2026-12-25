//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{
	{"-: Args.0 -> !", isIdent},
})
