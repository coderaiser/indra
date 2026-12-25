package convert_equal_to_deep_equal

import (
	"go/ast"

	"coderaiser/indra/internal/plugin_tape/bound"
	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

// Top-level exported funcs are readable and testable individually.

func Report() string { return "Equal: use DeepEqual for slices" }

func Match() Matcher {
	return Matcher{
		"__a.Equal(__b, __c)":    needsDeep,
		"Equal(__b, __c)":        needsDeep,
		"__a.NotEqual(__b, __c)": needsDeep,
	}
}

func Replace() Replacer {
	return Replacer{
		"__a.Equal(__b, __c)":    "__a.DeepEqual(__b, __c)",
		"Equal(__b, __c)":        "DeepEqual(__b, __c)",
		"__a.NotEqual(__b, __c)": "__a.NotDeepEqual(__b, __c)",
	}
}

func needsDeep(vars Vars, path Path) bool {
	left := bound.Value(path, vars["__b"])
	right := bound.Value(path, vars["__c"])
	if IsCompositeLit(vars["__b"]) || IsCompositeLit(right) {
		return true
	}
	if !IsIdent(vars["__c"]) {
		return false
	}
	if isTime(left) || isTime(right) {
		return true
	}
	return Extract(vars["__c"]) == "expected" && isBytes(right)
}

func isTime(node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	return ok && (Compare(call.Fun, "time.Date") || Compare(call.Fun, "time.Now"))
}

func isBytes(node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	array, ok := call.Fun.(*ast.ArrayType)
	return ok && Compare(array.Elt, "byte")
}

// Plugin wraps the rule for the registry: a replacer with a Match guard. The
// [match] config already scopes tape rules to *_test.go files, so no per-plugin
// import guard is needed.
type Plugin struct{}

func (Plugin) Report() string    { return Report() }
func (Plugin) Match() Matcher    { return Match() }
func (Plugin) Replace() Replacer { return Replace() }
