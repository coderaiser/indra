package merge_duplicate_functions

import (
	"go/ast"
	"go/token"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "merge duplicate functions" }

func candidate(decl ast.Decl) (*ast.FuncDecl, bool) {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Body == nil || len(fn.Body.List) == 0 {
		return nil, false
	}
	return fn, !fn.Name.IsExported() && fn.Name.Name != "init" && fn.Name.Name != "main"
}

func signature(fn *ast.FuncDecl) string {
	return rules.Print(fn.Type) + rules.Print(fn.Body)
}

func duplicate(file *ast.File) (int, string) {
	seen := map[string]string{}
	for i, decl := range file.Decls {
		fn, ok := candidate(decl)
		if !ok {
			continue
		}
		key := signature(fn)
		if first, ok := seen[key]; ok && !rules.Uses(fn.Body, fn.Name.Name) {
			return i, first
		}
		seen[key] = fn.Name.Name
	}
	return -1, ""
}

func find(p types.Path, push func(types.Path)) {
	if at, _ := duplicate(p.Node.(*ast.File)); at >= 0 {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	file := p.Node.(*ast.File)
	at, first := duplicate(file)
	if at < 0 {
		return
	}
	fn := file.Decls[at].(*ast.FuncDecl)
	file.Decls[at] = &ast.GenDecl{
		Doc:    fn.Doc,
		TokPos: fn.Pos(),
		Tok:    token.VAR,
		Specs: []ast.Spec{&ast.ValueSpec{
			Names:  []*ast.Ident{{Name: fn.Name.Name, NamePos: fn.Pos()}},
			Values: []ast.Expr{&ast.Ident{Name: first, NamePos: fn.Pos()}},
		}},
	}
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.File": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
