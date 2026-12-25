package remove_useless_match

import (
	"go/ast"

	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func Report(_ Path) string { return "remove useless Match" }

// Fix removes useless Match() decls from file.Decls. node is *ast.File;
// options is unused.
func Fix(p Path, _ map[string]any) {
	file := p.Node.(*ast.File)
	kept := file.Decls[:0]
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Name != nil && fn.Name.Name == "Match" && isUselessMatch(fn) {
			continue
		}
		kept = append(kept, decl)
	}
	file.Decls = kept
}

func Traverse() Traverser {
	return Traverser{"*ast.File": findUselessMatch}
}

// findUselessMatch pushes the file once when it declares a top-level Match()
// function that returns an empty Matcher or an all-nil-guard Matcher.
func findUselessMatch(p Path, push func(Path)) {
	p.Traverse(map[string]func(Path){
		"*ast.FuncDecl": func(declPath Path) {
			fn := declPath.Node.(*ast.FuncDecl)
			if fn.Name.Name != "Match" {
				return
			}
			if isUselessMatch(fn) {
				push(p)
				declPath.Stop()
			}
		},
	})
}

var hasNilValue = CreateTypeChecker(Checks{
	{"+: node.Value.Name -> nil"},
})

// isUselessMatch reports whether fn returns an empty Matcher or a Matcher
// whose every guard is nil. Either form makes Match() deletable: an empty
// Matcher does nothing, and all-nil guards are no-ops.
func isUselessMatch(fn *ast.FuncDecl) bool {
	lit := matcherLit(fn)
	if lit == nil {
		return false
	}
	if len(lit.Elts) == 0 {
		return true
	}
	for _, elt := range lit.Elts {
		if !hasNilValue(Path{Node: elt}) {
			return false
		}
	}
	return true
}

var returnsLiteralMatcher = CreateTypeChecker(Checks{
	{"-: node.Type.Results.List.1 -> +"},
	{"-: node.Type.Results.List.0.Type.Name -> !Matcher"},
	{"-: node.Body.List.1 -> +"},
	{"-: node.Body.List.0 -> !ReturnStmt"},
	{"-: node.Body.List.0.Results.1 -> +"},
	{"+: node.Body.List.0.Results.0 -> CompositeLit"},
})

// matcherLit returns the Matcher{...} composite literal returned by fn, or nil
// if fn does not have the func Match() Matcher { return Matcher{...} } shape.
func matcherLit(fn *ast.FuncDecl) *ast.CompositeLit {
	if !returnsLiteralMatcher(Path{Node: fn}) {
		return nil
	}
	return fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CompositeLit)
}

// Plugin wraps the rule for the registry: an AST-walking plugin.
type Plugin struct{}

func (Plugin) Report(p Path) string            { return Report(p) }
func (Plugin) Fix(p Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() Traverser             { return Traverse() }
