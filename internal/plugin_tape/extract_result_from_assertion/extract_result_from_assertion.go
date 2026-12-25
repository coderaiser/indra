package extract_result_from_assertion

import (
	"go/ast"

	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Report() string { return "extract inline expression from assertion" }

func Match() Matcher {
	return Matcher{
		"__a.Equal(__b(__args), __c)":     noResultInScope,
		"__a.DeepEqual(__b(__args), __c)": noResultInScope,
		"__a.Equal(__x + __y, __c)":       noResultInScope,
		"__a.DeepEqual(__x + __y, __c)":   noResultInScope,

		"__a.Equal(__b, __c)":     extractExpected,
		"__a.DeepEqual(__b, __c)": extractExpected,
		"DeepEqual(__b, __c)":     extractExpected,
	}
}

func Replace() Replacer {
	return Replacer{
		"__a.Equal(__b(__args), __c)":     "result := __b(__args)\n__a.Equal(result, __c)",
		"__a.DeepEqual(__b(__args), __c)": "result := __b(__args)\n__a.DeepEqual(result, __c)",
		"__a.Equal(__x + __y, __c)":       "result := __x + __y\n__a.Equal(result, __c)",
		"__a.DeepEqual(__x + __y, __c)":   "result := __x + __y\n__a.DeepEqual(result, __c)",
		"__a.Equal(__b, __c)":             "expected := __c\n__a.Equal(__b, expected)",
		"__a.DeepEqual(__b, __c)":         "expected := __c\n__a.DeepEqual(__b, expected)",
		"DeepEqual(__b, __c)":             "expected := __c\nDeepEqual(__b, expected)",
	}
}

func extractExpected(vars Vars, path Path) bool {
	return isOperand(vars["__b"]) && IsCompositeLit(vars["__c"]) && expectedNotDeclared(vars, path)
}

func isOperand(node ast.Node) bool {
	_, literal := node.(*ast.BasicLit)
	return literal || IsIdent(node)
}

// noResultInScope is a guard that rejects re-extraction when a "result"
// variable is already declared in scope (which would shadow the injected
// declaration). Statement matching always runs inside a block.
func noResultInScope(_ Vars, path Path) bool {
	return GetBinding(path, "result") == nil
}

// expectedNotDeclared rejects composite-literal extraction when an "expected"
// variable is already declared in scope.
func expectedNotDeclared(_ Vars, path Path) bool {
	return GetBinding(path, "expected") == nil
}

// Plugin wraps the rule for the registry: a replacer with a Match guard.
type Plugin struct{}

func (Plugin) Report() string    { return Report() }
func (Plugin) Match() Matcher    { return Match() }
func (Plugin) Replace() Replacer { return Replace() }
