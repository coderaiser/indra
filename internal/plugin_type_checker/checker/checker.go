package checker

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"coderaiser/indra/internal/rules"
	"coderaiser/indra/types"
)

func IsCall(node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	name := rules.Print(call.Fun)
	return name == "CreateTypeChecker" || name == "operator.CreateTypeChecker"
}

func Value(node ast.Node) (string, bool) {
	lit, ok := node.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, _ := strconv.Unquote(lit.Value)
	return value, true
}

func isHead(p types.Path) bool {
	entry, ok := p.ParentPath()
	if !ok {
		return false
	}
	elements := Elements(entry.Node)
	if len(elements) == 0 || elements[0] != p.Node {
		return false
	}
	list, ok := entry.ParentPath()
	if !ok || !isList(list.Node) {
		return false
	}
	call, ok := list.ParentPath()
	return ok && IsCall(call.Node)
}

func Set(node ast.Node, value string) {
	lit := node.(*ast.BasicLit)
	lit.Value = strconv.Quote(value)
}

func Find(changed func(string) bool) types.Traverser {
	return types.Traverser{"*ast.BasicLit": func(p types.Path, push func(types.Path)) {
		value, ok := Value(p.Node)
		if ok && isHead(p) && changed(value) {
			push(p)
		}
	}}
}

func IsType(name string) bool {
	return slices.Contains(nodeTypes, name)
}

var nodeTypes = strings.Fields(`
	ArrayType AssignStmt BadDecl BadExpr BadStmt BasicLit BinaryExpr BlockStmt BranchStmt
	CallExpr CaseClause ChanType CommClause Comment CommentGroup CompositeLit DeclStmt DeferStmt
	Ellipsis EmptyStmt ExprStmt Field FieldList File ForStmt FuncDecl FuncLit FuncType GenDecl GoStmt
	Ident IfStmt ImportSpec IncDecStmt IndexExpr IndexListExpr InterfaceType KeyValueExpr LabeledStmt
	MapType Package ParenExpr RangeStmt ReturnStmt SelectStmt SelectorExpr SendStmt SliceExpr StarExpr
	StructType SwitchStmt TypeAssertExpr TypeSpec TypeSwitchStmt UnaryExpr ValueSpec
`)

func isList(node ast.Node) bool {
	lit, ok := node.(*ast.CompositeLit)
	if !ok || lit.Type == nil {
		return false
	}
	name := rules.Print(lit.Type)
	return name == "Checks" || name == "operator.Checks"
}

func List(call *ast.CallExpr) *ast.CompositeLit {
	if len(call.Args) != 1 || !isList(call.Args[0]) {
		return &ast.CompositeLit{}
	}
	return call.Args[0].(*ast.CompositeLit)
}

func Elements(node ast.Node) []ast.Expr {
	lit, ok := node.(*ast.CompositeLit)
	if !ok || lit.Type != nil {
		return nil
	}
	return lit.Elts
}

func Head(node ast.Node) (ast.Expr, string, bool) {
	elements := Elements(node)
	if len(elements) == 0 {
		return nil, "", false
	}
	value, ok := Value(elements[0])
	return elements[0], value, ok
}

func String(value string, at token.Pos) *ast.BasicLit {
	return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(value), ValuePos: at}
}

func Calls(visit func(*ast.CallExpr, types.Path, func(types.Path))) types.Traverser {
	return types.Traverser{"*ast.CallExpr": func(p types.Path, push func(types.Path)) {
		if IsCall(p.Node) {
			visit(p.Node.(*ast.CallExpr), p, push)
		}
	}}
}

func Child(p types.Path, node ast.Node) types.Path {
	p.Stack = append(slices.Clone(p.Stack), p.Node, List(p.Node.(*ast.CallExpr)))
	p.Node = node
	p.Cursor = nil
	return p
}
