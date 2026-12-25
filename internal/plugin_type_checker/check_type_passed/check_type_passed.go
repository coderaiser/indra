package check_type_passed

import (
	"fmt"
	"go/token"
	"slices"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/types"
)

func passed(value string) string {
	_, rest, _ := strings.Cut(value, ": ")
	selector, expected, ok := strings.Cut(rest, "-> ")
	fields := strings.Split(strings.TrimSpace(selector), ".")
	if !ok || slices.Contains(valueFields, fields[len(fields)-1]) {
		return ""
	}
	return strings.TrimPrefix(expected, "!")
}

func unknown(value string) bool {
	name := passed(value)
	return token.IsIdentifier(name) && token.IsExported(name) && !checker.IsType(name)
}

var valueFields = []string{"Name", "Value", "Op", "Tok", "Kind"}

func Report(p types.Path) string {
	value, _ := checker.Value(p.Node)
	return fmt.Sprintf("Unknown type detected: '%s'", passed(value))
}

func Fix(types.Path, map[string]any) {}

func Traverse() types.Traverser { return checker.Find(unknown) }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
