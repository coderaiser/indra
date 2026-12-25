package convert_equal_to_not_ok

import (
	"go/ast"

	"coderaiser/indra/internal/plugin_tape/bound"
	. "coderaiser/indra/types"
)

func Report() string { return "convert Equal(x, nil/false) to NotOk(x)" }

func Match() Matcher {
	return Matcher{
		"__a.Equal(__b, __c)":     isFalsy,
		"__a.DeepEqual(__b, __c)": isFalsy,
	}
}

func Replace() Replacer {
	return Replacer{
		"__a.Equal(__b, nil, __c)":       "__a.NotOk(__b, __c)",
		"__a.Equal(__b, false, __c)":     "__a.NotOk(__b, __c)",
		"__a.DeepEqual(__b, nil, __c)":   "__a.NotOk(__b, __c)",
		"__a.DeepEqual(__b, false, __c)": "__a.NotOk(__b, __c)",
		"__a.Equal(__b, __c)":            "__a.NotOk(__b)",
		"__a.DeepEqual(__b, __c)":        "__a.NotOk(__b)",
		"__a.Equal(__b)":                 "__a.NotOk(__b)",
		"__a.NotEqual(__b)":              "__a.Ok(__b)",
	}
}

func isFalsy(vars Vars, p Path) bool {
	value := bound.Value(p, vars["__c"])
	if IsBoolLit(value, false) {
		return true
	}
	ident, ok := value.(*ast.Ident)
	return ok && ident.Name == "nil"
}

type Plugin struct{}

func (Plugin) Report() string    { return Report() }
func (Plugin) Match() Matcher    { return Match() }
func (Plugin) Replace() Replacer { return Replace() }
