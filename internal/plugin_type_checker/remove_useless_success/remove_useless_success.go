package remove_useless_success

import (
	"fmt"
	"go/ast"
	"regexp"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

var (
	success     = regexp.MustCompile(`^\+\s*:?\s*->\s*\+$`)
	failBoolean = regexp.MustCompile(`^-(.*->\s*)([+-])$`)
	failType    = regexp.MustCompile(`^-(.*->\s*)(!?)(\w+)$`)
)

func merge(value string) (string, bool) {
	if found := failBoolean.FindStringSubmatch(value); found != nil {
		flip := map[string]string{"+": "-", "-": "+"}
		return "+" + found[1] + flip[found[2]], true
	}
	if found := failType.FindStringSubmatch(value); found != nil {
		not := "!"
		if found[2] == "!" {
			not = ""
		}
		return "+" + found[1] + not + found[3], true
	}
	return "", false
}

func previous(node ast.Node) (ast.Expr, string, bool) {
	if !checker.IsCall(node) {
		return nil, "", false
	}
	args := node.(*ast.CallExpr).Args
	if len(args) < 2 {
		return nil, "", false
	}
	last, _ := checker.Value(args[len(args)-1])
	fail := args[len(args)-2]
	value, _ := checker.Value(fail)
	_, mergeable := merge(value)
	return fail, value, mergeable && success.MatchString(last)
}

func find(p types.Path, push func(types.Path)) {
	if _, _, ok := previous(p.Node); ok {
		push(p)
	}
}

func Report(p types.Path) string {
	_, value, _ := previous(p.Node)
	merged, _ := merge(value)
	return fmt.Sprintf("'%s' -> '%s'", value, merged)
}

func Fix(p types.Path, _ map[string]any) {
	fail, value, ok := previous(p.Node)
	if !ok {
		return
	}
	merged, _ := merge(value)
	checker.Set(fail, merged)
	call := p.Node.(*ast.CallExpr)
	call.Args = call.Args[:len(call.Args)-1]
}

func Traverse() types.Traverser { return types.Traverser{"*ast.CallExpr": find} }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
