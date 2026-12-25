package remove_useless_arrow

import (
	"fmt"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func change(value string, comparison bool) string {
	value = strings.Replace(value, "-> ->", "->", 1)
	if comparison && !strings.Contains(value, "!") {
		value = strings.TrimRight(strings.Replace(value, " ->", "", 1), " ")
	}
	return value
}

func comparison(p types.Path) bool {
	parent, _ := p.ParentPath()
	return len(checker.Elements(parent.Node)) == 3
}

func Report(p types.Path) string {
	value, _ := checker.Value(p.Node)
	return fmt.Sprintf("Remove useless arrow: '%s' -> '%s'", value, change(value, comparison(p)))
}

func Fix(p types.Path, _ map[string]any) {
	value, _ := checker.Value(p.Node)
	checker.Set(p.Node, change(value, comparison(p)))
}

func Traverse() types.Traverser {
	all := checker.Find(func(string) bool { return true })["*ast.BasicLit"]
	return types.Traverser{"*ast.BasicLit": func(p types.Path, push func(types.Path)) {
		all(p, func(found types.Path) {
			value, _ := checker.Value(found.Node)
			if change(value, comparison(found)) != value {
				push(found)
			}
		})
	}}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
