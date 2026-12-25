package convert_to_create_type_checker

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func Report(_ types.Path) string { return "use CreateTypeChecker" }

func checked(fn *ast.FuncDecl) (string, bool) {
	params := fn.Type.Params.List
	if fn.Recv != nil || fn.Body == nil || len(params) != 1 || len(params[0].Names) != 1 || len(fn.Body.List) != 2 {
		return "", false
	}
	kind := rules.Print(params[0].Type)
	if kind != "Path" && kind != "types.Path" {
		return "", false
	}
	assign, ok := fn.Body.List[0].(*ast.AssignStmt)
	result, also := fn.Body.List[1].(*ast.ReturnStmt)
	if !ok || !also || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 || len(result.Results) != 1 {
		return "", false
	}
	assert, ok := assign.Rhs[0].(*ast.TypeAssertExpr)
	if !ok || rules.Print(assert.X) != params[0].Names[0].Name+".Node" || rules.Print(assign.Lhs[0]) != "_" || !rules.Same(assign.Lhs[1], result.Results[0]) {
		return "", false
	}
	name, ok := strings.CutPrefix(rules.Print(assert.Type), "*ast.")
	return name, ok
}

func find(p types.Path, push func(types.Path)) {
	if _, ok := checked(p.Node.(*ast.FuncDecl)); ok {
		push(p)
	}
}

func Fix(p types.Path, _ map[string]any) {
	fn := p.Node.(*ast.FuncDecl)
	name, ok := checked(fn)
	if !ok {
		return
	}
	at := fn.Pos()
	p.Replace(&ast.GenDecl{
		Doc:    fn.Doc,
		TokPos: at,
		Tok:    token.VAR,
		Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{{Name: fn.Name.Name, NamePos: at}},
			Values: []ast.Expr{&ast.CallExpr{
				Fun:    &ast.Ident{Name: "CreateTypeChecker", NamePos: at},
				Lparen: at,
				Args: []ast.Expr{&ast.CompositeLit{
					Type:   &ast.Ident{Name: "Checks", NamePos: at},
					Lbrace: at,
					Elts: []ast.Expr{&ast.CompositeLit{
						Lbrace: at,
						Elts:   []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote("+: -> " + name), ValuePos: at}},
						Rbrace: at,
					}},
					Rbrace: at,
				}},
				Rparen: at,
			}},
		}},
	})
}

func Traverse() types.Traverser {
	return types.Traverser{"*ast.FuncDecl": find}
}

type Plugin struct{}

func (Plugin) Report(p types.Path) string            { return Report(p) }
func (Plugin) Fix(p types.Path, opts map[string]any) { Fix(p, opts) }
func (Plugin) Traverse() types.Traverser             { return Traverse() }
