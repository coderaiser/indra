package add_missing_spaces

import (
	"fmt"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func change(value string) string {
	result := value
	if strings.Contains(value, "->") {
		if !strings.Contains(value, " ->") {
			result = strings.Replace(result, "->", " ->", 1)
		}
		if !strings.Contains(value, "-> ") && !strings.HasSuffix(value, "->") {
			result = strings.Replace(result, "->", "-> ", 1)
		}
	}
	if strings.Contains(value, ":") && !strings.HasSuffix(value, ":") && !strings.Contains(value, ": ") && !strings.Contains(value, ":->") {
		result = strings.Replace(result, ":", ": ", 1)
	}
	return result
}

func changed(value string) bool { return change(value) != value }

func Report(p types.Path) string {
	value, _ := checker.Value(p.Node)
	return fmt.Sprintf("Add missing spaces: '%s' -> '%s'", value, change(value))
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
