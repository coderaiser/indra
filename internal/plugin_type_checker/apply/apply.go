package apply

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

type condition struct {
	selector string
	not      bool
	kind     string
	value    string
}

type scope struct {
	roots map[string]string
	types map[string]condition
}

var predicate = regexp.MustCompile(`^(is|has|Is|Has)[A-Z]`)

var inverted = map[string]string{"=": "!=", "!=": "=", "<": ">=", ">": "<=", "<=": ">", ">=": "<"}

var operators = map[token.Token]string{
	token.EQL: "=", token.NEQ: "!=", token.LSS: "<", token.GTR: ">", token.LEQ: "<=", token.GEQ: ">=",
}

func negate(c condition) condition {
	if op, ok := inverted[c.kind]; ok {
		c.kind = op
		return c
	}
	c.not = !c.not
	return c
}

func (s scope) selector(node ast.Expr) (string, bool) {
	switch n := node.(type) {
	case *ast.Ident:
		path, ok := s.roots[n.Name]
		return path, ok
	case *ast.ParenExpr:
		return s.selector(n.X)
	case *ast.TypeAssertExpr:
		return s.selector(n.X)
	case *ast.SelectorExpr:
		path, ok := s.selector(n.X)
		if path == "" && n.Sel.Name == "Node" && ok {
			return "", true
		}
		return join(path, n.Sel.Name), ok
	case *ast.IndexExpr:
		path, ok := s.selector(n.X)
		index, literal := n.Index.(*ast.BasicLit)
		if !literal || index.Kind != token.INT {
			return "", false
		}
		return join(path, index.Value), ok
	case *ast.CallExpr:
		if rules.Print(n.Fun) != "len" || len(n.Args) != 1 {
			return "", false
		}
		path, ok := s.selector(n.Args[0])
		return join(path, "length"), ok
	}
	return "", false
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func (s scope) comparison(n *ast.BinaryExpr) (condition, bool) {
	operator, known := operators[n.Op]
	path, ok := s.selector(n.X)
	if !known || !ok {
		return condition{}, false
	}
	if rules.Print(n.Y) == "nil" {
		return condition{selector: path, kind: "exists", not: operator == "="}, operator == "=" || operator == "!="
	}
	lit, literal := n.Y.(*ast.BasicLit)
	if !literal || lit.Kind != token.STRING && lit.Kind != token.INT {
		return condition{}, false
	}
	return condition{selector: path, kind: operator, value: lit.Value}, true
}

func (s scope) call(n *ast.CallExpr) (condition, bool) {
	name, ok := n.Fun.(*ast.Ident)
	if !ok || !predicate.MatchString(name.Name) || len(n.Args) != 1 {
		return condition{}, false
	}
	path, ok := s.selector(n.Args[0])
	return condition{selector: path, kind: "func", value: name.Name}, ok
}

func (s scope) parse(node ast.Expr) (condition, bool) {
	switch n := node.(type) {
	case *ast.ParenExpr:
		return s.parse(n.X)
	case *ast.UnaryExpr:
		inner, ok := s.parse(n.X)
		return negate(inner), ok && n.Op == token.NOT
	case *ast.BinaryExpr:
		return s.comparison(n)
	case *ast.CallExpr:
		return s.call(n)
	case *ast.Ident:
		if found, ok := s.types[n.Name]; ok {
			return found, true
		}
	}
	path, ok := s.selector(node)
	return condition{selector: path, kind: "bool"}, ok
}

func split(node ast.Expr, op token.Token) []ast.Expr {
	switch n := node.(type) {
	case *ast.ParenExpr:
		return split(n.X, op)
	case *ast.BinaryExpr:
		if n.Op == op {
			return append(split(n.X, op), split(n.Y, op)...)
		}
	}
	return []ast.Expr{node}
}

func entry(sign string, c condition) string {
	not := ""
	if c.not {
		not = "!"
	}
	head := sign
	if c.selector != "" {
		head += ": " + c.selector
	}
	full := sign + ": " + join("", c.selector)
	if c.selector != "" {
		full += " "
	}
	if c.kind == "type" {
		return fmt.Sprintf(`{"%s-> %s%s"}`, full, not, c.value)
	}
	if c.kind == "bool" {
		return fmt.Sprintf(`{"%s-> %strue"}`, full, not)
	}
	if c.kind == "exists" {
		mark := "+"
		if c.not {
			mark = "-"
		}
		return fmt.Sprintf(`{"%s-> %s"}`, full, mark)
	}
	if c.kind == "func" {
		if c.not {
			if c.selector == "" {
				head += ":"
			}
			head += " -> !"
		}
		return fmt.Sprintf(`{"%s", %s}`, head, c.value)
	}
	return fmt.Sprintf(`{"%s", "%s", %s}`, head, c.kind, c.value)
}

func (s scope) chain(sign string, node ast.Expr) ([]string, bool) {
	var out []string
	for _, part := range split(node, token.LOR) {
		found, ok := s.parse(part)
		if !ok {
			return nil, false
		}
		out = append(out, entry(sign, found))
	}
	return out, true
}

func (s scope) result(node ast.Expr) ([]string, bool) {
	switch rules.Print(node) {
	case "true":
		return []string{`{"+: -> +"}`}, true
	case "false":
		return nil, true
	}
	parts := split(node, token.LAND)
	if len(parts) == 1 {
		return s.chain("+", node)
	}
	var out []string
	for i, part := range parts {
		found, ok := s.parse(part)
		if !ok {
			return nil, false
		}
		if i < len(parts)-1 {
			out = append(out, entry("-", negate(found)))
			continue
		}
		out = append(out, entry("+", found))
	}
	return out, true
}

func returned(statements []ast.Stmt) (ast.Expr, bool) {
	if len(statements) != 1 {
		return nil, false
	}
	result, ok := statements[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return nil, false
	}
	return result.Results[0], true
}

func (s scope) branch(n *ast.IfStmt) ([]string, bool) {
	result, ok := returned(n.Body.List)
	if !ok || n.Init != nil || n.Else != nil {
		return nil, false
	}
	sign := map[string]string{"true": "+", "false": "-"}[rules.Print(result)]
	if sign == "" {
		return nil, false
	}
	return s.chain(sign, n.Cond)
}

func (s scope) assign(n *ast.AssignStmt) bool {
	if n.Tok != token.DEFINE || len(n.Rhs) != 1 || len(n.Lhs) > 2 {
		return false
	}
	path, ok := s.selector(n.Rhs[0])
	if !ok {
		return false
	}
	name := rules.Print(n.Lhs[0])
	if len(n.Lhs) == 1 {
		s.roots[name] = path
		return true
	}
	assert, ok := n.Rhs[0].(*ast.TypeAssertExpr)
	if !ok {
		return false
	}
	kind, ok := strings.CutPrefix(rules.Print(assert.Type), "*ast.")
	s.roots[name] = path
	s.types[rules.Print(n.Lhs[1])] = condition{selector: path, kind: "type", value: kind}
	return ok
}

func param(fn *ast.FuncDecl) (string, bool) {
	params, results := fn.Type.Params.List, fn.Type.Results
	if fn.Recv != nil || fn.Body == nil || len(fn.Body.List) == 0 || len(params) != 1 || len(params[0].Names) != 1 {
		return "", false
	}
	kind := rules.Print(params[0].Type)
	if kind != "Path" && kind != "types.Path" || results == nil || len(results.List) != 1 {
		return "", false
	}
	return params[0].Names[0].Name, rules.Print(results.List[0].Type) == "bool"
}

func analyze(fn *ast.FuncDecl) ([]string, bool) {
	name, ok := param(fn)
	if !ok {
		return nil, false
	}
	s := scope{roots: map[string]string{name: ""}, types: map[string]condition{}}
	var out []string
	branches := 0
	last := len(fn.Body.List) - 1
	for _, statement := range fn.Body.List[:last] {
		switch n := statement.(type) {
		case *ast.AssignStmt:
			if !s.assign(n) {
				return nil, false
			}
		case *ast.IfStmt:
			found, ok := s.branch(n)
			if !ok {
				return nil, false
			}
			branches++
			out = append(out, found...)
		default:
			return nil, false
		}
	}
	result, ok := returned(fn.Body.List[last:])
	if !ok {
		return nil, false
	}
	tail, ok := s.result(result)
	if !ok || branches == 0 && len(tail) < 2 {
		return nil, false
	}
	out = append(out, tail...)
	return out, slices.ContainsFunc(out, func(item string) bool { return strings.HasPrefix(item, `{"+`) })
}

func commented(p types.Path, fn *ast.FuncDecl) bool {
	file, ok := p.Stack[0].(*ast.File)
	return ok && slices.ContainsFunc(file.Comments, func(group *ast.CommentGroup) bool {
		return group.Pos() > fn.Body.Pos() && group.End() < fn.Body.End()
	})
}

func find(p types.Path, push func(types.Path)) {
	fn := p.Node.(*ast.FuncDecl)
	if _, ok := analyze(fn); ok && !commented(p, fn) {
		push(p)
	}
}

func Report(p types.Path) string {
	return fmt.Sprintf("Apply type checker to '%s'", p.Node.(*ast.FuncDecl).Name.Name)
}

func Fix(p types.Path, _ map[string]any) {
	fn := p.Node.(*ast.FuncDecl)
	items, ok := analyze(fn)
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
				Args:   []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: "Checks{" + strings.Join(items, ", ") + "}", ValuePos: at}},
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
