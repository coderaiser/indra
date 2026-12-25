//go:build ignore

package fixture

var isA = CreateTypeChecker("-: -> !Ident", "+: Op -> ==", "+: Name", "+: Fun.Name -> Report")
