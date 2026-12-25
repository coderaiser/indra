package convert_arrow_to_checker

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"coderaiser/indra/internal/plugin_type_checker/checker"
	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

type arrow struct {
	operation string
	name      ast.Expr
}

func selector(node ast.Expr, root string) ([]string, bool) {
	switch n := node.(type) {
	case *ast.Ident:
		return nil, n.Name == root
	case *ast.ParenExpr:
		return selector(n.X, root)
	case *ast.TypeAssertExpr:
		return selector(n.X, root)
	case *ast.SelectorExpr:
		segments, ok := selector(n.X, root)
		return append(segments, n.Sel.Name), ok
	case *ast.IndexExpr:
		segments, ok := selector(n.X, root)
		index, literal := n.Index.(*ast.BasicLit)
		if !ok || !literal || index.Kind != token.INT {
			return nil, false
		}
		return append(segments, index.Value), true
	}
	return nil, false
}

func body(fn *ast.FuncLit) (ast.Expr, bool) {
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) != 1 || len(fn.Body.List) != 1 {
		return nil, false
	}
	result, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return nil, false
	}
	return result.Results[0], true
}

func analyze(arg ast.Expr) (arrow, bool) {
	elements := checker.Elements(arg)
	if len(elements) != 2 {
		return arrow{}, false
	}
	sign, _ := checker.Value(elements[0])
	fn, ok := elements[1].(*ast.FuncLit)
	if !ok || sign != "+" && sign != "-" {
		return arrow{}, false
	}
	result, ok := body(fn)
	if !ok {
		return arrow{}, false
	}
	not := false
	if unary, ok := result.(*ast.UnaryExpr); ok && unary.Op == token.NOT {
		not, result = true, unary.X
	}
	call, ok := result.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return arrow{}, false
	}
	root := fn.Type.Params.List[0].Names[0].Name
	segments, ok := selector(call.Args[0], root)
	if _, plain := call.Fun.(*ast.FuncLit); plain || !ok || rules.Print(call.Fun) == root {
		return arrow{}, false
	}
	if strings.HasSuffix(rules.Print(fn.Type.Params.List[0].Type), "Path") && len(segments) > 0 && segments[0] == "Node" {
		segments = segments[1:]
	}
	command := strings.Join(segments, ".")
	if not {
		command = strings.TrimSpace(command + " -> !")
	}
	if command != "" {
		sign += ": " + command
	}
	return arrow{sign, call.Fun}, true
}

func find(call *ast.CallExpr, p types.Path, push func(types.Path)) {
	for _, arg := range checker.List(call).Elts {
		if _, ok := analyze(arg); ok {
			push(checker.Child(p, arg))
		}
	}
}

func Report(p types.Path) string {
	found, _ := analyze(p.Node.(ast.Expr))
	return fmt.Sprintf("Convert arrow to checker: '%s', %s", found.operation, rules.Print(found.name))
}

func Fix(p types.Path, _ map[string]any) {
	lit := p.Node.(*ast.CompositeLit)
	found, ok := analyze(lit)
	if ok {
		lit.Elts = []ast.Expr{checker.String(found.operation, lit.Elts[0].Pos()), found.name}
	}
}

func Traverse() types.Traverser { return checker.Calls(find) }

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
