package convert_deep_equal_to_equal

import (
	"go/ast"
	"go/types"

	"coderaiser/indra/internal/plugin_tape/bound"
	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Report() string { return "Use Equal() when comparing primitives" }

func Match() Matcher {
	return Matcher{
		"__a.DeepEqual(__b, __c)":      isPrimitiveLit,
		"__a.DeepEqual(__b, __c, __d)": isPrimitiveLit,
	}
}

func Replace() Replacer {
	return Replacer{
		"__a.DeepEqual(__b, __c)":      "__a.Equal(__b, __c)",
		"__a.DeepEqual(__b, __c, __d)": "__a.Equal(__b, __c, __d)",
	}
}

func isPrimitiveLit(vars Vars, path Path) bool {
	return isPrimitiveValue(bound.Value(path, vars["__c"]))
}

func isPrimitiveValue(node ast.Node) bool {
	if IsPrimitive(node) {
		return true
	}
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		if fun.Name == "montag" {
			return true
		}
		kind, ok := types.Universe.Lookup(fun.Name).(*types.TypeName)
		if !ok {
			return false
		}
		_, basic := kind.Type().(*types.Basic)
		return basic && len(call.Args) == 1 && isPrimitiveValue(call.Args[0])
	case *ast.SelectorExpr:
		return Compare(fun, "fmt.Sprintf") || Compare(fun, "strings.Join")
	}
	return false
}

// Plugin wraps the rule for the registry: a replacer with a Match guard.
type Plugin struct{}

func (Plugin) Report() string    { return Report() }
func (Plugin) Match() Matcher    { return Match() }
func (Plugin) Replace() Replacer { return Replace() }
