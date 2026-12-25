package remove_useless_success

import (
	"fmt"
	"go/ast"
	"regexp"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

var (
	success     = regexp.MustCompile(`^\+\s*:?\s*->\s*\+$`)
	failBoolean = regexp.MustCompile(`^-(.*->\s*)([+-])$`)
	failFunc    = regexp.MustCompile(`^-(.*->)\s*(!?)$`)
	failType    = regexp.MustCompile(`^-(.*->\s*)(!?)(\w+)$`)
)

var inverted = map[string]string{"=": "!=", "!=": "=", "<": ">=", ">": "<=", "<=": ">", ">=": "<"}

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

type change struct {
	literal  ast.Expr
	before   string
	after    string
	operator ast.Expr
	inverse  string
}

func mergeFail(node ast.Expr) (change, bool) {
	elements := checker.Elements(node)
	literal, value, ok := checker.Head(node)
	if !ok || !strings.HasPrefix(value, "-") {
		return change{}, false
	}
	switch len(elements) {
	case 0, 1:
		merged, ok := merge(value)
		return change{literal: literal, before: value, after: merged}, ok
	case 2:
		found := failFunc.FindStringSubmatch(value)
		if found == nil {
			return change{}, false
		}
		not := " !"
		if found[2] == "!" {
			not = ""
		}
		return change{literal: literal, before: value, after: "+" + found[1] + not}, true
	}
	name, _ := checker.Value(elements[1])
	inverse, ok := inverted[name]
	return change{literal: literal, before: value, after: "+" + value[1:], operator: elements[1], inverse: inverse}, ok
}

func previous(node ast.Node) (change, bool) {
	if !checker.IsCall(node) {
		return change{}, false
	}
	args := checker.List(node.(*ast.CallExpr)).Elts
	if len(args) < 2 || len(checker.Elements(args[len(args)-1])) > 1 {
		return change{}, false
	}
	_, last, _ := checker.Head(args[len(args)-1])
	found, ok := mergeFail(args[len(args)-2])
	return found, ok && success.MatchString(last)
}

func find(p types.Path, push func(types.Path)) {
	if _, ok := previous(p.Node); ok {
		push(p)
	}
}

func Report(p types.Path) string {
	found, _ := previous(p.Node)
	return fmt.Sprintf("'%s' -> '%s'", found.before, found.after)
}

func Fix(p types.Path, _ map[string]any) {
	found, ok := previous(p.Node)
	if !ok {
		return
	}
	checker.Set(found.literal, found.after)
	if found.operator != nil {
		checker.Set(found.operator, found.inverse)
	}
	list := checker.List(p.Node.(*ast.CallExpr))
	list.Elts = list.Elts[:len(list.Elts)-1]
}

func Traverse() types.Traverser { return types.Traverser{"*ast.CallExpr": find} }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
