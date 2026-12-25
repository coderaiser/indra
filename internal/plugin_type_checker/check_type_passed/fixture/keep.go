//go:build ignore

package fixture

var isA = CreateTypeChecker(Checks{{"-: -> !Ident"}, {"+: Op -> =="}, {"+: Name"}, {"+: Fun.Name -> Report"}})
