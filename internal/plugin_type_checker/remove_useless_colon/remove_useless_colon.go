package remove_useless_colon

import (
	"fmt"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func change(value string) string { return strings.TrimSuffix(value, ":") }

func useless(value string) bool { return value == "+:" || value == "-:" }

func Report(p types.Path) string {
	value, _ := checker.Value(p.Node)
	return fmt.Sprintf("Remove useless colon: '%s' -> '%s'", value, change(value))
}

func Fix(p types.Path, _ map[string]any) {
	value, _ := checker.Value(p.Node)
	checker.Set(p.Node, change(value))
}

func Traverse() types.Traverser {
	find := checker.Find(useless)["*ast.BasicLit"]
	return types.Traverser{"*ast.BasicLit": func(p types.Path, push func(types.Path)) {
		if parent, ok := p.ParentPath(); ok && len(checker.Elements(parent.Node)) > 1 {
			find(p, push)
		}
	}}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
