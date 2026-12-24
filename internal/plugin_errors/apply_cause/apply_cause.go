package apply_cause

import (
	"go/ast"
	"strings"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/operator"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "wrap the error with %w" }

func verb(p types.Path, call *ast.CallExpr) (string, bool) {
	if rules.Print(call.Fun) != "fmt.Errorf" || len(call.Args) < 2 {
		return "", false
	}
	format, ok := call.Args[0].(*ast.BasicLit)
	if !ok || strings.Contains(format.Value, "%w") {
		return "", false
	}
	last := call.Args[len(call.Args)-1]
	found := operator.GetType(p, last)
	if found == nil || found.String() != "error" {
		return "", false
	}
	for _, suffix := range []string{"%v\"", "%s\""} {
		if rest, ok := strings.CutSuffix(format.Value, suffix); ok {
			return rest + "%w\"", true
		}
	}
	return "", false
}

func find(p types.Path, push func(types.Path)) {
	if _, ok := verb(p, p.Node.(*ast.CallExpr)); ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	call := p.Node.(*ast.CallExpr)
	if value, ok := verb(p, call); ok {
		call.Args[0].(*ast.BasicLit).Value = value
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.CallExpr": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
