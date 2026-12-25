package receiver

import (
	"go/ast"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

const operator = `"coderaiser/indra/operator"`

func IsPath(p types.Path, expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && maybePath(ident) && dotImported(p)
}

func maybePath(ident *ast.Ident) bool {
	if ident.Name == "p" || ident.Name == "path" || ident.Obj == nil {
		return true
	}
	field, ok := ident.Obj.Decl.(*ast.Field)
	if !ok {
		return false
	}
	kind := rules.Print(field.Type)
	return kind == "Path" || kind == "types.Path"
}

func dotImported(p types.Path) bool {
	if len(p.Stack) == 0 {
		return false
	}
	file, ok := p.Stack[0].(*ast.File)
	if !ok {
		return false
	}
	for _, spec := range file.Imports {
		if spec.Name != nil && spec.Name.Name == "." && spec.Path.Value == operator {
			return true
		}
	}
	return false
}
