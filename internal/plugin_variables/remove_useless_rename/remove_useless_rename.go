package remove_useless_rename

import (
	"go/ast"
	"strconv"

	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "remove useless import rename" }

func find(p types.Path, push func(types.Path)) {
	spec := p.Node.(*ast.ImportSpec)
	value, err := strconv.Unquote(spec.Path.Value)
	if err == nil && spec.Name != nil && spec.Name.Name == value {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	p.Node.(*ast.ImportSpec).Name = nil
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.ImportSpec": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
