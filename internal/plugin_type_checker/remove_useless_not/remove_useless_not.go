package remove_useless_not

import (
	"fmt"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func change(value string) string {
	value = strings.Replace(value, "!+", "-", 1)
	return strings.Replace(value, "!-", "+", 1)
}

func changed(value string) bool { return change(value) != value }

func Report(p types.Path) string {
	value, _ := checker.Value(p.Node)
	return fmt.Sprintf("Avoid useless '!': '%s' -> '%s'", value, change(value))
}

func Fix(p types.Path, _ map[string]any) {
	value, _ := checker.Value(p.Node)
	checker.Set(p.Node, change(value))
}

func Traverse() types.Traverser { return checker.Find(changed) }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
