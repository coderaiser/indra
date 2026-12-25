package convert_equal_to_ok

import (
	"coderaiser/indra/internal/plugin_tape/bound"
	. "coderaiser/indra/types"
)

func Report() string { return "convert Equal(x, true) to Ok(x)" }

func Match() Matcher {
	return Matcher{
		"__a.Equal(__b, __c)":     isTrue,
		"__a.DeepEqual(__b, __c)": isTrue,
	}
}

func isTrue(vars Vars, path Path) bool {
	return IsBoolLit(bound.Value(path, vars["__c"]), true)
}

func Replace() Replacer {
	return Replacer{
		"__a.Equal(__b, __c)":           "__a.Ok(__b)",
		"__a.DeepEqual(__b, __c)":       "__a.Ok(__b)",
		"__a.Equal(__b, true, __c)":     "__a.Ok(__b, __c)",
		"__a.DeepEqual(__b, true, __c)": "__a.Ok(__b, __c)",
	}
}

type Plugin struct{}

func (Plugin) Report() string    { return Report() }
func (Plugin) Match() Matcher    { return Match() }
func (Plugin) Replace() Replacer { return Replace() }
